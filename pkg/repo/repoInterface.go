package repo

import (
	"github.com/diagnosis/todo-hello/pkg/repo/task"
	"github.com/diagnosis/todo-hello/pkg/repo/user"
)

type Deps struct {
	Tasks   task.TaskRepo
	Users   user.UserRepo
	Refresh user.RefreshRepo
}

func NewAppRepo(taskRepo task.TaskRepo, userRepo user.UserRepo, refreshRepo user.RefreshRepo) Deps {
	return Deps{Tasks: taskRepo, Users: userRepo, Refresh: refreshRepo}
}
