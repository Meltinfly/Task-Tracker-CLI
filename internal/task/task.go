package task

import (
	"errors"
	"strings"
	"time"
)

type TaskRepository interface {
	Load() ([]Task, error)
	Save(tasks []Task) error
}

var (
	ErrInvalidID        = errors.New("task ID must be positive")
	ErrEmptyDescription = errors.New("description cannot be empty")
	ErrInvalidStatus    = errors.New("invalid task status")
	ErrInvalidCreatedAt = errors.New("creation timestamp is required")
	ErrTaskNotFound     = errors.New("task not found")
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"descripiton"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (t Task) Validate() error {
	if t.ID <= 0 {
		return ErrInvalidID
	}

	if strings.TrimSpace(t.Description) == "" {
		return ErrEmptyDescription
	}

	if !isValidStatus(t.Status) {
		return ErrInvalidStatus
	}

	if t.CreatedAt.IsZero() {
		return ErrInvalidCreatedAt
	}

	return nil
}

func isValidStatus(status Status) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
