#!/usr/bin/env bash
# Bootstrap local dev environment — Spec §5 Deployment
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "==> Copying .env"
cp -n .env.example .env 2>/dev/null || true

echo "==> Starting infrastructure"
docker compose up -d

echo "==> Waiting for Postgres"
until docker compose exec -T postgres pg_isready -U ares >/dev/null 2>&1; do sleep 2; done

echo "==> Go mod tidy"
go mod tidy

echo "==> Rust check"
cargo check --workspace

echo "==> Python agents (optional)"
if command -v pip >/dev/null; then
  pip install -e . -q || true
fi

echo "==> Frontend deps (optional)"
if command -v npm >/dev/null; then
  (cd frontend && npm install) || true
fi

echo "✅ Bootstrap complete. Run: make api && make frontend"
