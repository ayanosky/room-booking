package in

import (
	"context"

	"github.com/room-booking/internal/domain"
	"github.com/google/uuid"
)

type SlotService interface {
	ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date string) ([]domain.Slot, error)
}
