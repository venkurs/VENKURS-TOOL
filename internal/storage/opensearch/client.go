// Package opensearch — OpenSearch hybrid search client
// Spec: §2 OpenSearch hybrid vector + text search
package opensearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Client for OpenSearch HTTP API.
type Client struct {
	BaseURL  string
	Username string
	Password string
	HTTP     *http.Client
}

// NewFromEnv creates client from environment.
func NewFromEnv() *Client {
	return &Client{
		BaseURL:  os.Getenv("OPENSEARCH_URL"),
		Username: os.Getenv("OPENSEARCH_USER"),
		Password: os.Getenv("OPENSEARCH_PASSWORD"),
		HTTP:     &http.Client{},
	}
}

// Ping checks cluster health.
func (c *Client) Ping(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/_cluster/health", nil)
	c.setAuth(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("opensearch unhealthy: %d", resp.StatusCode)
	}
	return nil
}

// IndexDocument indexes an entity document.
func (c *Client) IndexDocument(ctx context.Context, index, id string, doc map[string]any) error {
	b, _ := json.Marshal(doc)
	url := fmt.Sprintf("%s/%s/_doc/%s", c.BaseURL, index, id)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("index error: %s", body)
	}
	return nil
}

// Search performs text search.
func (c *Client) Search(ctx context.Context, index, query string) ([]map[string]any, error) {
	body := map[string]any{"query": map[string]any{"multi_match": map[string]any{
		"query": query, "fields": []string{"*"},
	}}}
	b, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/%s/_search", c.BaseURL, index)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	return []map[string]any{result}, nil
}

func (c *Client) setAuth(req *http.Request) {
	if c.Username != "" {
		req.SetBasicAuth(c.Username, c.Password)
	}
}
