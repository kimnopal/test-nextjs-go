.PHONY: run build test clean swagger install

# Run the application
run:
	go run cmd/main.go

# Build the application
build:
	go build -o bin/menu-api cmd/main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -cover ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf tmp/

# Generate swagger documentation
swagger:
	swag init -g cmd/main.go -o docs

# Install dependencies
install:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Create database (PostgreSQL)
db-create-postgres:
	createdb -U postgres menu_management

# Drop database (PostgreSQL)
db-drop-postgres:
	dropdb -U postgres menu_management

# Create database (MySQL)
db-create-mysql:
	mysql -u root -p -e "CREATE DATABASE menu_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Drop database (MySQL)
db-drop-mysql:
	mysql -u root -p -e "DROP DATABASE IF EXISTS menu_management;"

# Run with hot reload (requires air)
dev:
	air

# Help
help:
	@echo "Available commands:"
	@echo "  make run              - Run the application"
	@echo "  make build            - Build the application"
	@echo "  make test             - Run tests"
	@echo "  make test-coverage    - Run tests with coverage"
	@echo "  make clean            - Clean build artifacts"
	@echo "  make swagger          - Generate swagger documentation"
	@echo "  make install          - Install dependencies"
	@echo "  make fmt              - Format code"
	@echo "  make lint             - Run linter"
	@echo "  make db-create-postgres - Create PostgreSQL database"
	@echo "  make db-drop-postgres   - Drop PostgreSQL database"
	@echo "  make db-create-mysql    - Create MySQL database"
	@echo "  make db-drop-mysql      - Drop MySQL database"
	@echo "  make dev              - Run with hot reload"

