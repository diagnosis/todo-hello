package service

import (
	"context"
	"time"
	"todo-api/internal/domain"
	"todo-api/internal/repository"
)

type TaskService struct {
	taskRepo repository.TaskRepository
	userRepo repository.UserRepository
}

func NewTaskService(taskRepo repository.TaskRepository, userRepo repository.UserRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
		userRepo: userRepo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, userID int64, req domain.TaskCreateRequest) (*domain.Task, error) {
	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Validate assignee if provided
	if req.AssigneeID != nil {
		// Non-admin users can only assign to themselves
		if !user.IsAdmin() && *req.AssigneeID != userID {
			return nil, domain.ErrForbidden
		}

		// Check if assignee exists
		_, err := s.userRepo.GetByID(ctx, *req.AssigneeID)
		if err != nil {
			return nil, domain.ErrUserNotFound
		}
	} else {
		// Auto-assign to creator if not specified
		req.AssigneeID = &userID
	}

	task := &domain.Task{
		OwnerID:     userID,
		AssigneeID:  req.AssigneeID,
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.StatusPending,
		Done:        false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, taskID int64) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, taskID)
}

func (s *TaskService) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, error) {
	return s.taskRepo.List(ctx, filter)
}

func (s *TaskService) UpdateTask(ctx context.Context, userID int64, taskID int64, req domain.TaskUpdateRequest) (*domain.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check if user can update this task (owner or admin)
	if task.OwnerID != userID && !user.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	// Update task fields
	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	task.UpdatedAt = time.Now()

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) AssignTask(ctx context.Context, userID int64, taskID int64, assigneeID int64) (*domain.Task, error) {
	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Only admins can assign tasks
	if !user.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Check if assignee exists
	_, err = s.userRepo.GetByID(ctx, assigneeID)
	if err != nil {
		return nil, domain.ErrUserNotFound
	}

	// Update assignment
	task.AssigneeID = &assigneeID
	task.UpdatedAt = time.Now()

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) TransitionTask(ctx context.Context, userID int64, taskID int64, newStatus domain.TaskStatus) (*domain.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Check transition permissions
	if err := s.canTransition(user, task, newStatus); err != nil {
		return nil, err
	}

	// Update task status
	task.Status = newStatus
	if newStatus == domain.StatusDone {
		task.Done = true
	} else if newStatus == domain.StatusPending || newStatus == domain.StatusInProgress {
		task.Done = false
		task.ApprovedBy = nil
		task.ApprovedAt = nil
	}
	task.UpdatedAt = time.Now()

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) ApproveTask(ctx context.Context, userID int64, taskID int64) (*domain.Task, error) {
	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Only admins can approve tasks
	if !user.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Task must be done to be approved
	if !task.Done {
		return nil, domain.ErrTaskInvalidStatus
	}

	// Update approval
	now := time.Now()
	task.Status = domain.StatusApproved
	task.ApprovedBy = &userID
	task.ApprovedAt = &now
	task.UpdatedAt = now

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) RejectTask(ctx context.Context, userID int64, taskID int64) (*domain.Task, error) {
	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Only admins can reject tasks
	if !user.IsAdmin() {
		return nil, domain.ErrForbidden
	}

	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// Update rejection
	task.Status = domain.StatusRejected
	task.Done = false
	task.ApprovedBy = nil
	task.ApprovedAt = nil
	task.UpdatedAt = time.Now()

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, userID int64, taskID int64) error {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	// Get user to check permissions
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Check if user can delete this task (owner or admin)
	if task.OwnerID != userID && !user.IsAdmin() {
		return domain.ErrForbidden
	}

	return s.taskRepo.Delete(ctx, taskID)
}

func (s *TaskService) canTransition(user *domain.User, task *domain.Task, newStatus domain.TaskStatus) error {
	switch newStatus {
	case domain.StatusDone:
		// Assignee or admin can mark done
		if task.AssigneeID == nil || (*task.AssigneeID != user.ID && !user.IsAdmin()) {
			return domain.ErrForbidden
		}
	case domain.StatusPending, domain.StatusInProgress:
		// Owner or admin can set to pending/in-progress
		if task.OwnerID != user.ID && !user.IsAdmin() {
			return domain.ErrForbidden
		}
	case domain.StatusApproved, domain.StatusRejected:
		// Only admins can approve/reject (handled in separate methods)
		return domain.ErrForbidden
	default:
		return domain.ErrTaskInvalidStatus
	}
	return nil
}