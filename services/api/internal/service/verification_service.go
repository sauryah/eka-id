package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/repository"
)

var (
	ErrVerificationRequestNotFound = errors.New("verification request not found")
	ErrRequestAlreadyProcessed     = errors.New("verification request has already been approved or denied")
	ErrVerificationRequestExpired  = errors.New("verification request has expired")
	ErrUnauthorizedConsent         = errors.New("unauthorized: cannot consent for another identity")
	ErrInvalidVerificationScope    = errors.New("invalid verification scope")
	ErrOrganizationNotFound        = errors.New("organization not found")
)

var allowedVerificationScopes = map[string]bool{
	"identity_valid": true,
	"name_match":     true,
	"legal_name":     true,
	"dob":            true,
	"date_of_birth":  true,
	"phone":          true,
	"email":          true,
	"address":        true,
}

type VerificationService struct {
	verifRepo repository.VerificationRepository
	identRepo repository.IdentityRepository
	profRepo  repository.ProfileRepository
	orgRepo   repository.OrganizationRepository
	auditSvc  *AuditService
}

func NewVerificationService(
	verifRepo repository.VerificationRepository,
	identRepo repository.IdentityRepository,
	profRepo repository.ProfileRepository,
	auditSvc *AuditService,
) *VerificationService {
	return &VerificationService{
		verifRepo: verifRepo,
		identRepo: identRepo,
		profRepo:  profRepo,
		auditSvc:  auditSvc,
	}
}

// SetOrgRepository optionally enables organization existence checks during request creation
func (s *VerificationService) SetOrgRepository(orgRepo repository.OrganizationRepository) {
	s.orgRepo = orgRepo
}

type CreateVerificationRequestInput struct {
	OrgID           uuid.UUID `json:"org_id"`
	EkaID           string    `json:"eka_id"`
	RequestedScopes []string  `json:"requested_scopes"`
	Purpose         string    `json:"purpose"`
	DurationDays    int       `json:"duration_days"`
}

func (s *VerificationService) CreateRequest(ctx context.Context, in CreateVerificationRequestInput, actorID *uuid.UUID) (*domain.VerificationRequest, error) {
	if strings.TrimSpace(in.Purpose) == "" {
		return nil, errors.New("verification purpose is required")
	}
	if len(in.RequestedScopes) == 0 {
		return nil, errors.New("at least one requested scope is required")
	}
	for _, sc := range in.RequestedScopes {
		if !allowedVerificationScopes[sc] {
			return nil, fmt.Errorf("%w: %s", ErrInvalidVerificationScope, sc)
		}
	}

	var orgName string
	if s.orgRepo != nil {
		org, err := s.orgRepo.GetByID(ctx, in.OrgID)
		if err != nil || org == nil {
			return nil, ErrOrganizationNotFound
		}
		orgName = org.Name
	}

	ident, err := s.identRepo.GetByEkaID(ctx, in.EkaID)
	if err != nil {
		return nil, ErrIdentityNotFound
	}

	if in.DurationDays <= 0 {
		in.DurationDays = 7
	} else if in.DurationDays > 30 {
		in.DurationDays = 30
	}

	now := time.Now().UTC()
	req := &domain.VerificationRequest{
		ID:              uuid.New(),
		OrgID:           in.OrgID,
		OrgName:         orgName,
		IdentityID:      ident.ID,
		EkaID:           ident.EkaID,
		RequestedScopes: in.RequestedScopes,
		Purpose:         strings.TrimSpace(in.Purpose),
		Status:          domain.RequestStatusPending,
		ExpiresAt:       now.Add(time.Duration(in.DurationDays) * 24 * time.Hour),
		CreatedAt:       now,
	}

	if err := s.verifRepo.CreateRequest(ctx, req); err != nil {
		return nil, err
	}

	_ = s.auditSvc.Record(ctx, actorID, "ORG", "VERIFICATION_REQUESTED", "VERIFICATION_REQUEST", req.ID.String(), "SUCCESS", "", "", "", map[string]interface{}{
		"eka_id": ident.EkaID,
		"scopes": req.RequestedScopes,
	})

	return req, nil
}

