// Package clickhouse — ClickHouse analytics events
// Spec: §2 ClickHouse analytics, Kafka engine
package clickhouse

import (
	"context"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// Store writes OSINT events to ClickHouse.
type Store struct {
	conn clickhouse.Conn
}

// New connects to ClickHouse.
func New(ctx context.Context, addr, user, password, database string) (*Store, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{Database: database, Username: user, Password: password},
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, err
	}
	return &Store{conn: conn}, nil
}

// Migrate creates events table.
func (s *Store) Migrate(ctx context.Context) error {
	return s.conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS osint_events (
			event_id UUID,
			investigation_id String,
			collector String,
			target String,
			entity_type String,
			payload String,
			ts DateTime64(3) DEFAULT now64(3)
		) ENGINE = MergeTree()
		ORDER BY (investigation_id, ts)
	`)
}

// InsertEvent logs a collector event.
func (s *Store) InsertEvent(ctx context.Context, investigationID, collector, target, entityType, payload string) error {
	return s.conn.Exec(ctx,
		`INSERT INTO osint_events (event_id, investigation_id, collector, target, entity_type, payload, ts) VALUES (generateUUIDv4(), ?, ?, ?, ?, ?, ?)`,
		investigationID, collector, target, entityType, payload, time.Now(),
	)
}
