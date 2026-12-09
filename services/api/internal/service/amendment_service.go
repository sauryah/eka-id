package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/events"
	"github.com/sauryah/eka-id/services/api/internal/repository"
)

const maxDocumentSizeBytes = 10 << 20 // 10 MB

var (
	ErrAmendmentNotFound         = errors.New("amendment request not found")
	ErrAmendmentAlreadyProcessed = errors.New("amendment request has already been reviewed")
	ErrDocumentNotFound          = errors.New("identity document not found")
	ErrDocumentForbidden         = errors.New("document does not belong to this identity")
	ErrInvalidChanges            = errors.New("no valid profile attributes provided for amendment")
	ErrInvalidDocument           = errors.New("invalid document payload or unsupported file type")
)

var allowedDocumentTypes = map[string]bool{
	"PASSPORT":             true,
	"NATIONAL_ID":          true,
	"BIRTH_CERTIFICATE":    true,
	"DRIVING_LICENSE":      true,
	"UTILITY_BILL":         true,
	"MARRIAGE_CERTIFICATE": true,
	"GAZETTE_NOTIFICATION": true,
	"OTHER":                true,
}

var allowedMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
}

var allowedAmendmentFields = map[string]bool{
	"legal_name":    true,
	"date_of_birth": true,
	"gender":        true,
	"address_line1": true,
	"city":          true,
	"state":         true,
	"postal_code":   true,
	"country":       true,
}

type AmendmentService struct {
	docRepo   repository.DocumentRepository
	amendRepo repository.AmendmentRepository
	identRepo repository.IdentityRepository
	profRepo  repository.ProfileRepository
	auditSvc  *AuditService
	vcSvc     *VCService
}

func NewAmendmentService(
	docRepo repository.DocumentRepository,
	amendRepo repository.AmendmentRepository,
	identRepo repository.IdentityRepository,
	profRepo repository.ProfileRepository,
	auditSvc *AuditService,
	vcSvc *VCService,
) *AmendmentService {
	return &AmendmentService{
		docRepo:   docRepo,
		amendRepo: amendRepo,
		identRepo: identRepo,
		profRepo:  profRepo,
		auditSvc:  auditSvc,
		vcSvc:     vcSvc,
	}
}

// UploadDocument processes and stores supporting identity proof documents with SHA-256 integrity hash
func (s *AmendmentService) UploadDocument(
	ctx context.Context,
	identityID uuid.UUID,
	docType string,
	docName string,
	mimeType string,
	data []byte,
	actorID *uuid.UUID,
) (*domain.IdentityDocument, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: document data cannot be empty", ErrInvalidDocument)
	}
	if len(data) > maxDocumentSizeBytes {
		return nil, fmt.Errorf("%w: document exceeds 10MB limit", ErrInvalidDocument)
	}

	cleanMime := strings.ToLower(strings.TrimSpace(mimeType))
	if semiIdx := strings.Index(cleanMime, ";"); semiIdx != -1 {
		cleanMime = strings.TrimSpace(cleanMime[:semiIdx])
	}
	if !allowedMimeTypes[cleanMime] {
		return nil, fmt.Errorf("%w: unsupported MIME type %q (allowed: pdf, png, jpeg, webp)", ErrInvalidDocument, mimeType)
	}

	cleanType := strings.ToUpper(strings.TrimSpace(docType))
	if cleanType == "" {
		cleanType = "OTHER"
	}
	if !allowedDocumentTypes[cleanType] {
		cleanType = "OTHER"
	}

	safeName := filepath.Base(strings.TrimSpace(docName))
	if safeName == "" || safeName == "." || safeName == string(filepath.Separator) {
		safeName = "document"
	}
	if len(safeName) > 255 {
		safeName = safeName[:255]
	}

	h := sha256.Sum256(data)
	sha256Hex := hex.EncodeToString(h[:])

	doc := &domain.IdentityDocument{
		ID:           uuid.New(),
		IdentityID:   identityID,
		DocumentType: cleanType,
		DocumentName: safeName,
		MimeType:     cleanMime,
		FileSize:     int64(len(data)),
		SHA256Hash:   sha256Hex,
		FileContent:  base64.StdEncoding.EncodeToString(data),
		Status:       "PENDING",
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.docRepo.Create(ctx, doc); err != nil {
		return nil, err
	}

	_ = s.auditSvc.Record(ctx, actorID, "USER", "DOCUMENT_UPLOADED", "IDENTITY_DOCUMENT", doc.ID.String(), "SUCCESS", "", "", "", map[string]interface{}{
		"document_type": cleanType,
		"sha256_hash":   sha256Hex,
		"file_size":     len(data),
	})

	// Return metadata view without bloated base64 file content
	out := *doc
	out.FileContent = ""
	return &out, nil
}

