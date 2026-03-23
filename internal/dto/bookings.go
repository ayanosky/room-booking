package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Booking matches the Booking schema from api.yaml.
type Booking struct {
	ID             string     `json:"id"`
	SlotID         string     `json:"slotId"`
	UserID         string     `json:"userId"`
	Status         string     `json:"status"`
	ConferenceLink *string    `json:"conferenceLink,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
}

type CreateBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	Booking Booking `json:"booking"`
}

type CancelBookingResponse struct {
	Booking Booking `json:"booking"`
}

type ListBookingsResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}

type MyBookingsResponse struct {
	Bookings []Booking `json:"bookings"`
}

// Pagination matches the Pagination schema from api.yaml.
type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

func BookingFromDomain(b domain.Booking) Booking {
	return Booking{
		ID:             b.ID.String(),
		SlotID:         b.SlotID.String(),
		UserID:         b.UserID.String(),
		Status:         b.Status,
		ConferenceLink: b.ConferenceLink,
		CreatedAt:      &b.CreatedAt,
	}
}

func BookingsFromDomain(bs []domain.Booking) []Booking {
	out := make([]Booking, len(bs))
	for i, b := range bs {
		out[i] = BookingFromDomain(b)
	}
	return out
}
