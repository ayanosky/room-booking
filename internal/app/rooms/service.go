package rooms

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/ports/out"
)

type Service struct {
	repo out.RoomRepository
}

func NewService(repo out.RoomRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	if name == "" {
		return nil, domain.ErrInvalidRequest
	}
	room := &domain.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *Service) ListRooms(ctx context.Context) ([]domain.Room, error) {
	return s.repo.List(ctx)
}
