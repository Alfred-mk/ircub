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