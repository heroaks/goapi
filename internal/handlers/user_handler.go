package handlers

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/yourorg/goapi/internal/dto"
	"github.com/yourorg/goapi/internal/middlewares"
	"github.com/yourorg/goapi/internal/services"
	"github.com/yourorg/goapi/pkg/response"
	"go.uber.org/zap"
)

type UserHandler struct {
	users services.UserService
	log   *zap.Logger
}

func NewUserHandler(users services.UserService, log *zap.Logger) *UserHandler {
	return &UserHandler{users: users, log: log}
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	user, err := h.users.GetByID(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, services.ErrUserNotFound) {
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		h.log.Error("get user failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not fetch user")
		return
	}
	response.JSON(w, http.StatusOK, "User fetched", user)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateUserRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := h.users.Update(r.Context(), chi.URLParam(r, "id"), req, middlewares.UserID(r))
	if errors.Is(err, services.ErrForbidden) {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Forbidden")
		return
	}
	if errors.Is(err, services.ErrUserNotFound) {
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		h.log.Error("update user failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not update user")
		return
	}
	response.JSON(w, http.StatusOK, "User updated", user)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.users.Delete(r.Context(), chi.URLParam(r, "id"), middlewares.UserID(r), middlewares.UserRole(r))
	if errors.Is(err, services.ErrForbidden) {
		response.Error(w, http.StatusForbidden, "FORBIDDEN", "Forbidden")
		return
	}
	if errors.Is(err, services.ErrUserNotFound) {
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		h.log.Error("delete user failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not delete user")
		return
	}
	response.JSON(w, http.StatusOK, "User deleted", nil)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)
	users, total, err := h.users.List(r.Context(), page, pageSize)
	if err != nil {
		h.log.Error("list users failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not list users")
		return
	}
	meta := map[string]any{
		"page":        page,
		"page_size":   pageSize,
		"total_items": total,
		"total_pages": int(math.Ceil(float64(total) / float64(pageSize))),
	}
	response.Paginated(w, http.StatusOK, "Users fetched", users, meta)
}

func queryInt(r *http.Request, key string, fallback int) int {
	value, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return fallback
	}
	return value
}
