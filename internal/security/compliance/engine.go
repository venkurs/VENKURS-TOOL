// Package compliance — lawful use and GDPR compliance engine
// Spec: §5 Legal/Ethics, GDPR compliance engine
package compliance

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// Engine validates operations against compliance policy.
type Engine struct {
	Mode              string
	DataRetentionDays int
	BlockedTargets    []string
}

// NewFromEnv creates compliance engine from environment.
func NewFromEnv() *Engine {
	days := 90
	if v := os.Getenv("GDPR_DATA_RETENTION_DAYS"); v != "" {
		fmt.Sscanf(v, "%d", &days)
	}
	return &Engine{
		Mode:              os.Getenv("COMPLIANCE_MODE"),
		DataRetentionDays: days,
		BlockedTargets:    []string{},
	}
}

// ValidateInvestigation checks if target is allowed.
func (e *Engine) ValidateInvestigation(ctx context.Context, target string) error {
	_ = ctx
	if e.Mode == "strict" {
		target = strings.ToLower(strings.TrimSpace(target))
		for _, blocked := range e.BlockedTargets {
			if strings.Contains(target, blocked) {
				return fmt.Errorf("target blocked by compliance policy")
			}
		}
		if target == "" {
			return fmt.Errorf("empty target not allowed")
		}
	}
	return nil
}

// AuditRequired returns whether audit logging is enabled.
func (e *Engine) AuditRequired() bool {
	return os.Getenv("AUDIT_LOG_ENABLED") == "true"
}
