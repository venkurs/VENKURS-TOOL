// Package phone — PhoneInfoga-style phone OSINT collector
// Spec: §3 Email/Phone/Social
package phone

import (
	"context"
	"regexp"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

var phoneRe = regexp.MustCompile(`^\+?[0-9]{7,15}$`)

type Collector struct{}

func (Collector) Name() string { return "phone" }

func (Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	_ = ctx
	normalized := regexp.MustCompile(`[^\d+]`).ReplaceAllString(target, "")
	valid := phoneRe.MatchString(normalized)
	return &types.Result{
		Collector: "phone",
		Target:    normalized,
		Entities: []map[string]any{{
			"type": "phone", "value": normalized, "valid_format": valid,
			"carrier": "unknown", "country": "unknown",
		}},
	}, nil
}
