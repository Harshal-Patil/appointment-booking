# API Documentation

Base URL: `http://localhost:8080`

All responses are JSON unless noted otherwise.

Database: PostgreSQL

## `POST /coaches/availability`

Create a recurring weekly availability window for a coach.

Request body:

```json
{
  "coach_id": 1,
  "day": "Tuesday",
  "start_time": "09:00",
  "end_time": "14:00"
}
```

Rules:

- `day` must be a full weekday name.
- `start_time` and `end_time` use `HH:MM` 24-hour format.
- Availability must be aligned to 30-minute boundaries.

Success: `201 Created`

```json
{
  "id": 1,
  "coach_id": 1,
  "day": "Tuesday",
  "start_time": "09:00",
  "end_time": "14:00"
}
```

Validation error: `400 Bad Request`

## `GET /users/slots`

Fetch available 30-minute slots for a coach on a date.

Query params:

- `coach_id`: numeric coach identifier
- `date`: `YYYY-MM-DD`

Success: `200 OK`

```json
[
  "2025-10-28T09:00:00Z",
  "2025-10-28T09:30:00Z",
  "2025-10-28T10:00:00Z"
]
```

## `POST /users/bookings`

Book a 30-minute slot.

Request body:

```json
{
  "user_id": 101,
  "coach_id": 1,
  "datetime": "2025-10-28T09:30:00Z"
}
```

Success: `201 Created`

```json
{
  "id": 1,
  "user_id": 101,
  "coach_id": 1,
  "datetime": "2025-10-28T09:30:00Z"
}
```

Conflict: `409 Conflict`

```json
{
  "error": "slot is not available"
}
```

## `GET /users/bookings`

List upcoming bookings for a user.

Query params:

- `user_id`: numeric user identifier

Success: `200 OK`

```json
[
  {
    "id": 1,
    "user_id": 101,
    "coach_id": 1,
    "datetime": "2025-10-28T09:30:00Z"
  }
]
```

## `DELETE /users/bookings/{id}`

Cancel a booking owned by the user.

Query params:

- `user_id`: numeric user identifier

Success: `204 No Content`

Not found: `404 Not Found`

```json
{
  "error": "booking not found"
}
```
