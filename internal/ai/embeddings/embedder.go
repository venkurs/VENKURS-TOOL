// Package embeddings — vector embedding pipeline
// Spec: §2 Qdrant vectors, multimodal embeddings
package embeddings

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
)

// Embedder produces vector embeddings.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	Dimensions() int
}

// HashEmbedder is a deterministic stub embedder for dev (replace with Ollama/nomic).
type HashEmbedder struct {
	Dim int
}

func (h HashEmbedder) Dimensions() int {
	if h.Dim == 0 {
		return 384
	}
	return h.Dim
}

func (h HashEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	_ = ctx
	dim := h.Dimensions()
	vec := make([]float32, dim)
	hash := sha256.Sum256([]byte(text))
	for i := 0; i < dim; i++ {
		vec[i] = float32(binary.BigEndian.Uint32(hash[i%28:])%1000) / 1000.0
	}
	return vec, nil
}
