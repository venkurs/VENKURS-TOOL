// Package handlers — HTTP route handlers for ARES API
// Spec: §4 REST API, GraphQL/gRPC companion routes
package handlers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/osint-dominion/ares/internal/core/app"
	"github.com/osint-dominion/ares/internal/core/config"
	"github.com/osint-dominion/ares/internal/core/events"
	"github.com/osint-dominion/ares/internal/core/graphql"
	"github.com/osint-dominion/ares/internal/security/audit"
	"github.com/osint-dominion/ares/internal/ai/stylometry"
	"github.com/osint-dominion/ares/internal/utils"
)

// Handler groups API dependencies.
type Handler struct {
	cfg config.APIConfig
	app *app.Container
}

// New creates a Handler instance.
func New(cfg config.APIConfig) *Handler {
	return &Handler{cfg: cfg, app: app.NewContainer(cfg)}
}

// RegisterRoutes mounts all API routes.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	app.Get("/health", h.Health)
	app.Get("/ready", h.Ready)
	app.Get("/metrics", h.Metrics)

	v1 := app.Group("/api/v1")
	v1.Get("/status", h.Status)

	investigations := v1.Group("/investigations")
	investigations.Post("/", h.CreateInvestigation)
	investigations.Get("/:id", h.GetInvestigation)
	investigations.Post("/:id/run", h.RunInvestigation)
	investigations.Get("/:id/export", h.ExportInvestigation)

	entities := v1.Group("/entities")
	entities.Get("/:id", h.GetEntity)
	entities.Get("/:id/graph", h.GetEntityGraph)
	entities.Post("/search", h.SearchEntities)

	collectors := v1.Group("/collectors")
	collectors.Get("/", h.ListCollectors)
	collectors.Post("/:name/run", h.RunCollector)
	collectors.Post("/auto", h.RunAutoCollectors)

	agents := v1.Group("/agents")
	agents.Post("/query", h.AgentQuery)

	v1.Post("/analyze/stylometry", h.Stylometry)
	v1.Post("/compliance/validate", h.ValidateCompliance)
	v1.Post("/graphql", graphql.Handler)

	// SSE real-time stream §4
	v1.Get("/stream/:investigation_id", h.SSEStream)
}

func (h *Handler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok", "service": "osint-dominion-ares"})
}

func (h *Handler) Ready(c *fiber.Ctx) error {
	ready := h.app.Health.Ready(c.Context())
	return c.JSON(fiber.Map{"ready": ready, "components": h.app.Health.Status(c.Context())})
}

func (h *Handler) Metrics(c *fiber.Ctx) error {
	// Prometheus-compatible stub §1
	return c.Type("text/plain").SendString("# HELP ares_up ARES API is running\nares_up 1\n")
}

func (h *Handler) Status(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"version":    "0.2.0",
		"collectors": h.app.Collectors.List(),
		"health":     h.app.Health.Status(c.Context()),
	})
}

func (h *Handler) CreateInvestigation(c *fiber.Ctx) error {
	type req struct {
		Title  string `json:"title"`
		Target string `json:"target"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if err := h.app.Compliance.ValidateInvestigation(c.Context(), body.Target); err != nil {
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	}
	inv, err := h.app.Investigate.Create(c.Context(), body.Title, body.Target)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	_ = h.app.Audit.Log(c.Context(), audit.Entry{
		InvestigationID: inv.ID, Action: "investigation.created",
		Actor: c.Get("X-Actor", "api"), Payload: audit.MarshalPayload(body),
	})
	return c.Status(fiber.StatusCreated).JSON(inv)
}

func (h *Handler) GetInvestigation(c *fiber.Ctx) error {
	inv, err := h.app.Investigate.Get(c.Context(), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(inv)
}

func (h *Handler) RunInvestigation(c *fiber.Ctx) error {
	id := c.Params("id")
	inv, err := h.app.Investigate.Get(c.Context(), id)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	targetType := utils.DetectTargetType(inv.Target)
	suggested := utils.CollectorsForTarget(targetType)
	go func() {
		ctx := context.Background()
		for _, col := range suggested {
			r, _ := h.app.Investigate.RunCollector(ctx, id, col, inv.Target)
			_ = h.app.Events.Publish(ctx, events.Event{
				Type: "collector.completed", InvestigationID: id,
				Collector: col, Target: inv.Target,
				Payload: map[string]any{"result": r},
			})
		}
	}()
	return c.JSON(fiber.Map{
		"id": id, "status": "running", "collectors": suggested,
		"workflow": "InvestigationWorkflow", "temporal_host": h.cfg.TemporalHost,
	})
}


func (h *Handler) ExportInvestigation(c *fiber.Ctx) error {
	inv, err := h.app.Investigate.Get(c.Context(), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	data, err := h.app.Investigate.ExportJSON(c.Context(), inv.ID, inv.Target)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	c.Set("Content-Disposition", "attachment; filename=investigation-"+inv.ID+".json")
	return c.Type("application/json").Send(data)
}

func (h *Handler) GetEntity(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"id": c.Params("id"), "type": "entity"})
}

func (h *Handler) GetEntityGraph(c *fiber.Ctx) error {
	g, err := h.app.Investigate.Graph(c.Context(), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(g)
}

func (h *Handler) SearchEntities(c *fiber.Ctx) error {
	type req struct {
		Query string `json:"query"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	return c.JSON(fiber.Map{"query": body.Query, "results": []any{}})
}

func (h *Handler) ListCollectors(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"collectors": h.app.Collectors.List()})
}

