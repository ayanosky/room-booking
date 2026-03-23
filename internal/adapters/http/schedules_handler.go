package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

// handleCreateSchedule создаёт расписание для переговорки.
//
// @Summary      Создать расписание переговорки
// @Description  Создаёт расписание доступности для переговорки. Расписание можно создать только один раз — изменить его нельзя. Длительность одного слота фиксирована — 30 минут. daysOfWeek: 1=Пн..7=Вс. Доступно только для роли admin.
// @Tags         Schedules
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        roomId  path      string                     true  "UUID переговорки"
// @Param        body    body      dto.CreateScheduleRequest  true  "Параметры расписания"
// @Success      201     {object}  dto.CreateScheduleResponse
// @Failure      400     {object}  dto.ErrorResponse  "Неверный запрос (в т.ч. недопустимые значения daysOfWeek)"
// @Failure      401     {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403     {object}  dto.ErrorResponse  "Доступ запрещён (требуется роль admin)"
// @Failure      404     {object}  dto.ErrorResponse  "Переговорка не найдена"
// @Failure      409     {object}  dto.ErrorResponse  "Расписание уже существует и не может быть изменено"
// @Failure      500     {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /rooms/{roomId}/schedule/create [post]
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
