# Load variables from .env if it exists (the leading "-" means "don't fail if missing").
-include .env
export

.PHONY: help tools db-up db-down db-logs migrate-up migrate-down migrate-create sqlc seed run tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

tools: ## Install sqlc + golang-migrate CLIs
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

db-up: ## Start the Postgres container
	docker compose up -d

db-down: ## Stop the Postgres container
	docker compose down

db-logs: ## Tail Postgres logs
	docker compose logs -f db

migrate-up: ## Apply all up migrations
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" up

migrate-down: ## Roll back the last migration
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" down 1

migrate-create: ## Create a new migration: make migrate-create name=add_x
	migrate create -ext sql -dir internal/db/migrations -seq $(name)

sqlc: ## Regenerate type-safe DB code from SQL
	sqlc generate

seed: ## Insert sample data (nodes, users, topics)
	go run ./cmd/seed

run: ## Run the API server
	go run ./cmd/api

tidy: ## Sync go.mod / go.sum
	go mod tidy
