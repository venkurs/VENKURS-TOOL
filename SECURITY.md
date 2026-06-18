# Security policy

## Supported versions

| Version | Supported |
|---------|-----------|
| 0.2.x   | Yes       |
| < 0.2   | No        |

## Reporting a vulnerability

Email security reports to the maintainers via GitHub private vulnerability reporting (preferred) or open a **private** security advisory on the repository.

Please include:

- Description and impact
- Steps to reproduce
- Affected component (API, collector, agent, frontend)
- Suggested fix if you have one

We aim to acknowledge within 72 hours. Do not disclose publicly until a fix is released.

## Scope

In scope:

- Authentication/authorization bypass in the API
- Remote code execution in collectors or agents
- Secrets leaked in responses or logs
- Docker/K8s manifests with unsafe defaults that ship in this repo

Out of scope:

- Issues in third-party OSINT APIs (Shodan, etc.)
- Misuse of the tool against targets without authorization
- Denial of service against your own local Docker stack without a realistic production path

## Secure deployment notes

- Change all default passwords in `.env` before any network exposure
- Do not expose the API or Neo4j ports to the public internet without TLS and auth
- Keep API keys in environment variables or a secret manager, never in git
