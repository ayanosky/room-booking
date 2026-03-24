package out

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type SlotRepository interface {
	// UpsertSlots inserts slots that don't exist yet (idempotent via deterministic IDs).
	UpsertSlots(ctx context.Context, slots []domain.Slot) error
	// ListAvailable returns slots for a room on the given date that have no active booking.
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]domain.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
}
