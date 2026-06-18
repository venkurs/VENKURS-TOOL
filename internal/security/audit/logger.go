// Package audit — immutable audit trail
// Spec: §4 RBAC + immutable audit, §5 audit trails
package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Entry represents an audit log record.
type Entry struct {
	ID              string         `json:"id"`
	InvestigationID string         `json:"investigation_id,omitempty"`
	Action          string         `json:"action"`
	Actor           string         `json:"actor"`
	Payload         map[string]any `json:"payload,omitempty"`
	Timestamp       time.Time      `json:"timestamp"`
}

// Logger writes audit entries.
type Logger interface {
	Log(ctx context.Context, entry Entry) error
}

// MemoryLogger is an in-memory audit logger for dev.
type MemoryLogger struct {
	Entries []Entry
}

// Log appends an audit entry.
func (m *MemoryLogger) Log(ctx context.Context, entry Entry) error {
	_ = ctx
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	m.Entries = append(m.Entries, entry)
	return nil
}

// PostgresLogger persists to PostgreSQL (interface stub).
type PostgresLogger struct {
	Exec func(ctx context.Context, invID, action, actor string, payload map[string]any) error
}

func (p *PostgresLogger) Log(ctx context.Context, entry Entry) error {
	if p.Exec == nil {
		return nil
	}
	return p.Exec(ctx, entry.InvestigationID, entry.Action, entry.Actor, entry.Payload)
}

// MarshalPayload helper.
func MarshalPayload(v any) map[string]any {
	b, _ := json.Marshal(v)
	var m map[string]any
	json.Unmarshal(b, &m)
	return m
}
