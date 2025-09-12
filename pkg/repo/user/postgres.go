package user

import (
	"context"
	"time"

	"github.com/diagnosis/todo-hello/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

func (P PGStore) CreateUser(email, passwordHash string) (models.User, error) {
	ctx, cancel := getContext()
	defer cancel()

}

func (P PGStore) GetUserByEmail(email string) (models.User, error) {
	//TODO implement me
	panic("implement me")
}

func getContext() (context.Context, func()) {
	return context.WithTimeout(context.Background(), 3*time.Second)
}
