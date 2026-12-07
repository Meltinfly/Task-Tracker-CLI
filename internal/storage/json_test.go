package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"task-tracker-cli/internal/task"
)

func sampleTasks() []task.Task {
	return []task.Task{
		{
			ID:          1,
			Description: "Write tests",
			Status:      task.StatusTodo,
			CreatedAt:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			UpdatedAt:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		{
			ID:          2,
			Description: "Ship it",
			Status:      task.StatusInProgress,
			CreatedAt:   time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC),
			UpdatedAt:   time.Date(2026, 2, 4, 5, 6, 7, 0, time.UTC),
		},
		{
			ID:          3,
			Description: "Celebrate",
			Status:      task.StatusDone,
			CreatedAt:   time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC),
			UpdatedAt:   time.Date(2026, 3, 5, 6, 7, 8, 0, time.UTC),
		},
	}
}

func assertTasksEqual(t *testing.T, got, want []task.Task) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(tasks) = %d, want %d", len(got), len(want))
	}

	for i := range want {
		g, w := got[i], want[i]

		if g.ID != w.ID ||
			g.Description != w.Description ||
			g.Status != w.Status ||
			!g.CreatedAt.Equal(w.CreatedAt) ||
			!g.UpdatedAt.Equal(w.UpdatedAt) {
			t.Errorf("task[%d] = %+v, want %+v", i, g, w)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write fixture file: %v", err)
	}
}

func TestNewJSONRepository(t *testing.T) {
	repo := NewJSONRepository("some/path.json")

	if repo == nil {
		t.Fatal("NewJSONRepository returned nil")
	}
	if repo.filePath != "some/path.json" {
		t.Errorf("filePath = %q, want %q", repo.filePath, "some/path.json")
	}
}

func TestJSONRepository_Load(t *testing.T) {
	t.Run("file does not exist returns empty slice", func(t *testing.T) {
		repo := NewJSONRepository(filepath.Join(t.TempDir(), "missing.json"))

		tasks, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if tasks == nil {
			t.Fatal("Load() returned nil slice, want empty non-nil slice")
		}
		if len(tasks) != 0 {
			t.Errorf("len(tasks) = %d, want 0", len(tasks))
		}
	})

	t.Run("empty JSON array returns empty slice", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		writeFile(t, path, "[]")

		tasks, err := NewJSONRepository(path).Load()
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if tasks == nil || len(tasks) != 0 {
			t.Errorf("Load() = %#v, want empty non-nil slice", tasks)
		}
	})

	t.Run("JSON null returns empty non-nil slice", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		writeFile(t, path, "null")

		tasks, err := NewJSONRepository(path).Load()
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		if tasks == nil {
			t.Fatal("Load() returned nil slice, want empty non-nil slice")
		}
		if len(tasks) != 0 {
			t.Errorf("len(tasks) = %d, want 0", len(tasks))
		}
	})

	t.Run("valid file returns tasks", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		repo := NewJSONRepository(path)

		want := sampleTasks()
		if err := repo.Save(want); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v, want nil", err)
		}
		assertTasksEqual(t, got, want)
	})

	t.Run("invalid JSON returns error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		writeFile(t, path, "{not valid json")

		tasks, err := NewJSONRepository(path).Load()
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}
		if tasks != nil {
			t.Errorf("Load() tasks = %#v, want nil on error", tasks)
		}
	})

	t.Run("empty file returns error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		writeFile(t, path, "")

		tasks, err := NewJSONRepository(path).Load()
		if err == nil {
			t.Fatal("Load() error = nil, want error for empty file")
		}
		if tasks != nil {
			t.Errorf("Load() tasks = %#v, want nil on error", tasks)
		}
	})
}

func TestJSONRepository_Save(t *testing.T) {
	t.Run("creates file and round-trips tasks", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		repo := NewJSONRepository(path)

		want := sampleTasks()
		if err := repo.Save(want); err != nil {
			t.Fatalf("Save() error = %v, want nil", err)
		}

		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected file to exist after Save(): %v", err)
		}

		got, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		assertTasksEqual(t, got, want)
	})

	t.Run("output is indented JSON", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")

		if err := NewJSONRepository(path).Save(sampleTasks()[:1]); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read saved file: %v", err)
		}

		content := string(data)
		if !strings.Contains(content, "\n") {
			t.Error("expected multi-line (indented) output")
		}
		if !strings.Contains(content, "\n  {") {
			t.Errorf("expected two-space indentation, got:\n%s", content)
		}
	})

	t.Run("overwrites existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		repo := NewJSONRepository(path)

		if err := repo.Save(sampleTasks()); err != nil {
			t.Fatalf("first Save() error = %v", err)
		}

		want := sampleTasks()[:1]
		if err := repo.Save(want); err != nil {
			t.Fatalf("second Save() error = %v", err)
		}

		got, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		assertTasksEqual(t, got, want)
	})

	t.Run("empty slice saves and loads as empty", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		repo := NewJSONRepository(path)

		if err := repo.Save([]task.Task{}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		got, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("Load() = %#v, want empty non-nil slice", got)
		}
	})

	t.Run("nil slice saves and loads as empty non-nil", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tasks.json")
		repo := NewJSONRepository(path)

		if err := repo.Save(nil); err != nil {
			t.Fatalf("Save(nil) error = %v", err)
		}

		got, err := repo.Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if got == nil {
			t.Fatal("Load() returned nil slice, want empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("len(tasks) = %d, want 0", len(got))
		}
	})
}

func TestJSONRepository_SaveLoad_PreservesAllFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	repo := NewJSONRepository(path)

	statuses := []task.Status{task.StatusTodo, task.StatusInProgress, task.StatusDone}
	var want []task.Task
	for i, s := range statuses {
		ts := time.Date(2026, time.Month(i+1), i+1, 12, 30, 45, 0, time.UTC)
		want = append(want, task.Task{
			ID:          i + 1,
			Description: "task with status " + string(s),
			Status:      s,
			CreatedAt:   ts,
			UpdatedAt:   ts.Add(time.Hour),
		})
	}

	if err := repo.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := repo.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	assertTasksEqual(t, got, want)
}
