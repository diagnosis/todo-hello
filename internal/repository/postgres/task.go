package postgres

import (
	"context"
	"database/sql"
	"errors"
	"todo-api/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	query := `
		INSERT INTO tasks (owner_id, assignee_id, title, description, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		task.OwnerID,
		task.AssigneeID,
		task.Title,
		task.Description,
		task.Status,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return err
	}
	return nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	query := `
		SELECT 
			t.id, t.owner_id, t.assignee_id, t.title, t.description, t.status, 
			t.done, t.approved_by, t.approved_at, t.created_at, t.updated_at,
			o.email as owner_email,
			a.email as assignee_email
		FROM tasks t
		JOIN users o ON o.id = t.owner_id
		LEFT JOIN users a ON a.id = t.assignee_id
		WHERE t.id = $1`

	task := &domain.Task{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.OwnerID,
		&task.AssigneeID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.Done,
		&task.ApprovedBy,
		&task.ApprovedAt,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.OwnerEmail,
		&task.AssigneeEmail,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) List(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, error) {
	query := `
		SELECT 
			t.id, t.owner_id, t.assignee_id, t.title, t.description, t.status,
			t.done, t.approved_by, t.approved_at, t.created_at, t.updated_at,
			o.email as owner_email,
			a.email as assignee_email
		FROM tasks t
		JOIN users o ON o.id = t.owner_id
		LEFT JOIN users a ON a.id = t.assignee_id
		WHERE 1=1`

	args := []interface{}{}
	argCount := 0

	if filter.Done != nil {
		argCount++
		query += ` AND t.done = $` + string(rune(argCount+'0'))
		args = append(args, *filter.Done)
	}

	if filter.Status != nil {
		argCount++
		query += ` AND t.status = $` + string(rune(argCount+'0'))
		args = append(args, *filter.Status)
	}

	if filter.OwnerID != nil {
		argCount++
		query += ` AND t.owner_id = $` + string(rune(argCount+'0'))
		args = append(args, *filter.OwnerID)
	}

	if filter.AssigneeID != nil {
		argCount++
		query += ` AND t.assignee_id = $` + string(rune(argCount+'0'))
		args = append(args, *filter.AssigneeID)
	}

	query += ` ORDER BY t.created_at DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task := &domain.Task{}
		err := rows.Scan(
			&task.ID,
			&task.OwnerID,
			&task.AssigneeID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.Done,
			&task.ApprovedBy,
			&task.ApprovedAt,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.OwnerEmail,
			&task.AssigneeEmail,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	query := `
		UPDATE tasks 
		SET title = $2, description = $3, status = $4, done = $5, 
			assignee_id = $6, approved_by = $7, approved_at = $8, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`

	err := r.pool.QueryRow(ctx, query,
		task.ID,
		task.Title,
		task.Description,
		task.Status,
		task.Done,
		task.AssigneeID,
		task.ApprovedBy,
		task.ApprovedAt,
	).Scan(&task.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM tasks WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}