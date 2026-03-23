package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/room-booking/internal/app/auth"
	"github.com/room-booking/internal/dto"
	"github.com/room-booking/internal/ports/in"
	"github.com/google/uuid"
)

// Handler wires together all HTTP handlers for the booking service.
type Handler struct {
	authSvc     *auth.Service
	userSvc     in.UserService
	roomSvc     in.RoomService
	scheduleSvc in.ScheduleService
	slotSvc     in.SlotService
	bookingSvc  in.BookingService
}

func NewHandler(
	authSvc *auth.Service,
	userSvc in.UserService,
	roomSvc in.RoomService,
	scheduleSvc in.ScheduleService,
	slotSvc in.SlotService,
	bookingSvc in.BookingService,
) *Handler {
	return &Handler{
		authSvc:     authSvc,
		userSvc:     userSvc,
		roomSvc:     roomSvc,
		scheduleSvc: scheduleSvc,
		slotSvc:     slotSvc,
		bookingSvc:  bookingSvc,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	authed := authMiddleware(h.authSvc)
	admin := func(fn http.HandlerFunc) http.Handler { return authed(http.HandlerFunc(requireRole("admin", fn))) }
	user  := func(fn http.HandlerFunc) http.Handler { return authed(http.HandlerFunc(requireRole("user", fn))) }

	// Info
	mux.HandleFunc("/_info", h.handleInfo)

	// Auth (no authentication required)
	mux.HandleFunc("POST /dummyLogin", h.handleDummyLogin)
	mux.HandleFunc("POST /register",   h.handleRegister)
	mux.HandleFunc("POST /login",      h.handleLogin)

	// Rooms
	mux.Handle("GET /rooms/list",   authed(http.HandlerFunc(h.handleListRooms)))
	mux.Handle("POST /rooms/create", admin(h.handleCreateRoom))

	// Schedules
	mux.Handle("POST /rooms/{roomId}/schedule/create", admin(h.handleCreateSchedule))

	// Slots
	mux.Handle("GET /rooms/{roomId}/slots/list", authed(http.HandlerFunc(h.handleListSlots)))

	// Bookings
	mux.Handle("POST /bookings/create",             user(h.handleCreateBooking))
	mux.Handle("GET /bookings/list",               admin(h.handleListAllBookings))
	mux.Handle("GET /bookings/my",                  user(h.handleMyBookings))
	mux.Handle("POST /bookings/{bookingId}/cancel", user(h.handleCancelBooking))
}

// ── Shared helpers ────────────────────────────────────────────────────────────

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func parsePagination(w http.ResponseWriter, r *http.Request) (page, pageSize int, ok bool) {
	page, pageSize = 1, 20
	if p := r.URL.Query().Get("page"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil || v < 1 {
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid page parameter")
			return 0, 0, false
		}
		page = v
	}
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		v, err := strconv.Atoi(ps)
		if err != nil || v < 1 || v > 100 {
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "pageSize must be between 1 and 100")
			return 0, 0, false
		}
		pageSize = v
	}
	return page, pageSize, true
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, dto.NewErrorResponse(code, message))
}
