package task

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/diagnosis/todo-hello/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrForbidden = errors.New("forbidden")

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

func (s *PGStore) Create(actor models.User, assigneeID *int64, title, description string) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	// Non-admins can’t assign to others:
	if !IsAdmin(actor) {
		if assigneeID != nil && *assigneeID != actor.ID {
			return models.Task{}, ErrForbidden
		}
		// force assignment to self
		assigneeID = &actor.ID
	}

	// For admins, assigneeID can be nil -> unassigned.

	const q = `
	INSERT INTO tasks (owner_id, assignee_id, title, description)
	VALUES ($1, $2, $3, $4)
	RETURNING id, owner_id, assignee_id, title, description, done, created_at, updated_at;
`
	var t models.Task
	if err := s.pool.QueryRow(ctx, q, actor.ID, assigneeID, title, description).
		Scan(&t.ID, &t.OwnerID, &t.AssigneeID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return models.Task{}, err
	}
	return t, nil
}
func (s *PGStore) Get(id int64) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	const q = `
	SELECT
	  t.id,
	  t.owner_id,
	  t.assignee_id,
	  o.email AS owner_email,
	  a.email AS assignee_email,
	  t.title,
	  t.description,
	  t.done,
	  t.approved_by,
	  t.approved_at,
	  t.created_at,
	  t.updated_at
	FROM tasks t
	JOIN users o ON o.id = t.owner_id
	LEFT JOIN users a ON a.id = t.assignee_id
	WHERE t.id = $1
	`
	var t models.Task
	err := s.pool.QueryRow(ctx, q, id).Scan(
		&t.ID,
		&t.OwnerID,
		&t.AssigneeID,
		&t.OwnerEmail,
		&t.AssigneeEmail,
		&t.Title,
		&t.Description,
		&t.Done,
		&t.ApprovedBy,
		&t.ApprovedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	return t, err
}

func (s *PGStore) List(done *bool) ([]models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	const q = `
SELECT
  t.id,
  t.owner_id,
  t.assignee_id,
  o.email AS owner_email,
  a.email AS assignee_email,
  t.title,
  t.description,
  t.done,
  t.approved_by,
  t.approved_at,
  t.created_at,
  t.updated_at
FROM tasks t
JOIN users o ON o.id = t.owner_id
LEFT JOIN users a ON a.id = t.assignee_id
WHERE ($1::boolean IS NULL OR t.done = $1::boolean)
ORDER BY t.id
`

	rows, err := s.pool.Query(ctx, q, done) // pass the *bool directly
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.Task, 0, 32)
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(
			&t.ID,
			&t.OwnerID,
			&t.AssigneeID,
			&t.OwnerEmail,
			&t.AssigneeEmail,
			&t.Title,
			&t.Description,
			&t.Done,
			&t.ApprovedBy,
			&t.ApprovedAt,
			&t.CreatedAt,
			&t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PGStore) Assign(actor models.User, taskID, newAssigneeID int64) (models.Task, error) {
	if !IsAdmin(actor) {
		return models.Task{}, ErrForbidden
	}

	ctx, cancel := getContext()
	defer cancel()

	// Optional: ensure assignee exists (avoids FK error surfacing)
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, newAssigneeID).Scan(&exists); err != nil {
		return models.Task{}, err
	}
	if !exists {
		return models.Task{}, sql.ErrNoRows
	}

	const q = `
WITH upd AS (
  UPDATE tasks
  SET assignee_id = $2,
      updated_at  = now()
  WHERE id = $1
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT
  upd.id,
  upd.owner_id,
  upd.assignee_id,
  o.email  AS owner_email,
  a.email  AS assignee_email,
  upd.title,
  upd.description,
  upd.done,
  upd.approved_by,
  upd.approved_at,
  upd.created_at,
  upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
	var t models.Task
	err := s.pool.QueryRow(ctx, q, taskID, newAssigneeID).Scan(
		&t.ID,
		&t.OwnerID,
		&t.AssigneeID,
		&t.OwnerEmail,
		&t.AssigneeEmail,
		&t.Title,
		&t.Description,
		&t.Done,
		&t.ApprovedBy,
		&t.ApprovedAt,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		// If no row matched (no such task), you'll get ErrNoRows here
		return models.Task{}, err
	}
	return t, nil
}

func (s *PGStore) UpdateContent(actor models.User, taskID int64, title, description string) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	// Only owner or admin can edit content
	const where = `id = $1 AND (owner_id = $2 OR $3 = true)`

	const q = `
