package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/service"
	"github.com/sauryah/eka-id/services/api/internal/vc"
)

func (h *Handlers) GetDIDDocument(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	didURI := chi.URLParam(r, "did")
	if didURI == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "DID parameter is required", reqID)
		return
	}

	doc, err := h.vcSvc.ResolveDID(r.Context(), didURI)
	if err != nil {
		if errors.Is(err, service.ErrDIDNotFound) {
			ErrorResponse(w, http.StatusNotFound, "DID_NOT_FOUND", "Decentralized Identifier (DID) could not be resolved", reqID)
			return
		}
		ErrorResponse(w, http.StatusBadRequest, "INVALID_DID", err.Error(), reqID)
		return
	}

	w.Header().Set("Content-Type", "application/did+ld+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(doc)
}

func (h *Handlers) GetCredentialW3C(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	credIDStr := chi.URLParam(r, "id")
	credID, err := uuid.Parse(credIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_ID", "Invalid credential UUID", reqID)
		return
	}

	cred, err := h.credRepo.GetByID(r.Context(), credID)
	if err != nil || cred == nil {
		ErrorResponse(w, http.StatusNotFound, "CREDENTIAL_NOT_FOUND", "Credential not found", reqID)
		return
	}

	ident, err := h.identSvc.GetByID(r.Context(), cred.IdentityID)
	if err != nil || ident == nil {
		ErrorResponse(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", "Subject identity not found", reqID)
		return
	}

	profile, _ := h.profRepo.GetByIdentityID(r.Context(), ident.ID)

	w3cVC, err := h.vcSvc.MintVerifiableCredential(r.Context(), cred, ident, profile)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "VC_MINT_FAILED", "Failed to mint W3C credential", reqID)
		return
	}

	w.Header().Set("Content-Type", "application/credential+ld+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(w3cVC)
}

func (h *Handlers) VerifyW3CCredential(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	var credential vc.VerifiableCredential
	if err := json.NewDecoder(r.Body).Decode(&credential); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_PAYLOAD", "Malformed W3C Verifiable Credential payload", reqID)
		return
	}

	valid, statusReason, err := h.vcSvc.VerifyW3CCredential(r.Context(), &credential)
	if err != nil || !valid {
		JSON(w, http.StatusOK, map[string]interface{}{
			"valid":         false,
			"status":        "INVALID",
			"reason":        statusReason,
			"verified_at":   time.Now().UTC(),
			"specification": "W3C Verifiable Credentials Data Model v1.1/v2.0",
		})
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"valid":         true,
		"status":        "VERIFIED",
		"issuer":        credential.Issuer,
		"subject":       credential.CredentialSubject.ID,
		"issuance_date": credential.IssuanceDate,
		"verified_at":   time.Now().UTC(),
		"specification": "W3C Verifiable Credentials Data Model v1.1/v2.0",
	})
}
