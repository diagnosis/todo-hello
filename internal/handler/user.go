package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-api/internal/domain"
	"todo-api/internal/service"
	"todo-api/pkg/httputil"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())

	user, err := h.userService.GetUser(r.Context(), userID)
	if err != nil {
		switch err {
		case domain.ErrUserNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "user not found")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "failed to get user")
		}
		return
	}

	response := user.ToResponse()
	httputil.JSONResponse(w, http.StatusOK, response)
}

func (h *UserHandler) SetUserRole(w http.ResponseWriter, r *http.Request) {
	adminID := httputil.GetUserIDFromContext(r.Context())
	userID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	role := domain.Role(req.Role)
	if !role.IsValid() {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid role")
		return
	}

	err = h.userService.SetUserRole(r.Context(), adminID, userID, role)
	if err != nil {
		switch err {
		case domain.ErrUserNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "user not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to set roles")
		case domain.ErrInvalidRole:
			httputil.ErrorResponse(w, http.StatusBadRequest, "invalid role")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "role update failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"ok":   true,
		"id":   userID,
		"role": role,
	})
}