.PHONY: help proto run-grpc run-api test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

proto: ## Generate Go code from protobuf files
	@echo "Generating protobuf code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/*.proto
	@echo "✅ Protobuf code generated"

run-grpc: ## Run gRPC server
	go run cmd/grpc-server/main.go

run-api: ## Run REST API gateway
	go run cmd/api-gateway/main.go

test: ## Run tests
	go test -v ./...

install-proto: ## Install protobuf compiler tools
	@echo "Installing protobuf compiler tools..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "✅ Protobuf tools installed"
	@echo "Note: You also need to install protoc compiler:"
	@echo "  - macOS: brew install protobuf"
	@echo "  - Linux: apt-get install protobuf-compiler"

deps: ## Download Go dependencies
	go mod download
	go mod tidy

clean: ## Clean generated files
	rm -rf proto/*.pb.go

build-grpc: ## Build gRPC server binary
	go build -o bin/grpc-server cmd/grpc-server/main.go

build-api: ## Build API gateway binary
	go build -o bin/api-gateway cmd/api-gateway/main.go

build-all: build-grpc build-api ## Build all binaries
