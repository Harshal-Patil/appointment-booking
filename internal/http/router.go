package http

import (
	"log"
	nethttp "net/http"
	"time"

	"appointment-booking/internal/service"
)

func NewRouter(store service.Store) nethttp.Handler {
	svc := service.New(store)
	handler := &Handler{service: svc}

	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.health)
	mux.HandleFunc("POST /coaches/availability", handler.setAvailability)
	mux.HandleFunc("GET /users/slots", handler.listSlots)
	mux.HandleFunc("POST /users/bookings", handler.createBooking)
	mux.HandleFunc("GET /users/bookings", handler.listBookings)
	mux.HandleFunc("DELETE /users/bookings/{id}", handler.cancelBooking)

	return loggingMiddleware(mux)
}

func loggingMiddleware(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
