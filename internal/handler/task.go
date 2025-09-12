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

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())

	var req domain.TaskCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		httputil.ErrorResponse(w, http.StatusBadRequest, "title is required")
		return
	}

	task, err := h.taskService.CreateTask(r.Context(), userID, req)
	if err != nil {
		switch err {
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "cannot assign to other users")
		case domain.ErrUserNotFound:
			httputil.ErrorResponse(w, http.StatusBadRequest, "assignee not found")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task creation failed")
		}
		return
	}

	w.Header().Set("Location", "/tasks/"+strconv.FormatInt(task.ID, 10))
	httputil.JSONResponse(w, http.StatusCreated, task)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	task, err := h.taskService.GetTask(r.Context(), taskID)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "failed to get task")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	filter := domain.TaskFilter{}

	// Parse query parameters
	if doneStr := r.URL.Query().Get("done"); doneStr != "" {
		done, err := strconv.ParseBool(doneStr)
		if err != nil {
			httputil.ErrorResponse(w, http.StatusBadRequest, "invalid done parameter")
			return
		}
		filter.Done = &done
	}

	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		status := domain.TaskStatus(statusStr)
		if !status.IsValid() {
			httputil.ErrorResponse(w, http.StatusBadRequest, "invalid status parameter")
			return
		}
		filter.Status = &status
	}

	tasks, err := h.taskService.ListTasks(r.Context(), filter)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusInternalServerError, "failed to list tasks")
		return
	}

	httputil.JSONResponse(w, http.StatusOK, map[string][]*domain.Task{
		"tasks": tasks,
	})
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var req domain.TaskUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.taskService.UpdateTask(r.Context(), userID, taskID, req)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to update this task")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task update failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) AssignTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var req struct {
		AssigneeID int64 `json:"assignee_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.taskService.AssignTask(r.Context(), userID, taskID, req.AssigneeID)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrUserNotFound:
			httputil.ErrorResponse(w, http.StatusBadRequest, "assignee not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to assign tasks")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task assignment failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) TransitionTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status := domain.TaskStatus(req.Status)
	if !status.IsValid() {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid status")
		return
	}

	task, err := h.taskService.TransitionTask(r.Context(), userID, taskID, status)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized for this transition")
		case domain.ErrTaskInvalidStatus:
			httputil.ErrorResponse(w, http.StatusBadRequest, "invalid status transition")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task transition failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) ApproveTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	task, err := h.taskService.ApproveTask(r.Context(), userID, taskID)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to approve tasks")
		case domain.ErrTaskInvalidStatus:
			httputil.ErrorResponse(w, http.StatusBadRequest, "task must be completed before approval")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task approval failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) RejectTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	task, err := h.taskService.RejectTask(r.Context(), userID, taskID)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to reject tasks")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task rejection failed")
		}
		return
	}

	httputil.JSONResponse(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserIDFromContext(r.Context())
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.ErrorResponse(w, http.StatusBadRequest, "invalid task ID")
		return
	}

	err = h.taskService.DeleteTask(r.Context(), userID, taskID)
	if err != nil {
		switch err {
		case domain.ErrNotFound:
			httputil.ErrorResponse(w, http.StatusNotFound, "task not found")
		case domain.ErrForbidden:
			httputil.ErrorResponse(w, http.StatusForbidden, "not authorized to delete this task")
		default:
			httputil.ErrorResponse(w, http.StatusInternalServerError, "task deletion failed")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}