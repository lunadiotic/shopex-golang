# Define the default target that runs when someone types 'make' without arguments.
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make run    - Run the application locally"
	@echo "  make test   - Run unit tests with coverage"
	@echo "  make cover  - Run tests and open HTML coverage visualization"
	@echo "  make lint   - Run golangci-lint on the codebase"
	@echo "  make up     - Start all Docker Compose infrastructure"
	@echo "  make down   - Stop and remove Docker Compose infrastructure"
	@echo "  make seed   - Seed the database with dummy data"

# The 'up' command starts the PostgreSQL, Redis, and RabbitMQ containers in detached mode (-d).
.PHONY: up
up:
	docker-compose up -d

# The 'down' command stops all containers and removes them safely.
.PHONY: down
down:
	docker-compose down

# The 'test' command autonomously verifies our business logic without needing full DB execution.
.PHONY: test
test:
	# 'go test' runs all files ending in _test.go
	# '-v' prints verbose output for each test.
	# '-cover' measures test coverage to ensure we meet the 85.0% threshold.
	# './...' tells Go to look through all subdirectories.
	go test -v -cover ./...

# The 'cover' command generates a coverage profile and opens it in your default web browser.
.PHONY: cover
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# The 'lint' command checks for code quality, formatting, and potential bugs.
.PHONY: lint
lint:
	# Requires golangci-lint to be installed on the system.
	golangci-lint run

# The 'run' command compiles and starts our API entry point.
.PHONY: run
run:
	# Execute the main Go program located in our specific cmd directory.
	go run cmd/api/main.go

# The 'seed' command runs the database seeder to populate the database with dummy data.
.PHONY: seed
seed:
	# Execute the main Go program located in our specific cmd directory.
	go run cmd/seeder/main.go