func (s *VerificationService) RespondRequest(ctx context.Context, requestID, identityID uuid.UUID, approved bool, actorID *uuid.UUID) (*domain.VerificationResult, error) {
	req, err := s.verifRepo.GetRequestByID(ctx, requestID)
	if err != nil {
		return nil, ErrVerificationRequestNotFound
	}

	if req.IdentityID != identityID {
		return nil, ErrUnauthorizedConsent
	}

	if req.Status != domain.RequestStatusPending {
		return nil, ErrRequestAlreadyProcessed
	}

	now := time.Now().UTC()
	if now.After(req.ExpiresAt) {
		_ = s.verifRepo.UpdateRequestStatus(ctx, requestID, domain.RequestStatusExpired, nil)
		return nil, ErrVerificationRequestExpired
	}

	if !approved {
		if err := s.verifRepo.UpdateRequestStatus(ctx, requestID, domain.RequestStatusDenied, &now); err != nil {
			return nil, err
		}
		_ = s.auditSvc.Record(ctx, actorID, "USER", "VERIFICATION_DENIED", "VERIFICATION_REQUEST", requestID.String(), "DENIED", "", "", "", nil)
		return nil, nil
	}

	profile, _ := s.profRepo.GetByIdentityID(ctx, identityID)
	ident, _ := s.identRepo.GetByID(ctx, identityID)

	disclosed := make(map[string]interface{})
	for _, scope := range req.RequestedScopes {
		switch scope {
		case "identity_valid":
			disclosed["identity_valid"] = (ident != nil && ident.Status == domain.IdentityStatusActive)
		case "name_match", "legal_name":
			if profile != nil {
				disclosed["legal_name"] = profile.LegalName
			}
		case "dob", "date_of_birth":
			if profile != nil {
				disclosed["date_of_birth"] = profile.DateOfBirth
			}
		case "phone":
			if profile != nil {
				disclosed["phone"] = profile.Phone
			}
		case "email":
			if profile != nil {
				disclosed["email"] = profile.Email
			}
		case "address":
			if profile != nil {
				disclosed["address_line1"] = profile.AddressLine1
				disclosed["city"] = profile.City
				disclosed["state"] = profile.State
				disclosed["postal_code"] = profile.PostalCode
				disclosed["country"] = profile.Country
			}
		}
	}

	res := &domain.VerificationResult{
		ID:                uuid.New(),
		RequestID:         requestID,
		DisclosedClaims:   disclosed,
		Status:            "VALID",
		VerifiedByActorID: actorID,
		CreatedAt:         now,
	}

	if err := s.verifRepo.CreateResult(ctx, res); err != nil {
		return nil, err
	}

	if err := s.verifRepo.UpdateRequestStatus(ctx, requestID, domain.RequestStatusApproved, &now); err != nil {
		return nil, err
	}

	_ = s.auditSvc.Record(ctx, actorID, "USER", "VERIFICATION_APPROVED", "VERIFICATION_REQUEST", requestID.String(), "SUCCESS", "", "", "", map[string]interface{}{
		"disclosed_scopes": req.RequestedScopes,
	})

	return res, nil
}

func (s *VerificationService) ListPendingByIdentity(ctx context.Context, identityID uuid.UUID) ([]*domain.VerificationRequest, error) {
	all, err := s.verifRepo.ListRequestsByIdentity(ctx, identityID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	pending := make([]*domain.VerificationRequest, 0)
	for _, req := range all {
		if req.Status == domain.RequestStatusPending && now.Before(req.ExpiresAt) {
			pending = append(pending, req)
		}
	}
	return pending, nil
}

func (s *VerificationService) GetRequestByID(ctx context.Context, requestID uuid.UUID) (*domain.VerificationRequest, error) {
	return s.verifRepo.GetRequestByID(ctx, requestID)
}
