package service_test

import (
	"context"
	"testing"
	"time"

	"appointment-booking/internal/service"
	"appointment-booking/internal/testsupport"
)

func TestListAvailableSlotsExcludesBookedAppointments(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.SetAvailability(ctx, 1, time.Tuesday, 9*60, 11*60)
	if err != nil {
		t.Fatalf("set availability: %v", err)
	}

	slot := time.Date(2025, 10, 28, 9, 30, 0, 0, time.UTC)
	if _, err := svc.CreateBooking(ctx, 101, 1, slot); err != nil {
		t.Fatalf("create booking: %v", err)
	}

	slots, err := svc.ListAvailableSlots(ctx, 1, slot)
	if err != nil {
		t.Fatalf("list available slots: %v", err)
	}

	if len(slots) != 3 {
		t.Fatalf("expected 3 open slots, got %d", len(slots))
	}

	for _, candidate := range slots {
		if candidate.Equal(slot) {
			t.Fatalf("booked slot %s should not be returned", slot)
		}
	}
}

func TestCreateBookingRejectsDoubleBooking(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	_, err := svc.SetAvailability(ctx, 7, time.Tuesday, 10*60, 11*60)
	if err != nil {
		t.Fatalf("set availability: %v", err)
	}

	slot := time.Date(2025, 10, 28, 10, 0, 0, 0, time.UTC)
	if _, err := svc.CreateBooking(ctx, 201, 7, slot); err != nil {
		t.Fatalf("create first booking: %v", err)
	}

	if _, err := svc.CreateBooking(ctx, 202, 7, slot); err == nil {
		t.Fatal("expected second booking to fail")
	}
}

func TestCancelBookingRemovesUpcomingAppointment(t *testing.T) {
	svc, cleanup := newTestServiceWithCleanup(t)
	defer cleanup()

	ctx := context.Background()
	svcNow := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	setNow(t, svc, svcNow)

	_, err := svc.SetAvailability(ctx, 3, time.Tuesday, 9*60, 10*60)
	if err != nil {
		t.Fatalf("set availability: %v", err)
	}

	slot := time.Date(2025, 10, 28, 9, 0, 0, 0, time.UTC)
	booking, err := svc.CreateBooking(ctx, 303, 3, slot)
	if err != nil {
		t.Fatalf("create booking: %v", err)
	}

	if err := svc.CancelBooking(ctx, booking.ID, 303); err != nil {
		t.Fatalf("cancel booking: %v", err)
	}

	bookings, err := svc.ListUpcomingBookings(ctx, 303)
	if err != nil {
		t.Fatalf("list bookings: %v", err)
	}
	if len(bookings) != 0 {
		t.Fatalf("expected no bookings after cancellation, got %d", len(bookings))
	}
}

func newTestService(t *testing.T) *service.Service {
	svc, cleanup := newTestServiceWithCleanup(t)
	t.Cleanup(cleanup)
	return svc
}

func newTestServiceWithCleanup(t *testing.T) (*service.Service, func()) {
	t.Helper()

	store := testsupport.NewMemoryStore()
	return service.New(store), func() {}
}

func setNow(t *testing.T, svc *service.Service, now time.Time) {
	t.Helper()
	svc.SetNow(func() time.Time { return now })
}
