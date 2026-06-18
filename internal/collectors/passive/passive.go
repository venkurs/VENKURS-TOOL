// Package passive — Shodan, crt.sh, Censys passive recon
// Spec: §3 Passive Recon
package passive

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct {
	HTTP *http.Client
}

func New() *Collector {
	return &Collector{HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Collector) Name() string { return "passive_recon" }

func (c *Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	entities := []map[string]any{}
	target = strings.TrimSpace(target)

	// crt.sh certificate transparency
	if strings.Contains(target, ".") {
		certs, err := c.queryCRTSh(ctx, target)
		if err == nil {
			for _, cert := range certs {
				entities = append(entities, map[string]any{
					"type": "certificate", "issuer": cert, "domain": target,
				})
			}
		}
	}

	// Shodan if API key present
	if key := os.Getenv("SHODAN_API_KEY"); key != "" {
		if host, err := c.queryShodan(ctx, target, key); err == nil {
			entities = append(entities, host)
		}
	}

	if len(entities) == 0 {
		entities = append(entities, map[string]any{
			"type": "domain", "value": target, "note": "no passive data (configure SHODAN_API_KEY)",
		})
	}

	return &types.Result{Collector: c.Name(), Target: target, Entities: entities}, nil
}

func (c *Collector) queryCRTSh(ctx context.Context, domain string) ([]string, error) {
	url := fmt.Sprintf("https://crt.sh/?q=%%25.%s&output=json", domain)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var rows []map[string]any
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var issuers []string
	for _, row := range rows {
		if name, ok := row["common_name"].(string); ok && !seen[name] {
			seen[name] = true
			issuers = append(issuers, name)
		}
	}
	return issuers, nil
}

func (c *Collector) queryShodan(ctx context.Context, query, apiKey string) (map[string]any, error) {
	url := fmt.Sprintf("https://api.shodan.io/shodan/host/%s?key=%s", query, apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var data map[string]any
	json.NewDecoder(resp.Body).Decode(&data)
	return map[string]any{"type": "shodan_host", "data": data}, nil
}
