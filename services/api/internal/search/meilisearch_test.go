package search_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sauryah/eka-id/services/api/internal/search"
)

func TestMeiliClient_PingIndexAndSearch(t *testing.T) {
	var indexed []search.IdentityDocument

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/health":
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "available"})
		case r.Method == http.MethodPost && r.URL.Path == "/indexes":
			w.WriteHeader(http.StatusAccepted)
		case r.Method == http.MethodPatch && r.URL.Path == "/indexes/identities/settings":
			w.WriteHeader(http.StatusAccepted)
		case r.Method == http.MethodPost && r.URL.Path == "/indexes/identities/documents":
			_ = json.NewDecoder(r.Body).Decode(&indexed)
			w.WriteHeader(http.StatusAccepted)
		case r.Method == http.MethodPost && r.URL.Path == "/indexes/identities/search":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"hits": indexed})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := search.NewMeiliClient(srv.URL, "", "test-key")
	ctx := context.Background()

	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}
	if err := client.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes failed: %v", err)
	}
	err := client.IndexIdentities(ctx, []search.IdentityDocument{{
		ID:     "id-1",
		EkaID:  "EKA-7K4M-92PX",
		Status: "ACTIVE",
	}})
	if err != nil {
		t.Fatalf("IndexIdentities failed: %v", err)
	}

	hits, err := client.SearchIdentities(ctx, "7K4M", 10)
	if err != nil {
		t.Fatalf("SearchIdentities failed: %v", err)
	}
	if len(hits) != 1 || hits[0].EkaID != "EKA-7K4M-92PX" {
		t.Fatalf("unexpected search hits: %+v", hits)
	}
}
