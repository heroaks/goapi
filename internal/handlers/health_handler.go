package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	goredis "github.com/redis/go-redis/v9"
	"github.com/yourorg/goapi/pkg/response"
)

type HealthHandler struct {
	db  *sqlx.DB
	rdb *goredis.Client
}

func NewHealthHandler(db *sqlx.DB, rdb *goredis.Client) *HealthHandler {
	return &HealthHandler{db: db, rdb: rdb}
}

func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, "OK", map[string]string{"status": "live"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database unavailable")
		return
	}
	if err := h.rdb.Ping(ctx).Err(); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "REDIS_UNAVAILABLE", "Redis unavailable")
		return
	}
	response.JSON(w, http.StatusOK, "Ready", map[string]string{"status": "ready"})
}
