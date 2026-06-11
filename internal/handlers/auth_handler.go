package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/yourorg/goapi/internal/dto"
	"github.com/yourorg/goapi/internal/services"
	"github.com/yourorg/goapi/pkg/response"
	"go.uber.org/zap"
)

type AuthHandler struct {
	users services.UserService
	log   *zap.Logger
}

func NewAuthHandler(users services.UserService, log *zap.Logger) *AuthHandler {
	return &AuthHandler{users: users, log: log}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Email == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email and password are required")
		return
	}
	if len(req.Password) < 8 || !strings.Contains(req.Email, "@") {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Provide a valid email and password with at least 8 characters")
		return
	}

	auth, err := h.users.Register(r.Context(), req)
	if errors.Is(err, services.ErrEmailTaken) {
		response.Error(w, http.StatusConflict, "EMAIL_TAKEN", "Email already registered")
		return
	}
	if err != nil {
		h.log.Error("register failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not register user")
		return
	}
	response.JSON(w, http.StatusCreated, "User registered", auth)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	auth, err := h.users.Login(r.Context(), req)
	if errors.Is(err, services.ErrInvalidCreds) {
		response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid credentials")
		return
	}
	if err != nil {
		h.log.Error("login failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not log in")
		return
	}
	response.JSON(w, http.StatusOK, "Logged in", auth)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	auth, err := h.users.Refresh(r.Context(), req)
	if errors.Is(err, services.ErrInvalidCreds) || errors.Is(err, services.ErrUserNotFound) {
		response.Error(w, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid refresh token")
		return
	}
	if err != nil {
		h.log.Error("refresh failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Could not refresh token")
		return
	}
	response.JSON(w, http.StatusOK, "Token refreshed", auth)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON body")
		return false
	}
	return true
}
