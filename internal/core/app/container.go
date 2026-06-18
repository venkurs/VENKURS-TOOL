// Package app — application bootstrap and dependency wiring
// Spec: §1 Core Infrastructure
package app

import (
	"context"
	"os"

	"github.com/osint-dominion/ares/internal/collectors"
	"github.com/osint-dominion/ares/internal/core/config"
	"github.com/osint-dominion/ares/internal/core/events"
	"github.com/osint-dominion/ares/internal/core/services"
	"github.com/osint-dominion/ares/internal/security/audit"
	"github.com/osint-dominion/ares/internal/security/compliance"
	clickstore "github.com/osint-dominion/ares/internal/storage/clickhouse"
	neo4jstore "github.com/osint-dominion/ares/internal/storage/neo4j"
	"github.com/osint-dominion/ares/internal/storage/opensearch"
	"github.com/osint-dominion/ares/internal/storage/postgres"
	"github.com/osint-dominion/ares/internal/storage/qdrant"
	redisstore "github.com/osint-dominion/ares/internal/storage/redis"
)

// Container holds wired application dependencies.
type Container struct {
	Config      config.APIConfig
	Collectors  *collectors.Registry
	Investigate *services.InvestigationService
	Compliance  *compliance.Engine
	Audit       audit.Logger
	Events      *events.Publisher
	Health      *HealthChecker
}

// NewContainer wires all dependencies (graceful degradation if services offline).
func NewContainer(cfg config.APIConfig) *Container {
	c := &Container{
		Config:     cfg,
		Collectors: collectors.DefaultRegistry(),
		Compliance: compliance.NewFromEnv(),
		Audit:      &audit.MemoryLogger{},
	}

	var pg *postgres.Store
	if cfg.DatabaseURL != "" {
		if store, err := postgres.New(context.Background(), cfg.DatabaseURL); err == nil {
			_ = store.Migrate(context.Background())
			pg = store
		}
	}

	var neo *neo4jstore.Store
	if cfg.Neo4jURI != "" {
		user := os.Getenv("NEO4J_USER")
		pass := os.Getenv("NEO4J_PASSWORD")
		if store, err := neo4jstore.New(context.Background(), cfg.Neo4jURI, user, pass); err == nil {
			neo = store
		}
	}

	c.Investigate = services.NewInvestigationService(c.Collectors, pg, neo)
	if pub, err := events.NewFromEnv(); err == nil {
		c.Events = pub
	} else {
		c.Events = &events.Publisher{}
	}
	c.Health = NewHealthChecker(cfg, pg, neo, qdrant.New(cfg.QdrantURL, os.Getenv("QDRANT_API_KEY"), os.Getenv("QDRANT_COLLECTION")),
		redisstoreFromEnv(), clickhouseFromEnv(), opensearch.NewFromEnv())

	return c
}

func redisstoreFromEnv() *redisstore.Store {
	s, _ := redisstore.New(os.Getenv("REDIS_URL"))
	return s
}

func clickhouseFromEnv() *clickstore.Store {
	host := os.Getenv("CLICKHOUSE_HOST")
	if host == "" {
		return nil
	}
	s, _ := clickstore.New(context.Background(), host+":9000",
		os.Getenv("CLICKHOUSE_USER"), os.Getenv("CLICKHOUSE_PASSWORD"), os.Getenv("CLICKHOUSE_DB"))
	return s
}
