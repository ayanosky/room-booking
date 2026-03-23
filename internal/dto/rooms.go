package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Room matches the Room schema from api.yaml.
type Room struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Capacity    *int       `json:"capacity,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

type CreateRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type CreateRoomResponse struct {
	Room Room `json:"room"`
}

type ListRoomsResponse struct {
	Rooms []Room `json:"rooms"`
}

func RoomFromDomain(r domain.Room) Room {
	return Room{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
		CreatedAt:   &r.CreatedAt,
	}
}

func RoomsFromDomain(rs []domain.Room) []Room {
	out := make([]Room, len(rs))
	for i, r := range rs {
		out[i] = RoomFromDomain(r)
	}
	return out
}
