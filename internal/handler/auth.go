package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"todo-api/internal/domain"
	"todo-api/internal/service"
	"todo-api/pkg/httputil"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Basic validation
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || len(req.Password) < 6 {
		httputil.ErrorResponse(w, http.StatusBadRequest, "email and password (>=6 chars) required")
		return
	}

	user, err := h.authService.Register(r.Context(), req)
	if err != nil {
		switch err {
		case domain.ErrUserExists:
			httputil.ErrorResponse(w, http.StatusConflict, "email already registered")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "registration failed")
		}
		return
	}

	response := user.ToResponse()
	httputil.JSONResponse(w, http.StatusCreated, response)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	tokens, err := h.authService.Login(r.Context(), req)
	if err != nil {
		switch err {
		case domain.ErrInvalidCredentials:
			httputil.ErrorResponse(w, http.StatusUnauthorized, "invalid credentials")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "login failed")
		}
		return
	}

	// Set refresh token as HTTP-only cookie
	httputil.SetRefreshTokenCookie(w, tokens.RefreshToken)

	// Return access token
	httputil.JSONResponse(w, http.StatusOK, map[string]string{
		"access_token": tokens.AccessToken,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		httputil.ErrorResponse(w, http.StatusUnauthorized, "missing refresh token")
		return
	}

	tokens, err := h.authService.RefreshToken(r.Context(), cookie.Value)
	if err != nil {
		switch err {
		case domain.ErrTokenInvalid, domain.ErrTokenExpired:
			httputil.ErrorResponse(w, http.StatusUnauthorized, "invalid refresh token")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "token refresh failed")
		}
		return
	}

	// Set new refresh token cookie
	httputil.SetRefreshTokenCookie(w, tokens.RefreshToken)

	// Return new access token
	httputil.JSONResponse(w, http.StatusOK, map[string]string{
		"access_token": tokens.AccessToken,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err == nil {
		// Try to revoke the token
		_ = h.authService.Logout(r.Context(), cookie.Value)
	}

	// Clear refresh token cookie
	httputil.ClearRefreshTokenCookie(w)
	w.WriteHeader(http.StatusNoContent)
}