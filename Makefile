.PHONY: up down seed db swag test test-unit test-integration build lint help

# ── Docker ────────────────────────────────────────────────────────────────────
up:
	docker compose up --build -d
	@echo "Service:   http://localhost:8080"
	@echo "Swagger:   http://localhost:8080/swagger/"

down:
	docker compose down -v

db:
	docker compose exec postgres psql -U booking -d booking

# ── Swagger ───────────────────────────────────────────────────────────────────
swag:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
	@echo "Docs generated in docs/"

# ── Seed ──────────────────────────────────────────────────────────────────────
seed:
	@echo "Seeding database..."
	go run ./cmd/seed
	@echo ""

# ── Testing ───────────────────────────────────────────────────────────────────
test-unit:
	go test ./internal/... -v -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out | tail -1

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

test: test-unit test-integration

# ── Development ───────────────────────────────────────────────────────────────
build:
	go build -o bin/booking-service ./cmd/server

lint:
	golangci-lint run ./...

## lint-fix: Run golangci-lint with auto-fix (gofmt, goimports)
lint-fix:
	golangci-lint run --fix ./...

help:
	@echo "Available commands:"
	@grep -E '^## ' Makefile | sed 's/## /  make /' | column -t -s ':'
