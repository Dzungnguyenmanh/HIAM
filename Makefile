.PHONY: build run test migrate clean docker-build docker-run

# Default values
PORT ?= 8080

build:
	@echo "Building application..."
	go build -o bin/app ./cmd/app/main.go
	go build -o bin/migrator ./cmd/migrator/main.go

run: build
	@echo "Running application on port $(PORT)..."
	./bin/app

test:
	@echo "Running tests..."
	go test -v ./...

migrate: build
	@echo "Running database migrations..."
	./bin/migrator

clean:
	@echo "Cleaning up..."
	rm -rf bin/

docker-build:
	@echo "Building Docker image..."
	docker build -t user-management:latest .

docker-run:
	@echo "Running Docker containers..."
	docker-compose up -d

docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down

help:
	@echo "Available commands:"
	@echo "  make build         - Build the application"
	@echo "  make run           - Run the application"
	@echo "  make test          - Run tests"
	@echo "  make migrate       - Run database migrations"
	@echo "  make clean         - Clean up build artifacts"
	@echo "  make docker-build  - Build Docker image"
	@echo "  make docker-run    - Run Docker containers"
	@echo "  make docker-stop   - Stop Docker containers"
	@echo "  make help          - Show this help"