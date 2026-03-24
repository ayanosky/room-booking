package out

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type SlotRepository interface {
	UpsertSlots(ctx context.Context, slots []domain.Slot) error
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
}
