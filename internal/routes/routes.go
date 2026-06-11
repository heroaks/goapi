package routes

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jmoiron/sqlx"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	goredis "github.com/redis/go-redis/v9"
	"github.com/yourorg/goapi/internal/config"
	"github.com/yourorg/goapi/internal/handlers"
	"github.com/yourorg/goapi/internal/middlewares"
	"github.com/yourorg/goapi/internal/models"
	"github.com/yourorg/goapi/internal/repositories"
	"github.com/yourorg/goapi/internal/services"
	"go.uber.org/zap"
)

func Setup(cfg *config.Config, db *sqlx.DB, rdb *goredis.Client, log *zap.Logger) http.Handler {
	userRepo := repositories.NewUserRepository(db)
	userSvc := services.NewUserService(userRepo, cfg.JWT)

	authHandler := handlers.NewAuthHandler(userSvc, log)
	userHandler := handlers.NewUserHandler(userSvc, log)
	healthHandler := handlers.NewHealthHandler(db, rdb)

	r := chi.NewRouter()
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RealIP)
	r.Use(middlewares.RequestID)
	r.Use(middlewares.Logger(log))
	r.Use(middlewares.SecureHeaders)
	r.Use(middlewares.Metrics)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(httprate.LimitByIP(100, time.Minute))

	r.Get("/health", healthHandler.Live)
	r.Get("/ready", healthHandler.Ready)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/api/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(httprate.LimitByIP(10, time.Minute))
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
			r.Post("/auth/refresh", authHandler.Refresh)
		})

		r.Group(func(r chi.Router) {
			r.Use(middlewares.Authenticate(cfg.JWT))

			r.Get("/users/{id}", userHandler.GetByID)
			r.Put("/users/{id}", userHandler.Update)
			r.Delete("/users/{id}", userHandler.Delete)

			r.Group(func(r chi.Router) {
				r.Use(middlewares.RequireRole(models.RoleAdmin))
				r.Get("/users", userHandler.List)
			})
		})
	})

	return r
}
