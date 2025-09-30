.PHONY: help start stop restart logs clean test deploy

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

start: ## Start all services
	docker-compose up -d
	@echo "✅ All services started"
	@echo "Backend API: http://localhost:8080"
	@echo "Frontend: http://localhost:3000"

stop: ## Stop all services
	docker-compose down
	@echo "✅ All services stopped"

restart: ## Restart all services
	docker-compose restart
	@echo "✅ All services restarted"

logs: ## View logs
	docker-compose logs -f

logs-backend: ## View backend logs
	docker-compose logs -f backend

logs-frontend: ## View frontend logs
	docker-compose logs -f frontend

clean: ## Clean up containers and volumes
	docker-compose down -v
	@echo "✅ Cleaned up all containers and volumes"

build: ## Build all Docker images
	docker-compose build

rebuild: ## Rebuild all Docker images from scratch
	docker-compose build --no-cache

test-backend: ## Run backend tests
	cd backend && go test ./...

test-contracts: ## Run smart contract tests
	cd contracts/evm && npm test

deploy-contracts: ## Deploy smart contracts to testnet
	cd contracts/evm && npm run deploy:testnet

setup-backend: ## Setup backend dependencies
	cd backend && go mod download

setup-frontend: ## Setup frontend dependencies
	cd frontend && npm install

setup-contracts: ## Setup contract dependencies
	cd contracts/evm && npm install

setup: setup-backend setup-frontend setup-contracts ## Setup all dependencies

dev-backend: ## Run backend in development mode
	cd backend && go run cmd/api-gateway/main.go

dev-frontend: ## Run frontend in development mode
	cd frontend && npm run dev

psql: ## Connect to PostgreSQL
	docker-compose exec postgres psql -U rwa_user -d rwa_system

mongo: ## Connect to MongoDB
	docker-compose exec mongodb mongosh

redis-cli: ## Connect to Redis
	docker-compose exec redis redis-cli
