package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

func (h *Handlers) RequestOTP(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	var body struct {
		Target string `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Target) == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Target phone or email is required", reqID)
		return
	}

	otp, err := h.authSvc.RequestOTP(r.Context(), body.Target)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate verification code", reqID)
		return
	}

	resp := map[string]interface{}{
		"message": "Verification code dispatched",
		"target":  strings.TrimSpace(body.Target),
	}
	if h.authSvc.IsDevMockOTPEnabled() {
		resp["dev_otp"] = otp
	}
	JSON(w, http.StatusOK, resp)
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	var input service.RegistrationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Malformed registration payload", reqID)
		return
	}

	if strings.TrimSpace(input.Email) == "" || input.Password == "" || strings.TrimSpace(input.LegalName) == "" || strings.TrimSpace(input.DateOfBirth) == "" {
		ErrorResponse(w, http.StatusBadRequest, "VALIDATION_FAILED", "Email, password, legal name, and date of birth are required", reqID)
		return
	}

	ip := h.clientIP(r)
	ua := r.UserAgent()

	result, err := h.authSvc.Register(r.Context(), input, ip, ua, reqID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrValidationFailed):
			ErrorResponse(w, http.StatusBadRequest, "VALIDATION_FAILED", err.Error(), reqID)
		case errors.Is(err, service.ErrInvalidOTP):
			ErrorResponse(w, http.StatusUnauthorized, "INVALID_OTP", "The verification code is invalid or expired.", reqID)
		case errors.Is(err, service.ErrUserAlreadyExists):
			ErrorResponse(w, http.StatusConflict, "USER_EXISTS", "A user is already registered with this email.", reqID)
		default:
			ErrorResponse(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Unable to complete registration.", reqID)
		}
		return
	}

	if result.Identity != nil {
		h.indexIdentityAsync(result.Identity.ID)
	}

	JSON(w, http.StatusCreated, result)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Email) == "" || body.Password == "" {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Email and password are required", reqID)
		return
	}

	ip := h.clientIP(r)
	ua := r.UserAgent()

	result, err := h.authSvc.Login(r.Context(), body.Email, body.Password, ip, ua, reqID)
	if err != nil {
		if errors.Is(err, service.ErrAccountInactive) {
			ErrorResponse(w, http.StatusForbidden, "ACCOUNT_INACTIVE", "Account is suspended or inactive.", reqID)
			return
		}
		ErrorResponse(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Incorrect email or password.", reqID)
		return
	}

	JSON(w, http.StatusOK, result)
}
