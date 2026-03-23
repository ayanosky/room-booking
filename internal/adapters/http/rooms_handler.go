package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/room-booking/internal/dto"
)

// handleListRooms возвращает список всех переговорок.
//
// @Summary      Список переговорок
// @Description  Возвращает все переговорки. Доступно для ролей admin и user.
// @Tags         Rooms
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ListRoomsResponse
// @Failure      401  {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      500  {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /rooms/list [get]
func (h *Handler) handleListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomSvc.ListRooms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.ListRoomsResponse{Rooms: dto.RoomsFromDomain(rooms)})
}

// handleCreateRoom создаёт новую переговорку.
//
// @Summary      Создать переговорку
// @Description  Создаёт новую переговорку. Доступно только для роли admin.
// @Tags         Rooms
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateRoomRequest  true  "Данные переговорки"
// @Success      201   {object}  dto.CreateRoomResponse
// @Failure      400   {object}  dto.ErrorResponse  "Неверный запрос"
// @Failure      401   {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403   {object}  dto.ErrorResponse  "Доступ запрещён (требуется роль admin)"
// @Failure      500   {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /rooms/create [post]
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
