package routes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/diagnosis/todo-hello/repo/task"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRoutes(store task.TaskRepo) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Logger)
	r.Get("/healthz", HandleHealthCheck())
	r.Post("/tasks", HandleCreate(store))
	r.Get("/tasks", HandleListTasks(store))
	r.Get("/tasks/{id}", HandleGet(store))
	r.Patch("/tasks/{id}", HandleUpdate(store))
	r.Delete("/tasks/{id}", HandleDelete(store))
	return r
}
func HandleHealthCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := map[string]any{"status": "ok"}
		writeJSON(w, http.StatusOK, status)
	}
}
func HandleCreate(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title       string `json:"title"`
			Description string `json:"description,omitempty"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		if in.Title == "" {
			writeErr(w, http.StatusBadRequest, "title is required")
			return
		}
		created, err := store.Create(in.Title, in.Description)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "could not create task")
			return
		}
		w.Header().Set("Location", "/tasks/"+strconv.FormatInt(created.ID, 10)) // nice REST touch
		writeJSON(w, http.StatusCreated, created)

	}
}
func HandleListTasks(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("done")
		if q == "" {
			list, err := store.List(nil)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "list failed")
				return // <-- add this
			}
			writeJSON(w, http.StatusOK, map[string]any{"tasks": list})
			return
		}

		want, err := strconv.ParseBool(q)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "done must be true or false")
			return
		}
		list, err := store.List(&want)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "list failed")
			return // <-- add this
		}
		writeJSON(w, http.StatusOK, map[string]any{"tasks": list})
	}
}
func HandleGet(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		t, err := store.Get(id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else {
				writeErr(w, http.StatusInternalServerError, "get failed")
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}
func HandleUpdate(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		var in struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Done        bool   `json:"done"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err = dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "bad json")
			return
		}
		u, err := store.Update(id, in.Title, in.Description, in.Done)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else {
				writeErr(w, http.StatusInternalServerError, "update failed")
			}
			return
		}
		writeJSON(w, http.StatusOK, u)
	}
}
func HandleDelete(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		if err := store.Delete(id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else {
				writeErr(w, http.StatusInternalServerError, "delete failed")
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
