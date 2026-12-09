package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserAlreadyExists  = errors.New("user already registered with this email")
	ErrInvalidOTP         = errors.New("invalid or expired verification code")
	ErrAccountInactive    = errors.New("account is suspended or inactive")
	ErrValidationFailed   = errors.New("validation failed")
)

type JWTClaims struct {
	UserID     uuid.UUID `json:"user_id"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	IdentityID uuid.UUID `json:"identity_id,omitempty"`
	EkaID      string    `json:"eka_id,omitempty"`
	jwt.RegisteredClaims
}

type OTPEntry struct {
	Code      string
	ExpiresAt time.Time
	Attempts  int
}

type AuthService struct {
	userRepo           repository.UserRepository
	identSvc           *IdentityService
	profRepo           repository.ProfileRepository
	dedupSvc           *DeduplicationService
	auditSvc           *AuditService
	jwtSecret          []byte
	jwtExpirationHours int
	otpStore           map[string]*OTPEntry
	otpMu              sync.RWMutex
	devMode            bool
	mockOTP            string
}

func NewAuthService(
	userRepo repository.UserRepository,
	identSvc *IdentityService,
	profRepo repository.ProfileRepository,
	dedupSvc *DeduplicationService,
	auditSvc *AuditService,
	jwtSecret string,
) *AuthService {
	return &AuthService{
		userRepo:           userRepo,
		identSvc:           identSvc,
		profRepo:           profRepo,
		dedupSvc:           dedupSvc,
		auditSvc:           auditSvc,
		jwtSecret:          []byte(jwtSecret),
		jwtExpirationHours: 24,
		otpStore:           make(map[string]*OTPEntry),
	}
}

// SetJWTExpiration configures JWT token lifetime in hours
func (s *AuthService) SetJWTExpiration(hours int) {
	if hours > 0 {
		s.jwtExpirationHours = hours
	}
}

// SetDevMockOTP enables developer/testing mock OTP behavior
func (s *AuthService) SetDevMockOTP(enabled bool, mockCode string) {
	s.otpMu.Lock()
	defer s.otpMu.Unlock()
	s.devMode = enabled
	s.mockOTP = mockCode
}

// IsDevMockOTPEnabled reports whether mock OTP dev mode is active
func (s *AuthService) IsDevMockOTPEnabled() bool {
	s.otpMu.RLock()
	defer s.otpMu.RUnlock()
	return s.devMode && s.mockOTP != ""
}

func (s *AuthService) pruneExpiredOTPsLocked(now time.Time) {
	for k, v := range s.otpStore {
		if now.After(v.ExpiresAt) {
			delete(s.otpStore, k)
		}
	}
}

func (s *AuthService) RequestOTP(ctx context.Context, target string) (string, error) {
	cleanTarget := strings.TrimSpace(strings.ToLower(target))
	if cleanTarget == "" {
		return "", errors.New("target is required")
	}

	s.otpMu.RLock()
	devEnabled := s.devMode && s.mockOTP != ""
	mockCode := s.mockOTP
	s.otpMu.RUnlock()

	var otp string
	if devEnabled {
		otp = mockCode
	} else {
		// Generate cryptographically secure 6-digit random code
		b := make([]byte, 4)
		if _, err := rand.Read(b); err != nil {
			return "", fmt.Errorf("failed to generate secure random otp: %w", err)
		}
		val := (uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3]))%900000 + 100000
		otp = fmt.Sprintf("%06d", val)
	}

	now := time.Now()
	s.otpMu.Lock()
	s.pruneExpiredOTPsLocked(now)
	s.otpStore[cleanTarget] = &OTPEntry{
		Code:      otp,
		ExpiresAt: now.Add(5 * time.Minute),
		Attempts:  0,
	}
	s.otpMu.Unlock()

	return otp, nil
}

func (s *AuthService) VerifyOTP(ctx context.Context, target, code string) bool {
	cleanTarget := strings.TrimSpace(strings.ToLower(target))
	cleanCode := strings.TrimSpace(code)
	if cleanCode == "" {
		return false
	}

	now := time.Now()
	s.otpMu.Lock()
	defer s.otpMu.Unlock()

	entry, exists := s.otpStore[cleanTarget]
	if !exists {
		if s.devMode && s.mockOTP != "" && cleanCode == s.mockOTP {
			return true
		}
		return false
	}

	if now.After(entry.ExpiresAt) {
		delete(s.otpStore, cleanTarget)
		return false
	}

	if entry.Attempts >= 5 {
		delete(s.otpStore, cleanTarget)
		return false
	}

	if entry.Code == cleanCode {
		delete(s.otpStore, cleanTarget)
		return true
	}

	entry.Attempts++
	return false
}

type RegistrationInput struct {
	Email           string                 `json:"email"`
	Phone           string                 `json:"phone"`
	Password        string                 `json:"password"`
	LegalName       string                 `json:"legal_name"`
	DateOfBirth     string                 `json:"date_of_birth"`
	Gender          string                 `json:"gender,omitempty"`
	ProfilePhotoURL string                 `json:"profile_photo_url,omitempty"`
	AddressLine1    string                 `json:"address_line1,omitempty"`
	City            string                 `json:"city,omitempty"`
	State           string                 `json:"state,omitempty"`
	PostalCode      string                 `json:"postal_code,omitempty"`
	Country         string                 `json:"country,omitempty"`
	OTPCode         string                 `json:"otp_code"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

type AuthResult struct {
	Token    string           `json:"token"`
	User     *domain.User     `json:"user"`
	Identity *domain.Identity `json:"identity"`
	Profile  *domain.Profile  `json:"profile"`
}

func validateRegistrationInput(input RegistrationInput) error {
	cleanEmail := strings.TrimSpace(input.Email)
	if _, err := mail.ParseAddress(cleanEmail); err != nil {
		return fmt.Errorf("%w: invalid email address", ErrValidationFailed)
	}
	if len(input.Password) < 8 || len(input.Password) > 128 {
		return fmt.Errorf("%w: password must be between 8 and 128 characters", ErrValidationFailed)
	}
	if strings.TrimSpace(input.LegalName) == "" || len(strings.TrimSpace(input.LegalName)) > 150 {
		return fmt.Errorf("%w: legal_name must be between 1 and 150 characters", ErrValidationFailed)
	}
	dob := strings.TrimSpace(input.DateOfBirth)
	parsedDOB, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return fmt.Errorf("%w: date_of_birth must be in YYYY-MM-DD format", ErrValidationFailed)
	}
	if parsedDOB.After(time.Now().UTC()) {
		return fmt.Errorf("%w: date_of_birth cannot be in the future", ErrValidationFailed)
	}
	return nil
}

