// Package iot — IoT/SCADA/vehicle recon via Shodan-style queries
package iot

import (
	"context"
	"os"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "iot" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	entity := map[string]any{
		"type": "iot_query", "target": target,
		"categories": []string{"ics", "scada", "camera", "vehicle", "openport"},
	}
	if os.Getenv("SHODAN_API_KEY") != "" {
		entity["shodan"] = "configured"
	}
	return &types.Result{
		Collector: "iot",
		Target:    target,
		Entities:  []map[string]any{entity},
	}, nil
}
