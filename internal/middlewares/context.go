package middlewares

import (
	"context"
	"net/http"

	"github.com/yourorg/goapi/internal/models"
)

type contextKey string

const (
	userIDKey   contextKey = "user_id"
	userRoleKey contextKey = "user_role"
)

func WithUser(next http.Handler, id string, role models.Role) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), userIDKey, id)
		ctx = context.WithValue(ctx, userRoleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserID(r *http.Request) string {
	value, _ := r.Context().Value(userIDKey).(string)
	return value
}

func UserRole(r *http.Request) models.Role {
	value, _ := r.Context().Value(userRoleKey).(models.Role)
	return value
}
