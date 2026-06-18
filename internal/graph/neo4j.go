// Package graph — Neo4j GraphRAG client
// Spec: §2 GraphRAG, multi-hop reasoning, adaptive retrieval
package graph

import "context"

// Client wraps Neo4j graph operations for ARES.
type Client struct {
	URI      string
	Username string
	Password string
}

// NewClient creates a GraphRAG client (connection pool TODO).
func NewClient(uri, user, pass string) *Client {
	return &Client{URI: uri, Username: user, Password: pass}
}

// Query runs a Cypher query and returns records.
// TODO(§2): Wire official neo4j-go-driver v5 + connection pooling.
func (c *Client) Query(ctx context.Context, cypher string, params map[string]any) ([]map[string]any, error) {
	_ = cypher
	_ = params
	return []map[string]any{}, nil
}

// GraphRAGRetrieve performs hybrid vector + graph traversal retrieval.
func (c *Client) GraphRAGRetrieve(ctx context.Context, entityID string, hops int) ([]map[string]any, error) {
	_ = hops
	return []map[string]any{{"entity_id": entityID, "source": "graphrag_stub"}}, nil
}
