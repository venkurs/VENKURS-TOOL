// Package postgres — PostgreSQL metadata store
// Spec: §2 PostgreSQL + PostGIS + TimescaleDB
package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store handles investigation metadata.
type Store struct {
	pool *pgxpool.Pool
}

// New connects to PostgreSQL.
func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool}, nil
}

// Ping checks DB connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// Migrate creates core tables.
func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS investigations (
			id UUID PRIMARY KEY,
			title TEXT NOT NULL,
			target TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'created',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS audit_log (
			id BIGSERIAL PRIMARY KEY,
			investigation_id UUID,
			action TEXT NOT NULL,
			actor TEXT,
			payload JSONB,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS entities (
			id TEXT PRIMARY KEY,
			entity_type TEXT NOT NULL,
			properties JSONB,
			risk_score FLOAT DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

// Investigation record.
type Investigation struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Target    string    `json:"target"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateInvestigation inserts a new investigation.
func (s *Store) CreateInvestigation(ctx context.Context, title, target string) (*Investigation, error) {
	id := uuid.New().String()
	_, err := s.pool.Exec(ctx,
		`INSERT INTO investigations (id, title, target, status) VALUES ($1, $2, $3, 'created')`,
		id, title, target)
	if err != nil {
		return nil, err
	}
	return &Investigation{ID: id, Title: title, Target: target, Status: "created", CreatedAt: time.Now()}, nil
}

// GetInvestigation fetches by ID.
func (s *Store) GetInvestigation(ctx context.Context, id string) (*Investigation, error) {
	var inv Investigation
	err := s.pool.QueryRow(ctx,
		`SELECT id, title, target, status, created_at FROM investigations WHERE id = $1`, id).
		Scan(&inv.ID, &inv.Title, &inv.Target, &inv.Status, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// UpdateStatus updates investigation status.
func (s *Store) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE investigations SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	return err
}
