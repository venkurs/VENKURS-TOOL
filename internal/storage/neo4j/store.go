// Package neo4j — Neo4j GraphStore implementation
// Spec: §2 GraphRAG, Neo4j Enterprise
package neo4jstore

import (
	"context"
	"fmt"

	neo4j "github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// Store implements graph persistence via Neo4j driver.
type Store struct {
	driver neo4j.DriverWithContext
}

// New connects to Neo4j.
func New(ctx context.Context, uri, user, password string) (*Store, error) {
	driver, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(user, password, ""))
	if err != nil {
		return nil, err
	}
	if err := driver.VerifyConnectivity(ctx); err != nil {
		driver.Close(ctx)
		return nil, err
	}
	return &Store{driver: driver}, nil
}

func (s *Store) Close(ctx context.Context) error {
	return s.driver.Close(ctx)
}

// Ping checks connectivity.
func (s *Store) Ping(ctx context.Context) error {
	return s.driver.VerifyConnectivity(ctx)
}

// UpsertEntity creates or updates an entity node.
func (s *Store) UpsertEntity(ctx context.Context, id, entityType string, props map[string]any) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `
			MERGE (e:Entity {id: $id})
			SET e.type = $type, e += $props, e.updated_at = datetime()
			RETURN e`
		_, err := tx.Run(ctx, query, map[string]any{
			"id": id, "type": entityType, "props": props,
		})
		return nil, err
	})
	return err
}

// LinkEntities creates a relationship between entities.
func (s *Store) LinkEntities(ctx context.Context, fromID, toID, relType string, props map[string]any) error {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := fmt.Sprintf(`
			MATCH (a:Entity {id: $from}), (b:Entity {id: $to})
			MERGE (a)-[r:%s]->(b)
			SET r += $props
			RETURN r`, relType)
		_, err := tx.Run(ctx, query, map[string]any{
			"from": fromID, "to": toID, "props": props,
		})
		return nil, err
	})
	return err
}

// Neighbors returns nodes within hop depth.
func (s *Store) Neighbors(ctx context.Context, id string, depth int) ([]map[string]any, error) {
	session := s.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := fmt.Sprintf(`
			MATCH (e:Entity {id: $id})-[*1..%d]-(n)
			RETURN DISTINCT n`, depth)
		res, err := tx.Run(ctx, query, map[string]any{"id": id})
		if err != nil {
			return nil, err
		}
		var nodes []map[string]any
		for res.Next(ctx) {
			rec := res.Record()
			if node, ok := rec.Get("n"); ok {
				if n, ok := node.(neo4j.Node); ok {
					nodes = append(nodes, n.GetProperties())
				}
			}
		}
		return nodes, res.Err()
	})
	if err != nil {
		return nil, err
	}
	return result.([]map[string]any), nil
}

// GraphForAPI returns cytoscape-compatible nodes/edges.
func (s *Store) GraphForAPI(ctx context.Context, id string) (nodes, edges []map[string]any, err error) {
	nbs, err := s.Neighbors(ctx, id, 2)
	if err != nil {
		return nil, nil, err
	}
	nodes = append(nodes, map[string]any{"id": id, "label": id})
	for _, n := range nbs {
		nid, _ := n["id"].(string)
		nodes = append(nodes, map[string]any{"id": nid, "label": nid, "data": n})
		edges = append(edges, map[string]any{"id": id + "-" + nid, "source": id, "target": nid})
	}
	return nodes, edges, nil
}
