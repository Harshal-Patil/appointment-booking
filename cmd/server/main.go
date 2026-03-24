package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	apiserver "appointment-booking/internal/http"
	"appointment-booking/internal/storage"
)

func main() {
	addr := getenv("APP_ADDR", ":8080")
	databaseURL := getenv("APP_DATABASE_URL", "postgres://postgres:postgres@localhost:5432/appointments?sslmode=disable")

	store, err := storage.NewPostgresStore(databaseURL)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer store.Close()

	server := &http.Server{
		Addr:              addr,
		Handler:           apiserver.NewRouter(store),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("appointment booking API listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
