.PHONY: dev infra api worker cli frontend agents tidy rust-test go-test bootstrap app

dev: infra api

bootstrap:
	bash scripts/bootstrap.sh

infra:
	docker compose up -d

app:
	docker compose --profile app up -d --build

api:
	go run ./cmd/api

worker:
	go run ./cmd/worker

cli:
	go run ./cmd/cli --help

frontend:
	cd frontend && npm run dev

agents:
	PYTHONPATH=internal/agents python -m agents.http_server

migrate:
	go run ./scripts/migrate/

bot:
	python cmd/bot/main.py

go-test:
	go test ./...

rust-test:
	cargo test --workspace

tidy:
	go mod tidy
	cargo check --workspace
