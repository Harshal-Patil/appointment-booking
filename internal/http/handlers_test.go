package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	apiserver "appointment-booking/internal/http"
	"appointment-booking/internal/testsupport"
)

func TestBookingFlowOverHTTP(t *testing.T) {
	store, cleanup := newTestStore(t)
	defer cleanup()

	router := apiserver.NewRouter(store)

	postJSON(t, router, "POST", "/coaches/availability", map[string]any{
		"coach_id":   1,
		"day":        "Tuesday",
		"start_time": "09:00",
		"end_time":   "10:00",
	}, 201)

	response := getJSON(t, router, "/users/slots?coach_id=1&date=2025-10-28", 200)
	var slots []string
	if err := json.Unmarshal(response, &slots); err != nil {
		t.Fatalf("unmarshal slots: %v", err)
	}
	if len(slots) != 2 {
		t.Fatalf("expected 2 slots, got %d", len(slots))
	}

	postJSON(t, router, "POST", "/users/bookings", map[string]any{
		"user_id":  101,
		"coach_id": 1,
		"datetime": "2025-10-28T09:00:00Z",
	}, 201)

	response = getJSON(t, router, "/users/slots?coach_id=1&date=2025-10-28", 200)
	if err := json.Unmarshal(response, &slots); err != nil {
		t.Fatalf("unmarshal slots after booking: %v", err)
	}
	if len(slots) != 1 || slots[0] != "2025-10-28T09:30:00Z" {
		t.Fatalf("unexpected remaining slots: %v", slots)
	}
}

func newTestStore(t *testing.T) (*testsupport.MemoryStore, func()) {
	t.Helper()

	store := testsupport.NewMemoryStore()
	return store, func() {}
}

func postJSON(t *testing.T, handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}, method, path string, payload any, expectedStatus int) []byte {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, recorder.Code)
	}

	return recorder.Body.Bytes()
}

func getJSON(t *testing.T, handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}, path string, expectedStatus int) []byte {
	t.Helper()

	request := httptest.NewRequest("GET", path, nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, recorder.Code)
	}

	return recorder.Body.Bytes()
}
