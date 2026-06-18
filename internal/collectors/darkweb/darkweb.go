// Package darkweb — Ahmia/Tor breach search collector
// Spec: §3 Dark Web / Breaches
package darkweb

import (
	"context"
	"os"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "darkweb" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	entities := []map[string]any{{
		"type": "breach_search", "target": target, "status": "stub",
	}}

	if key := os.Getenv("DEHASHED_API_KEY"); key != "" {
		entities[0]["dehashed_configured"] = true
		// TODO(§3): Integrate DeHashed API with lawful authorization
	}

	proxy := os.Getenv("TOR_SOCKS_PROXY")
	if proxy != "" {
		entities[0]["tor_proxy"] = proxy
	}

	return &types.Result{Collector: "darkweb", Target: target, Entities: entities}, nil
}
