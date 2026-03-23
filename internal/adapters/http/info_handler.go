package http

import (
	"net/http"

	"github.com/room-booking/internal/dto"
)

// handleInfo возвращает статус сервиса.
//
// @Summary      Health check
// @Description  Возвращает 200 OK на любой запрос. Используется для проверки доступности сервиса.
// @Tags         System
// @Produce      json
// @Success      200  {object}  dto.InfoResponse
// @Router       /_info [get]
func (h *Handler) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, dto.InfoResponse{Status: "ok"})
}
