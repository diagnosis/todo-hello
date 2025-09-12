// pkg/repo/user/userrepo.go
package user

import (
	"context"
	"database/sql"
	"time"

	"github.com/diagnosis/todo-hello/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

func (s PGStore) CreateUser(email, passwordHash string) (models.User, error) {
	ctx, cancel := getContext()
	defer cancel()

	var u models.User
	// role defaults to 'user' in the table; you can also pass it explicitly if needed
	const q = `
        INSERT INTO users (email, password_hash)
        VALUES ($1, $2)
        RETURNING id, email, password_hash, role, created_at
    `
	err := s.pool.QueryRow(ctx, q, email, passwordHash).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	return u, err
}

func (s PGStore) GetUserByEmail(email string) (models.User, error) {
	ctx, cancel := getContext()
	defer cancel()

	var u models.User
	const q = `
        SELECT id, email, password_hash, role, created_at
        FROM users
        WHERE email = $1
    `
	err := s.pool.QueryRow(ctx, q, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	return u, err
}

func (s PGStore) GetUserByID(id int64) (models.User, error) {
	ctx, cancel := getContext()
	defer cancel()

	var u models.User
	const q = `
        SELECT id, email, password_hash, role, created_at
        FROM users
        WHERE id = $1
    `
	err := s.pool.QueryRow(ctx, q, id).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	return u, err
}
func (s PGStore) SetRole(id int64, role models.Role) error {
	ctx, cancel := getContext()
	defer cancel()

	const q = `UPDATE users SET role = $2 WHERE id = $1`
	ct, err := s.pool.Exec(ctx, q, id, role)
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
