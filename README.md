# OSINT Dominion (ARES)

[![CI](https://github.com/venkurs/osint-dominion/actions/workflows/ci.yml/badge.svg)](https://github.com/venkurs/osint-dominion/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Open-source platform for structuring OSINT investigations: collectors, entity graph, agent-assisted analysis, and evidence export.

Built for analysts, journalists, and security teams who need a self-hosted stack instead of a patchwork of scripts.

> **Legal notice:** Use only on targets you are authorized to investigate. The built-in compliance layer blocks empty targets in strict mode and logs actions for audit. You are responsible for local law (GDPR, etc.).

## What it does

- Runs modular **collectors** (username, email, domain, crypto, GEOINT, and others) through a single API
- Stores relationships in **Neo4j** and optional vector search in **Qdrant**
- Orchestrates long jobs with **Temporal** and streams events over Kafka/NATS
- Exposes a **Next.js** dashboard with graph view and chat-style co-pilot
- Optional **LangGraph** agents for multi-step recon and report drafts

## Stack

| Component | Technology |
|-----------|------------|
| API | Go 1.23, Fiber |
| Workers | Go + Temporal |
| Hot paths | Rust (parser, proxy rotator, crypto tracer) |
| Agents | Python 3.12, LangGraph |
| UI | Next.js 15, Cytoscape |
| Data | PostgreSQL, Neo4j, Qdrant, ClickHouse, MinIO, OpenSearch, Redis |
| Messaging | Redpanda (Kafka), NATS |
| Deploy | Docker Compose, Helm, ArgoCD manifests |

## Quick start

**Requirements:** Docker Compose v2, Go 1.23+, 8–16 GB RAM for the full infra profile.

```bash
git clone https://github.com/venkurs/osint-dominion.git
cd osint-dominion
cp .env.example .env
# edit .env — at minimum DATABASE_URL and Neo4j passwords

make bootstrap    # starts infra + optional dependency install
make migrate      # postgres / clickhouse schema
make api          # http://localhost:8080
```

In separate terminals:

```bash
make agents       # LangGraph HTTP bridge :8090
make worker       # Temporal worker
cd frontend && npm install && npm run dev   # :3000
```

Health check: `curl http://localhost:8080/ready`

### Docker (app + infra)

```bash
docker compose up -d              # databases only
docker compose --profile app up -d --build   # api + agents + frontend
```

## API examples

```bash
# Create investigation
curl -X POST http://localhost:8080/api/v1/investigations \
  -H 'Content-Type: application/json' \
  -d '{"title":"Case 1","target":"example.com"}'

# Run a collector
curl -X POST http://localhost:8080/api/v1/collectors/passive_recon/run \
  -H 'Content-Type: application/json' \
  -d '{"target":"example.com"}'

# Auto-select collectors by target type
curl -X POST http://localhost:8080/api/v1/collectors/auto \
  -H 'Content-Type: application/json' \
  -d '{"target":"user@example.com"}'
```

CLI:

```bash
go run ./cmd/cli collectors
go run ./cmd/cli transform username-to-social johndoe
```

## Repository layout

```
cmd/           api, worker, cli, telegram bot
internal/      collectors, storage drivers, services, security
rust/          performance-sensitive crates
internal/agents/   LangGraph supervisor + specialists
frontend/      web dashboard
k8s/           helm chart, argocd, crossplane stubs
docker/        service images
docs/          architecture notes
scripts/       bootstrap, migrations
```

## Configuration

All variables are documented in [`.env.example`](.env.example). External APIs (Shodan, DeHashed, Wigle) are optional — collectors degrade gracefully when keys are missing.

## Development

```bash
make tidy         # go mod tidy + cargo check
make go-test
make rust-test
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [docs/architecture.md](docs/architecture.md).

## Deployment

Helm chart: `k8s/helm/osint-dominion/`. Production values: `k8s/helm/values-prod.yaml`.

## License

MIT — see [LICENSE](LICENSE). No warranty; lawful use only.

## Публикация на GitHub

Полная инструкция на русском: **[docs/GITHUB.ru.md](docs/GITHUB.ru.md)**  
Репозиторий: https://github.com/venkurs/osint-dominion

```bash
bash scripts/prepare-github.sh
git remote add origin git@github.com:venkurs/osint-dominion.git
git push -u origin main
```
# VENKURS-TOOL
