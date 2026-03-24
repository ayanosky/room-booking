package out

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/room-booking/internal/domain"
)

type BookingRepository interface {
	Create(ctx context.Context, booking *domain.Booking) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*domain.Booking, error)
	UpdateConferenceLink(ctx context.Context, id uuid.UUID, link string) (*domain.Booking, error)
	ListAll(ctx context.Context, offset, limit int) ([]domain.Booking, int, error)
	ListByUserFuture(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.Booking, error)
	HasActiveBooking(ctx context.Context, slotID uuid.UUID) (bool, error)
}
