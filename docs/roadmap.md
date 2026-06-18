# Roadmap

Rough priority order. Dates are estimates, not commitments.

## Done (0.2 alpha)

- [x] Collector registry with 11 modules
- [x] Storage drivers (Neo4j, Qdrant, Postgres, MinIO, ClickHouse, Redis, OpenSearch)
- [x] REST API with investigations, collectors, graph, export
- [x] LangGraph agents + HTTP bridge
- [x] Next.js dashboard (graph, timeline, evidence pages)
- [x] Docker Compose stack, Helm skeleton, CI workflow

## Next

### Data and reliability
- [ ] API authentication (API keys or OIDC)
- [ ] Wire Temporal activities to collector registry (replace goroutine shortcut)
- [ ] Readiness probes that fail when configured stores are down
- [ ] Idempotent evidence uploads to MinIO with content hashes

### Collectors
- [ ] Maigret / Holehe as optional subprocess with parsed JSON output
- [ ] Telethon session pool for messenger collector
- [ ] Rate limiting and per-collector timeouts

### UI
- [ ] Live investigation list from Postgres
- [ ] Kepler.gl for GEOINT layer
- [ ] Export button (HTML/PDF via agents export module)

### Ops
- [ ] Complete Helm templates for worker, agents, frontend
- [ ] External Secrets Operator example manifests
- [ ] Prometheus metrics beyond `ares_up` stub

### Security
- [ ] mTLS between internal services
- [ ] Real PQC signing for evidence packages

## Later

- gRPC server generated from `api/proto`
- Tauri mobile with offline DuckDB cache
- Plugin marketplace for CLI transforms
