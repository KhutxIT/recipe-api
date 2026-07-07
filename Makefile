GO      ?= go
COMPOSE  = docker compose -f deployments/docker-compose.yml

.PHONY: up down run build test tidy seed logs

up: ## Start MySQL and wait until healthy
	$(COMPOSE) up -d --wait

down: ## Stop MySQL (keep data volume)
	$(COMPOSE) down

run: ## Run the API server (auto-migrates on start)
	$(GO) run ./cmd/api

build: ## Build the API binary
	$(GO) build -o bin/api ./cmd/api

test: ## Run all tests
	$(GO) test ./...

tidy: ## Tidy go modules
	$(GO) mod tidy

seed: ## Load sample data into MySQL
	docker exec -i recipe-mysql mysql -urecipe -precipe_secret recipe_db < scripts/seed.sql

logs: ## Tail MySQL logs
	$(COMPOSE) logs -f
