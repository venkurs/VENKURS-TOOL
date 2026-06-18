// Package types — shared collector types (avoids import cycles)
package types

import "context"

// Result is normalized collector output.
type Result struct {
	Collector string           `json:"collector"`
	Target    string           `json:"target"`
	Entities  []map[string]any `json:"entities"`
	Raw       map[string]any   `json:"raw,omitempty"`
}

// Collector interface for OSINT modules.
type Collector interface {
	Name() string
	Run(ctx context.Context, target string) (*Result, error)
}
