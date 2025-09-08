package repo

import "github.com/diagnosis/todo-hello/models"

type TaskRepo interface {
	Create(title, description string) (models.Task, error)
	List(done *bool) ([]models.Task, error)
	Get(id int64) (models.Task, error)
	Update(id int64, title, description string, done bool) (models.Task, error)
	Delete(id int64) error
}
