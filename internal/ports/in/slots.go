package in

import (
	"context"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type SlotService interface {
	ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date string) ([]domain.Slot, error)
}
