package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

// handleCreateBooking создаёт бронь на слот.
//
// @Summary      Создать бронь
// @Description  Создаёт бронь на указанный слот от имени текущего пользователя (user_id берётся из JWT, не из тела запроса). Нельзя забронировать слот в прошлом — возвращается 400. Доступно только для роли user.
// @Tags         Bookings
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.CreateBookingRequest  true  "Данные бронирования"
// @Success      201   {object}  dto.CreateBookingResponse
// @Failure      400   {object}  dto.ErrorResponse  "Неверный запрос или слот в прошлом"
// @Failure      401   {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403   {object}  dto.ErrorResponse  "Доступ запрещён (бронирование доступно только роли user)"
// @Failure      404   {object}  dto.ErrorResponse  "Слот не найден"
// @Failure      409   {object}  dto.ErrorResponse  "Слот уже занят"
// @Failure      500   {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /bookings/create [post]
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

// handleListAllBookings возвращает все брони с пагинацией.
//
// @Summary      Список всех броней
// @Description  Возвращает все брони системы с поддержкой пагинации. page и pageSize опциональны; по умолчанию page=1, pageSize=20, максимум pageSize=100. Доступно только для роли admin.
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int  false  "Номер страницы, начиная с 1 (по умолчанию 1)"          minimum(1)
// @Param        pageSize  query     int  false  "Размер страницы (по умолчанию 20, максимум 100)"  minimum(1)  maximum(100)
// @Success      200       {object}  dto.ListBookingsResponse
// @Failure      400       {object}  dto.ErrorResponse  "Некорректные параметры пагинации"
// @Failure      401       {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403       {object}  dto.ErrorResponse  "Доступ запрещён (только для роли admin)"
// @Failure      500       {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /bookings/list [get]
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

// handleMyBookings возвращает брони текущего пользователя.
//
// @Summary      Мои брони
// @Description  Возвращает брони текущего пользователя (user_id из JWT). Включаются только брони на будущие слоты (start >= now); прошедшие не возвращаются. Доступно только для роли user.
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.MyBookingsResponse
// @Failure      401  {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403  {object}  dto.ErrorResponse  "Доступ запрещён (только для роли user)"
// @Failure      500  {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /bookings/my [get]
func (h *Handler) handleMyBookings(w http.ResponseWriter, r *http.Request) {
	userID, _ := getUserFromCtx(r)
	bookings, err := h.bookingSvc.ListMyBookings(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.MyBookingsResponse{Bookings: dto.BookingsFromDomain(bookings)})
}

// handleCancelBooking отменяет бронь.
//
// @Summary      Отменить бронь
// @Description  Отменяет бронь текущего пользователя. Операция идемпотентна: повторный вызов на уже отменённой брони возвращает 200 с актуальным состоянием. Нельзя отменить чужую бронь — 403. Доступно только для роли user.
// @Tags         Bookings
// @Produce      json
// @Security     BearerAuth
// @Param        bookingId  path      string  true  "UUID брони"
// @Success      200        {object}  dto.CancelBookingResponse
// @Failure      401        {object}  dto.ErrorResponse  "Не авторизован"
// @Failure      403        {object}  dto.ErrorResponse  "Нельзя отменить чужую бронь или роль не user"
// @Failure      404        {object}  dto.ErrorResponse  "Бронь не найдена"
// @Failure      500        {object}  dto.ErrorResponse  "Внутренняя ошибка сервера"
// @Router       /bookings/{bookingId}/cancel [post]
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
