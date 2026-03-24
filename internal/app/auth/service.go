package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Fixed UUIDs for dummy login
var (
	AdminUserID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	RegularUserID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)

type Service struct {
	jwtSecret []byte
}

func NewService(jwtSecret string) *Service {
	return &Service{jwtSecret: []byte(jwtSecret)}
}

func (s *Service) DummyLogin(_ context.Context, role string) (string, error) {
	var userID uuid.UUID
	switch role {
	case "admin":
		userID = AdminUserID
	case "user":
		userID = RegularUserID
	default:
		return "", fmt.Errorf("invalid role")
	}
	return s.IssueToken(userID, role)
}

// IssueToken creates a signed JWT for the given user. Used by both DummyLogin and the real Login flow.
func (s *Service) IssueToken(userID uuid.UUID, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *Service) ParseToken(tokenStr string) (uuid.UUID, string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, "", fmt.Errorf("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("invalid claims")
	}
	userIDStr, _ := claims["user_id"].(string)
	role, _ := claims["role"].(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("invalid user_id")
	}
	return userID, role, nil
}
