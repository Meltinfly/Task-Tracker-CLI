# Task Tracker CLI

A simple command-line task tracker written in Go. It allows you to manage tasks directly from your terminal and stores them locally in a JSON file.

This project was built as a learning exercise to practice Go fundamentals, application structure, file handling, error handling, and testing.

## Features

- Add new tasks
- Update task descriptions
- Delete tasks
- List all tasks
- Filter tasks by status
- Mark tasks as `todo`, `in-progress`, or `done`
- Automatically assign task IDs
- Track task creation and last update timestamps
- Persist tasks in a local JSON file

## Requirements

- Go 1.21 or later

## Installation

Clone the repository:

```bash
git clone https://github.com/Meltinfly/task-tracker-cli.git
cd task-tracker-cli
```

Build the executable:

```bash
go build -o task-cli ./cmd/task-cli
```

## Usage

Run commands using the built executable:

```bash
./task-cli <command> [arguments]
```

### Add a task

```bash
./task-cli add "Buy groceries"
```

### Update a task

```bash
./task-cli update 1 "Buy groceries and milk"
```

### Delete a task

```bash
./task-cli delete 1
```

### Mark a task as in progress

```bash
./task-cli mark-in-progress 1
```

### Mark a task as done

```bash
./task-cli mark-done 1
```

### List all tasks

```bash
./task-cli list
```

### Filter tasks by status

```bash
./task-cli list todo
./task-cli list in-progress
./task-cli list done
```

> Note: Adjust command names and arguments above if your CLI implementation uses different names.

## Data Storage

Tasks are stored locally in a JSON file named `tasks.json`.

Each task contains:

- `id` — unique task identifier
- `description` — task description
- `status` — current task status
- `createdAt` — task creation timestamp
- `updatedAt` — last modification timestamp

The JSON file is created automatically when needed.

## Project Structure

- `cmd/task-cli` — application entry point
- `internal/cli` — command-line argument handling and output formatting
- `internal/task` — task model and business logic
- `internal/storage` — JSON persistence implementation

## Learning Objectives

This project was developed to practice:

- Go packages and project organization
- Structs, methods, and interfaces
- Error handling
- Slices and data manipulation
- JSON encoding and decoding
- File system operations
- Unit testing and dependency isolation