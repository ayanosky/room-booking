package out

import (
	"context"

	"github.com/google/uuid"
)

// ConferenceService is the port for creating conference links.
// Implementations may call a real external API or return a stub.
type ConferenceService interface {
	// CreateLink requests a conference link for the given booking.
	// Returns the link URL or an error. The caller treats this as best-effort:
	// a failure here must NOT roll back the booking.
	CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error)
}
