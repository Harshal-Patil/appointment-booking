package http

import (
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"appointment-booking/internal/domain"
	"appointment-booking/internal/service"
)

type Handler struct {
	service *service.Service
}

type setAvailabilityRequest struct {
	CoachID   int64  `json:"coach_id"`
	Day       string `json:"day"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type createBookingRequest struct {
	UserID   int64  `json:"user_id"`
	CoachID  int64  `json:"coach_id"`
	Datetime string `json:"datetime"`
}

type bookingResponse struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	CoachID  int64  `json:"coach_id"`
	Datetime string `json:"datetime"`
}

func (h *Handler) health(w nethttp.ResponseWriter, _ *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) setAvailability(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req setAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid JSON body")
		return
	}

	day, err := parseWeekday(req.Day)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	startMinute, err := parseClock(req.StartTime)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	endMinute, err := parseClock(req.EndTime)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	availability, err := h.service.SetAvailability(r.Context(), req.CoachID, day, startMinute, endMinute)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusCreated, map[string]any{
		"id":         availability.ID,
		"coach_id":   availability.CoachID,
		"day":        day.String(),
		"start_time": req.StartTime,
		"end_time":   req.EndTime,
	})
}

func (h *Handler) listSlots(w nethttp.ResponseWriter, r *nethttp.Request) {
	coachID, err := parseInt64Query(r, "coach_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	date, err := time.Parse("2006-01-02", r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "date must be in YYYY-MM-DD format")
		return
	}

	slots, err := h.service.ListAvailableSlots(r.Context(), coachID, date)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := make([]string, 0, len(slots))
	for _, slot := range slots {
		response = append(response, slot.Format(time.RFC3339))
	}

	writeJSON(w, nethttp.StatusOK, response)
}

func (h *Handler) createBooking(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req createBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, nethttp.StatusBadRequest, "invalid JSON body")
		return
	}

	slotTime, err := time.Parse(time.RFC3339, req.Datetime)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "datetime must be RFC3339, for example 2025-10-28T09:30:00Z")
		return
	}

	booking, err := h.service.CreateBooking(r.Context(), req.UserID, req.CoachID, slotTime)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, nethttp.StatusCreated, toBookingResponse(booking))
}

func (h *Handler) listBookings(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, err := parseInt64Query(r, "user_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	bookings, err := h.service.ListUpcomingBookings(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	response := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		response = append(response, toBookingResponse(booking))
	}

	writeJSON(w, nethttp.StatusOK, response)
}

func (h *Handler) cancelBooking(w nethttp.ResponseWriter, r *nethttp.Request) {
	userID, err := parseInt64Query(r, "user_id")
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	bookingID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "booking id must be numeric")
		return
	}

	if err := h.service.CancelBooking(r.Context(), bookingID, userID); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(nethttp.StatusNoContent)
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w nethttp.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeDomainError(w nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidAvailability):
		writeError(w, nethttp.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrUnavailableSlot):
		writeError(w, nethttp.StatusConflict, err.Error())
	case errors.Is(err, service.ErrBookingNotFound):
		writeError(w, nethttp.StatusNotFound, err.Error())
	default:
		writeError(w, nethttp.StatusInternalServerError, "internal server error")
	}
}

func parseWeekday(day string) (time.Weekday, error) {
	switch strings.ToLower(strings.TrimSpace(day)) {
	case "sunday":
		return time.Sunday, nil
	case "monday":
		return time.Monday, nil
	case "tuesday":
		return time.Tuesday, nil
	case "wednesday":
		return time.Wednesday, nil
	case "thursday":
		return time.Thursday, nil
	case "friday":
		return time.Friday, nil
	case "saturday":
		return time.Saturday, nil
	default:
		return 0, fmt.Errorf("day must be a full weekday name, for example Tuesday")
	}
}

func parseClock(value string) (int, error) {
	t, err := time.Parse("15:04", value)
	if err != nil {
		return 0, fmt.Errorf("time must be in HH:MM 24-hour format")
	}
	return t.Hour()*60 + t.Minute(), nil
}

func parseInt64Query(r *nethttp.Request, key string) (int64, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", key)
	}

	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be numeric", key)
	}

	return value, nil
}

func toBookingResponse(booking domain.Booking) bookingResponse {
	return bookingResponse{
		ID:       booking.ID,
		UserID:   booking.UserID,
		CoachID:  booking.CoachID,
		Datetime: booking.SlotTimeUTC.UTC().Format(time.RFC3339),
	}
}
