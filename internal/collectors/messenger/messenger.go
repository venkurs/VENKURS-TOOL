// Package messenger — Telethon/Pyrogram messenger dump collector
// Spec: §3 Messenger parser
package messenger

import (
	"context"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "messenger" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	// Delegates to Python Telethon worker via NATS/HTTP in production
	return &types.Result{
		Collector: "messenger",
		Target:    target,
		Entities: []map[string]any{{
			"type": "messenger_target", "value": target,
			"backend": "telethon", "status": "delegated_to_python_worker",
		}},
	}, nil
}