func (s *AuthService) Register(ctx context.Context, input RegistrationInput, ip, ua, reqID string) (*AuthResult, error) {
	if err := validateRegistrationInput(input); err != nil {
		return nil, err
	}

	cleanEmail := strings.TrimSpace(strings.ToLower(input.Email))

	if !s.VerifyOTP(ctx, cleanEmail, input.OTPCode) {
		return nil, ErrInvalidOTP
	}

	existing, _ := s.userRepo.GetByEmail(ctx, cleanEmail)
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now().UTC()
	userID := uuid.New()
	user := &domain.User{
		ID:           userID,
		Email:        cleanEmail,
		Phone:        strings.TrimSpace(input.Phone),
		PasswordHash: string(hashedPassword),
		Role:         domain.RoleUser,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	identity, err := s.identSvc.CreateIdentity(ctx, user.ID, domain.VerificationTier1Basic)
	if err != nil {
		return nil, err
	}

	country := strings.TrimSpace(input.Country)
	if country == "" {
		country = "India"
	}
	profile := &domain.Profile{
		IdentityID:      identity.ID,
		LegalName:       strings.TrimSpace(input.LegalName),
		DateOfBirth:     strings.TrimSpace(input.DateOfBirth),
		Gender:          strings.TrimSpace(input.Gender),
		ProfilePhotoURL: strings.TrimSpace(input.ProfilePhotoURL),
		Phone:           strings.TrimSpace(input.Phone),
		Email:           cleanEmail,
		AddressLine1:    strings.TrimSpace(input.AddressLine1),
		City:            strings.TrimSpace(input.City),
		State:           strings.TrimSpace(input.State),
		PostalCode:      strings.TrimSpace(input.PostalCode),
		Country:         country,
		Metadata:        input.Metadata,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.profRepo.Create(ctx, profile); err != nil {
		return nil, err
	}

	if s.dedupSvc != nil {
		_ = s.dedupSvc.EvaluateDuplicates(ctx, identity.ID, profile)
	}

	token, err := s.generateToken(user, identity)
	if err != nil {
		return nil, err
	}

	_ = s.auditSvc.Record(ctx, &user.ID, "USER", "USER_REGISTERED", "IDENTITY", identity.EkaID, "SUCCESS", ip, ua, reqID, map[string]interface{}{
		"email":  cleanEmail,
		"eka_id": identity.EkaID,
	})

	return &AuthResult{
		Token:    token,
		User:     user,
		Identity: identity,
		Profile:  profile,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, ip, ua, reqID string) (*AuthResult, error) {
	cleanEmail := strings.TrimSpace(strings.ToLower(email))
	user, err := s.userRepo.GetByEmail(ctx, cleanEmail)
	if err != nil || user == nil {
		_ = s.auditSvc.Record(ctx, nil, "ANONYMOUS", "LOGIN_FAILED", "USER", cleanEmail, "DENIED", ip, ua, reqID, map[string]interface{}{
			"reason": "user not found",
		})
		return nil, ErrInvalidCredentials
	}

	if user.Status != domain.IdentityStatusActive {
		_ = s.auditSvc.Record(ctx, &user.ID, "USER", "LOGIN_FAILED", "USER", user.Email, "DENIED", ip, ua, reqID, map[string]interface{}{
			"reason": "account inactive",
		})
		return nil, ErrAccountInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		_ = s.auditSvc.Record(ctx, &user.ID, "USER", "LOGIN_FAILED", "USER", user.Email, "DENIED", ip, ua, reqID, map[string]interface{}{
			"reason": "invalid password",
		})
		return nil, ErrInvalidCredentials
	}

	identity, _ := s.identSvc.GetByUserID(ctx, user.ID)
	var profile *domain.Profile
	if identity != nil {
		profile, _ = s.profRepo.GetByIdentityID(ctx, identity.ID)
	}

	token, err := s.generateToken(user, identity)
	if err != nil {
		return nil, err
	}

	var ekaID string
	if identity != nil {
		ekaID = identity.EkaID
	}

	_ = s.auditSvc.Record(ctx, &user.ID, "USER", "LOGIN_SUCCESS", "USER", user.Email, "SUCCESS", ip, ua, reqID, map[string]interface{}{
		"eka_id": ekaID,
	})

	return &AuthResult{
		Token:    token,
		User:     user,
		Identity: identity,
		Profile:  profile,
	}, nil
}

func (s *AuthService) generateToken(user *domain.User, identity *domain.Identity) (string, error) {
	var identID uuid.UUID
	var ekaID string
	if identity != nil {
		identID = identity.ID
		ekaID = identity.EkaID
	}

	expHours := s.jwtExpirationHours
	if expHours <= 0 {
		expHours = 24
	}

	claims := JWTClaims{
		UserID:     user.ID,
		Email:      user.Email,
		Role:       user.Role,
		IdentityID: identID,
		EkaID:      ekaID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "eka-id-platform",
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func (s *AuthService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}

	if claims, ok := token.Claims.(*JWTClaims); ok {
		return claims, nil
	}

	return nil, errors.New("could not parse claims")
}
