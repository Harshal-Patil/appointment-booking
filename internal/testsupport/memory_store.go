package testsupport

import (
	"context"
	"sync"
	"time"

	"appointment-booking/internal/domain"
	"appointment-booking/internal/service"
)

type MemoryStore struct {
	mu             sync.Mutex
	nextAvailID    int64
	nextBookingID  int64
	availabilities []domain.Availability
	bookings       []domain.Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextAvailID:   1,
		nextBookingID: 1,
	}
}

func (m *MemoryStore) UpsertAvailability(_ context.Context, availability domain.Availability) (domain.Availability, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range m.availabilities {
		current := &m.availabilities[i]
		if current.CoachID == availability.CoachID &&
			current.DayOfWeek == availability.DayOfWeek &&
			current.StartMinute == availability.StartMinute {
			current.EndMinute = availability.EndMinute
			return *current, nil
		}
	}

	availability.ID = m.nextAvailID
	m.nextAvailID++
	availability.CreatedAt = time.Now().UTC()
	m.availabilities = append(m.availabilities, availability)
	return availability, nil
}

func (m *MemoryStore) ListAvailabilitiesByCoachAndDay(_ context.Context, coachID int64, day time.Weekday) ([]domain.Availability, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Availability
	for _, availability := range m.availabilities {
		if availability.CoachID == coachID && availability.DayOfWeek == day {
			out = append(out, availability)
		}
	}

	return out, nil
}

func (m *MemoryStore) ListBookingsByCoachAndRange(_ context.Context, coachID int64, start, end time.Time) ([]domain.Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Booking
	for _, booking := range m.bookings {
		if booking.CoachID == coachID && !booking.SlotTimeUTC.Before(start) && booking.SlotTimeUTC.Before(end) {
			out = append(out, booking)
		}
	}

	return out, nil
}

func (m *MemoryStore) CreateBooking(_ context.Context, booking domain.Booking) (domain.Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, existing := range m.bookings {
		if existing.CoachID == booking.CoachID && existing.SlotTimeUTC.Equal(booking.SlotTimeUTC) {
			return domain.Booking{}, service.ErrUnavailableSlot
		}
	}

	booking.ID = m.nextBookingID
	m.nextBookingID++
	booking.CreatedAt = time.Now().UTC()
	m.bookings = append(m.bookings, booking)
	return booking, nil
}

func (m *MemoryStore) ListUpcomingBookingsByUser(_ context.Context, userID int64, from time.Time) ([]domain.Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var out []domain.Booking
	for _, booking := range m.bookings {
		if booking.UserID == userID && !booking.SlotTimeUTC.Before(from) {
			out = append(out, booking)
		}
	}

	return out, nil
}

func (m *MemoryStore) DeleteBooking(_ context.Context, bookingID, userID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, booking := range m.bookings {
		if booking.ID == bookingID && booking.UserID == userID {
			m.bookings = append(m.bookings[:i], m.bookings[i+1:]...)
			return nil
		}
	}

	return service.ErrBookingNotFound
}
