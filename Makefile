.PHONY: up down build test seed lint swagger run

# Start all services
up:
	docker-compose up --build -d

# Stop all services
down:
	docker-compose down -v

# Build the service
build:
	docker-compose build

# Run tests with coverage
test:
	go test ./... -v -coverprofile=coverage.out -count=1
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Seed database with test data
seed:
	@echo "Seeding database..."
	@curl -s -X POST http://localhost:8080/dummyLogin -H "Content-Type: application/json" -d '{"role":"admin"}' > /tmp/admin_token.json 2>/dev/null || echo "Service not running"
	@if [ -f /tmp/admin_token.json ]; then \
		TOKEN=$$(cat /tmp/admin_token.json | grep -o '"token":"[^"]*"' | cut -d'"' -f4); \
		if [ -n "$$TOKEN" ]; then \
			echo "Creating rooms..."; \
			curl -s -X POST http://localhost:8080/rooms/create -H "Authorization: Bearer $$TOKEN" -H "Content-Type: application/json" -d '{"name":"Переговорка A","capacity":6}' | grep -q "id" && echo "Room A created" || true; \
			curl -s -X POST http://localhost:8080/rooms/create -H "Authorization: Bearer $$TOKEN" -H "Content-Type: application/json" -d '{"name":"Переговорка B","capacity":10}' | grep -q "id" && echo "Room B created" || true; \
			echo "Done seeding!"; \
		else \
			echo "Could not extract token"; \
		fi; \
	fi

# Generate swagger documentation
swagger:
	swag init -g cmd/server/main.go --parseDependency --parseInternal

# Run linter
lint:
	golangci-lint run ./...

# Run the service locally (requires PostgreSQL running)
run:
	go run ./cmd/server/main.go