// ListDocuments retrieves all uploaded documents for an identity without raw file content bloat
func (s *AmendmentService) ListDocuments(ctx context.Context, identityID uuid.UUID) ([]*domain.IdentityDocument, error) {
	docs, err := s.docRepo.ListByIdentityID(ctx, identityID)
	if err != nil {
		return nil, err
	}
	sanitized := make([]*domain.IdentityDocument, 0, len(docs))
	for _, d := range docs {
		copyDoc := *d
		copyDoc.FileContent = ""
		sanitized = append(sanitized, &copyDoc)
	}
	return sanitized, nil
}

// CreateAmendmentRequest registers a formal profile modification request with previous snapshot
func (s *AmendmentService) CreateAmendmentRequest(
	ctx context.Context,
	identityID uuid.UUID,
	requestedChanges map[string]interface{},
	justification string,
	docIDs []uuid.UUID,
	actorID *uuid.UUID,
) (*domain.AmendmentRequest, error) {
	cleanJustification := strings.TrimSpace(justification)
	if cleanJustification == "" {
		return nil, errors.New("justification is required")
	}

	filteredChanges := make(map[string]interface{})
	for field, val := range requestedChanges {
		if !allowedAmendmentFields[field] {
			continue
		}
		strVal, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("%w: field %s must be a string", ErrInvalidChanges, field)
		}
		trimmed := strings.TrimSpace(strVal)
		if trimmed == "" {
			continue
		}
		if field == "date_of_birth" {
			parsedDOB, err := time.Parse("2006-01-02", trimmed)
			if err != nil || parsedDOB.After(time.Now().UTC()) {
				return nil, fmt.Errorf("%w: date_of_birth must be a valid past YYYY-MM-DD date", ErrInvalidChanges)
			}
		}
		filteredChanges[field] = trimmed
	}

	if len(filteredChanges) == 0 {
		return nil, ErrInvalidChanges
	}

	ident, err := s.identRepo.GetByID(ctx, identityID)
	if err != nil || ident == nil {
		return nil, ErrIdentityNotFound
	}

	profile, err := s.profRepo.GetByIdentityID(ctx, identityID)
	if err != nil || profile == nil {
		return nil, errors.New("identity profile not found")
	}

	// Verify ownership of every attached proof document (IDOR mitigation)
	attachedDocs := make([]*domain.IdentityDocument, 0, len(docIDs))
	for _, docID := range docIDs {
		doc, err := s.docRepo.GetByID(ctx, docID)
		if err != nil || doc == nil {
			return nil, fmt.Errorf("%w: %s", ErrDocumentNotFound, docID)
		}
		if doc.IdentityID != identityID {
			return nil, ErrDocumentForbidden
		}
		docMeta := *doc
		docMeta.FileContent = ""
		attachedDocs = append(attachedDocs, &docMeta)
	}

	currentValues := make(map[string]interface{}, len(filteredChanges))
	for field := range filteredChanges {
		switch field {
		case "legal_name":
			currentValues["legal_name"] = profile.LegalName
		case "date_of_birth":
			currentValues["date_of_birth"] = profile.DateOfBirth
		case "gender":
			currentValues["gender"] = profile.Gender
		case "address_line1":
			currentValues["address_line1"] = profile.AddressLine1
		case "city":
			currentValues["city"] = profile.City
		case "state":
			currentValues["state"] = profile.State
		case "postal_code":
			currentValues["postal_code"] = profile.PostalCode
		case "country":
			currentValues["country"] = profile.Country
		}
	}

	now := time.Now().UTC()
	req := &domain.AmendmentRequest{
		ID:               uuid.New(),
		IdentityID:       identityID,
		EkaID:            ident.EkaID,
		RequestedChanges: filteredChanges,
		CurrentValues:    currentValues,
		Justification:    cleanJustification,
		DocumentIDs:      docIDs,
		Documents:        attachedDocs,
		Status:           domain.AmendmentStatusPending,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.amendRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	_ = s.auditSvc.Record(ctx, actorID, "USER", "AMENDMENT_REQUEST_SUBMITTED", "AMENDMENT_REQUEST", req.ID.String(), "SUCCESS", "", "", "", map[string]interface{}{
		"eka_id":            ident.EkaID,
		"requested_changes": filteredChanges,
		"documents_count":   len(docIDs),
	})

	return req, nil
}

