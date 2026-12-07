package cli

import (
	"errors"
	"strconv"
	"task-tracker-cli/internal/task"
)

var (
	ErrInvalidCommand   = errors.New("invalid command")
	ErrDescriptionLengh = errors.New("Description Length over maximum length (25)")
	ErrInvalidID        = errors.New("invalid id must be an integer")
)

type CLI struct {
	service *task.Service
}

func New(service *task.Service) *CLI {
	return &CLI{service: service}
}

func (c *CLI) Execute(args []string) error {
	if len(args) < 1 {
		return ErrInvalidCommand
	} else if len(args) < 2 && args[0] != "list" {
		return ErrInvalidCommand
	} else if len(args) > 2 && args[0] != "update" {
		return ErrInvalidCommand
	}

	switch args[0] {
	case "add":
		return c.handleAdd(args)
	case "update":
		return c.handleUpdate(args)
	case "mark-todo", "mark-in-progress", "mark-done":
		return c.handleMark(args)
	case "delete":
		return c.handleDelete(args)
	case "list":
		return c.handleList(args)
	}

	return nil
}

func (c *CLI) handleAdd(args []string) error {
	if len(args[1]) > 25 {
		return ErrDescriptionLengh
	}

	return c.service.Add(args[1])
}

func (c *CLI) handleUpdate(args []string) error {
	if len(args[2]) > 25 {
		return ErrDescriptionLengh
	}

	id, err := strconv.Atoi(args[1])
	if err != nil {
		return ErrInvalidID
	}

	return c.service.Update(id, args[2])
}

func (c *CLI) handleMark(args []string) error {
	id, err := strconv.Atoi(args[1])
	if err != nil {
		return ErrInvalidID
	}

	switch args[0] {
	case "mark-in-progress":
		return c.service.MarkTaskStatus(id, task.StatusInProgress)
	case "mark-done":
		return c.service.MarkTaskStatus(id, task.StatusDone)
	case "mark-todo":
		return c.service.MarkTaskStatus(id, task.StatusTodo)
	}

	return ErrInvalidCommand
}

func (c *CLI) handleDelete(args []string) error {
	id, err := strconv.Atoi(args[1])
	if err != nil {
		return ErrInvalidID
	}

	return c.service.Delete(id)
}

func (c *CLI) handleList(args []string) error {
	if len(args) == 1 {
		return c.service.List(task.ListAll)
	}
	switch args[1] {
	case "done":
		return c.service.List(task.ListDone)
	case "todo":
		return c.service.List(task.ListTodo)
	case "in-progress":
		return c.service.List(task.ListInProgress)
	}

	return ErrInvalidCommand
}
