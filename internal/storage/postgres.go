package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"appointment-booking/internal/domain"
	"appointment-booking/internal/service"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(databaseURL string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	store := &PostgresStore{db: db}
	if err := store.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

func (s *PostgresStore) migrate(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS coach_availabilities (
			id BIGSERIAL PRIMARY KEY,
			coach_id BIGINT NOT NULL,
			day_of_week INTEGER NOT NULL,
			start_minute INTEGER NOT NULL,
			end_minute INTEGER NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(coach_id, day_of_week, start_minute)
		);`,
		`CREATE TABLE IF NOT EXISTS bookings (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL,
			coach_id BIGINT NOT NULL,
			slot_time_utc TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(coach_id, slot_time_utc)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_availability_lookup
			ON coach_availabilities (coach_id, day_of_week);`,
		`CREATE INDEX IF NOT EXISTS idx_user_bookings
			ON bookings (user_id, slot_time_utc);`,
	}

	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}

func (s *PostgresStore) UpsertAvailability(ctx context.Context, availability domain.Availability) (domain.Availability, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO coach_availabilities (coach_id, day_of_week, start_minute, end_minute)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (coach_id, day_of_week, start_minute)
		DO UPDATE SET end_minute = EXCLUDED.end_minute
		RETURNING id, created_at
	`, availability.CoachID, int(availability.DayOfWeek), availability.StartMinute, availability.EndMinute)

	if err := row.Scan(&availability.ID, &availability.CreatedAt); err != nil {
		return domain.Availability{}, err
	}

	return availability, nil
}

func (s *PostgresStore) ListAvailabilitiesByCoachAndDay(ctx context.Context, coachID int64, day time.Weekday) ([]domain.Availability, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, coach_id, day_of_week, start_minute, end_minute, created_at
		FROM coach_availabilities
		WHERE coach_id = $1 AND day_of_week = $2
		ORDER BY start_minute ASC
	`, coachID, int(day))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var availabilities []domain.Availability
	for rows.Next() {
		var availability domain.Availability
		var dayValue int
		if err := rows.Scan(
			&availability.ID,
			&availability.CoachID,
			&dayValue,
			&availability.StartMinute,
			&availability.EndMinute,
			&availability.CreatedAt,
		); err != nil {
			return nil, err
		}

		availability.DayOfWeek = time.Weekday(dayValue)
		availabilities = append(availabilities, availability)
	}

	return availabilities, rows.Err()
}

func (s *PostgresStore) ListBookingsByCoachAndRange(ctx context.Context, coachID int64, start, end time.Time) ([]domain.Booking, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, coach_id, slot_time_utc, created_at
		FROM bookings
		WHERE coach_id = $1 AND slot_time_utc >= $2 AND slot_time_utc < $3
		ORDER BY slot_time_utc ASC
	`, coachID, start.UTC(), end.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanBookings(rows)
}

func (s *PostgresStore) CreateBooking(ctx context.Context, booking domain.Booking) (domain.Booking, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return domain.Booking{}, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		INSERT INTO bookings (user_id, coach_id, slot_time_utc)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, booking.UserID, booking.CoachID, booking.SlotTimeUTC.UTC())

	if err := row.Scan(&booking.ID, &booking.CreatedAt); err != nil {
		if isUniqueConstraintError(err) {
			return domain.Booking{}, service.ErrUnavailableSlot
		}
		return domain.Booking{}, err
	}

	if err := tx.Commit(); err != nil {
		if isUniqueConstraintError(err) {
			return domain.Booking{}, service.ErrUnavailableSlot
		}
		return domain.Booking{}, err
	}

	return booking, nil
}

func (s *PostgresStore) ListUpcomingBookingsByUser(ctx context.Context, userID int64, from time.Time) ([]domain.Booking, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, coach_id, slot_time_utc, created_at
		FROM bookings
		WHERE user_id = $1 AND slot_time_utc >= $2
		ORDER BY slot_time_utc ASC
	`, userID, from.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanBookings(rows)
}

func (s *PostgresStore) DeleteBooking(ctx context.Context, bookingID, userID int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM bookings WHERE id = $1 AND user_id = $2`, bookingID, userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrBookingNotFound
	}

	return nil
}

func scanBookings(rows *sql.Rows) ([]domain.Booking, error) {
	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		if err := rows.Scan(&booking.ID, &booking.UserID, &booking.CoachID, &booking.SlotTimeUTC, &booking.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	return bookings, rows.Err()
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}

	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
