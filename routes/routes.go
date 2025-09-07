package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/diagnosis/todo-hello/repo"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRoutes(store *repo.Store) *chi.Mux {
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
func HandleCreate(store *repo.Store) http.HandlerFunc {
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
		created := store.Create(in.Title, in.Description)
		w.Header().Set("Location", "/tasks/"+strconv.FormatInt(created.ID, 10)) // nice REST touch
		writeJSON(w, http.StatusCreated, created)

	}
}
func HandleListTasks(store *repo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ?done=true|false (optional)
		q := r.URL.Query().Get("done")
		if q == "" {
			// no filter => list all
			writeJSON(w, http.StatusOK, map[string]any{"tasks": store.List(nil)})
			return
		}

		want, err := strconv.ParseBool(q)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "done must be true or false")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tasks": store.List(&want)})
	}
}
func HandleGet(store *repo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		task, ok := store.Get(id)
		if !ok {
			writeErr(w, http.StatusNotFound, "could not find the task")
			return
		}
		writeJSON(w, http.StatusOK, task)
	}
}
func HandleUpdate(store *repo.Store) http.HandlerFunc {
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
		updated, ok := store.Update(id, in.Title, in.Description, in.Done)
		if !ok {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, updated)
	}
}
func HandleDelete(store *repo.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}
		if ok := store.Delete(id); !ok {
			writeErr(w, http.StatusNotFound, "not found")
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
