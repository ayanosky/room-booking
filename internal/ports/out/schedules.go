package out

import (
	"context"

	"github.com/room-booking/internal/domain"
	"github.com/google/uuid"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *domain.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)
}
