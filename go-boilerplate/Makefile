BINARY     = bin/api
CMD        = ./cmd/api
MIGRATIONS = migrations
DB_URL    ?= postgres://postgres:postgres@localhost:5432/app_db?sslmode=disable

.PHONY: all build run dev test lint fmt vet tidy \
        migrate-up migrate-down migrate-create \
        docker-up docker-down docker-logs \
        swag clean help

all: build

## ── Build ─────────────────────────────────────────────────────────────────────

build:                        ## Compile the binary
	@mkdir -p bin
	go build -ldflags="-w -s" -o $(BINARY) $(CMD)

run: build                    ## Build and run
	./$(BINARY)

dev:                          ## Run with live-reload (requires air)
	air

## ── Quality ───────────────────────────────────────────────────────────────────

test:                         ## Run all tests with race detector
	go test -race -cover ./...

test-v:                       ## Run tests (verbose)
	go test -race -v -cover ./...

lint:                         ## Run golangci-lint
	golangci-lint run ./...

fmt:                          ## Format code
	gofmt -w .
	goimports -w .

vet:                          ## Run go vet
	go vet ./...

tidy:                         ## Tidy and vendor dependencies
	go mod tidy

## ── Migrations ────────────────────────────────────────────────────────────────

migrate-up:                   ## Apply all pending migrations
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" up

migrate-down:                 ## Roll back the last migration
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" down 1

migrate-status:               ## Show migration status
	migrate -path $(MIGRATIONS) -database "$(DB_URL)" version

migrate-create:               ## Create a new migration (usage: make migrate-create NAME=add_posts)
	migrate create -ext sql -dir $(MIGRATIONS) -seq $(NAME)

## ── Docker ────────────────────────────────────────────────────────────────────

docker-up:                    ## Start all services
	docker compose up -d

docker-down:                  ## Stop all services
	docker compose down

docker-logs:                  ## Follow service logs
	docker compose logs -f

docker-build:                 ## Rebuild the API image
	docker compose build api

## ── Swagger ───────────────────────────────────────────────────────────────────

swag:                         ## Regenerate Swagger docs (requires swag CLI)
	swag init -g cmd/api/main.go -o docs

## ── Misc ──────────────────────────────────────────────────────────────────────

clean:                        ## Remove build artifacts
	rm -rf bin/ docs/

help:                         ## Display this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
