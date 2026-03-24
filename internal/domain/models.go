package domain

import "time"

const SlotDuration = 30 * time.Minute

type Availability struct {
	ID          int64        `json:"id"`
	CoachID     int64        `json:"coach_id"`
	DayOfWeek   time.Weekday `json:"-"`
	StartMinute int          `json:"-"`
	EndMinute   int          `json:"-"`
	CreatedAt   time.Time    `json:"created_at"`
}

type Booking struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	CoachID     int64     `json:"coach_id"`
	SlotTimeUTC time.Time `json:"datetime"`
	CreatedAt   time.Time `json:"created_at"`
}
