package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

func (h *Handlers) UploadDocument(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity credentials required", reqID)
		return
	}

	contentType := r.Header.Get("Content-Type")
	r.Body = http.MaxBytesReader(w, r.Body, 15<<20) // Allow overhead for base64 encoding of up to 10MB file
	var docType, docName, mimeType string
	var fileData []byte

	if strings.Contains(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			ErrorResponse(w, http.StatusBadRequest, "INVALID_MULTIPART", "Uploaded file exceeds size limit or is malformed", reqID)
			return
		}
		file, fileHeader, err := r.FormFile("file")
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "FILE_MISSING", "Supporting document file is required", reqID)
			return
		}
		defer file.Close()

		docType = r.FormValue("document_type")
		docName = fileHeader.Filename
		mimeType = fileHeader.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		fileData, err = io.ReadAll(file)
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "READ_ERROR", "Failed to read uploaded file", reqID)
			return
		}
	} else {
		var body struct {
			DocumentType string `json:"document_type"`
			DocumentName string `json:"document_name"`
			MimeType     string `json:"mime_type"`
			FileContent  string `json:"file_content"` // Base64
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.FileContent == "" {
			ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Document type, name, and base64 file_content are required", reqID)
			return
		}

		docType = body.DocumentType
		docName = body.DocumentName
		mimeType = body.MimeType
		if mimeType == "" {
			mimeType = "application/pdf"
		}

		rawBase64 := body.FileContent
		if commaIdx := strings.Index(rawBase64, ","); commaIdx != -1 {
			rawBase64 = rawBase64[commaIdx+1:]
		}

		decoded, err := base64.StdEncoding.DecodeString(rawBase64)
		if err != nil {
			ErrorResponse(w, http.StatusBadRequest, "DECODE_ERROR", "Invalid base64 document content", reqID)
			return
		}
		fileData = decoded
	}

	doc, err := h.amendSvc.UploadDocument(r.Context(), claims.IdentityID, docType, docName, mimeType, fileData, &claims.UserID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidDocument) {
			ErrorResponse(w, http.StatusBadRequest, "INVALID_DOCUMENT", err.Error(), reqID)
			return
		}
		ErrorResponse(w, http.StatusInternalServerError, "UPLOAD_FAILED", "Failed to store supporting document", reqID)
		return
	}

	JSON(w, http.StatusCreated, doc)
}

func (h *Handlers) ListMyDocuments(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity credentials required", reqID)
		return
	}

	docs, err := h.amendSvc.ListDocuments(r.Context(), claims.IdentityID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve documents", reqID)
		return
	}

	JSON(w, http.StatusOK, docs)
}

func (h *Handlers) CreateAmendmentRequest(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity credentials required", reqID)
		return
	}

	var body struct {
		RequestedChanges map[string]interface{} `json:"requested_changes"`
		Justification    string                 `json:"justification"`
		DocumentIDs      []uuid.UUID            `json:"document_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.RequestedChanges) == 0 {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Target change attributes are required", reqID)
		return
	}

	req, err := h.amendSvc.CreateAmendmentRequest(r.Context(), claims.IdentityID, body.RequestedChanges, body.Justification, body.DocumentIDs, &claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDocumentForbidden):
			ErrorResponse(w, http.StatusForbidden, "DOCUMENT_FORBIDDEN", err.Error(), reqID)
		case errors.Is(err, service.ErrDocumentNotFound):
			ErrorResponse(w, http.StatusNotFound, "DOCUMENT_NOT_FOUND", err.Error(), reqID)
		case errors.Is(err, service.ErrInvalidChanges):
			ErrorResponse(w, http.StatusBadRequest, "INVALID_CHANGES", err.Error(), reqID)
		default:
			ErrorResponse(w, http.StatusBadRequest, "AMENDMENT_FAILED", err.Error(), reqID)
		}
		return
	}

	JSON(w, http.StatusCreated, req)
}

func (h *Handlers) ListMyAmendments(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.IdentityID == uuid.Nil {
		ErrorResponse(w, http.StatusUnauthorized, "UNAUTHORIZED", "Identity credentials required", reqID)
		return
	}

	list, err := h.amendSvc.ListAmendmentsByIdentity(r.Context(), claims.IdentityID)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve amendments", reqID)
		return
	}

	JSON(w, http.StatusOK, list)
}

func (h *Handlers) AdminListAmendments(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	limit, offset := parsePagination(r, 50)

	list, total, err := h.amendSvc.ListAllAmendments(r.Context(), limit, offset)
	if err != nil {
		ErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list amendments", reqID)
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"amendments": list,
		"total":      total,
	})
}

func (h *Handlers) AdminReviewAmendment(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.GetRequestID(r.Context())
	claims := middleware.GetUserClaims(r.Context())
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_ID", "Invalid amendment UUID", reqID)
		return
	}

	var body struct {
		Approved        *bool  `json:"approved"`
		RejectionReason string `json:"rejection_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Approved == nil {
		ErrorResponse(w, http.StatusBadRequest, "INVALID_INPUT", "Review decision (approved: true/false) is required", reqID)
		return
	}

	reviewerID := uuid.Nil
	if claims != nil {
		reviewerID = claims.UserID
	}

	req, err := h.amendSvc.ReviewAmendment(r.Context(), id, *body.Approved, body.RejectionReason, reviewerID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAmendmentNotFound):
			ErrorResponse(w, http.StatusNotFound, "AMENDMENT_NOT_FOUND", err.Error(), reqID)
		case errors.Is(err, service.ErrAmendmentAlreadyProcessed):
			ErrorResponse(w, http.StatusConflict, "ALREADY_REVIEWED", err.Error(), reqID)
		default:
			ErrorResponse(w, http.StatusBadRequest, "REVIEW_FAILED", "Failed to process amendment review", reqID)
		}
		return
	}

	if *body.Approved {
		h.indexIdentityAsync(req.IdentityID)
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"message":   "Amendment review processed",
		"amendment": req,
	})
}
