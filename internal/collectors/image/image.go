// Package image — reverse image / CLIP / PimEyes-style collector
// Spec: §3 Reverse Image/Video/Audio
package image

import (
	"context"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "image" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	return &types.Result{
		Collector: "image",
		Target:    target,
		Entities: []map[string]any{{
			"type": "image_query", "url": target,
			"engines": []string{"google_lens", "yandex", "tineye", "clip"},
		}},
	}, nil
}
