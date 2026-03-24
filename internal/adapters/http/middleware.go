package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/room-booking/internal/app/auth"
	"github.com/room-booking/internal/dto"
)

type contextKey string

const (
	ctxUserID contextKey = "user_id"
	ctxRole   contextKey = "role"
)

func getUserFromCtx(r *http.Request) (uuid.UUID, string) {
	userID, _ := r.Context().Value(ctxUserID).(uuid.UUID)
	role, _ := r.Context().Value(ctxRole).(string)
	return userID, role
}

func authMiddleware(authSvc *auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				writeError(w, http.StatusUnauthorized, dto.ErrCodeUnauthorized, "unauthorized")
				return
			}
			token := strings.TrimPrefix(header, "Bearer ")
			userID, role, err := authSvc.ParseToken(token)
			if err != nil {
				writeError(w, http.StatusUnauthorized, dto.ErrCodeUnauthorized, "unauthorized")
				return
			}
			ctx := context.WithValue(r.Context(), ctxUserID, userID)
			ctx = context.WithValue(ctx, ctxRole, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, userRole := getUserFromCtx(r)
		if userRole != role {
			writeError(w, http.StatusForbidden, dto.ErrCodeForbidden, "forbidden")
			return
		}
		next(w, r)
	}
}
