package user

import (
	"github.com/diagnosis/todo-hello/pkg/models"
)

type UserRepo interface {
	CreateUser(email, passwordHash string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
	GetUserByID(id int64) (models.User, error)
	SetRole(int64, models.Role) error
}
