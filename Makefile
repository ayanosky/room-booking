.PHONY: up down seed db test test-unit test-integration build lint help

# ── Docker ────────────────────────────────────────────────────────────────────

## up: Build and start all services (app + postgres)
up:
	docker compose up --build -d
	@echo "Service is up at http://localhost:8080"

## down: Stop and remove containers and volumes
down:
	docker compose down -v

## db: Open psql in the running postgres container
db:
	docker compose exec postgres psql -U booking -d booking

# ── Seed ──────────────────────────────────────────────────────────────────────

## seed: Populate the DB with test data (service must be running)
seed:
	@echo "Seeding database..."
	go run ./cmd/seed
	@echo ""

# ── Testing ───────────────────────────────────────────────────────────────────

## test-unit: Run unit tests with coverage report (no DB needed)
test-unit:
	go test ./internal/... -v -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

## test-integration: Spin up test DB, run E2E tests, tear down
test-integration:
	docker compose -f docker-compose.test.yml up -d
	@echo "Waiting for test postgres..."
	@until docker compose -f docker-compose.test.yml exec -T postgres-test \
	  pg_isready -U booking_test > /dev/null 2>&1; do sleep 1; done
	TEST_DATABASE_URL="host=localhost port=5433 user=booking_test password=booking_test dbname=booking_test sslmode=disable" \
		go test ./tests/integration/... -v -count=1; \
	EXIT_CODE=$$?; \
	docker compose -f docker-compose.test.yml down -v; \
	exit $$EXIT_CODE

## test: Run all tests (unit + integration)
test: test-unit test-integration

# ── Development ───────────────────────────────────────────────────────────────

## build: Compile the server binary
build:
	go build -o bin/booking-service ./cmd/server

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## help: Show available commands
help:
	@echo "Available commands:"
	@grep -E '^## ' Makefile | sed 's/## /  make /' | column -t -s ':'
