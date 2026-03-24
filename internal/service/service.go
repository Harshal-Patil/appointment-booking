package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"appointment-booking/internal/domain"
)

var (
	ErrInvalidAvailability = errors.New("invalid availability window")
	ErrUnavailableSlot     = errors.New("slot is not available")
	ErrBookingNotFound     = errors.New("booking not found")
)

type Store interface {
	UpsertAvailability(ctx context.Context, availability domain.Availability) (domain.Availability, error)
	ListAvailabilitiesByCoachAndDay(ctx context.Context, coachID int64, day time.Weekday) ([]domain.Availability, error)
	ListBookingsByCoachAndRange(ctx context.Context, coachID int64, start, end time.Time) ([]domain.Booking, error)
	CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error)
	ListUpcomingBookingsByUser(ctx context.Context, userID int64, from time.Time) ([]domain.Booking, error)
	DeleteBooking(ctx context.Context, bookingID, userID int64) error
}

type Service struct {
	store Store
	now   func() time.Time
}

func New(store Store) *Service {
	return &Service{
		store: store,
		now:   time.Now,
	}
}

func (s *Service) SetNow(now func() time.Time) {
	if now != nil {
		s.now = now
	}
}

func (s *Service) SetAvailability(ctx context.Context, coachID int64, day time.Weekday, startMinute, endMinute int) (domain.Availability, error) {
	if coachID <= 0 || startMinute < 0 || endMinute > 24*60 || endMinute <= startMinute {
		return domain.Availability{}, ErrInvalidAvailability
	}
	if startMinute%30 != 0 || endMinute%30 != 0 {
		return domain.Availability{}, fmt.Errorf("%w: times must align to 30-minute boundaries", ErrInvalidAvailability)
	}

	return s.store.UpsertAvailability(ctx, domain.Availability{
		CoachID:     coachID,
		DayOfWeek:   day,
		StartMinute: startMinute,
		EndMinute:   endMinute,
	})
}

func (s *Service) ListAvailableSlots(ctx context.Context, coachID int64, date time.Time) ([]time.Time, error) {
	date = date.UTC()
	dayStart := startOfDayUTC(date)
	dayEnd := dayStart.Add(24 * time.Hour)

	availabilities, err := s.store.ListAvailabilitiesByCoachAndDay(ctx, coachID, dayStart.Weekday())
	if err != nil {
		return nil, err
	}

	bookings, err := s.store.ListBookingsByCoachAndRange(ctx, coachID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}

	booked := make(map[time.Time]struct{}, len(bookings))
	for _, booking := range bookings {
		booked[booking.SlotTimeUTC.UTC()] = struct{}{}
	}

	var slots []time.Time
	seen := make(map[time.Time]struct{})
	for _, availability := range availabilities {
		for minute := availability.StartMinute; minute+30 <= availability.EndMinute; minute += 30 {
			slot := dayStart.Add(time.Duration(minute) * time.Minute)
			if _, exists := booked[slot]; !exists {
				if _, duplicate := seen[slot]; duplicate {
					continue
				}
				seen[slot] = struct{}{}
				slots = append(slots, slot)
			}
		}
	}

	slices.SortFunc(slots, func(a, b time.Time) int {
		return a.Compare(b)
	})

	return slots, nil
}

func (s *Service) CreateBooking(ctx context.Context, userID, coachID int64, slotTime time.Time) (domain.Booking, error) {
	if userID <= 0 || coachID <= 0 {
		return domain.Booking{}, ErrUnavailableSlot
	}

	slotTime = slotTime.UTC()
	if slotTime.Minute()%30 != 0 || slotTime.Second() != 0 || slotTime.Nanosecond() != 0 {
		return domain.Booking{}, fmt.Errorf("%w: booking must start on a 30-minute boundary", ErrUnavailableSlot)
	}

	slots, err := s.ListAvailableSlots(ctx, coachID, slotTime)
	if err != nil {
		return domain.Booking{}, err
	}

	if !slices.ContainsFunc(slots, func(candidate time.Time) bool {
		return candidate.Equal(slotTime)
	}) {
		return domain.Booking{}, ErrUnavailableSlot
	}

	booking, err := s.store.CreateBooking(ctx, domain.Booking{
		UserID:      userID,
		CoachID:     coachID,
		SlotTimeUTC: slotTime,
	})
	if err != nil {
		return domain.Booking{}, err
	}

	return booking, nil
}

func (s *Service) ListUpcomingBookings(ctx context.Context, userID int64) ([]domain.Booking, error) {
	return s.store.ListUpcomingBookingsByUser(ctx, userID, s.now().UTC())
}

func (s *Service) CancelBooking(ctx context.Context, bookingID, userID int64) error {
	if bookingID <= 0 || userID <= 0 {
		return ErrBookingNotFound
	}

	return s.store.DeleteBooking(ctx, bookingID, userID)
}

func startOfDayUTC(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
