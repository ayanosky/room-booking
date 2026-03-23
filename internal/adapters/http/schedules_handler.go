package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

func (h *Handler) handleCreateSchedule(w http.ResponseWriter, r *http.Request) {
	roomID, err := parseUUID(r.PathValue("roomId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid roomId")
		return
	}
	var req dto.CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	schedule, err := h.scheduleSvc.CreateSchedule(r.Context(), roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrRoomNotFound):
			writeError(w, http.StatusNotFound, dto.ErrCodeRoomNotFound, "room not found")
		case errors.Is(err, domain.ErrScheduleExists):
			writeError(w, http.StatusConflict, dto.ErrCodeScheduleExists, "schedule for this room already exists and cannot be changed")
		case errors.Is(err, domain.ErrInvalidRequest):
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, dto.CreateScheduleResponse{Schedule: dto.ScheduleFromDomain(*schedule)})
}
