// Package rag — RAG and GraphRAG helpers
// Spec: §3 LLM Enrichment, §2 GraphRAG
package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// Client calls Ollama for RAG enrichment.
type Client struct {
	BaseURL string
	Model   string
	HTTP    *http.Client
}

// NewFromEnv creates RAG client.
func NewFromEnv() *Client {
	return &Client{
		BaseURL: os.Getenv("OLLAMA_BASE_URL"),
		Model:   os.Getenv("OLLAMA_MODEL"),
		HTTP:    &http.Client{},
	}
}

// Summarize generates investigation summary from context.
func (c *Client) Summarize(ctx context.Context, context string) (string, error) {
	if c.BaseURL == "" {
		return "Ollama not configured", nil
	}
	body := map[string]any{
		"model": c.Model,
		"prompt": fmt.Sprintf("Summarize this OSINT investigation context concisely:\n\n%s", context),
		"stream": false,
	}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/generate", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		Response string `json:"response"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Response, nil
}

// GraphRAGContext builds context from graph + vector hits.
func GraphRAGContext(graphNodes []map[string]any, vectorHits []map[string]any) string {
	data := map[string]any{"graph": graphNodes, "vectors": vectorHits}
	b, _ := json.MarshalIndent(data, "", "  ")
	return string(b)
}
