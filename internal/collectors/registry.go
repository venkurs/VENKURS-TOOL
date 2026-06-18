// Package collectors — OSINT data collector registry
// Spec: §3 Full God Mode collector modules
package collectors

import (
	"context"

	"github.com/osint-dominion/ares/internal/collectors/canary"
	"github.com/osint-dominion/ares/internal/collectors/crypto"
	"github.com/osint-dominion/ares/internal/collectors/darkweb"
	"github.com/osint-dominion/ares/internal/collectors/disinfo"
	"github.com/osint-dominion/ares/internal/collectors/email"
	"github.com/osint-dominion/ares/internal/collectors/geoint"
	"github.com/osint-dominion/ares/internal/collectors/image"
	"github.com/osint-dominion/ares/internal/collectors/messenger"
	"github.com/osint-dominion/ares/internal/collectors/passive"
	"github.com/osint-dominion/ares/internal/collectors/phone"
	"github.com/osint-dominion/ares/internal/collectors/types"
	"github.com/osint-dominion/ares/internal/collectors/username"
)

// Re-export types for convenience.
type Result = types.Result
type Collector = types.Collector

// Registry holds registered collectors.
type Registry struct {
	byName map[string]Collector
}

// NewRegistry creates an empty collector registry.
func NewRegistry() *Registry {
	return &Registry{byName: make(map[string]Collector)}
}

// Register adds a collector.
func (r *Registry) Register(c Collector) {
	r.byName[c.Name()] = c
}

// List returns all registered collector names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.byName))
	for n := range r.byName {
		names = append(names, n)
	}
	return names
}

// Run executes a collector by name.
func (r *Registry) Run(ctx context.Context, name, target string) (*Result, error) {
	c, ok := r.byName[name]
	if !ok {
		return nil, ErrNotFound{Name: name}
	}
	return c.Run(ctx, target)
}

// ErrNotFound when collector name is unknown.
type ErrNotFound struct{ Name string }

func (e ErrNotFound) Error() string { return "collector not found: " + e.Name }

// DefaultRegistry returns all God Mode collectors.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(username.Collector{})
	r.Register(email.Collector{})
	r.Register(phone.Collector{})
	r.Register(passive.New())
	r.Register(darkweb.Collector{})
	r.Register(geoint.New())
	r.Register(crypto.New())
	r.Register(messenger.Collector{})
	r.Register(image.Collector{})
	r.Register(disinfo.Collector{})
	r.Register(canary.Collector{})
	return r
}
