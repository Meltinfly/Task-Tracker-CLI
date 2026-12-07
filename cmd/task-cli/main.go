package main

import (
	"fmt"
	"os"
	"task-tracker-cli/internal/cli"
	"task-tracker-cli/internal/storage"
	"task-tracker-cli/internal/task"
)

func main() {
	repository := storage.NewJSONRepository("tasks.json")

	service, err := task.NewService(repository)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	cli := cli.New(service)

	if err := cli.Execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
