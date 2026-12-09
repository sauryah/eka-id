package handler_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/handler"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"github.com/sauryah/eka-id/services/api/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type testEnv struct {
	router http.Handler
	store  *repository.MemoryStore
	orgID  uuid.UUID
}

func setupTestAPI(t *testing.T) *testEnv {
	t.Helper()
	store := repository.NewMemoryStore()
	ctx := context.Background()
	hash, _ := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.MinCost)
	now := time.Now().UTC()

	// Seed Admin
	_ = store.Users.Create(ctx, &domain.User{
		ID:           uuid.MustParse("a0000000-0000-0000-0000-000000000001"),
		Email:        "admin@eka.dev",
		PasswordHash: string(hash),
		Role:         domain.RoleSystemAdmin,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	// Seed Org & Org Admin
	orgID := uuid.MustParse("d0000000-0000-0000-0000-000000000004")
	_ = store.Organizations.Create(ctx, &domain.Organization{
		ID:         orgID,
		Name:       "Acme Technologies Ltd.",
		Slug:       "acme-tech",
		ApiKeyHash: string(hash),
		Status:     "ACTIVE",
		CreatedAt:  now,
		UpdatedAt:  now,
	})
	_ = store.Users.Create(ctx, &domain.User{
		ID:           uuid.MustParse("e0000000-0000-0000-0000-000000000005"),
		Email:        "sarah.recruiter@acme.example.com",
		PasswordHash: string(hash),
		Role:         domain.RoleOrgAdmin,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	jwtSecret := "test-jwt-secret-key-32-bytes-minimum!!"
	auditSvc := service.NewAuditService(store.Audit)
	identSvc := service.NewIdentityService(store.Identities, store.Profiles, auditSvc)
	dedupSvc := service.NewDeduplicationService(store.Profiles, store.Duplicates, store.Identities, auditSvc)
	authSvc := service.NewAuthService(store.Users, identSvc, store.Profiles, dedupSvc, auditSvc, jwtSecret)
	authSvc.SetDevMockOTP(true, "123456")
	qrSvc := service.NewQRService(store.QR, store.Identities, store.Profiles, auditSvc, "http://localhost:3000/verify")
	verifSvc := service.NewVerificationService(store.Verification, store.Identities, store.Profiles, auditSvc)
	verifSvc.SetOrgRepository(store.Organizations)
	vcSvc := service.NewVCService(store.Identities, store.Profiles, store.Organizations, store.Credentials, auditSvc, jwtSecret, "http://localhost:3000/verify")
	amendSvc := service.NewAmendmentService(store.Documents, store.Amendments, store.Identities, store.Profiles, auditSvc, vcSvc)

	h := handler.NewHandlers(authSvc, identSvc, qrSvc, verifSvc, dedupSvc, auditSvc, vcSvc, amendSvc, store.Profiles, store.Credentials)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.SecurityHeaders)
	r.Get("/health", h.Health)
	r.Get("/ready", h.Ready)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/request-otp", h.RequestOTP)
		r.Post("/auth/register", h.Register)
		r.Post("/auth/login", h.Login)
		r.Get("/identities/{ekaId}", h.GetPublicIdentity)
		r.Post("/qr/verify", h.VerifyQR)
		r.Get("/did/{did}", h.GetDIDDocument)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))
			r.Get("/identities/me", h.GetMyIdentity)
			r.Post("/qr/generate", h.GenerateQR)
			r.Get("/verification-requests/pending", h.ListPendingVerificationRequests)
			r.Post("/verification-requests/{id}/respond", h.RespondVerificationRequest)
			r.Post("/identities/me/documents", h.UploadDocument)
			r.Get("/identities/me/documents", h.ListMyDocuments)
			r.Post("/identities/me/amendments", h.CreateAmendmentRequest)
			r.Get("/identities/me/amendments", h.ListMyAmendments)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))
			r.Use(middleware.RequireRole(domain.RoleOrgAdmin, domain.RoleOrgMember, domain.RoleSystemAdmin))
			r.Post("/verification-requests", h.CreateVerificationRequest)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))
			r.Use(middleware.RequireRole(domain.RoleSystemAdmin))
			r.Get("/admin/identities", h.AdminListIdentities)
			r.Post("/admin/identities/{id}/status", h.AdminUpdateIdentityStatus)
			r.Get("/admin/duplicates", h.AdminListDuplicates)
			r.Post("/admin/duplicates/{id}/resolve", h.AdminResolveDuplicate)
			r.Get("/admin/audit", h.AdminListAudit)
			r.Get("/admin/amendments", h.AdminListAmendments)
			r.Post("/admin/amendments/{id}/review", h.AdminReviewAmendment)
		})
	})

	return &testEnv{router: r, store: store, orgID: orgID}
}

