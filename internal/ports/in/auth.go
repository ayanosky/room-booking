package in

import (
	"context"

	"github.com/room-booking/internal/domain"
)

type AuthService interface {
	DummyLogin(ctx context.Context, role string) (string, error)
}

type UserService interface {
	Register(ctx context.Context, email, password, role string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}
