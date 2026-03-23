package http

import (
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

func (h *Handler) handleListSlots(w http.ResponseWriter, r *http.Request) {
	roomID, err := parseUUID(r.PathValue("roomId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid roomId")
		return
	}
	date := r.URL.Query().Get("date")
	if date == "" {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "date is required")
		return
	}
	slots, err := h.slotSvc.ListAvailableSlots(r.Context(), roomID, date)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, dto.ErrCodeRoomNotFound, "room not found")
		case errors.Is(err, domain.ErrInvalidRequest):
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, dto.ListSlotsResponse{Slots: dto.SlotsFromDomain(slots)})
}
