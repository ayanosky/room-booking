package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/room-booking/internal/domain"
	"github.com/room-booking/internal/dto"
)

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
