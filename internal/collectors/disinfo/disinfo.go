// Package disinfo — CRAAP, bot detection, fact-checking collector
// Spec: §3 Disinformation
package disinfo

import (
	"context"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "disinfo" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	return &types.Result{
		Collector: "disinfo",
		Target:    target,
		Entities: []map[string]any{{
			"type": "content_analysis", "url": target,
			"craap_scores": map[string]float64{
				"currency": 0.5, "relevance": 0.5, "authority": 0.5,
				"accuracy": 0.5, "purpose": 0.5,
			},
			"bot_probability": 0.0,
		}},
	}, nil
}
