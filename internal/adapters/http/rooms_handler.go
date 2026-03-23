package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/room-booking/internal/dto"
)

func (h *Handler) handleListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomSvc.ListRooms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.ListRoomsResponse{Rooms: dto.RoomsFromDomain(rooms)})
}

func (h *Handler) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "name is required")
		return
	}
	room, err := h.roomSvc.CreateRoom(r.Context(), req.Name, req.Description, req.Capacity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, dto.CreateRoomResponse{Room: dto.RoomFromDomain(*room)})
}