func doJSON(t *testing.T, router http.Handler, method, path, token string, payload interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("failed to marshal payload: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func TestHealthAndReady(t *testing.T) {
	env := setupTestAPI(t)

	rr := doJSON(t, env.router, "GET", "/health", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", rr.Code)
	}
	if rr.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected X-Content-Type-Options security header")
	}

	rrReady := doJSON(t, env.router, "GET", "/ready", "", nil)
	if rrReady.Code != http.StatusOK {
		t.Fatalf("expected 200 on /ready, got %d", rrReady.Code)
	}
}

func TestEndToEndAuthRBACQRConsentAndAmendments(t *testing.T) {
	env := setupTestAPI(t)

	// 1. Register validation failures
	badReg := doJSON(t, env.router, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"email":         "not-an-email",
		"password":      "short",
		"legal_name":    "Test",
		"date_of_birth": "1995-01-01",
		"otp_code":      "123456",
	})
	if badReg.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid registration input, got %d", badReg.Code)
	}

	// 2. Register User A & User B
	regA := doJSON(t, env.router, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"email":         "usera@example.com",
		"phone":         "+919000000001",
		"password":      "Password123!",
		"legal_name":    "User Alpha",
		"date_of_birth": "1993-04-12",
		"otp_code":      "123456",
	})
	if regA.Code != http.StatusCreated {
		t.Fatalf("expected 201 registering User A, got %d: %s", regA.Code, regA.Body.String())
	}
	var resA struct {
		Token    string          `json:"token"`
		Identity domain.Identity `json:"identity"`
	}
	_ = json.Unmarshal(regA.Body.Bytes(), &resA)

	regB := doJSON(t, env.router, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"email":         "userb@example.com",
		"phone":         "+919000000002",
		"password":      "Password123!",
		"legal_name":    "User Beta",
		"date_of_birth": "1994-06-20",
		"otp_code":      "123456",
	})
	if regB.Code != http.StatusCreated {
		t.Fatalf("expected 201 registering User B, got %d", regB.Code)
	}
	var resB struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(regB.Body.Bytes(), &resB)

	// 3. RBAC: normal user cannot create org verification requests or access admin routes
	unauthVerif := doJSON(t, env.router, "POST", "/api/v1/verification-requests", resA.Token, map[string]interface{}{
		"eka_id":           resA.Identity.EkaID,
		"purpose":          "Unauthorized probe",
		"requested_scopes": []string{"identity_valid"},
	})
	if unauthVerif.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for regular user creating verification request, got %d", unauthVerif.Code)
	}

	unauthAdmin := doJSON(t, env.router, "GET", "/api/v1/admin/identities", resA.Token, nil)
	if unauthAdmin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for regular user accessing admin endpoint, got %d", unauthAdmin.Code)
	}

	// 4. Org Admin login & create verification request
	orgLogin := doJSON(t, env.router, "POST", "/api/v1/auth/login", "", map[string]string{
		"email":    "sarah.recruiter@acme.example.com",
		"password": "Password123!",
	})
	if orgLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 on org admin login, got %d", orgLogin.Code)
	}
	var orgAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(orgLogin.Body.Bytes(), &orgAuth)

	createVerif := doJSON(t, env.router, "POST", "/api/v1/verification-requests", orgAuth.Token, map[string]interface{}{
		"eka_id":           resA.Identity.EkaID,
		"purpose":          "Hiring verification",
		"requested_scopes": []string{"identity_valid", "name_match"},
	})
	if createVerif.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating verification request, got %d: %s", createVerif.Code, createVerif.Body.String())
	}
	var verifReq domain.VerificationRequest
	_ = json.Unmarshal(createVerif.Body.Bytes(), &verifReq)

	// Malformed consent body (missing approved boolean) must return 400, NOT silently deny
	badConsent := doJSON(t, env.router, "POST", "/api/v1/verification-requests/"+verifReq.ID.String()+"/respond", resA.Token, map[string]interface{}{})
	if badConsent.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when approved field is missing, got %d", badConsent.Code)
	}

	// User B cannot respond to User A's consent request
	crossConsent := doJSON(t, env.router, "POST", "/api/v1/verification-requests/"+verifReq.ID.String()+"/respond", resB.Token, map[string]bool{"approved": true})
	if crossConsent.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-user consent, got %d", crossConsent.Code)
	}

	// User A approves consent
	okConsent := doJSON(t, env.router, "POST", "/api/v1/verification-requests/"+verifReq.ID.String()+"/respond", resA.Token, map[string]bool{"approved": true})
	if okConsent.Code != http.StatusOK {
		t.Fatalf("expected 200 approving consent, got %d", okConsent.Code)
	}

	// Pending list should now be empty
	pendingAfter := doJSON(t, env.router, "GET", "/api/v1/verification-requests/pending", resA.Token, nil)
	var pendingList []domain.VerificationRequest
	_ = json.Unmarshal(pendingAfter.Body.Bytes(), &pendingList)
	if len(pendingList) != 0 {
		t.Fatalf("expected 0 pending requests after approval, got %d", len(pendingList))
	}

	// 5. QR Generation bounds & verification replay protection
	badQR := doJSON(t, env.router, "POST", "/api/v1/qr/generate", resA.Token, map[string]interface{}{
		"scopes":           []string{"identity_valid"},
		"duration_minutes": 9999,
	})
	if badQR.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for excessive QR duration, got %d", badQR.Code)
	}

	goodQR := doJSON(t, env.router, "POST", "/api/v1/qr/generate", resA.Token, map[string]interface{}{
		"scopes":           []string{"identity_valid", "legal_name"},
		"duration_minutes": 10,
	})
	if goodQR.Code != http.StatusOK {
		t.Fatalf("expected 200 generating QR, got %d", goodQR.Code)
	}
	var qrResp service.CreateQRResponse
	_ = json.Unmarshal(goodQR.Body.Bytes(), &qrResp)

	verifyQR := doJSON(t, env.router, "POST", "/api/v1/qr/verify", "", map[string]string{"token": qrResp.Token})
	if verifyQR.Code != http.StatusOK {
		t.Fatalf("expected 200 verifying QR, got %d", verifyQR.Code)
	}

	replayQR := doJSON(t, env.router, "POST", "/api/v1/qr/verify", "", map[string]string{"token": qrResp.Token})
	if replayQR.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone on QR replay, got %d", replayQR.Code)
	}

	// 6. Document upload validation & Amendment IDOR + double-review protection
	badDoc := doJSON(t, env.router, "POST", "/api/v1/identities/me/documents", resA.Token, map[string]string{
		"document_type": "PASSPORT",
		"document_name": "evil.html",
		"mime_type":     "text/html",
		"file_content":  base64.StdEncoding.EncodeToString([]byte("<script>alert(1)</script>")),
	})
	if badDoc.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for disallowed document MIME type, got %d", badDoc.Code)
	}

	goodDoc := doJSON(t, env.router, "POST", "/api/v1/identities/me/documents", resA.Token, map[string]string{
		"document_type": "PASSPORT",
		"document_name": "passport.pdf",
		"mime_type":     "application/pdf",
		"file_content":  base64.StdEncoding.EncodeToString([]byte("%PDF-1.4 valid")),
	})
	if goodDoc.Code != http.StatusCreated {
		t.Fatalf("expected 201 uploading document, got %d: %s", goodDoc.Code, goodDoc.Body.String())
	}
	var docA domain.IdentityDocument
	_ = json.Unmarshal(goodDoc.Body.Bytes(), &docA)

	// User B attempts to attach User A's document -> 403 Forbidden
	idorAmend := doJSON(t, env.router, "POST", "/api/v1/identities/me/amendments", resB.Token, map[string]interface{}{
		"requested_changes": map[string]string{"legal_name": "Hijacked"},
		"justification":     "Attempt IDOR",
		"document_ids":      []uuid.UUID{docA.ID},
	})
	if idorAmend.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for cross-identity document attachment, got %d", idorAmend.Code)
	}

	// User A creates amendment
	okAmend := doJSON(t, env.router, "POST", "/api/v1/identities/me/amendments", resA.Token, map[string]interface{}{
		"requested_changes": map[string]string{"legal_name": "User Alpha Updated"},
		"justification":     "Passport update",
		"document_ids":      []uuid.UUID{docA.ID},
	})
	if okAmend.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating amendment, got %d: %s", okAmend.Code, okAmend.Body.String())
	}
	var amendA domain.AmendmentRequest
	_ = json.Unmarshal(okAmend.Body.Bytes(), &amendA)

	// 7. System Admin login, negative pagination safety, amendment approval, and double-review conflict
	adminLogin := doJSON(t, env.router, "POST", "/api/v1/auth/login", "", map[string]string{
		"email":    "admin@eka.dev",
		"password": "Password123!",
	})
	if adminLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 on admin login, got %d", adminLogin.Code)
	}
	var adminAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(adminLogin.Body.Bytes(), &adminAuth)

	negPag := doJSON(t, env.router, "GET", "/api/v1/admin/identities?limit=10&offset=-5", adminAuth.Token, nil)
	if negPag.Code != http.StatusOK {
		t.Fatalf("expected 200 on negative offset pagination, got %d", negPag.Code)
	}

	adminListAmend := doJSON(t, env.router, "GET", "/api/v1/admin/amendments", adminAuth.Token, nil)
	if adminListAmend.Code != http.StatusOK {
		t.Fatalf("expected 200 listing admin amendments, got %d", adminListAmend.Code)
	}
	var adminAmendResp struct {
		Amendments []domain.AmendmentRequest `json:"amendments"`
	}
	_ = json.Unmarshal(adminListAmend.Body.Bytes(), &adminAmendResp)
	if len(adminAmendResp.Amendments) == 0 || len(adminAmendResp.Amendments[0].Documents) != 1 {
		t.Fatalf("expected amendment with 1 attached document metadata, got: %+v", adminAmendResp.Amendments)
	}
	if adminAmendResp.Amendments[0].Documents[0].FileContent != "" {
		t.Fatal("expected FileContent to be omitted from list metadata")
	}

	approveAmend := doJSON(t, env.router, "POST", "/api/v1/admin/amendments/"+amendA.ID.String()+"/review", adminAuth.Token, map[string]interface{}{
		"approved": true,
	})
	if approveAmend.Code != http.StatusOK {
		t.Fatalf("expected 200 approving amendment, got %d: %s", approveAmend.Code, approveAmend.Body.String())
	}

	doubleReview := doJSON(t, env.router, "POST", "/api/v1/admin/amendments/"+amendA.ID.String()+"/review", adminAuth.Token, map[string]interface{}{
		"approved": false,
	})
	if doubleReview.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on re-reviewing already-processed amendment, got %d", doubleReview.Code)
	}
}
