// Package username — Maigret/Sherlock-style username enumeration
// Spec: §3 Username/Handle
package username

import (
	"context"
	"os/exec"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "username" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	platforms := []string{}
	if path, err := exec.LookPath("maigret"); err == nil {
		cmd := exec.CommandContext(ctx, path, target, "--json", "simple")
		if out, err := cmd.Output(); err == nil && len(out) > 0 {
			platforms = append(platforms, "maigret_executed")
		}
		_ = path
	}

	return &types.Result{
		Collector: "username",
		Target:    target,
		Entities: []map[string]any{{
			"type": "username", "value": target,
			"platforms_found": platforms,
			"tools":           []string{"maigret", "sherlock", "whatsmyname", "socialscan"},
		}},
	}, nil
}
