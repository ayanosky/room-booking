package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// Booking — бронь слота.
type Booking struct {
	ID             string     `json:"id"                       example:"3fa85f64-5717-4562-b3fc-2c963f66afa6"`
	SlotID         string     `json:"slotId"                   example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	UserID         string     `json:"userId"                   example:"00000000-0000-0000-0000-000000000002"`
	Status         string     `json:"status"                   example:"active" enums:"active,cancelled"`
	ConferenceLink *string    `json:"conferenceLink,omitempty" example:"https://meet.example.com/conf-abc123"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
}

// CreateBookingRequest — запрос на создание брони.
type CreateBookingRequest struct {
	SlotID               string `json:"slotId"               example:"7c9e6679-7425-40de-944b-e07fc1f90ae7"`
	CreateConferenceLink bool   `json:"createConferenceLink" example:"false"`
}

// CreateBookingResponse — ответ после создания брони.
type CreateBookingResponse struct {
	Booking Booking `json:"booking"`
}

// CancelBookingResponse — ответ после отмены брони.
type CancelBookingResponse struct {
	Booking Booking `json:"booking"`
}

// ListBookingsResponse — список броней с пагинацией.
type ListBookingsResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}

// MyBookingsResponse — брони текущего пользователя.
type MyBookingsResponse struct {
	Bookings []Booking `json:"bookings"`
}

// Pagination — параметры пагинации.
type Pagination struct {
	Page     int `json:"page"     example:"1"`
	PageSize int `json:"pageSize" example:"20"`
	Total    int `json:"total"    example:"42"`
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
