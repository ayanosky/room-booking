package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Slot matches the Slot schema from api.yaml.
type Slot struct {
	ID     string    `json:"id"`
	RoomID string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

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
