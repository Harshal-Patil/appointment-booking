# Appointment Booking API

A small Go REST API for a coach appointment booking system. Coaches can publish weekly availability, users can view open 30-minute slots for a specific date, and users can book or cancel appointments without double booking.

## Design choices

- Language/framework: Go with the standard `net/http` router to keep the service lightweight and dependency-light.
- Database: PostgreSQL via `database/sql` with the `pgx` driver, which gives us a relational database with strong constraints and a production-friendlier setup.
- Data model:
  - `coach_availabilities` stores weekly recurring windows using `day_of_week`, `start_minute`, and `end_minute`.
  - `bookings` stores concrete UTC slot timestamps.
- Slot generation: for a requested coach and date, the service expands matching weekly availability into 30-minute slots and subtracts any bookings already stored for that day.
- Double booking protection: `bookings` has a unique constraint on `(coach_id, slot_time_utc)`. Even if two requests race, only one insert can succeed, and the application maps that database error to an API conflict.
- Assumptions:
  - Coach and user records already exist in another system, so this service accepts `coach_id` and `user_id` as opaque numeric IDs.
  - Availability times are stored in UTC for simplicity.
  - Availability windows must align to 30-minute boundaries.

## Project structure

- `cmd/server/main.go`: server bootstrap and graceful shutdown.
- `internal/http`: HTTP handlers and routing.
- `internal/service`: booking and slot-generation business logic.
- `internal/storage`: PostgreSQL persistence and startup migrations.
- `docs/api.md`: endpoint documentation.
- `docs/openapi.yaml`: OpenAPI 3 specification.
- `docs/postman_collection.json`: importable Postman collection.
- `Dockerfile` and `docker-compose.yml`: containerized local setup.
- `scripts/reset_demo_data.sh` and `scripts/seed_demo_data.sh`: demo reset helpers for PostgreSQL.
- `Makefile`: shortcut commands for local development and demos.

## Run locally

### Prerequisites

- Go 1.26+
- PostgreSQL 16+ running locally

### Steps

1. Install dependencies:

   ```bash
   go mod tidy
   ```

2. Start PostgreSQL and create a database named `appointments`.

   Example connection string:

   ```bash
   export APP_DATABASE_URL="postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable"
   ```

3. Start the API:

   ```bash
   go run ./cmd/server
   ```

4. The server listens on `http://localhost:8080` by default.

## Run with Docker

Build and start the API with Docker Compose:

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`, and PostgreSQL will be available at `localhost:5432`. Database data is persisted in the Docker volume `postgres_data`.

To stop the stack:

```bash
docker compose down
```

### Configuration

- `APP_ADDR`: HTTP bind address. Default: `:8080`
- `APP_DATABASE_URL`: PostgreSQL connection string. Default: `postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable`

## Run tests

```bash
go test ./...
```

Or use:

```bash
make test
```

## Reset demo data

If you want a clean PostgreSQL state before a demo:

```bash
./scripts/reset_demo_data.sh
./scripts/seed_demo_data.sh
```

Or use:

```bash
make reset-demo
make seed-demo
```

These scripts use `APP_DATABASE_URL` if it is set, otherwise they default to:

```bash
postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable
```

After seeding, coach `1` is available on Tuesdays from `09:00` to `11:00` UTC.

## Makefile shortcuts

```bash
make help
make run
make test
make docker-up
make docker-down
make reset-demo
make seed-demo
make db-data
```

## Example flow

Set coach availability:

```bash
curl -X POST http://localhost:8080/coaches/availability \
  -H "Content-Type: application/json" \
  -d '{"coach_id":1,"day":"Tuesday","start_time":"09:00","end_time":"11:00"}'
```

List available slots:

```bash
curl "http://localhost:8080/users/slots?coach_id=1&date=2026-10-27"
```

Create a booking:

```bash
curl -X POST http://localhost:8080/users/bookings \
  -H "Content-Type: application/json" \
  -d '{"user_id":101,"coach_id":1,"datetime":"2026-10-27T09:30:00Z"}'
```

List a user's bookings:

```bash
curl "http://localhost:8080/users/bookings?user_id=101"
```

Cancel a booking:

```bash
curl -X DELETE "http://localhost:8080/users/bookings/1?user_id=101"
```

## Postman

Import [docs/postman_collection.json](/Users/harshalpatil/GoPractice/docs/postman_collection.json) and [docs/postman_environment.json](/Users/harshalpatil/GoPractice/docs/postman_environment.json) into Postman. The collection includes requests for:

- Health check
- Set coach availability
- List available slots
- Create booking
- List user bookings
- Cancel booking
Select the `Appointment Booking Local` environment after import. It sets `base_url` to `http://localhost:8080`.

## OpenAPI

The project also includes an OpenAPI 3 spec at [openapi.yaml](/Users/harshalpatil/GoPractice/docs/openapi.yaml), which can be imported into Swagger Editor, Postman, or any OpenAPI-compatible tooling.