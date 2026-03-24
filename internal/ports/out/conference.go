package out

import (
	"context"

	"github.com/google/uuid"
)

type ConferenceService interface {
	CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error)
}
