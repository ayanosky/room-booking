package in

import (
	"context"

	"github.com/room-booking/internal/domain"
	"github.com/google/uuid"
)

type BookingService interface {
	CreateBooking(ctx context.Context, userID uuid.UUID, slotID uuid.UUID, createConferenceLink bool) (*domain.Booking, error)
	CancelBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID) (*domain.Booking, error)
	ListAllBookings(ctx context.Context, page, pageSize int) ([]domain.Booking, int, error)
	ListMyBookings(ctx context.Context, userID uuid.UUID) ([]domain.Booking, error)
}
