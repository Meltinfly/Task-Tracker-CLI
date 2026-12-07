package task

import (
	"errors"
	"testing"
	"time"
)

type fakeRepository struct {
	tasks   []Task
	loadErr error
	saveErr error
}

func (f *fakeRepository) Load() ([]Task, error) {
	return f.tasks, f.loadErr
}

func (f *fakeRepository) Save(tasks []Task) error {
	if f.saveErr != nil {
		return f.saveErr
	}

	f.tasks = append([]Task(nil), tasks...)
	return nil
}

func TestService_NewService(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeRepository
		wantNextID int
		wantErr    bool
	}{
		{
			name: "existing tasks",
			repo: &fakeRepository{
				tasks: []Task{
					{ID: 1},
					{ID: 5},
					{ID: 3},
				},
			},
			wantNextID: 6,
		},
		{
			name:       "empty repository",
			repo:       &fakeRepository{},
			wantNextID: 1,
		},
		{
			name: "repository load error",
			repo: &fakeRepository{
				loadErr: errors.New("load failed"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := NewService(tt.repo)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				if service != nil {
					t.Fatal("expected nil service")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if service.nextID != tt.wantNextID {
				t.Errorf("nextID = %d, want %d",
					service.nextID, tt.wantNextID)
			}

			if len(service.tasks) != len(tt.repo.tasks) {
				t.Errorf("tasks count = %d, want %d",
					len(service.tasks), len(tt.repo.tasks))
			}
		})
	}
}

func TestService_Add(t *testing.T) {
	repo := &fakeRepository{}
	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	before := time.Now()

	err = service.Add("Learn Go")
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	after := time.Now()

	if len(service.tasks) != 1 {
		t.Fatalf("tasks count = %d, want 1", len(service.tasks))
	}

	got := service.tasks[0]

	if got.ID != 1 {
		t.Errorf("ID = %d, want 1", got.ID)
	}

	if got.Description != "Learn Go" {
		t.Errorf("Description = %q, want %q",
			got.Description, "Learn Go")
	}

	if got.Status != StatusTodo {
		t.Errorf("Status = %q, want %q",
			got.Status, StatusTodo)
	}

	if got.CreatedAt.Before(before) || got.CreatedAt.After(after) {
		t.Error("CreatedAt is outside expected time range")
	}

	if !got.CreatedAt.Equal(got.UpdatedAt) {
		t.Error("CreatedAt and UpdatedAt should be equal")
	}

	if len(repo.tasks) != 1 {
		t.Errorf("repository tasks count = %d, want 1", len(repo.tasks))
	}
}

func TestService_Update(t *testing.T) {
	repo := &fakeRepository{
		tasks: []Task{
			{
				ID:          1,
				Description: "Old description",
				Status:      StatusTodo,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
		},
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	oldUpdatedAt := service.tasks[0].UpdatedAt

	if err := service.Update(1, "New description"); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got := service.tasks[0]

	if got.Description != "New description" {
		t.Errorf("Description = %q, want %q",
			got.Description, "New description")
	}

	if !got.UpdatedAt.After(oldUpdatedAt) {
		t.Error("UpdatedAt should have changed")
	}
}

func TestService_Delete(t *testing.T) {
	repo := &fakeRepository{
		tasks: []Task{
			{ID: 1},
			{ID: 2},
			{ID: 3},
		},
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	if err := service.Delete(2); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if len(service.tasks) != 2 {
		t.Fatalf("tasks count = %d, want 2", len(service.tasks))
	}

	if service.tasks[0].ID != 1 || service.tasks[1].ID != 3 {
		t.Errorf("unexpected remaining tasks: %+v", service.tasks)
	}
}

func TestService_MarkTaskStatus(t *testing.T) {
	repo := &fakeRepository{
		tasks: []Task{
			{
				ID:          1,
				Description: "Learn Go",
				Status:      StatusTodo,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			},
		},
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatal(err)
	}

	oldUpdatedAt := service.tasks[0].UpdatedAt

	if err := service.MarkTaskStatus(1, StatusInProgress); err != nil {
		t.Fatalf("MarkTaskStatus() error = %v", err)
	}

	got := service.tasks[0]

	if got.Status != StatusInProgress {
		t.Errorf("Status = %q, want %q",
			got.Status, StatusInProgress)
	}

	if !got.UpdatedAt.After(oldUpdatedAt) {
		t.Error("UpdatedAt should have changed")
	}
}

func TestService_SaveFailureDoesNotChangeTasks(t *testing.T) {
	tests := []struct {
		name   string
		action func(*Service) error
	}{
		{
			name: "Add",
			action: func(s *Service) error {
				return s.Add("New task")
			},
		},
		{
			name: "Update",
			action: func(s *Service) error {
				return s.Update(1, "Updated task")
			},
		},
		{
			name: "Delete",
			action: func(s *Service) error {
				return s.Delete(1)
			},
		},
		{
			name: "MarkTaskStatus",
			action: func(s *Service) error {
				return s.MarkTaskStatus(1, StatusDone)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepository{
				tasks: []Task{
					{
						ID:          1,
						Description: "Original task",
						Status:      StatusTodo,
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					},
				},
			}

			service, err := NewService(repo)
			if err != nil {
				t.Fatal(err)
			}

			original := service.tasks[0]
			originalNextID := service.nextID

			repo.saveErr = errors.New("disk failure")

			err = tt.action(service)
			if err == nil {
				t.Fatal("expected save error, got nil")
			}

			if len(service.tasks) != 1 {
				t.Fatalf("tasks count = %d, want 1",
					len(service.tasks))
			}

			if service.tasks[0] != original {
				t.Error("in-memory task changed after failed save")
			}

			if service.nextID != originalNextID {
				t.Errorf("nextID = %d, want %d",
					service.nextID, originalNextID)
			}
		})
	}
}

func TestService_UpdateNonexistentTask(t *testing.T) {
	service, err := NewService(&fakeRepository{})
	if err != nil {
		t.Fatal(err)
	}

	err = service.Update(42, "Updated")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("error = %v, want %v", err, ErrTaskNotFound)
	}
}

func TestService_DeleteNonexistentTask(t *testing.T) {
	service, err := NewService(&fakeRepository{})
	if err != nil {
		t.Fatal(err)
	}

	err = service.Delete(42)
	if !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("error = %v, want %v", err, ErrTaskNotFound)
	}
}

func TestService_MarkTaskStatusInvalidStatus(t *testing.T) {
	service, err := NewService(&fakeRepository{
		tasks: []Task{{ID: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	err = service.MarkTaskStatus(1, "invalid")
	if !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("error = %v, want %v", err, ErrInvalidStatus)
	}
}
