// Package main — OSINT Dominion ARES API Server
// Spec: §1 Core Infrastructure, §4 API (REST/gRPC), §5 Security
// Entry point for the primary HTTP API (Fiber).
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/osint-dominion/ares/internal/core/config"
	"github.com/osint-dominion/ares/internal/core/handlers"
	"github.com/osint-dominion/ares/internal/security/middleware"
)

func main() {
	_ = godotenv.Load()

	cfg := config.LoadAPI()
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if cfg.LogFormat == "console" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	app := fiber.New(fiber.Config{
		AppName:      "OSINT Dominion ARES API",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization, X-Request-ID",
	}))
	app.Use(middleware.RequestID())
	if cfg.MTLSEnabled {
		// TODO(§5): Wire SPIFFE/mTLS middleware when certs are provisioned
		log.Info().Msg("mTLS enabled — SPIFFE middleware pending cert bootstrap")
	}

	h := handlers.New(cfg)
	h.RegisterRoutes(app)

	go func() {
		addr := cfg.APIHost + ":" + cfg.APIPort
		log.Info().Str("addr", addr).Msg("starting ARES API server")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("API server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
