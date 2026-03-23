package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

func (h *Handler) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserFromCtx(r)
	var req dto.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	slotID, err := parseUUID(req.SlotID)
	if err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid slotId")
		return
	}
	booking, err := h.bookingSvc.CreateBooking(r.Context(), userID, slotID, req.CreateConferenceLink)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrSlotNotFound):
			writeError(w, http.StatusNotFound, dto.ErrCodeSlotNotFound, "slot not found")
		case errors.Is(err, domain.ErrSlotBooked):
			writeError(w, http.StatusConflict, dto.ErrCodeSlotBooked, "slot is already booked")
		case errors.Is(err, domain.ErrSlotInPast):
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "slot is in the past")
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, dto.CreateBookingResponse{Booking: dto.BookingFromDomain(*booking)})
}

func (h *Handler) handleListAllBookings(w http.ResponseWriter, r *http.Request) {
	page, pageSize, ok := parsePagination(w, r)
	if !ok {
		return
	}
	bookings, total, err := h.bookingSvc.ListAllBookings(r.Context(), page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.ListBookingsResponse{
		Bookings: dto.BookingsFromDomain(bookings),
		Pagination: dto.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

func (h *Handler) handleMyBookings(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserFromCtx(r)
	bookings, err := h.bookingSvc.ListMyBookings(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.MyBookingsResponse{Bookings: dto.BookingsFromDomain(bookings)})
}

func (h *Handler) handleCancelBooking(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserFromCtx(r)
	bookingID, err := parseUUID(r.PathValue("bookingId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid bookingId")
		return
	}
	booking, err := h.bookingSvc.CancelBooking(r.Context(), userID, bookingID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrBookingNotFound):
			writeError(w, http.StatusNotFound, dto.ErrCodeBookingNotFound, "booking not found")
		case errors.Is(err, domain.ErrForbidden):
			writeError(w, http.StatusForbidden, dto.ErrCodeForbidden, "cannot cancel another user's booking")
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, dto.CancelBookingResponse{Booking: dto.BookingFromDomain(*booking)})
}
