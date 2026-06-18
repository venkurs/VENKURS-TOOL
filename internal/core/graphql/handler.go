// Package graphql — GraphQL API stub
// Spec: §4 API gRPC + REST + GraphQL
package graphql

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
)

// Handler serves a minimal GraphQL-over-HTTP endpoint.
func Handler(c *fiber.Ctx) error {
	type req struct {
		Query string `json:"query"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	// Stub — wire gqlgen in production
	resp := map[string]any{
		"data": map[string]any{
			"status":     "ok",
			"collectors": []string{"username", "email", "crypto"},
		},
	}
	return c.Type("application/json").Send(mustJSON(resp))
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