func (s *AmendmentService) attachDocuments(ctx context.Context, reqs []*domain.AmendmentRequest) {
	if len(reqs) == 0 || s.docRepo == nil {
		return
	}
	docCache := make(map[uuid.UUID]*domain.IdentityDocument)
	for _, req := range reqs {
		if len(req.DocumentIDs) == 0 {
			continue
		}
		docs := make([]*domain.IdentityDocument, 0, len(req.DocumentIDs))
		for _, docID := range req.DocumentIDs {
			if cached, ok := docCache[docID]; ok {
				docs = append(docs, cached)
				continue
			}
			if doc, err := s.docRepo.GetByID(ctx, docID); err == nil && doc != nil {
				meta := *doc
				meta.FileContent = ""
				docCache[docID] = &meta
				docs = append(docs, &meta)
			}
		}
		req.Documents = docs
	}
}

// ListAmendmentsByIdentity retrieves all amendment requests for a user
func (s *AmendmentService) ListAmendmentsByIdentity(ctx context.Context, identityID uuid.UUID) ([]*domain.AmendmentRequest, error) {
	list, err := s.amendRepo.ListByIdentityID(ctx, identityID)
	if err != nil {
		return nil, err
	}
	s.attachDocuments(ctx, list)
	return list, nil
}

// ListPendingAmendments returns all pending amendment requests for admin review
func (s *AmendmentService) ListPendingAmendments(ctx context.Context) ([]*domain.AmendmentRequest, error) {
	list, err := s.amendRepo.ListPending(ctx)
	if err != nil {
		return nil, err
	}
	s.attachDocuments(ctx, list)
	return list, nil
}

// ListAllAmendments returns all amendment requests with pagination
func (s *AmendmentService) ListAllAmendments(ctx context.Context, limit, offset int) ([]*domain.AmendmentRequest, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	list, total, err := s.amendRepo.ListAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	s.attachDocuments(ctx, list)
	return list, total, nil
}

