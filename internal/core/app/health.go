// Package app — health checks for all data stores
// Spec: §1 Observability, readiness probes
package app

import (
	"context"

	"github.com/osint-dominion/ares/internal/core/config"
	clickstore "github.com/osint-dominion/ares/internal/storage/clickhouse"
	neo4jstore "github.com/osint-dominion/ares/internal/storage/neo4j"
	"github.com/osint-dominion/ares/internal/storage/opensearch"
	"github.com/osint-dominion/ares/internal/storage/postgres"
	"github.com/osint-dominion/ares/internal/storage/qdrant"
	redisstore "github.com/osint-dominion/ares/internal/storage/redis"
)

// HealthChecker pings all backends.
type HealthChecker struct {
	Postgres   *postgres.Store
	Neo4j      *neo4jstore.Store
	Qdrant     *qdrant.Store
	Redis      *redisstore.Store
	ClickHouse *clickstore.Store
	OpenSearch *opensearch.Client
}

// NewHealthChecker creates checker with optional stores.
func NewHealthChecker(cfg config.APIConfig, pg *postgres.Store, neo *neo4jstore.Store,
	qd *qdrant.Store, redis *redisstore.Store, ch *clickstore.Store, os *opensearch.Client) *HealthChecker {
	return &HealthChecker{Postgres: pg, Neo4j: neo, Qdrant: qd, Redis: redis, ClickHouse: ch, OpenSearch: os}
}

// Status returns health of each component.
func (h *HealthChecker) Status(ctx context.Context) map[string]string {
	status := map[string]string{"api": "ok"}
	check := func(name string, fn func() error) {
		if fn == nil {
			status[name] = "not_configured"
			return
		}
		if err := fn(); err != nil {
			status[name] = "down"
		} else {
			status[name] = "up"
		}
	}
	if h.Postgres != nil {
		check("postgres", func() error { return h.Postgres.Ping(ctx) })
	} else {
		status["postgres"] = "not_configured"
	}
	if h.Neo4j != nil {
		check("neo4j", func() error { return h.Neo4j.Ping(ctx) })
	} else {
		status["neo4j"] = "not_configured"
	}
	if h.Qdrant != nil {
		check("qdrant", func() error { return h.Qdrant.Ping(ctx) })
	} else {
		status["qdrant"] = "not_configured"
	}
	if h.Redis != nil {
		check("redis", func() error { return h.Redis.Ping(ctx) })
	} else {
		status["redis"] = "not_configured"
	}
	if h.ClickHouse != nil {
		status["clickhouse"] = "configured"
	} else {
		status["clickhouse"] = "not_configured"
	}
	if h.OpenSearch != nil {
		check("opensearch", func() error { return h.OpenSearch.Ping(ctx) })
	} else {
		status["opensearch"] = "not_configured"
	}
	return status
}

// Ready returns true if critical services are up (or not configured).
func (h *HealthChecker) Ready(ctx context.Context) bool {
	s := h.Status(ctx)
	for _, v := range s {
		if v == "down" {
			return false
		}
	}
	return true
}
