package http

import (
	"net/http"

	"github.com/room-booking/internal/dto"
)

func (h *Handler) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, dto.InfoResponse{Status: "ok"})
}
