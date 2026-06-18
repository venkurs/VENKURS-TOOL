#!/usr/bin/env bash
# Run database migrations — Spec §2
set -euo pipefail
export $(grep -v '^#' .env | xargs -0 2>/dev/null || true)
go run ./scripts/migrate/main.go
