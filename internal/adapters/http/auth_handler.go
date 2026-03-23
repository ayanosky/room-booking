package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

// handleDummyLogin выдаёт тестовый JWT по роли.
//
// @Summary      Получить тестовый JWT по роли
// @Description  Выдаёт тестовый JWT для указанной роли (admin / user). Для каждой роли возвращается фиксированный UUID пользователя.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.DummyLoginRequest  true  "Роль пользователя"
// @Success      200   {object}  dto.TokenResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /dummyLogin [post]
func (h *Handler) handleDummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.DummyLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	if req.Role != "admin" && req.Role != "user" {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "role must be admin or user")
		return
	}
	token, err := h.authSvc.DummyLogin(r.Context(), req.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}

// handleRegister регистрирует нового пользователя.
//
// @Summary      Регистрация пользователя
// @Description  Создаёт нового пользователя с указанными email, паролем и ролью. Доступен без авторизации.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.RegisterRequest  true  "Данные нового пользователя"
// @Success      201   {object}  dto.RegisterResponse
// @Failure      400   {object}  dto.ErrorResponse  "Невалидный запрос или email уже занят"
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /register [post]
func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	user, err := h.userSvc.Register(r.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailTaken):
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "email already taken")
		case errors.Is(err, domain.ErrInvalidRequest):
			writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, dto.RegisterResponse{User: dto.UserFromDomain(*user)})
}

// handleLogin авторизует пользователя по email и паролю.
//
// @Summary      Авторизация по email и паролю
// @Description  Проверяет email и пароль, возвращает JWT токен. Доступен без авторизации.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Учётные данные"
// @Success      200   {object}  dto.TokenResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      401   {object}  dto.ErrorResponse  "Неверный email или пароль"
// @Failure      500   {object}  dto.ErrorResponse
// @Router       /login [post]
func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, dto.ErrCodeInvalidRequest, "invalid request body")
		return
	}
	token, err := h.userSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeError(w, http.StatusUnauthorized, dto.ErrCodeUnauthorized, "invalid email or password")
		default:
			writeError(w, http.StatusInternalServerError, dto.ErrCodeInternalError, "internal server error")
		}
		return
	}
	writeJSON(w, http.StatusOK, dto.TokenResponse{Token: token})
}
