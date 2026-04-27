package handler

import (
	"net/http"

	"go.uber.org/zap"

	"weather-users-api/internal/domain"
)

type AuthHandler struct {
	svc domain.AuthService
	log *zap.Logger
}

type refreshInput struct {
	RefreshToken string `json:"refresh_token"`
}

type restoreInput struct {
	UserID  string `json:"user_id"`
	IsAdmin bool   `json:"is_admin"`
}

func NewAuthHandler(svc domain.AuthService, log *zap.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, log: log}
}

// Register godoc
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param input body domain.RegisterInput true "Register input"
// @Success 201 {object} domain.User
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in domain.RegisterInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, h.log, err)
		return
	}

	user, err := h.svc.Register(r.Context(), in)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

// Login godoc
// @Summary Authenticate user and return tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param input body domain.LoginInput true "Login input"
// @Success 200 {object} domain.AuthTokens
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in domain.LoginInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, h.log, err)
		return
	}

	tokens, err := h.svc.Login(r.Context(), in)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, tokens)
}

// Refresh godoc
// @Summary Refresh auth tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param input body refreshInput true "Refresh token"
// @Success 200 {object} domain.AuthTokens
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, h.log, err)
		return
	}

	tokens, err := h.svc.Refresh(r.Context(), in.RefreshToken)
	if err != nil {
		writeError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, tokens)
}

// Restore godoc
// @Summary Restore a deleted user (admin only)
// @Tags admin
// @Accept json
// @Produce json
// @Param input body restoreInput true "Restore input"
// @Success 204
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/restore [post]
func (h *AuthHandler) Restore(w http.ResponseWriter, r *http.Request) {
	var in restoreInput
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, h.log, err)
		return
	}

	if err := h.svc.RestoreUser(r.Context(), in.UserID, in.IsAdmin); err != nil {
		writeError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
