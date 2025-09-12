package routes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/diagnosis/todo-hello/pkg/models"
	"github.com/diagnosis/todo-hello/pkg/repo"
	"github.com/diagnosis/todo-hello/pkg/repo/task"
	"github.com/diagnosis/todo-hello/pkg/repo/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

var Env string = "dev"

func SetupRoutes(store repo.Deps) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Logger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", HandleHealthCheck())

	// auth
	r.Post("/users/register", HandleRegister(store.Users))
	r.Post("/users/login", HandleLogin(store.Users, store.Refresh))
	r.Post("/users/refresh", HandleRefresh(store.Users, store.Refresh))
	r.Post("/users/logout", HandleLogout(store.Refresh))

	// public task reads
	r.Get("/tasks", HandleListTasks(store.Tasks))
	r.Get("/tasks/{id}", HandleGet(store.Tasks))

	// authed task writes / transitions
	r.Group(func(pr chi.Router) {
		pr.Use(AuthMiddleware)
		pr.Get("/user/me", HandleMe(store.Users))
		pr.Post("/tasks", HandleCreate(store.Tasks, store.Users))
		pr.Patch("/tasks/{id}", HandleUpdate(store.Tasks, store.Users))                // content only
		pr.Patch("/tasks/{id}/assign", HandleAssign(store.Tasks, store.Users))         // admin
		pr.Patch("/tasks/{id}/transition", HandleTransition(store.Tasks, store.Users)) // done/pending/in_progress by rules
		pr.Post("/tasks/{id}/approve", HandleApprove(store.Tasks, store.Users))        // admin
		pr.Post("/tasks/{id}/reject", HandleReject(store.Tasks, store.Users))          // admin
		pr.Post("/users/{id}/role", HandleSetRole(store.Users))
		pr.Delete("/tasks/{id}", HandleDelete(store.Tasks, store.Users))
	})

	return r
}
func HandleHealthCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := map[string]any{"status": "ok"}
		writeJSON(w, http.StatusOK, status)
	}
}

func HandleMe(users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := UserIDFromCtx(r)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}
		u, err := users.GetUserByID(uid)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusUnauthorized, "no user")
				return
			}
			writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "failed"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":    u.ID,
			"email": u.Email,
			"role":  u.Role,
		})

	}
}

func HandleCreate(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title       string `json:"title"`
			Description string `json:"description,omitempty"`
			AssigneeID  *int64 `json:"assignee_id,omitempty"` // allow admin to assign
		}

		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, errOrGeneric(err, "invalid json"))
			return
		}
		// OPTIONAL: ensure single JSON object only
		// if dec.More() { writeErr(w, http.StatusBadRequest, "unexpected extra data"); return }

		if in.Title == "" {
			writeErr(w, http.StatusBadRequest, "title is required")
			return
		}

		uid, ok := UserIDFromCtx(r)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		actor, err := users.GetUserByID(uid)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "unable to get user"))
			return
		}

		created, err := tasks.Create(actor, in.AssigneeID, in.Title, in.Description)
		if err != nil {
			// map RBAC error to 403
			if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "not allowed to assign others")
				return
			}
			writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "could not create task"))
			return
		}

		w.Header().Set("Location", "/tasks/"+strconv.FormatInt(created.ID, 10))
		writeJSON(w, http.StatusCreated, created)
	}
}
func HandleListTasks(store task.TaskRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("done")
		if q == "" {
			list, err := store.List(nil)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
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
			return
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
func HandleUpdate(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		var in struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, errOrGeneric(err, "bad json"))
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}
		t, err := tasks.UpdateContent(actor, id, in.Title, in.Description)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "update failed"))
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}

func HandleAssign(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		var in struct {
			AssigneeID int64 `json:"assignee_id"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, errOrGeneric(err, "bad json"))
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		t, err := tasks.Assign(actor, id, in.AssigneeID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "assign failed"))
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}

func HandleTransition(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		var in struct {
			Status string `json:"status"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, errOrGeneric(err, "bad json"))
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		next := models.TaskStatus(in.Status)
		t, err := tasks.Transition(actor, id, next)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusBadRequest, errOrGeneric(err, "invalid transition"))
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}
func HandleApprove(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		t, err := tasks.Approve(actor, id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found or not done")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "approve failed"))
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}

func HandleReject(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		t, err := tasks.Reject(actor, id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "reject failed"))
			}
			return
		}
		writeJSON(w, http.StatusOK, t)
	}
}
func HandleDelete(tasks task.TaskRepo, users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		actor, ok := actorFromRequest(r, users)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "no user")
			return
		}

		if err := tasks.Delete(actor, id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "not found")
			} else if errors.Is(err, task.ErrForbidden) {
				writeErr(w, http.StatusForbidden, "forbidden")
			} else {
				writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "delete failed"))
			}
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
func HandleSetRole(users user.UserRepo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromRequest(r, users)
		if !ok || actor.Role != models.RoleAdmin {
			writeErr(w, http.StatusForbidden, "forbidden")
			return
		}

		// Parse user id
		uidStr := chi.URLParam(r, "id")
		uid, err := strconv.ParseInt(uidStr, 10, 64)
		if err != nil || uid <= 0 {
			writeErr(w, http.StatusBadRequest, "bad id")
			return
		}

		// Parse body
		var in struct {
			Role string `json:"role"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}

		// Validate role
		role := models.Role(in.Role)
		if role != models.RoleAdmin && role != models.RoleUser {
			writeErr(w, http.StatusBadRequest, "role must be 'admin' or 'user'")
			return
		}

		// Update
		if err := users.SetRole(uid, role); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeErr(w, http.StatusNotFound, "user not found")
				return
			}
			writeErr(w, http.StatusInternalServerError, errOrGeneric(err, "update failed"))
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": uid, "role": role})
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
func errOrGeneric(err error, generic string) string {
	if Env == "dev" {
		return err.Error()
	}
	return generic
}
func actorFromRequest(r *http.Request, users user.UserRepo) (models.User, bool) {
	uid, ok := UserIDFromCtx(r)
	if !ok {
		return models.User{}, false
	}
	u, err := users.GetUserByID(uid)
	if err != nil {
		return models.User{}, false
	}
	return u, true
}
