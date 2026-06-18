// Package geoint — EXIF, Wigle, ADSB GEOINT collector
// Spec: §3 Geolocation & GEOINT
package geoint

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/osint-dominion/ares/internal/collectors/types"
)

type Collector struct {
	HTTP *http.Client
}

func New() *Collector {
	return &Collector{HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Collector) Name() string { return "geoint" }

func (c *Collector) Run(ctx context.Context, target string) (*types.Result, error) {
	entities := []map[string]any{{
		"type": "geoint_query", "target": target,
		"sources": []string{"exif", "wigle", "adsb", "marinetraffic"},
	}}

	// Wigle net search if credentials configured
	user := os.Getenv("WIGLE_API_NAME")
	pass := os.Getenv("WIGLE_API_TOKEN")
	if user != "" && pass != "" {
		if data, err := c.wigleSearch(ctx, target, user, pass); err == nil {
			entities = append(entities, data)
		}
	}

	return &types.Result{Collector: c.Name(), Target: target, Entities: entities}, nil
}

func (c *Collector) wigleSearch(ctx context.Context, ssid, user, token string) (map[string]any, error) {
	url := fmt.Sprintf("https://api.wigle.net/api/v2/network/search?ssid=%s", ssid)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.SetBasicAuth(user, token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var data map[string]any
	json.NewDecoder(resp.Body).Decode(&data)
	return map[string]any{"type": "wigle", "data": data}, nil
}
