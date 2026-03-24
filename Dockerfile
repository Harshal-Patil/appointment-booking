FROM golang:1.26-bookworm AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/appointment-api ./cmd/server

FROM debian:bookworm-slim

RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build /out/appointment-api /usr/local/bin/appointment-api

ENV APP_ADDR=:8080
ENV APP_DATABASE_URL=postgres://postgres:postgres@postgres:5432/appointments?sslmode=disable

EXPOSE 8080

CMD ["appointment-api"]
