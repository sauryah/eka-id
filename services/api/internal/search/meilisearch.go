package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const identitiesIndex = "identities"

// IdentityDocument represents an indexed EKA identity record in Meilisearch.
type IdentityDocument struct {
	ID                string `json:"id"`
	EkaID             string `json:"eka_id"`
	UserID            string `json:"user_id"`
	LegalName         string `json:"legal_name,omitempty"`
	Email             string `json:"email,omitempty"`
	Status            string `json:"status"`
	VerificationLevel string `json:"verification_level"`
	CreatedAt         string `json:"created_at"`
}

// MeiliClient provides lightweight HTTP integration with a local Meilisearch container.
type MeiliClient struct {
	baseURL   string
	masterKey string
	enabled   bool
	client    *http.Client
}

// NewMeiliClient initializes a Meilisearch client; disabled cleanly when host or port is empty.
func NewMeiliClient(host, port, masterKey string) *MeiliClient {
	cleanHost := strings.TrimSpace(host)
	cleanPort := strings.TrimSpace(port)
	if cleanHost == "" {
		return &MeiliClient{enabled: false}
	}
	isURL := strings.HasPrefix(cleanHost, "http://") || strings.HasPrefix(cleanHost, "https://")
	if !isURL && cleanPort == "" {
		return &MeiliClient{enabled: false}
	}
	baseURL := fmt.Sprintf("http://%s:%s", cleanHost, cleanPort)
	if isURL {
		baseURL = strings.TrimRight(cleanHost, "/")
		if cleanPort != "" && !strings.Contains(strings.TrimPrefix(baseURL, "https://"), ":") && !strings.Contains(strings.TrimPrefix(baseURL, "http://"), ":") {
			baseURL = fmt.Sprintf("%s:%s", baseURL, cleanPort)
		}
	}
	return &MeiliClient{
		baseURL:   baseURL,
		masterKey: masterKey,
		enabled:   true,
		client:    &http.Client{Timeout: 2 * time.Second},
	}
}

func (m *MeiliClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	if !m.enabled {
		return nil, fmt.Errorf("meilisearch is disabled")
	}

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, m.baseURL+path, &buf)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if m.masterKey != "" {
		req.Header.Set("Authorization", "Bearer "+m.masterKey)
	}
	return m.client.Do(req)
}

// Ping checks whether Meilisearch is healthy and available.
func (m *MeiliClient) Ping(ctx context.Context) error {
	resp, err := m.doRequest(ctx, http.MethodGet, "/health", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("meilisearch health returned status %d", resp.StatusCode)
	}
	var payload struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return err
	}
	if payload.Status != "available" {
		return fmt.Errorf("meilisearch status: %s", payload.Status)
	}
	return nil
}

// EnsureIndexes configures the identities index and searchable attributes.
func (m *MeiliClient) EnsureIndexes(ctx context.Context) error {
	if !m.enabled {
		return nil
	}
	createResp, err := m.doRequest(ctx, http.MethodPost, "/indexes", map[string]string{
		"uid":        identitiesIndex,
		"primaryKey": "id",
	})
	if err != nil {
		return err
	}
	_ = createResp.Body.Close()

	settingsResp, err := m.doRequest(ctx, http.MethodPatch, "/indexes/"+identitiesIndex+"/settings", map[string]interface{}{
		"searchableAttributes": []string{"eka_id", "legal_name", "email", "status", "verification_level"},
		"filterableAttributes": []string{"status", "verification_level"},
	})
	if err != nil {
		return err
	}
	_ = settingsResp.Body.Close()
	return nil
}

// IndexIdentities upserts identity documents into Meilisearch.
func (m *MeiliClient) IndexIdentities(ctx context.Context, docs []IdentityDocument) error {
	if !m.enabled || len(docs) == 0 {
		return nil
	}
	resp, err := m.doRequest(ctx, http.MethodPost, "/indexes/"+identitiesIndex+"/documents", docs)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("meilisearch index returned status %d", resp.StatusCode)
	}
	return nil
}

// SearchIdentities performs typo-tolerant search across indexed identities.
func (m *MeiliClient) SearchIdentities(ctx context.Context, query string, limit int) ([]IdentityDocument, error) {
	if !m.enabled {
		return nil, fmt.Errorf("meilisearch disabled")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	resp, err := m.doRequest(ctx, http.MethodPost, "/indexes/"+identitiesIndex+"/search", map[string]interface{}{
		"q":     query,
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("meilisearch search returned status %d", resp.StatusCode)
	}

	var result struct {
		Hits []IdentityDocument `json:"hits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Hits, nil
}
