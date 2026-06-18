// Package temporal — Temporal workflows and worker bootstrap
// Spec: §1 Temporal.io (retries, sagas, compensation, human-in-the-loop)
package temporal

import (
	"context"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/osint-dominion/ares/internal/core/config"
)

// RunWorker starts the Temporal worker with registered workflows/activities.
func RunWorker(cfg config.WorkerConfig) error {
	c, err := client.Dial(client.Options{
		HostPort:  cfg.TemporalHost,
		Namespace: cfg.TemporalNamespace,
	})
	if err != nil {
		return err
	}
	defer c.Close()

	w := worker.New(c, cfg.TemporalTaskQueue, worker.Options{})

	w.RegisterWorkflow(InvestigationWorkflow)
	w.RegisterActivity(CollectActivity)
	w.RegisterActivity(EnrichActivity)
	w.RegisterActivity(VerifyActivity)

	return w.Run(worker.InterruptCh())
}

// InvestigationWorkflow orchestrates a full OSINT investigation.
// TODO(§3): Add parallel collector fan-out, verification loops, HITL signals.
func InvestigationWorkflow(ctx workflow.Context, target string) (string, error) {
	ao := workflow.ActivityOptions{StartToCloseTimeout: 10 * time.Minute}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var collected map[string]any
	_ = workflow.ExecuteActivity(ctx, CollectActivity, target, "username").Get(ctx, &collected)

	var enriched map[string]any
	_ = workflow.ExecuteActivity(ctx, EnrichActivity, collected).Get(ctx, &enriched)

	var verified map[string]any
	_ = workflow.ExecuteActivity(ctx, VerifyActivity, enriched).Get(ctx, &verified)

	return "investigation_complete:" + target, nil
}

// CollectActivity runs collector modules against a target.
func CollectActivity(ctx context.Context, target, collector string) (map[string]any, error) {
	return map[string]any{
		"target":    target,
		"collector": collector,
		"status":    "collected",
	}, nil
}

// EnrichActivity applies LLM/GraphRAG enrichment.
func EnrichActivity(ctx context.Context, data map[string]any) (map[string]any, error) {
	data["enriched"] = true
	return data, nil
}

// VerifyActivity runs verification agent checks.
func VerifyActivity(ctx context.Context, data map[string]any) (map[string]any, error) {
	data["verified"] = true
	return data, nil
}
