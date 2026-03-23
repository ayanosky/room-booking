package in

import (
	"context"

	"github.com/room-booking/internal/domain"
)

type RoomService interface {
	CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error)
	ListRooms(ctx context.Context) ([]domain.Room, error)
}
