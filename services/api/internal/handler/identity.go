package handler

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
)

func (h *Handlers) GetMyIdentity(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized", reqID)
		return
	}

	identity, err := h.identSvc.GetByUserID(r.Context(), claims.UserID)
	if err != nil {
		ErrorResponse(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", "No identity associated with current user", reqID)
		return
	}

	profile, _ := h.profRepo.GetByIdentityID(r.Context(), identity.ID)
	creds, _ := h.credRepo.ListByIdentityID(r.Context(), identity.ID)

	did := fmt.Sprintf("did:eka:%s", identity.EkaID)

	JSON(w, http.StatusOK, map[string]interface{}{
		"did":         did,
		"identity":    identity,
		"profile":     profile,
		"credentials": creds,
	})
}

func (h *Handlers) GetPublicIdentity(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	ekaID := chi.URLParam(r, "ekaId")

	ident, err := h.identSvc.GetByEkaID(r.Context(), ekaID)
	if err != nil {
		ErrorResponse(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", "Identity could not be found", reqID)
		return
	}

	// Strictly public view: public status, verification tier, and subject DID
	JSON(w, http.StatusOK, map[string]interface{}{
		"did":                fmt.Sprintf("did:eka:%s", ident.EkaID),
		"eka_id":             ident.EkaID,
		"status":             ident.Status,
		"verification_level": ident.VerificationLevel,
		"verified_at":        ident.VerifiedAt,
	})
}
