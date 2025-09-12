package domain

import "time"

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
	StatusApproved   TaskStatus = "approved"
	StatusRejected   TaskStatus = "rejected"
)

func (s TaskStatus) IsValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusDone, StatusApproved, StatusRejected:
		return true
	}
	return false
}

type Task struct {
	ID          int64      `json:"id"`
	OwnerID     int64      `json:"owner_id"`
	AssigneeID  *int64     `json:"assignee_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	Done        bool       `json:"done"`
	ApprovedBy  *int64     `json:"approved_by,omitempty"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Embedded user information for API responses
	OwnerEmail    string  `json:"owner_email,omitempty"`
	AssigneeEmail *string `json:"assignee_email,omitempty"`
}

type TaskCreateRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description,omitempty" validate:"max=1000"`
	AssigneeID  *int64 `json:"assignee_id,omitempty"`
}

type TaskUpdateRequest struct {
	Title       string `json:"title,omitempty" validate:"max=255"`
	Description string `json:"description,omitempty" validate:"max=1000"`
}

type TaskFilter struct {
	Done       *bool
	Status     *TaskStatus
	OwnerID    *int64
	AssigneeID *int64
}