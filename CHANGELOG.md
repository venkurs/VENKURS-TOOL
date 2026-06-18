# Changelog

All notable changes are documented here. Format based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### Added
- Eleven OSINT collectors with registry and auto-target detection
- Storage drivers: Neo4j, Qdrant, MinIO, PostgreSQL, ClickHouse, Redis, OpenSearch
- Investigation service with graph export and JSON export
- LangGraph supervisor with five specialist agents and HTTP bridge
- Next.js dashboard with investigations, timeline, evidence, GEOINT pages
- Helm chart, Docker images, GitHub Actions CI
- Compliance validation and audit logging stubs
- CLI transform plugins (Maltego-style)

### Changed
- API handlers wired through dependency container with `/ready` health checks
- Documentation rewritten for public repository

## [0.2.0-alpha] - 2026-06-18

Initial public alpha scaffold.
