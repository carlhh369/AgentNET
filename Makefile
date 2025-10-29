.PHONY: build run test clean deps

# Build the application
build:
	go build -o bin/orchestrator cmd/orchestrator/main.go

# Run the application
run:
	go run cmd/orchestrator/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run with hot reload (requires air)
dev:
	air

# Start infrastructure services
infra-up:
	docker-compose up -d

# Stop infrastructure services
infra-down:
	docker-compose down

# View infrastructure logs
infra-logs:
	docker-compose logs -f