func (h *Handler) RunCollector(c *fiber.Ctx) error {
	type req struct {
		Target string `json:"target"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if body.Target == "" {
		return fiber.NewError(fiber.StatusBadRequest, "target required")
	}
	if err := h.app.Compliance.ValidateInvestigation(c.Context(), body.Target); err != nil {
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	}
	result, err := h.app.Investigate.RunCollector(c.Context(), "", c.Params("name"), body.Target)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(result)
}

func (h *Handler) RunAutoCollectors(c *fiber.Ctx) error {
	type req struct {
		Target          string `json:"target"`
		InvestigationID string `json:"investigation_id"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	targetType := utils.DetectTargetType(body.Target)
	var results []*collectorsResult
	for _, name := range utils.CollectorsForTarget(targetType) {
		r, err := h.app.Investigate.RunCollector(c.Context(), body.InvestigationID, name, body.Target)
		if err != nil {
			continue
		}
		results = append(results, &collectorsResult{Collector: r.Collector, Entities: r.Entities})
	}
	return c.JSON(fiber.Map{"target": body.Target, "target_type": targetType, "results": results})
}

type collectorsResult struct {
	Collector string           `json:"collector"`
	Entities  []map[string]any `json:"entities"`
}

func (h *Handler) AgentQuery(c *fiber.Ctx) error {
	type req struct {
		Query string `json:"query"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	agentURL := os.Getenv("AGENTS_HTTP_URL")
	if agentURL == "" {
		agentURL = "http://localhost:8090"
	}
	payload, _ := json.Marshal(map[string]string{"target": body.Query})
	resp, err := http.Post(agentURL+"/investigate", "application/json", bytes.NewReader(payload))
	if err != nil {
		return c.JSON(fiber.Map{"query": body.Query, "status": "agent_offline", "error": err.Error()})
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return c.Type("application/json").Send(data)
}

func (h *Handler) Stylometry(c *fiber.Ctx) error {
	type req struct {
		TextA string `json:"text_a"`
		TextB string `json:"text_b"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	fa, fb := stylometry.Extract(body.TextA), stylometry.Extract(body.TextB)
	return c.JSON(fiber.Map{
		"features_a": fa, "features_b": fb,
		"similarity": stylometry.Similarity(fa, fb),
	})
}

func (h *Handler) ValidateCompliance(c *fiber.Ctx) error {
	type req struct {
		Target string `json:"target"`
	}
	var body req
	if err := c.BodyParser(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	err := h.app.Compliance.ValidateInvestigation(c.Context(), body.Target)
	if err != nil {
		return c.JSON(fiber.Map{"allowed": false, "reason": err.Error()})
	}
	return c.JSON(fiber.Map{"allowed": true})
}

func (h *Handler) SSEStream(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	invID := c.Params("investigation_id")
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		for i := 0; i < 3; i++ {
			msg, _ := json.Marshal(fiber.Map{"investigation_id": invID, "tick": i, "ts": time.Now()})
			w.WriteString("data: ")
			w.Write(msg)
			w.WriteString("\n\n")
			w.Flush()
			time.Sleep(time.Second)
		}
	})
	return nil
}
