.PHONY: help run run-worker build build-worker test lint migrate migrate-down \
        docker-up docker-down docker-logs swag tidy clean

APP_NAME     := planta-track-backend
WEB_CMD      := ./cmd/web
WORKER_CMD   := ./cmd/worker
MIGRATION_DIR:= ./db/migrations
DB_URL       := postgres://postgres:postgres@localhost:5432/planta_track?sslmode=disable
GOFLAGS      := -ldflags="-s -w"

help:
	@echo ""
	@echo "  Planta Track — Available Commands"
	@echo "  ─────────────────────────────────────"
	@echo "  make run            Run HTTP server (hot-reload via air)"
	@echo "  make run-worker     Run background worker"
	@echo "  make build          Build HTTP server binary"
	@echo "  make build-worker   Build worker binary"
	@echo "  make test           Run all tests"
	@echo "  make lint           Run golangci-lint"
	@echo "  make migrate        Run all up migrations"
	@echo "  make migrate-down   Rollback last migration"
	@echo "  make migrate-reset  Drop all and re-migrate"
	@echo "  make docker-up      Start all services via docker-compose"
	@echo "  make docker-down    Stop all services"
	@echo "  make docker-logs    Tail all logs"
	@echo "  make swag           Generate Swagger docs"
	@echo "  make tidy           go mod tidy"
	@echo "  make clean          Remove build artifacts"
	@echo ""

run:
	@which air > /dev/null 2>&1 || go install github.com/air-verse/air@latest
	air -c .air.toml

run-worker:
	go run $(WORKER_CMD)/main.go

build:
	go build $(GOFLAGS) -o bin/$(APP_NAME) $(WEB_CMD)/main.go

build-worker:
	go build $(GOFLAGS) -o bin/$(APP_NAME)-worker $(WORKER_CMD)/main.go

build-all: build build-worker

test:
	go test -v -race -timeout 120s ./test/...

test-cover:
	go test -v -race -coverprofile=coverage.out ./test/...
	go tool cover -html=coverage.out -o coverage.html

lint:
	@which golangci-lint > /dev/null 2>&1 || \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.57.2
	golangci-lint run ./...

migrate:
	@which migrate > /dev/null 2>&1 || go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" up

migrate-down:
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" down 1

migrate-reset:
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" drop -f
	migrate -path $(MIGRATION_DIR) -database "$(DB_URL)" up

migrate-create:
	@read -p "Migration name: " name; \
	/c/Users/User/go/bin/migrate create -ext sql -dir $(MIGRATION_DIR) $$name

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-down-v:
	docker compose down -v

docker-logs:
	docker compose logs -f

docker-ps:
	docker compose ps

swag:
	@which swag > /dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/web/main.go -o docs --parseDependency --parseInternal

tidy:
	go mod tidy

vendor:
	go mod vendor

clean:
	rm -rf bin/ coverage.out coverage.html docs/