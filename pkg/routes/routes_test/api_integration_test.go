package routes_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/diagnosis/todo-hello/pkg/config"
	"github.com/diagnosis/todo-hello/pkg/db"
	"github.com/diagnosis/todo-hello/pkg/models"
	"github.com/diagnosis/todo-hello/pkg/repo/task"
	"github.com/diagnosis/todo-hello/pkg/routes"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	router http.Handler
	pool   = (*pgxpool.Pool)(nil)
)

// --- test bootstrap ---

func TestMain(m *testing.M) {
	// use test DB from config (no envs)
	cfg := config.Load("test")

	// connect once for all tests
	ctx := context.Background()
	pool = db.NewDB(ctx, cfg.DatabaseURL).Pool
	defer pool.Close()

	// build router with PG repo
	store := task.NewPGStore(pool)
	router = routes.SetupRoutes(store)

	// run
	code := m.Run()
	// os.Exit(code) is not needed in go 1.20+ if you don't need custom teardown,
	// but it's fine to leave it in; here we keep it simple:
	if code != 0 {
		panic(code)
	}
}

// truncate between tests so IDs restart at 1 and data is clean
func resetDB(t *testing.T) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `TRUNCATE tasks RESTART IDENTITY CASCADE;`); err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
}

// --- tiny HTTP helpers ---

func doJSON(t *testing.T, method, path string, body any, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()

	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		r = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("%s %s: want %d, got %d: %s", method, path, wantStatus, rec.Code, rec.Body.String())
	}
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

// --- tests ---

func TestCreateAndGet(t *testing.T) {
	resetDB(t)

	// Create
	rec := doJSON(t, "POST", "/tasks", map[string]any{
		"title":       "read book",
		"description": "golang patterns",
	}, http.StatusCreated)
	created := decode[models.Task](t, rec)
	if created.ID == 0 || created.Title != "read book" || created.Description != "golang patterns" || created.Done {
		t.Fatalf("bad create payload: %+v", created)
	}

	// Get
	rec = doJSON(t, "GET", "/tasks/"+strconv.FormatInt(created.ID, 10), nil, http.StatusOK)
	got := decode[models.Task](t, rec)
	if got.ID != created.ID || got.Title != "read book" || got.Description != "golang patterns" || got.Done {
		t.Fatalf("mismatch get: %+v", got)
	}
}

func TestListAndFilter(t *testing.T) {
	resetDB(t)

	// three tasks
	for _, title := range []string{"one", "two", "three"} {
		doJSON(t, "POST", "/tasks", map[string]any{"title": title}, http.StatusCreated)
	}

	// mark id=2 as done
	doJSON(t, "PATCH", "/tasks/2", map[string]any{"title": "", "done": true}, http.StatusOK)

	// list all
	type wrap struct {
		Tasks []models.Task `json:"tasks"`
	}

	rec := doJSON(t, "GET", "/tasks", nil, http.StatusOK)
	all := decode[wrap](t, rec)
	if len(all.Tasks) != 3 {
		t.Fatalf("want 3 tasks, got %d", len(all.Tasks))
	}

	// done=true
	rec = doJSON(t, "GET", "/tasks?done=true", nil, http.StatusOK)
	doneOnly := decode[wrap](t, rec)
	if len(doneOnly.Tasks) != 1 || !doneOnly.Tasks[0].Done || doneOnly.Tasks[0].ID != 2 {
		t.Fatalf("bad done filter: %+v", doneOnly.Tasks)
	}

	// done=false
	rec = doJSON(t, "GET", "/tasks?done=false", nil, http.StatusOK)
	notDone := decode[wrap](t, rec)
	if len(notDone.Tasks) != 2 {
		t.Fatalf("bad undone filter: %+v", notDone.Tasks)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	resetDB(t)

	// create
	rec := doJSON(t, "POST", "/tasks", map[string]any{"title": "alpha"}, http.StatusCreated)
	created := decode[models.Task](t, rec)

	// update description & done, keep title (empty string => unchanged)
	rec = doJSON(t, "PATCH", "/tasks/"+strconv.FormatInt(created.ID, 10),
		map[string]any{"title": "", "description": "updated", "done": true},
		http.StatusOK)
	updated := decode[models.Task](t, rec)
	if !updated.Done || updated.Description != "updated" || updated.Title != "alpha" {
		t.Fatalf("bad update: %+v", updated)
	}

	// delete
	doJSON(t, "DELETE", "/tasks/"+strconv.FormatInt(created.ID, 10), nil, http.StatusNoContent)

	// get deleted -> 404
	req := httptest.NewRequest("GET", "/tasks/"+strconv.FormatInt(created.ID, 10), nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("want 404 after delete, got %d", rec2.Code)
	}
}
