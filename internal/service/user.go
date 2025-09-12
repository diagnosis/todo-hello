package service

import (
	"context"
	"todo-api/internal/domain"
	"todo-api/internal/repository"
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) GetUser(ctx context.Context, userID int64) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

func (s *UserService) SetUserRole(ctx context.Context, adminID, userID int64, role domain.Role) error {
	// Get admin user to check permissions
	admin, err := s.userRepo.GetByID(ctx, adminID)
	if err != nil {
		return err
	}

	// Only admins can set roles
	if !admin.IsAdmin() {
		return domain.ErrForbidden
	}

	// Validate role
	if !role.IsValid() {
		return domain.ErrInvalidRole
	}

	return s.userRepo.SetRole(ctx, userID, role)
}