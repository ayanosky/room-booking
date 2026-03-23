package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Slot — временной слот для бронирования.
type Slot struct {
	ID     string    `json:"id"     example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	RoomID string    `json:"roomId" example:"550e8400-e29b-41d4-a716-446655440000"`
	Start  time.Time `json:"start"  example:"2024-06-10T09:00:00Z"`
	End    time.Time `json:"end"    example:"2024-06-10T09:30:00Z"`
}

// ListSlotsResponse — список доступных слотов.
type ListSlotsResponse struct {
	Slots []Slot `json:"slots"`
}

func SlotFromDomain(s domain.Slot) Slot {
	return Slot{
		ID:     s.ID.String(),
		RoomID: s.RoomID.String(),
		Start:  s.Start,
		End:    s.End,
	}
}

func SlotsFromDomain(ss []domain.Slot) []Slot {
	out := make([]Slot, len(ss))
	for i, s := range ss {
		out[i] = SlotFromDomain(s)
	}
	return out
}
