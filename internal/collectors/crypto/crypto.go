// Package crypto — blockchain address tracing collector
// Spec: §3 Crypto analysis
package crypto

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

var btcRe = regexp.MustCompile(`^(bc1|[13])[a-zA-HJ-NP-Z0-9]{25,62}$`)
var ethRe = regexp.MustCompile(`^0x[a-fA-F0-9]{40}$`)

type Collector struct {
	HTTP *http.Client
}

func New() *Collector {
	return &Collector{HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Collector) Name() string { return "crypto" }

func (c *Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	chain := detectChain(target)
	entity := map[string]any{
		"type": "crypto_address", "address": target, "chain": chain,
	}

	if chain == "btc" || chain == "eth" {
		if info, err := c.blockchair(ctx, target, chain); err == nil {
			entity["blockchair"] = info
		}
	}

	return &types.Result{
		Collector: c.Name(),
		Target:    target,
		Entities:  []map[string]any{entity},
	}, nil
}

func detectChain(addr string) string {
	switch {
	case btcRe.MatchString(addr):
		return "btc"
	case ethRe.MatchString(addr):
		return "eth"
	default:
		return "unknown"
	}
}

func (c *Collector) blockchair(ctx context.Context, addr, chain string) (map[string]any, error) {
	url := fmt.Sprintf("https://api.blockchair.com/%s/dashboards/address/%s", chain, addr)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var data map[string]any
	json.NewDecoder(resp.Body).Decode(&data)
	return data, nil
}
