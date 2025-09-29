.PHONY: deps proto lint test build up down migrate-up seed

GO ?= go

MODULES := ./services/auth/... ./services/user/... ./services/project/... ./services/nvflare-orchestrator/... ./services/chat/... ./services/ehr/... ./services/audit/... ./services/notifications/...

deps:
$(GO) mod tidy

proto:
buf generate proto

lint:
golangci-lint run ./...

test:
$(GO) test ./...

build:
$(GO) build ./...

up:
docker compose -f configs/dev/docker-compose.yaml up --build -d

down:
docker compose -f configs/dev/docker-compose.yaml down

migrate-up:
golang-migrate -path services/auth/migrations -database $$DATABASE_URL up

seed:
$(GO) run ./scripts/seed
