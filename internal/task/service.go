package task

import (
	"fmt"
	"os"
	"slices"
	"text/tabwriter"
	"time"
)

type ListType string

const (
	ListAll        ListType = "all"
	ListDone       ListType = "done"
	ListTodo       ListType = "todo"
	ListInProgress ListType = "in-progress"
)

type Service struct {
	repository TaskRepository
	tasks      []Task
	nextID     int
}

func NewService(repo TaskRepository) (*Service, error) {
	tasks, err := repo.Load()
	if err != nil {
		return nil, fmt.Errorf("load tasks: %w", err)
	}

	nextID := 1

	for _, task := range tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}

	return &Service{
		repository: repo,
		tasks:      tasks,
		nextID:     nextID,
	}, nil
}

func (s *Service) Add(desc string) error {
	now := time.Now()
	task := Task{
		ID:          s.nextID,
		Description: desc,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := task.Validate(); err != nil {
		return err
	}

	updatedTasks := append(s.tasks, task)

	if err := s.repository.Save(updatedTasks); err != nil {
		return err
	}

	s.tasks = updatedTasks
	s.nextID++

	return nil
}

func (s *Service) Update(id int, desc string) error {
	index, found := findTaskByID(s.tasks, id)
	if !found {
		return ErrTaskNotFound
	}

	updatedTasks := slices.Clone(s.tasks)

	task := &updatedTasks[index]
	task.Description = desc
	task.UpdatedAt = time.Now()

	if err := task.Validate(); err != nil {
		return err
	}

	if err := s.repository.Save(updatedTasks); err != nil {
		return err
	}

	s.tasks = updatedTasks

	return nil
}

func (s *Service) Delete(id int) error {
	index, found := findTaskByID(s.tasks, id)
	if !found {
		return ErrTaskNotFound
	}

	updatedTasks := slices.Clone(s.tasks)
	updatedTasks = append(updatedTasks[:index], updatedTasks[index+1:]...)

	if err := s.repository.Save(updatedTasks); err != nil {
		return err
	}

	s.tasks = updatedTasks

	return nil
}

func (s *Service) MarkTaskStatus(id int, status Status) error {
	index, found := findTaskByID(s.tasks, id)
	if !found {
		return ErrTaskNotFound
	}

	if status != StatusDone && status != StatusInProgress && status != StatusTodo {
		return ErrInvalidStatus
	}

	updatedTasks := slices.Clone(s.tasks)

	task := &updatedTasks[index]
	task.Status = status
	task.UpdatedAt = time.Now()

	if err := s.repository.Save(updatedTasks); err != nil {
		return err
	}

	s.tasks = updatedTasks

	return nil
}

func (s *Service) List(lt ListType) error {
	switch lt {
	case ListAll:
		fmt.Println("- Printing All Tasks -")
	case ListDone:
		fmt.Println("- Printing done Tasks -")
	case ListTodo:
		fmt.Println("- Printing TO-DO Tasks -")
	case ListInProgress:
		fmt.Println("- Printing In Progress Tasks -")
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDESCRIPTION\tSTATUS\tCREATED\tUPDATED")

	for _, task := range s.tasks {
		if lt == ListAll || ListType(task.Status) == lt {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
				task.ID,
				task.Description,
				task.Status,
				task.CreatedAt.Format("02.01.2006 15:04"),
				task.UpdatedAt.Format("02.01.2006 15:04"),
			)
		}
	}

	w.Flush()

	return nil
}

func findTaskByID(tasks []Task, id int) (int, bool) {
	for i, task := range tasks {
		if task.ID == id {
			return i, true
		}
	}

	return -1, false
}
