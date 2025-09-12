package task

import "github.com/diagnosis/todo-hello/pkg/models"

type TaskRepo interface {
	Create(actor models.User, assigneeID *int64, title, description string) (models.Task, error)
	List(*bool) ([]models.Task, error)
	Get(int64) (models.Task, error)
	Assign(actor models.User, taskID, newAssigneeID int64) (models.Task, error)
	UpdateContent(actor models.User, taskID int64, title, description string) (models.Task, error)
	Transition(actor models.User, taskID int64, next models.TaskStatus) (models.Task, error)
	Approve(actor models.User, taskID int64) (models.Task, error)
	Reject(actor models.User, taskID int64) (models.Task, error)
	Delete(actor models.User, taskID int64) error
}
