package repo

import (
	"context"
	"database/sql"
	"time"

	"github.com/diagnosis/todo-hello/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

func (s *PGStore) Create(title, description string) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	var t models.Task
	//return colums,
	q := `INSERT INTO tasks (title, description) VALUES ($1,$2) RETURNING id, title, description, done`
	if err := s.pool.QueryRow(ctx, q, title, description).Scan(&t.ID, &t.Title, &t.Description, &t.Done); err != nil {
		return models.Task{}, err
	}
	return t, nil
}
func (s *PGStore) List(done *bool) ([]models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	var rows pgx.Rows
	var err error
	if done == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT id, title, description, done FROM tasks ORDER BY id`)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT id, title, description, done FROM tasks WHERE done = $1 ORDER BY id`,
			*done, // <-- pass the value
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.Task, 0, 32)
	for rows.Next() {
		var t models.Task
		if scanErr := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Done); scanErr != nil {
			return nil, scanErr
		}
		out = append(out, t)
	}
	return out, nil
}

func (s *PGStore) Get(id int64) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	var t models.Task
	q := `SELECT id, title, description, done FROM tasks WHERE id = $1`
	err := s.pool.QueryRow(ctx, q, id).Scan(&t.ID, &t.Title, &t.Description, &t.Done)
	if err != nil {
		return models.Task{}, err
	}
	return t, nil
}

func (s *PGStore) Update(id int64, title, description string, done bool) (models.Task, error) {
	ctx, cancel := getContext()
	defer cancel()

	q := `UPDATE tasks 
		SET title = COALESCE(NULLIF($2, ''), title),
		description = COALESCE(NULLIF($3, ''), description),
		done = $4 WHERE id = $1
		RETURNING id, title, description, done`

	err := s.pool.QueryRow(ctx, q, id, title, description, done).Scan(&id, &title, &description, &done)
	if err != nil {
		return models.Task{}, err
	}
	return models.Task{ID: id, Title: title, Description: description, Done: done}, nil
}

func (s *PGStore) Delete(id int64) error {
	ctx, cancel := getContext()
	defer cancel()
	ct, err := s.pool.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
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
