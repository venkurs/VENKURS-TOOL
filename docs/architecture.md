# Architecture

High-level design of OSINT Dominion (ARES). For setup instructions see the root [README](../README.md).

## Components

```mermaid
flowchart TB
    subgraph clients [Clients]
        WEB[Web UI]
        CLI[CLI]
        TG[Telegram bot]
    end

    subgraph api [API layer]
        REST[Go API - Fiber]
        AGENTS_HTTP[Python agents :8090]
    end

    subgraph workers [Workers]
        TEMPORAL[Temporal worker]
        COLLECTORS[Collector modules]
    end

    subgraph data [Data stores]
        PG[(PostgreSQL)]
        NEO[(Neo4j)]
        QD[(Qdrant)]
        S3[(MinIO)]
        CH[(ClickHouse)]
    end

    WEB --> REST
    CLI --> REST
    TG --> REST
    REST --> TEMPORAL
    REST --> AGENTS_HTTP
    TEMPORAL --> COLLECTORS
    COLLECTORS --> NEO
    COLLECTORS --> QD
    REST --> PG
    COLLECTORS --> CH
    REST --> S3
```

## Investigation flow

1. Client creates an investigation (`POST /api/v1/investigations`).
2. Compliance engine validates the target (strict mode).
3. Running an investigation selects collectors based on target type (email, domain, username, etc.).
4. Results are normalized to entities and written to Neo4j when available.
5. Events are published to Kafka/NATS for downstream indexing.
6. The UI loads the entity graph via `/api/v1/entities/:id/graph`.
7. Optional: LangGraph agents produce a narrative report via `/api/v1/agents/query`.

## Collector modules

| Name | Purpose |
|------|---------|
| `username` | Handle enumeration (Maigret if installed) |
| `email` | Email registration checks |
| `phone` | Number normalization and metadata |
| `passive_recon` | crt.sh, optional Shodan |
| `darkweb` | Breach search hooks |
| `geoint` | Wigle and GEOINT placeholders |
| `crypto` | BTC/ETH via Blockchair |
| `messenger` | Delegates to Telethon worker |
| `image` | Reverse image search hooks |
| `disinfo` | CRAAP-style content scoring |
| `canary` | Canary token generation |

Collectors are registered in `internal/collectors/registry.go`. Each implements `types.Collector`.

## Agent layer

Python package under `internal/agents/agents/`:

- **supervisor** — plans and routes between specialists
- **specialists** — recon, verification, deepfake, crypto, hypothesis
- **http_server** — HTTP API on port 8090 for the Go bridge

Configure `OLLAMA_BASE_URL` for local LLM inference.

## Security

- Request IDs on all API calls (`internal/security/middleware`)
- PQC scaffolding in `internal/security/pqc` (production: wire liboqs or HSM)
- Audit log interface in `internal/security/audit`
- Compliance engine in `internal/security/compliance`

## Deployment paths

| Environment | Tooling |
|-------------|---------|
| Local dev | `docker compose`, `make api` |
| Full stack in Docker | `docker compose --profile app up` |
| Kubernetes | Helm chart in `k8s/helm/osint-dominion/` |

## Known gaps

See [roadmap.md](roadmap.md). Main items: production auth on the API, real gRPC server from `api/proto`, Kepler.gl map layer, and hardened secret management.
