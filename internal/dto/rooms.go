package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Room — данные переговорки.
type Room struct {
	ID          string     `json:"id"                    example:"550e8400-e29b-41d4-a716-446655440000"`
	Name        string     `json:"name"                  example:"Переговорка Alpha"`
	Description *string    `json:"description,omitempty" example:"Большой зал для совещаний"`
	Capacity    *int       `json:"capacity,omitempty"    example:"12"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

// CreateRoomRequest — запрос на создание переговорки.
type CreateRoomRequest struct {
	Name        string  `json:"name"                  example:"Переговорка Alpha"`
	Description *string `json:"description,omitempty" example:"Большой зал"`
	Capacity    *int    `json:"capacity,omitempty"    example:"12"`
}

// CreateRoomResponse — ответ после создания переговорки.
type CreateRoomResponse struct {
	Room Room `json:"room"`
}

// ListRoomsResponse — список переговорок.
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
