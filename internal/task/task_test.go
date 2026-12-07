package task

import (
	"errors"
	"testing"
	"time"
)

func TestTask_Validate(t *testing.T) {
	validTask := Task{
		ID:          1,
		Description: "Buy chair",
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tests := []struct {
		name    string
		task    Task
		wantErr error
	}{
		{
			name:    "valid task",
			task:    validTask,
			wantErr: nil,
		},
		{
			name: "invalid ID",
			task: func() Task {
				task := validTask
				task.ID = 0
				return task
			}(),
			wantErr: ErrInvalidID,
		},
		{
			name: "empty description",
			task: func() Task {
				task := validTask
				task.Description = ""
				return task
			}(),
			wantErr: ErrEmptyDescription,
		},
		{
			name: "missing creation timestamp",
			task: func() Task {
				task := validTask
				task.CreatedAt = time.Time{}
				return task
			}(),
			wantErr: ErrInvalidCreatedAt,
		},
		{
			name: "invalid status",
			task: func() Task {
				task := validTask
				task.Status = "lkjw"
				return task
			}(),
			wantErr: ErrInvalidStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.task.Validate()

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}
