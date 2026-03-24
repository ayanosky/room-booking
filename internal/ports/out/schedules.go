package out

import (
	"context"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *domain.Schedule) error
	GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)
}
