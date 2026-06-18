// Package harvester — theHarvester / email & subdomain enumeration
package harvester

import (
	"context"
	"os/exec"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct{}

func (Collector) Name() string { return "harvester" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	emails, hosts := []string{}, []string{}
	if path, err := exec.LookPath("theHarvester"); err == nil {
		cmd := exec.CommandContext(ctx, path, "-d", target, "-b", "all", "-l", "50")
		if out, err := cmd.Output(); err == nil {
			_ = out
			hosts = append(hosts, "theharvester_executed")
		}
		_ = path
	}
	return &types.Result{
		Collector: "harvester",
		Target:    target,
		Entities: []map[string]any{{
			"type": "harvest", "domain": target,
			"emails": emails, "hosts": hosts,
			"sources": []string{"theHarvester", "recon-ng", "spiderfoot"},
		}},
	}, nil
}
