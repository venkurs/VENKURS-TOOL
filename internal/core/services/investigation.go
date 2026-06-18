// Package services — investigation orchestration service
// Spec: §3 Agentic OSINT Core, §4 Investigations API
package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/osint-dominion/ares/internal/collectors"
	"github.com/osint-dominion/ares/internal/storage/postgres"
	neo4jstore "github.com/osint-dominion/ares/internal/storage/neo4j"
)

// InvestigationService coordinates collectors + persistence.
type InvestigationService struct {
	Collectors *collectors.Registry
	Postgres   *postgres.Store
	Neo4j      *neo4jstore.Store
}

// NewInvestigationService creates the service.
func NewInvestigationService(c *collectors.Registry, pg *postgres.Store, neo *neo4jstore.Store) *InvestigationService {
	return &InvestigationService{Collectors: c, Postgres: pg, Neo4j: neo}
}

// Create creates an investigation record.
func (s *InvestigationService) Create(ctx context.Context, title, target string) (*postgres.Investigation, error) {
	if s.Postgres == nil {
		return &postgres.Investigation{
			ID: "local-" + target, Title: title, Target: target, Status: "created",
		}, nil
	}
	return s.Postgres.CreateInvestigation(ctx, title, target)
}

// Get returns investigation by ID.
func (s *InvestigationService) Get(ctx context.Context, id string) (*postgres.Investigation, error) {
	if s.Postgres == nil {
		return &postgres.Investigation{ID: id, Status: "pending"}, nil
	}
	return s.Postgres.GetInvestigation(ctx, id)
}

// RunCollector executes a collector and persists entities to graph.
func (s *InvestigationService) RunCollector(ctx context.Context, invID, name, target string) (*collectors.Result, error) {
	result, err := s.Collectors.Run(ctx, name, target)
	if err != nil {
		return nil, err
	}
	if s.Neo4j != nil {
		for i, ent := range result.Entities {
			eid := fmt.Sprintf("%s-%s-%d", invID, name, i)
			_ = s.Neo4j.UpsertEntity(ctx, eid, name, ent)
			if invID != "" {
				_ = s.Neo4j.LinkEntities(ctx, invID, eid, "DISCOVERED", map[string]any{"collector": name})
			}
		}
	}
	return result, nil
}

// RunAllCollectors runs all registered collectors for a target.
func (s *InvestigationService) RunAllCollectors(ctx context.Context, invID, target string) ([]*collectors.Result, error) {
	var results []*collectors.Result
	for _, name := range s.Collectors.List() {
		r, err := s.RunCollector(ctx, invID, name, target)
		if err != nil {
			continue
		}
		results = append(results, r)
	}
	return results, nil
}

// Graph returns entity graph for API.
func (s *InvestigationService) Graph(ctx context.Context, entityID string) (map[string]any, error) {
	if s.Neo4j == nil {
		return map[string]any{"id": entityID, "nodes": []any{}, "edges": []any{}}, nil
	}
	nodes, edges, err := s.Neo4j.GraphForAPI(ctx, entityID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": entityID, "nodes": nodes, "edges": edges, "engine": "neo4j"}, nil
}

// ExportJSON exports investigation results.
func (s *InvestigationService) ExportJSON(ctx context.Context, invID, target string) ([]byte, error) {
	results, _ := s.RunAllCollectors(ctx, invID, target)
	return json.MarshalIndent(map[string]any{
		"investigation_id": invID,
		"target":           target,
		"results":          results,
	}, "", "  ")
}
