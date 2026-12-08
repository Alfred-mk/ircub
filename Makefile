.DEFAULT_GOAL := help

.PHONY: help infra-up infra-down infra-logs infra-status \
        api test build fmt vet db-shell redis-shell

help:
	@echo "IRCUB development commands"
	@echo "make infra-up      Start infrastructure"
	@echo "make infra-down    Stop infrastructure"
	@echo "make infra-status  Show container status"
	@echo "make infra-logs    View container logs"
	@echo "make api           Start Go API"
	@echo "make test          Run backend tests"
	@echo "make build         Build backend"
	@echo "make fmt           Format Go code"
	@echo "make vet           Run static analysis"
	@echo "make db-shell      Open PostgreSQL shell"
	@echo "make redis-shell   Open Redis shell"

infra-up:
	docker compose up -d

infra-down:
	docker compose down

infra-status:
	docker compose ps

infra-logs:
	docker compose logs -f

api:
	cd backend && go run ./cmd/api

test:
	cd backend && go test -race ./...

build:
	cd backend && mkdir -p bin && go build -o bin/ircub-api ./cmd/api

fmt:
	cd backend && go fmt ./...

vet:
	cd backend && go vet ./...

db-shell:
	docker compose exec postgres psql -U ircub -d ircub

redis-shell:
	docker compose exec redis redis-cli

include .env

DATABASE_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

MIGRATIONS_PATH := backend/migrations

.PHONY: migrate-up migrate-down migrate-version migrate-create db-seed

migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" down 1

migrate-version:
	migrate -path $(MIGRATIONS_PATH) -database "$(DATABASE_URL)" version

migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)

db-seed:
	docker compose exec -T postgres psql \
		-U $(DB_USER) \
		-d $(DB_NAME) \
		-v ON_ERROR_STOP=1 \
		< backend/seeds/development.sql

.PHONY: test-reports

test-reports:
	./scripts/test-reports.sh

.PHONY: test-payments test-integration

test-payments:
	cd backend && go test -race -v ./internal/payments/...

test-integration:
	@test -n "$$TEST_DATABASE_URL" || \
		(echo "TEST_DATABASE_URL is required"; exit 1)
	cd backend && go test -race -v ./... \
		-run TestIntegration \
		-count=1 \
		-timeout=120s