// ReviewAmendment applies or rejects requested profile changes with audit logging and SSE broadcast
func (s *AmendmentService) ReviewAmendment(
	ctx context.Context,
	requestID uuid.UUID,
	approved bool,
	rejectionReason string,
	reviewerID uuid.UUID,
) (*domain.AmendmentRequest, error) {
	req, err := s.amendRepo.GetByID(ctx, requestID)
	if err != nil || req == nil {
		return nil, ErrAmendmentNotFound
	}

	if req.Status != domain.AmendmentStatusPending {
		return nil, ErrAmendmentAlreadyProcessed
	}

	ident, _ := s.identRepo.GetByID(ctx, req.IdentityID)
	ekaID := ""
	if ident != nil {
		ekaID = ident.EkaID
	}

	now := time.Now().UTC()
	if !approved {
		reason := strings.TrimSpace(rejectionReason)
		if reason == "" {
			reason = "Supporting proof did not meet verification requirements"
		}
		if err := s.amendRepo.UpdateStatus(ctx, requestID, domain.AmendmentStatusRejected, &reviewerID, reason); err != nil {
			return nil, err
		}

		for _, docID := range req.DocumentIDs {
			_ = s.docRepo.UpdateStatus(ctx, docID, "REJECTED")
		}

		_ = s.auditSvc.Record(ctx, &reviewerID, "ADMIN", "PROFILE_AMENDMENT_REJECTED", "AMENDMENT_REQUEST", requestID.String(), "REJECTED", "", "", "", map[string]interface{}{
			"identity_id":      req.IdentityID,
			"rejection_reason": reason,
		})

		payload := map[string]interface{}{
			"request_id":       requestID,
			"status":           domain.AmendmentStatusRejected,
			"rejection_reason": reason,
			"reviewed_at":      now,
		}
		events.GetBroker().Publish(req.IdentityID.String(), events.Event{
			Type:      events.EventAmendmentStatusChanged,
			TargetID:  req.IdentityID.String(),
			Payload:   payload,
			Timestamp: now,
		})

		updated := *req
		updated.Status = domain.AmendmentStatusRejected
		updated.RejectionReason = reason
		updated.ReviewedBy = &reviewerID
		updated.ReviewedAt = &now
		s.attachDocuments(ctx, []*domain.AmendmentRequest{&updated})
		return &updated, nil
	}

	profile, err := s.profRepo.GetByIdentityID(ctx, req.IdentityID)
	if err != nil || profile == nil {
		return nil, errors.New("identity profile not found for applying amendment")
	}

	updatedProfile := *profile
	for field, val := range req.RequestedChanges {
		strVal, _ := val.(string)
		strVal = strings.TrimSpace(strVal)
		if strVal == "" {
			continue
		}
		switch field {
		case "legal_name":
			updatedProfile.LegalName = strVal
		case "date_of_birth":
			updatedProfile.DateOfBirth = strVal
		case "gender":
			updatedProfile.Gender = strVal
		case "address_line1":
			updatedProfile.AddressLine1 = strVal
		case "city":
			updatedProfile.City = strVal
		case "state":
			updatedProfile.State = strVal
		case "postal_code":
			updatedProfile.PostalCode = strVal
		case "country":
			updatedProfile.Country = strVal
		}
	}

	if err := s.profRepo.Update(ctx, &updatedProfile); err != nil {
		return nil, err
	}

	if err := s.amendRepo.UpdateStatus(ctx, requestID, domain.AmendmentStatusApproved, &reviewerID, ""); err != nil {
		return nil, err
	}

	for _, docID := range req.DocumentIDs {
		_ = s.docRepo.UpdateStatus(ctx, docID, "VERIFIED")
	}

	_ = s.auditSvc.Record(ctx, &reviewerID, "ADMIN", "PROFILE_AMENDMENT_APPROVED", "AMENDMENT_REQUEST", requestID.String(), "SUCCESS", "", "", "", map[string]interface{}{
		"identity_id":     req.IdentityID,
		"eka_id":          ekaID,
		"applied_changes": req.RequestedChanges,
		"previous_values": req.CurrentValues,
		"verified_docs":   req.DocumentIDs,
	})

	payload := map[string]interface{}{
		"request_id":      requestID,
		"identity_id":     req.IdentityID,
		"status":          domain.AmendmentStatusApproved,
		"applied_changes": req.RequestedChanges,
		"reviewed_at":     now,
	}

	events.GetBroker().Publish(req.IdentityID.String(), events.Event{
		Type:      events.EventAmendmentStatusChanged,
		TargetID:  req.IdentityID.String(),
		Payload:   payload,
		Timestamp: now,
	})
	if ekaID != "" {
		events.GetBroker().Publish(ekaID, events.Event{
			Type:      events.EventAmendmentStatusChanged,
			TargetID:  ekaID,
			Payload:   payload,
			Timestamp: now,
		})
	}

	updated := *req
	updated.Status = domain.AmendmentStatusApproved
	updated.ReviewedBy = &reviewerID
	updated.ReviewedAt = &now
	s.attachDocuments(ctx, []*domain.AmendmentRequest{&updated})
	return &updated, nil
}
