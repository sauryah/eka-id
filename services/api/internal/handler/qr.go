package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/service"
	"github.com/sauryah/eka-id/services/api/internal/vc"
)

func (h *Handlers) GenerateQR(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid identity required to generate QR", reqID)
		return
	}

	var body struct {
		Scopes          []string `json:"scopes"`
		DurationMinutes int      `json:"duration_minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Malformed QR generation payload", reqID)
		return
	}

	if body.DurationMinutes < 0 || body.DurationMinutes > 60 {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_DURATION", "Duration must be between 1 and 60 minutes", reqID)
		return
	}

	duration := 15 * time.Minute
	if body.DurationMinutes > 0 {
		duration = time.Duration(body.DurationMinutes) * time.Minute
	}

	resp, err := h.qrSvc.GenerateVerificationToken(r.Context(), claims.IdentityID, body.Scopes, duration, &claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidQRScope) {
			ErrorResponse(w, http.StatusBadRequest, "INVALID_SCOPE", err.Error(), reqID)
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "QR_GENERATION_FAILED", "Failed to generate QR token", reqID)
		return
	}

	JSON(w, http.StatusOK, resp)
}

func (h *Handlers) VerifyQR(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Token) == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Verification token is required", reqID)
		return
	}

	ip := h.clientIP(r)
	ua := r.UserAgent()

	result, err := h.qrSvc.VerifyToken(r.Context(), strings.TrimSpace(body.Token), ip, ua, reqID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrQRTokenExpired):
			ErrorResponse(w, http.StatusGone, "TOKEN_EXPIRED", "This verification request has expired.", reqID)
		case errors.Is(err, service.ErrQRTokenUsed):
			ErrorResponse(w, http.StatusGone, "TOKEN_USED", "This single-use verification token has already been used.", reqID)
		case errors.Is(err, service.ErrIdentityInactive):
			ErrorResponse(w, http.StatusForbidden, "IDENTITY_INACTIVE", "Identity is not active or has been suspended.", reqID)
		default:
			ErrorResponse(w, http.StatusNotFound, "TOKEN_INVALID", "This verification request is no longer valid or does not exist.", reqID)
		}
		return
	}

	var vp *vc.VerifiablePresentation
	if h.vcSvc != nil {
		vp, _ = h.vcSvc.MintVerifiablePresentation(r.Context(), result.EkaID, result.VerificationLevel, result.DisclosedClaims)
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"status":                  result.Status,
		"did":                     fmt.Sprintf("did:eka:%s", result.EkaID),
		"eka_id":                  result.EkaID,
		"verification_level":      result.VerificationLevel,
		"verified_at":             result.VerifiedAt,
		"legal_name":              result.LegalName,
		"disclosed_claims":        result.DisclosedClaims,
		"verification_date":       result.VerificationDate,
		"verifiable_presentation": vp,
	})
}
