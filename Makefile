APP_DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable
GOCACHE ?= $(CURDIR)/.gocache

.PHONY: help tidy run test docker-up docker-down reset-demo seed-demo db-data

help:
	@echo "Available targets:"
	@echo "  make tidy        - Run go mod tidy"
	@echo "  make run         - Start the API locally"
	@echo "  make test        - Run the test suite"
	@echo "  make docker-up   - Build and start Docker Compose"
	@echo "  make docker-down - Stop Docker Compose"
	@echo "  make reset-demo  - Truncate demo data in PostgreSQL"
	@echo "  make seed-demo   - Seed demo availability in PostgreSQL"
	@echo "  make db-data     - Show Postgres demo data from Docker"

tidy:
	go mod tidy

run:
	APP_DATABASE_URL="$(APP_DATABASE_URL)" go run ./cmd/server

test:
	GOCACHE="$(GOCACHE)" go test ./...

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

reset-demo:
	APP_DATABASE_URL="$(APP_DATABASE_URL)" ./scripts/reset_demo_data.sh

seed-demo:
	APP_DATABASE_URL="$(APP_DATABASE_URL)" ./scripts/seed_demo_data.sh

db-data:
	docker exec -it appointment-booking-db psql -U postgres -d appointments -c "SELECT * FROM coach_availabilities ORDER BY coach_id, day_of_week, start_minute; SELECT * FROM bookings ORDER BY slot_time_utc;"
