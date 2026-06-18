// Package plugins — Maltego-like CLI transform plugins
// Spec: §4 CLI plugin system
package plugins

import "context"

// Transform is a CLI plugin transform.
type Transform interface {
	Name() string
	Description() string
	Run(ctx context.Context, input string) (map[string]any, error)
}

// Registry of CLI transforms.
type Registry struct {
	transforms map[string]Transform
}

func NewRegistry() *Registry {
	r := &Registry{transforms: make(map[string]Transform)}
	r.Register(DomainToIPs{})
	r.Register(EmailToBreaches{})
	r.Register(UsernameToSocial{})
	return r
}

func (r *Registry) Register(t Transform) { r.transforms[t.Name()] = t }

func (r *Registry) Run(ctx context.Context, name, input string) (map[string]any, error) {
	t, ok := r.transforms[name]
	if !ok {
		return nil, ErrNotFound{name}
	}
	return t.Run(ctx, input)
}

type ErrNotFound struct{ Name string }

func (e ErrNotFound) Error() string { return "transform not found: " + e.Name }

type DomainToIPs struct{}

func (DomainToIPs) Name() string        { return "domain-to-ips" }
func (DomainToIPs) Description() string { return "Resolve domain to IP addresses" }
func (DomainToIPs) Run(ctx context.Context, input string) (map[string]any, error) {
	return map[string]any{"domain": input, "ips": []string{}, "transform": "domain-to-ips"}, nil
}

type EmailToBreaches struct{}

func (EmailToBreaches) Name() string        { return "email-to-breaches" }
func (EmailToBreaches) Description() string { return "Search breach databases for email" }
func (EmailToBreaches) Run(ctx context.Context, input string) (map[string]any, error) {
	return map[string]any{"email": input, "breaches": []string{}, "transform": "email-to-breaches"}, nil
}

type UsernameToSocial struct{}

func (UsernameToSocial) Name() string        { return "username-to-social" }
func (UsernameToSocial) Description() string { return "Enumerate social profiles by username" }
func (UsernameToSocial) Run(ctx context.Context, input string) (map[string]any, error) {
	return map[string]any{"username": input, "profiles": []string{}, "transform": "username-to-social"}, nil
}
