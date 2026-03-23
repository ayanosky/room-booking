package http

import (
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

// handleListSlots возвращает доступные слоты переговорки на дату.
//
// @Summary      Доступные слоты переговорки на дату
// @Description  Возвращает слоты, не занятые активной бронью, для указанной переговорки на указанную дату. Самый нагруженный эндпоинт (SLI времени ответа — 200 мс). Если у переговорки нет расписания или дата не входит в расписание — возвращается пустой список.
// @Tags         Slots
// @Produce      json
// @Security     BearerAuth
// @Param        roomId  path      string  true  "UUID переговорки"
// @Param        date    query     string  true  "Дата в формате YYYY-MM-DD (например: 2024-06-10). Обязательный параметр; при отсутствии — 400."
// @Success      200     {object}  dto.ListSlotsResponse  "Список доступных слотов. Пустой список, если нет расписания или слотов на дату."
// @Failure      400     {object}  dto.ErrorResponse      "Отсутствует или некорректен параметр date"
// @Failure      401     {object}  dto.ErrorResponse      "Не авторизован"
// @Failure      404     {object}  dto.ErrorResponse      "Переговорка не найдена"
// @Failure      500     {object}  dto.ErrorResponse      "Внутренняя ошибка сервера"
// @Router       /rooms/{roomId}/slots/list [get]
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
