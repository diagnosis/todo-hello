package domain

import "errors"

// Domain errors
var (
	ErrNotFound           = errors.New("resource not found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidInput       = errors.New("invalid input")
	ErrConflict           = errors.New("resource conflict")
	ErrInternalServer     = errors.New("internal server error")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenInvalid       = errors.New("token invalid")
)

// Task specific errors
var (
	ErrTaskNotOwner        = errors.New("user is not task owner")
	ErrTaskNotAssignee     = errors.New("user is not task assignee")
	ErrTaskInvalidStatus   = errors.New("invalid task status transition")
	ErrTaskAlreadyApproved = errors.New("task already approved")
)

// User specific errors
var (
	ErrUserExists     = errors.New("user already exists")
	ErrUserNotFound   = errors.New("user not found")
	ErrInvalidRole    = errors.New("invalid role")
	ErrWeakPassword   = errors.New("password too weak")
	ErrInvalidEmail   = errors.New("invalid email format")
)