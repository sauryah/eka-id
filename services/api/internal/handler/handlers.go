package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"github.com/sauryah/eka-id/services/api/internal/search"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

// ReadinessChecker probes backing infrastructure health.
type ReadinessChecker interface {
	Ping(ctx context.Context) error
}

type Handlers struct {
	authSvc        *service.AuthService
	identSvc       *service.IdentityService
	qrSvc          *service.QRService
	verifSvc       *service.VerificationService
	dedupSvc       *service.DeduplicationService
	auditSvc       *service.AuditService
	vcSvc          *service.VCService
	amendSvc       *service.AmendmentService
	profRepo       repository.ProfileRepository
	credRepo       repository.CredentialRepository
	trustedProxies *middleware.TrustedProxyMatcher
	dbChecker      ReadinessChecker
	redisChecker   ReadinessChecker
	searchClient   *search.MeiliClient
}

func NewHandlers(
	authSvc *service.AuthService,
	identSvc *service.IdentityService,
	qrSvc *service.QRService,
	verifSvc *service.VerificationService,
	dedupSvc *service.DeduplicationService,
	auditSvc *service.AuditService,
	vcSvc *service.VCService,
	amendSvc *service.AmendmentService,
	profRepo repository.ProfileRepository,
	credRepo repository.CredentialRepository,
) *Handlers {
	return &Handlers{
		authSvc:        authSvc,
		identSvc:       identSvc,
		qrSvc:          qrSvc,
		verifSvc:       verifSvc,
		dedupSvc:       dedupSvc,
		auditSvc:       auditSvc,
		vcSvc:          vcSvc,
		amendSvc:       amendSvc,
		profRepo:       profRepo,
		credRepo:       credRepo,
		trustedProxies: middleware.NewTrustedProxyMatcher(""),
	}
}

// SetTrustedProxies configures trusted proxy matching for audit IP extraction.
func (h *Handlers) SetTrustedProxies(proxies string) {
	h.trustedProxies = middleware.NewTrustedProxyMatcher(proxies)
}

// SetReadinessCheckers configures optional DB and Redis health checkers for /ready.
func (h *Handlers) SetReadinessCheckers(dbChecker, redisChecker ReadinessChecker) {
	h.dbChecker = dbChecker
	h.redisChecker = redisChecker
}

// SetSearchClient configures optional Meilisearch integration.
func (h *Handlers) SetSearchClient(client *search.MeiliClient) {
	h.searchClient = client
}

func (h *Handlers) indexIdentityAsync(identID uuid.UUID) {
	if h.searchClient == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		ident, err := h.identSvc.GetByID(ctx, identID)
		if err != nil || ident == nil {
			return
		}
		doc := search.IdentityDocument{
			ID:                ident.ID.String(),
			EkaID:             ident.EkaID,
			UserID:            ident.UserID.String(),
			Status:            ident.Status,
			VerificationLevel: ident.VerificationLevel,
			CreatedAt:         ident.CreatedAt.UTC().Format(time.RFC3339),
		}
		if prof, err := h.profRepo.GetByIdentityID(ctx, ident.ID); err == nil && prof != nil {
			doc.LegalName = prof.LegalName
			doc.Email = prof.Email
		}
		_ = h.searchClient.IndexIdentities(ctx, []search.IdentityDocument{doc})
	}()
}

func (h *Handlers) clientIP(r *http.Request) string {
	return middleware.GetClientIP(r, h.trustedProxies)
}

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// ErrorResponse writes a standardized error payload.
func ErrorResponse(w http.ResponseWriter, status int, code, message, reqID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":       code,
			"message":    message,
			"request_id": reqID,
		},
	})
}

func parsePagination(r *http.Request, defaultLimit int) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		limit = defaultLimit
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}

// Health returns basic service liveness status.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]interface{}{
		"status":    "UP",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"w3c_vc":    "COMPLIANT_V1_V2",
	})
}

// Ready probes backend dependencies and returns readiness status.
func (h *Handlers) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "IN_MEMORY_PERSISTED"
	overallStatus := "READY"
	httpStatus := http.StatusOK

	if h.dbChecker != nil {
		if err := h.dbChecker.Ping(ctx); err != nil {
			dbStatus = "UNAVAILABLE"
			overallStatus = "DEGRADED"
			httpStatus = http.StatusServiceUnavailable
		} else {
			dbStatus = "POSTGRES_CONNECTED"
		}
	}

	redisStatus := "IN_MEMORY_FALLBACK"
	if h.redisChecker != nil {
		if err := h.redisChecker.Ping(ctx); err == nil {
			redisStatus = "REDIS_CONNECTED"
		}
	}

	searchStatus := "SQL_MEMORY_FALLBACK"
	if h.searchClient != nil {
		if err := h.searchClient.Ping(ctx); err == nil {
			searchStatus = "MEILISEARCH_CONNECTED"
		}
	}

	JSON(w, httpStatus, map[string]interface{}{
		"status":    overallStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"features": map[string]string{
			"did_resolver": "ACTIVE",
			"w3c_vc":       "ACTIVE",
			"storage":      dbStatus,
			"rate_limiter": redisStatus,
			"search":       searchStatus,
		},
	})
}
