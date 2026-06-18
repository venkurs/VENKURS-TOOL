// Package storage — unified storage abstraction
// Spec: §2 Neo4j, Qdrant, ClickHouse, MinIO, PostgreSQL
package storage

import "context"

// Store abstracts evidence and entity persistence.
type Store interface {
	PutEvidence(ctx context.Context, key string, data []byte, meta map[string]string) error
	GetEvidence(ctx context.Context, key string) ([]byte, map[string]string, error)
}

// GraphStore abstracts Neo4j GraphRAG operations.
type GraphStore interface {
	UpsertEntity(ctx context.Context, id, entityType string, props map[string]any) error
	LinkEntities(ctx context.Context, fromID, toID, relType string, props map[string]any) error
	Neighbors(ctx context.Context, id string, depth int) ([]map[string]any, error)
}

// VectorStore abstracts Qdrant embedding search.
type VectorStore interface {
	Upsert(ctx context.Context, id string, vector []float32, payload map[string]any) error
	Search(ctx context.Context, vector []float32, limit int) ([]map[string]any, error)
}
