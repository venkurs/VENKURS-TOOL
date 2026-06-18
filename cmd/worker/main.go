// Package main — Temporal worker for OSINT Dominion ARES
// Spec: §1 Temporal.io orchestration (workflows, sagas, human-in-the-loop)
package main

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/osint-dominion/ares/internal/core/config"
	"github.com/osint-dominion/ares/internal/core/temporal"
)

func main() {
	_ = godotenv.Load()
	cfg := config.LoadWorker()
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().
		Str("temporal_host", cfg.TemporalHost).
		Str("task_queue", cfg.TemporalTaskQueue).
		Msg("starting ARES Temporal worker")

	if err := temporal.RunWorker(cfg); err != nil {
		log.Fatal().Err(err).Msg("worker exited with error")
	}
}
