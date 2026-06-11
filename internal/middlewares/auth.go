package middlewares

import (
	"net/http"
	"strings"

	"github.com/yourorg/goapi/internal/config"
	"github.com/yourorg/goapi/internal/models"
	pkgjwt "github.com/yourorg/goapi/pkg/jwt"
	"github.com/yourorg/goapi/pkg/response"
)

func Authenticate(cfg config.JWTConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing bearer token")
				return
			}

			claims, err := pkgjwt.Validate(strings.TrimPrefix(header, "Bearer "), cfg.Secret)
			if err != nil || claims.Type != "access" {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token")
				return
			}

			WithUser(next, claims.UserID, models.Role(claims.Role)).ServeHTTP(w, r)
		})
	}
}

func RequireRole(role models.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if UserRole(r) != role {
				response.Error(w, http.StatusForbidden, "FORBIDDEN", "Forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
