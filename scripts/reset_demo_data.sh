#!/usr/bin/env sh

set -eu

: "${APP_DATABASE_URL:=postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable}"

psql "$APP_DATABASE_URL" <<'SQL'
TRUNCATE TABLE bookings, coach_availabilities RESTART IDENTITY;
SQL

echo "Demo data reset complete."
