.PHONY: help build run test clean docker-up docker-down migrate

help:
	@echo "Available commands:"
	@echo "  make build       - Build the Go application"
	@echo "  make run         - Run the application locally"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make docker-up   - Start Docker services"
	@echo "  make docker-down - Stop Docker services"
	@echo "  make migrate     - Run database migrations"

build:
	go build -o bin/gomailbox cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate:
	@echo "Migrations are applied automatically by PostgreSQL container on startup"

dev: docker-up
	@./scripts/run-dev.sh

dev-clean:
	@echo "Starting fresh development environment..."
	docker-compose down -v
	docker-compose up -d
	@./scripts/run-dev.sh