WITH upd AS (
  UPDATE tasks
  SET title       = COALESCE(NULLIF($4,''), title),
      description = COALESCE(NULLIF($5,''), description),
      updated_at  = now()
  WHERE ` + where + `
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT
  upd.id,
  upd.owner_id,
  upd.assignee_id,
  o.email,
  a.email,
  upd.title,
  upd.description,
  upd.done,
  upd.approved_by,
  upd.approved_at,
  upd.created_at,
  upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
	var t models.Task
	err := s.pool.QueryRow(ctx, q,
		taskID, actor.ID, IsAdmin(actor),
		title, description,
	).Scan(
		&t.ID, &t.OwnerID, &t.AssigneeID, &t.OwnerEmail, &t.AssigneeEmail,
		&t.Title, &t.Description, &t.Done, &t.ApprovedBy, &t.ApprovedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func (s *PGStore) Transition(actor models.User, taskID int64, next models.TaskStatus) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	switch next {
	case models.StatusDone:
		// assignee (or admin) can mark done
		const q = `
WITH upd AS (
  UPDATE tasks
  SET done = true, updated_at = now()
  WHERE id = $1 AND ($2 = true OR assignee_id = $3)
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT upd.id, upd.owner_id, upd.assignee_id, o.email, a.email, upd.title, upd.description, upd.done, upd.approved_by, upd.approved_at, upd.created_at, upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
		var t models.Task
		err := s.pool.QueryRow(ctx, q, taskID, IsAdmin(actor), actor.ID).Scan(
			&t.ID, &t.OwnerID, &t.AssigneeID, &t.OwnerEmail, &t.AssigneeEmail,
			&t.Title, &t.Description, &t.Done, &t.ApprovedBy, &t.ApprovedAt, &t.CreatedAt, &t.UpdatedAt,
		)
		return t, err

	case models.StatusPending, models.StatusInProgress:
		// example: allow owner/admin to set undone/in-progress
		const q = `
WITH upd AS (
  UPDATE tasks
  SET done = false, approved_by = NULL, approved_at = NULL, updated_at = now()
  WHERE id = $1 AND (owner_id = $2 OR $3 = true)
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT upd.id, upd.owner_id, upd.assignee_id, o.email, a.email, upd.title, upd.description, upd.done, upd.approved_by, upd.approved_at, upd.created_at, upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
		var t models.Task
		err := s.pool.QueryRow(ctx, q, taskID, actor.ID, IsAdmin(actor)).Scan(
			&t.ID, &t.OwnerID, &t.AssigneeID, &t.OwnerEmail, &t.AssigneeEmail,
			&t.Title, &t.Description, &t.Done, &t.ApprovedBy, &t.ApprovedAt, &t.CreatedAt, &t.UpdatedAt,
		)
		return t, err

	default:
		return models.Task{}, errors.New("unsupported transition")
	}
}

func (s *PGStore) Approve(actor models.User, taskID int64) (models.Task, error) {
	if !IsAdmin(actor) {
		return models.Task{}, ErrForbidden
	}
	ctx, cancel := getContext()
	defer cancel()

	const q = `
WITH upd AS (
  UPDATE tasks
  SET approved_by = $2,
      approved_at = now(),
      updated_at  = now()
  WHERE id = $1 AND done = true
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT upd.id, upd.owner_id, upd.assignee_id, o.email, a.email, upd.title, upd.description, upd.done, upd.approved_by, upd.approved_at, upd.created_at, upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
	var t models.Task
	err := s.pool.QueryRow(ctx, q, taskID, actor.ID).Scan(
		&t.ID, &t.OwnerID, &t.AssigneeID, &t.OwnerEmail, &t.AssigneeEmail,
		&t.Title, &t.Description, &t.Done, &t.ApprovedBy, &t.ApprovedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func (s *PGStore) Reject(actor models.User, taskID int64) (models.Task, error) {
	if !IsAdmin(actor) {
		return models.Task{}, ErrForbidden
	}
	ctx, cancel := getContext()
	defer cancel()

	const q = `
WITH upd AS (
  UPDATE tasks
  SET done        = false,         -- push back to undone
      approved_by = NULL,
      approved_at = NULL,
      updated_at  = now()
  WHERE id = $1
  RETURNING id, owner_id, assignee_id, title, description, done, approved_by, approved_at, created_at, updated_at
)
SELECT upd.id, upd.owner_id, upd.assignee_id, o.email, a.email, upd.title, upd.description, upd.done, upd.approved_by, upd.approved_at, upd.created_at, upd.updated_at
FROM upd
JOIN users o ON o.id = upd.owner_id
LEFT JOIN users a ON a.id = upd.assignee_id
`
	var t models.Task
	err := s.pool.QueryRow(ctx, q, taskID).Scan(
		&t.ID, &t.OwnerID, &t.AssigneeID, &t.OwnerEmail, &t.AssigneeEmail,
		&t.Title, &t.Description, &t.Done, &t.ApprovedBy, &t.ApprovedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func (s *PGStore) Delete(actor models.User, taskID int64) error {
	ctx, cancel := getContext()
	defer cancel()

	ct, err := s.pool.Exec(ctx,
		`DELETE FROM tasks WHERE id = $1 AND (owner_id = $2 OR $3 = true)`,
		taskID, actor.ID, IsAdmin(actor),
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}
func getContext() (context.Context, func()) {
	return context.WithTimeout(context.Background(), 3*time.Second)
}
func IsAdmin(u models.User) bool { return u.Role == models.RoleAdmin }
