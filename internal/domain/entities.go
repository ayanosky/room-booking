package domain

import (
	"time"

	"github.com/google/uuid"
)

// Roles
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// Booking statuses
const (
	BookingStatusActive    = "active"
	BookingStatusCancelled = "cancelled"
)

const SlotDuration = 30 * time.Minute

type User struct {
	ID           uuid.UUID
	Email        string
	Role         string
	PasswordHash string // bcrypt hash, empty for dummy-login users
	CreatedAt    time.Time
}

type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

type Schedule struct {
	ID         uuid.UUID
	RoomID     uuid.UUID
	DaysOfWeek []int  // 1=Mon .. 7=Sun (ISO weekday)
	StartTime  string // HH:MM
	EndTime    string // HH:MM
}

type Slot struct {
	ID     uuid.UUID
	RoomID uuid.UUID
	Start  time.Time
	End    time.Time
}

type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         string
	ConferenceLink *string
	CreatedAt      time.Time
}
