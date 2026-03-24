#!/usr/bin/env sh

set -eu

: "${APP_DATABASE_URL:=postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable}"

psql "$APP_DATABASE_URL" <<'SQL'
INSERT INTO coach_availabilities (coach_id, day_of_week, start_minute, end_minute)
VALUES (1, 2, 540, 660)
ON CONFLICT (coach_id, day_of_week, start_minute)
DO UPDATE SET end_minute = EXCLUDED.end_minute;
SQL

echo "Seeded demo availability for coach 1 on Tuesday from 09:00 to 11:00 UTC."
