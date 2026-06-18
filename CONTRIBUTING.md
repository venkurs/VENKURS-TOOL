# Contributing

Thanks for considering a contribution. This project is early-stage; small, focused PRs are easier to review than large rewrites.

## Getting started

1. Fork and clone the repo
2. `cp .env.example .env` and run `make bootstrap`
3. `make migrate && make api`
4. Create a branch from `main`

## Code guidelines

- **Go:** match existing package layout under `internal/`. New collectors go in `internal/collectors/<name>/` and register in `registry.go`.
- **Rust:** workspace crates live under `rust/`. Keep binaries thin; logic in `lib.rs`.
- **Python agents:** `internal/agents/agents/`. Run `ruff check` before pushing.
- **Frontend:** `frontend/src/`. Prefer existing Tailwind patterns over new CSS.

Keep changes scoped. If you fix a collector, don't refactor unrelated handlers in the same PR.

## Commits

Use clear subjects:

```
collectors: add crt.sh timeout handling
frontend: wire graph to live API
docs: fix helm install path
```

## Tests

```bash
make go-test
make rust-test
```

Add tests for non-trivial logic (parsers, target detection, stylometry). Integration tests that need Docker are optional but welcome in `scripts/` or `_test` files behind build tags.

## Security issues

Do not open public issues for vulnerabilities. See [SECURITY.md](SECURITY.md).

## Ethics

Contributions that facilitate unauthorized surveillance, harassment, or illegal access will not be merged.
