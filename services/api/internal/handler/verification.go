package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/events"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

var defaultSeedOrgID = uuid.MustParse("d0000000-0000-0000-0000-000000000004")

func (h *Handlers) CreateVerificationRequest(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())

	var input service.CreateVerificationRequestInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || strings.TrimSpace(input.EkaID) == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Target EKA ID and requested claims are required", reqID)
		return
	}

	if input.OrgID == uuid.Nil {
		input.OrgID = defaultSeedOrgID
	}

	var actorID *uuid.UUID
	if claims != nil {
		actorID = &claims.UserID
	}

	req, err := h.verifSvc.CreateRequest(r.Context(), input, actorID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrIdentityNotFound):
			ErrorResponse(w, http.StatusNotFound, "IDENTITY_NOT_FOUND", "Target identity not found", reqID)
		case errors.Is(err, service.ErrOrganizationNotFound):
			ErrorResponse(w, http.StatusNotFound, "ORGANIZATION_NOT_FOUND", "Target organization not found", reqID)
		default:
			ErrorResponse(w, http.StatusBadRequest, "REQUEST_CREATION_FAILED", err.Error(), reqID)
		}
		return
	}

	payload := map[string]interface{}{
		"request_id":       req.ID,
		"eka_id":           req.EkaID,
		"org_id":           req.OrgID,
		"org_name":         req.OrgName,
		"requested_scopes": req.RequestedScopes,
		"purpose":          req.Purpose,
		"created_at":       req.CreatedAt,
	}

	now := time.Now().UTC()
	events.GetBroker().Publish(req.EkaID, events.Event{
		Type:      events.EventConsentRequested,
		TargetID:  req.EkaID,
		Payload:   payload,
		Timestamp: now,
	})
	if req.IdentityID != uuid.Nil {
		events.GetBroker().Publish(req.IdentityID.String(), events.Event{
			Type:      events.EventConsentRequested,
			TargetID:  req.IdentityID.String(),
			Payload:   payload,
			Timestamp: now,
		})
	}

	JSON(w, http.StatusCreated, req)
}

func (h *Handlers) ListPendingVerificationRequests(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity required", reqID)
		return
	}

	list, err := h.verifSvc.ListPendingByIdentity(r.Context(), claims.IdentityID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve verification requests", reqID)
		return
	}

	JSON(w, http.StatusOK, list)
}

func (h *Handlers) RespondVerificationRequest(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity required", reqID)
		return
	}

	reqUUIDStr := chi.URLParam(r, "id")
	reqUUID, err := uuid.Parse(reqUUIDStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_ID", "Invalid request UUID", reqID)
		return
	}

	var body struct {
		Approved *bool `json:"approved"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Approved == nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Consent decision (approved: true/false) is required", reqID)
		return
	}

	result, err := h.verifSvc.RespondRequest(r.Context(), reqUUID, claims.IdentityID, *body.Approved, &claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrVerificationRequestNotFound):
			ErrorResponse(w, http.StatusNotFound, "REQUEST_NOT_FOUND", err.Error(), reqID)
		case errors.Is(err, service.ErrUnauthorizedConsent):
			ErrorResponse(w, http.StatusForbidden, "FORBIDDEN", err.Error(), reqID)
		case errors.Is(err, service.ErrRequestAlreadyProcessed):
			ErrorResponse(w, http.StatusConflict, "ALREADY_PROCESSED", err.Error(), reqID)
		case errors.Is(err, service.ErrVerificationRequestExpired):
			ErrorResponse(w, http.StatusGone, "REQUEST_EXPIRED", err.Error(), reqID)
		default:
			ErrorResponse(w, http.StatusBadRequest, "ACTION_FAILED", "Unable to process consent response", reqID)
		}
		return
	}

	now := time.Now().UTC()
	events.GetBroker().Publish(reqUUID.String(), events.Event{
		Type:     events.EventConsentResponded,
		TargetID: reqUUID.String(),
		Payload: map[string]interface{}{
			"request_id":  reqUUID,
			"approved":    *body.Approved,
			"identity_id": claims.IdentityID,
			"result":      result,
		},
		Timestamp: now,
	})
	if reqObj, err := h.verifSvc.GetRequestByID(r.Context(), reqUUID); err == nil && reqObj != nil {
		events.GetBroker().Publish(reqObj.OrgID.String(), events.Event{
			Type:     events.EventConsentResponded,
			TargetID: reqObj.OrgID.String(),
			Payload: map[string]interface{}{
				"request_id":  reqUUID,
				"org_id":      reqObj.OrgID,
				"approved":    *body.Approved,
				"identity_id": claims.IdentityID,
				"result":      result,
			},
			Timestamp: now,
		})
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"status":   "PROCESSED",
		"result":   result,
		"approved": *body.Approved,
	})
}

func (h *Handlers) EventsStream(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	flusher, ok := w.(http.Flusher)
	if !ok {
		ErrorResponse(w, http.StatusInternalServerError, "STREAM_UNSUPPORTED", "Streaming unsupported", reqID)
		return
	}

	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Valid authentication token required", reqID)
		return
	}

	broker := events.GetBroker()
	topics := []string{claims.UserID.String()}
	if claims.IdentityID != uuid.Nil {
		topics = append(topics, claims.IdentityID.String())
	}

	var userEkaID string
	if claims.IdentityID != uuid.Nil {
		if ident, err := h.identSvc.GetByID(r.Context(), claims.IdentityID); err == nil && ident != nil {
			userEkaID = ident.EkaID
			topics = append(topics, userEkaID)
		}
	}

	if customTopic := r.URL.Query().Get("topic"); customTopic != "" {
		isAuthorized := claims.Role == domain.RoleSystemAdmin ||
			claims.Role == domain.RoleOrgAdmin ||
			claims.Role == domain.RoleOrgMember ||
			customTopic == claims.UserID.String() ||
			(claims.IdentityID != uuid.Nil && customTopic == claims.IdentityID.String()) ||
			(userEkaID != "" && customTopic == userEkaID)

		if !isAuthorized {
			ErrorResponse(w, http.StatusForbidden, "FORBIDDEN_TOPIC", "Cannot subscribe to topics outside your authorization scope", reqID)
			return
		}

		hasTopic := false
		for _, t := range topics {
			if t == customTopic {
				hasTopic = true
				break
			}
		}
		if !hasTopic {
			topics = append(topics, customTopic)
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	combinedChan := make(chan events.Event, 32)
	var unsubList []struct {
		topic string
		ch    chan events.Event
	}

	for _, topic := range topics {
		ch := broker.Subscribe(topic)
		unsubList = append(unsubList, struct {
			topic string
			ch    chan events.Event
		}{topic: topic, ch: ch})

		go func(c chan events.Event) {
			for ev := range c {
				select {
				case combinedChan <- ev:
				case <-r.Context().Done():
					return
				}
			}
		}(ch)
	}

	defer func() {
		for _, u := range unsubList {
			broker.Unsubscribe(u.topic, u.ch)
		}
	}()

	initMsg := events.Event{
		Type:      "CONNECTED",
		TargetID:  claims.UserID.String(),
		Payload:   map[string]interface{}{"status": "active", "topics": topics},
		Timestamp: time.Now().UTC(),
	}
	_, _ = w.Write(initMsg.ToSSE())
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if _, err := w.Write([]byte(": heartbeat\n\n")); err != nil {
				return
			}
			flusher.Flush()
		case ev := <-combinedChan:
			if _, err := w.Write(ev.ToSSE()); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
