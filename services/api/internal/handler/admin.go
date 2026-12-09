package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

func (h *Handlers) AdminListIdentities(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	limit, offset := parsePagination(r, 20)
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	if query != "" && h.searchClient != nil {
		if hits, err := h.searchClient.SearchIdentities(r.Context(), query, limit); err == nil {
			matched := make([]*domain.Identity, 0, len(hits))
			for _, hit := range hits {
				if parsedID, err := uuid.Parse(hit.ID); err == nil {
					if ident, err := h.identSvc.GetByID(r.Context(), parsedID); err == nil && ident != nil {
						matched = append(matched, ident)
					}
				}
			}
			JSON(w, http.StatusOK, map[string]interface{}{
				"identities": matched,
				"total":      len(matched),
				"engine":     "meilisearch",
			})
			return
		}
	}

	list, total, err := h.identSvc.List(r.Context(), limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list identities", reqID)
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"identities": list,
		"total":      total,
	})
}

func (h *Handlers) AdminUpdateIdentityStatus(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_ID", "Invalid identity UUID", reqID)
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Status) == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "New status is required", reqID)
		return
	}

	var actorID *uuid.UUID
	if claims != nil {
		actorID = &claims.UserID
	}

	if err := h.identSvc.UpdateStatus(r.Context(), id, strings.ToUpper(strings.TrimSpace(body.Status)), actorID); err != nil {
		switch {
		case errors.Is(err, service.ErrIdentityNotFound):
			ErrorResponse(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", err.Error(), reqID)
		case errors.Is(err, service.ErrInvalidStatusTransition):
			ErrorResponse(w, http.StatusBadRequest, "INVALID_STATUS", err.Error(), reqID)
		default:
			ErrorResponse(w, http.StatusInternalServerError, "UPDATE_FAILED", "Failed to update identity status", reqID)
		}
		return
	}

	h.indexIdentityAsync(id)
	JSON(w, http.StatusOK, map[string]string{"message": "Identity status updated successfully"})
}

func (h *Handlers) AdminListDuplicates(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	flags, err := h.dedupSvc.ListPendingFlags(r.Context())
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list duplicate flags", reqID)
		return
	}

	JSON(w, http.StatusOK, flags)
}

func (h *Handlers) AdminResolveDuplicate(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	flagIDStr := chi.URLParam(r, "id")
	flagID, err := uuid.Parse(flagIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_ID", "Invalid flag UUID", reqID)
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Status) == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Resolution status is required", reqID)
		return
	}

	reviewerID := uuid.Nil
	if claims != nil {
		reviewerID = claims.UserID
	}

	if err := h.dedupSvc.ResolveFlag(r.Context(), flagID, body.Status, reviewerID); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidDuplicateStatus):
			ErrorResponse(w, http.StatusBadRequest, "INVALID_STATUS", err.Error(), reqID)
		case errors.Is(err, repository.ErrNotFound):
			ErrorResponse(w, http.StatusNotFound, "FLAG_NOT_FOUND", "Duplicate flag not found", reqID)
		default:
			ErrorResponse(w, http.StatusInternalServerError, "RESOLVE_FAILED", "Failed to resolve duplicate flag", reqID)
		}
		return
	}

	JSON(w, http.StatusOK, map[string]string{"message": "Duplicate flag resolved"})
}

func (h *Handlers) AdminListAudit(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	limit, offset := parsePagination(r, 20)

	var actorID *uuid.UUID
	if rawActor := strings.TrimSpace(r.URL.Query().Get("actor_id")); rawActor != "" {
		parsed, err := uuid.Parse(rawActor)
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "INVALID_ACTOR_ID", "Invalid actor_id UUID", reqID)
			return
		}
		actorID = &parsed
	}
	resourceID := strings.TrimSpace(r.URL.Query().Get("resource_id"))

	events, total, err := h.auditSvc.ListEvents(r.Context(), limit, offset, actorID, resourceID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list audit events", reqID)
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"events": events,
		"total":  total,
	})
}
