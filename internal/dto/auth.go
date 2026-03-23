package dto

import (
	"time"

	"github.com/room-booking/internal/domain"
)

// TokenResponse содержит JWT токен.
type TokenResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// DummyLoginRequest — запрос на получение тестового токена.
type DummyLoginRequest struct {
	Role string `json:"role" example:"user" enums:"admin,user"`
}

// RegisterRequest — запрос на регистрацию нового пользователя.
type RegisterRequest struct {
	Email    string `json:"email"    example:"alice@example.com"`
	Password string `json:"password" example:"password123"`
	Role     string `json:"role"     example:"user" enums:"admin,user"`
}

// RegisterResponse — ответ после успешной регистрации.
type RegisterResponse struct {
	User User `json:"user"`
}

// LoginRequest — запрос на авторизацию по email и паролю.
type LoginRequest struct {
	Email    string `json:"email"    example:"alice@example.com"`
	Password string `json:"password" example:"password123"`
}

// User — данные пользователя.
type User struct {
	ID        string     `json:"id"        example:"00000000-0000-0000-0000-000000000002"`
	Email     string     `json:"email"     example:"alice@example.com"`
	Role      string     `json:"role"      example:"user" enums:"admin,user"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

func UserFromDomain(u domain.User) User {
	return User{
		ID:        u.ID.String(),
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: &u.CreatedAt,
	}
}
