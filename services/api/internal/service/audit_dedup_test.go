package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"github.com/sauryah/eka-id/services/api/internal/service"
)

func TestAuditLog_NestedRedaction(t *testing.T) {
	mem := repository.NewMemoryStore()
	auditSvc := service.NewAuditService(mem.Audit)
	ctx := context.Background()

	userID := uuid.New()
	err := auditSvc.Record(ctx, &userID, "USER", "NESTED_TEST", "IDENTITY", "EKA-1111-2222", "SUCCESS", "127.0.0.1", "ua", "req-nested", map[string]interface{}{
		"safe": "ok",
		"nested": map[string]interface{}{
			"api_key":       "secret-api-key",
			"authorization": "Bearer xyz",
			"public_note":   "visible",
		},
		"items": []interface{}{
			map[string]interface{}{"client_secret": "shh"},
		},
	})
	if err != nil {
		t.Fatalf("Record failed: %v", err)
	}

	evs, _, err := auditSvc.ListEvents(ctx, 10, -5, &userID, "")
	if err != nil || len(evs) != 1 {
		t.Fatalf("expected 1 audit event, got %d (err: %v)", len(evs), err)
	}

	nested := evs[0].Metadata["nested"].(map[string]interface{})
	if nested["api_key"] != "[REDACTED]" || nested["authorization"] != "[REDACTED]" {
		t.Fatalf("nested sensitive fields were not redacted: %+v", nested)
	}
	if nested["public_note"] != "visible" {
		t.Fatalf("expected public_note to remain visible, got %v", nested["public_note"])
	}

	items := evs[0].Metadata["items"].([]interface{})
	firstItem := items[0].(map[string]interface{})
	if firstItem["client_secret"] != "[REDACTED]" {
		t.Fatalf("slice nested secret was not redacted: %+v", firstItem)
	}
}

func TestDeduplication_NumericTypesAndResolveValidation(t *testing.T) {
	mem := repository.NewMemoryStore()
	auditSvc := service.NewAuditService(mem.Audit)
	dedupSvc := service.NewDeduplicationService(mem.Profiles, mem.Duplicates, mem.Identities, auditSvc)
	ctx := context.Background()

	id1 := uuid.New()
	id2 := uuid.New()
	_ = mem.Profiles.Create(ctx, &domain.Profile{
		IdentityID:  id1,
		LegalName:   "Person One",
		DateOfBirth: "1990-01-01",
		Metadata: map[string]interface{}{
			"face_embedding": []float32{0.5, 0.5, 0.5, 0.5},
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	})

	p2 := &domain.Profile{
		IdentityID:  id2,
		LegalName:   "Person Two",
		DateOfBirth: "1995-02-02",
		Metadata: map[string]interface{}{
			"face_embedding": []interface{}{json.Number("0.5"), json.Number("0.5"), json.Number("0.5"), json.Number("0.5")},
		},
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	_ = mem.Profiles.Create(ctx, p2)

	if err := dedupSvc.EvaluateDuplicates(ctx, id2, p2); err != nil {
		t.Fatalf("EvaluateDuplicates failed: %v", err)
	}
	// Calling again should not create duplicate pending flags for the same pair
	if err := dedupSvc.EvaluateDuplicates(ctx, id2, p2); err != nil {
		t.Fatalf("second EvaluateDuplicates failed: %v", err)
	}

	flags, err := dedupSvc.ListPendingFlags(ctx)
	if err != nil {
		t.Fatalf("ListPendingFlags failed: %v", err)
	}
	if len(flags) != 1 {
		t.Fatalf("expected 1 unique pending flag, got %d", len(flags))
	}

	if err := dedupSvc.ResolveFlag(ctx, flags[0].ID, "INVALID_STATUS", uuid.New()); err == nil {
		t.Fatal("expected error for invalid duplicate resolution status")
	}

	if err := dedupSvc.ResolveFlag(ctx, flags[0].ID, "RESOLVED_FALSE_POSITIVE", uuid.New()); err != nil {
		t.Fatalf("expected valid resolution to succeed, got: %v", err)
	}
}
