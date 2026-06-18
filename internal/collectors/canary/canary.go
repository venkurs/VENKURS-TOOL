// Package canary — GoCanary / Thinkst-style canary tokens
// Spec: §3 Active collection — canary tokens
package canary

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "canary" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	token := randomToken(16)
	return &types.Result{
		Collector: "canary",
		Target:    target,
		Entities: []map[string]any{{
			"type": "canary_token", "token": token,
			"webhook_path": "/api/v1/canary/" + token,
			"formats":      []string{"pixel", "docx", "pdf", "url"},
		}},
	}, nil
}

func randomToken(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
