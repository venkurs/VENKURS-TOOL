// Package qdrant — Qdrant vector store HTTP client
// Spec: §2 Qdrant vectors, hybrid GraphRAG
package qdrant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Store is a Qdrant HTTP client.
type Store struct {
	BaseURL    string
	APIKey     string
	Collection string
	HTTP       *http.Client
}

// New creates a Qdrant store client.
func New(baseURL, apiKey, collection string) *Store {
	return &Store{
		BaseURL: baseURL, APIKey: apiKey, Collection: collection,
		HTTP: &http.Client{},
	}
}

// Ping checks Qdrant health.
func (s *Store) Ping(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/healthz", nil)
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("qdrant unhealthy: %d", resp.StatusCode)
	}
	return nil
}

// Upsert inserts or updates a vector point.
func (s *Store) Upsert(ctx context.Context, id string, vector []float32, payload map[string]any) error {
	body := map[string]any{
		"points": []map[string]any{{
			"id": id, "vector": vector, "payload": payload,
		}},
	}
	return s.post(ctx, "/collections/"+s.Collection+"/points?wait=true", body)
}

// Search finds nearest neighbors.
func (s *Store) Search(ctx context.Context, vector []float32, limit int) ([]map[string]any, error) {
	body := map[string]any{"vector": vector, "limit": limit, "with_payload": true}
	data, err := s.postRaw(ctx, "/collections/"+s.Collection+"/points/search", body)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Result []map[string]any `json:"result"`
	}
	json.Unmarshal(data, &resp)
	return resp.Result, nil
}

func (s *Store) post(ctx context.Context, path string, body any) error {
	_, err := s.postRaw(ctx, path, body)
	return err
}

func (s *Store) postRaw(ctx context.Context, path string, body any) ([]byte, error) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if s.APIKey != "" {
		req.Header.Set("api-key", s.APIKey)
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("qdrant error %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

// EnsureCollection creates collection if missing.
func (s *Store) EnsureCollection(ctx context.Context, dim int) error {
	body := map[string]any{
		"vectors": map[string]any{"size": dim, "distance": "Cosine"},
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut,
		s.BaseURL+"/collections/"+s.Collection, bytes.NewReader(mustJSON(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
