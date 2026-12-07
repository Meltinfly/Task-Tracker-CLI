package storage

import (
	"encoding/json"
	"os"
	"task-tracker-cli/internal/task"
)

type JSONRepository struct {
	filePath string
}

func NewJSONRepository(path string) *JSONRepository {
	return &JSONRepository{
		filePath: path,
	}
}

func (j *JSONRepository) Load() ([]task.Task, error) {
	file, err := os.Open(j.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []task.Task{}, nil
		}

		return nil, err
	}
	defer file.Close()

	var tasks []task.Task

	if err := json.NewDecoder(file).Decode(&tasks); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = []task.Task{}
	}

	return tasks, nil
}

func (j *JSONRepository) Save(tasks []task.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(j.filePath, data, 0644)
}
