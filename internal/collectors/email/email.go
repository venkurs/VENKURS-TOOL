// Package email — Holehe/Epieos-style email OSINT collector
// Spec: §3 Email/Phone/Social
package email

import (
	"context"
	"os/exec"
	"strings"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "email" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	target = strings.TrimSpace(strings.ToLower(target))
	entities := []map[string]any{
		{"type": "email", "value": target, "registered_services": []string{}},
	}

	// Optional: shell out to holehe if installed
	if path, err := exec.LookPath("holehe"); err == nil {
		cmd := exec.CommandContext(ctx, path, target, "--only-used")
		out, _ := cmd.Output()
		if len(out) > 0 {
			entities[0]["holehe_raw"] = string(out)
		}
		_ = path
	}

	return &types.Result{
		Collector: "email",
		Target:    target,
		Entities:  entities,
	}, nil
}
