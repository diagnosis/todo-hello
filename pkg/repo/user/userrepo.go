package user

import "github.com/diagnosis/todo-hello/models"

type UserRepo interface {
	CreateUser(email, passwordHash string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
}
