# TaskMaster

TaskMaster is a small command-line task management application written in Go. It provides simple task CRUD, time tracking, and project grouping backed by a JSON file in your home directory.

Key features
- Add tasks with title, description, project, priority and due date
- List tasks (optionally filter by project)
- Mark tasks complete
- Delete tasks
- Add time spent on a task

Requirements
- Go 1.25+ (module-aware)

Installation

From the `taskmaster` module root (this folder):

```bash
# Build a local binary
cd /home/ahmad/Project/Golang/taskmaster
go build -o taskmaster

# Or install to your $GOBIN
go install ./...
```

Running without building:

```bash
go run ./cmd/taskmaster
```

Usage

Binary name: `taskmaster` (the cobra root command is defined in `cmd/taskmaster`)

General form:

```
taskmaster <command> [arguments] [flags]
```

Commands (discovered from `cmd/taskmaster`):

- `add [title]`
  - Add a new task. Required positional: `title`.
  - Flags:
    - `-p, --project` string — project name
    - `-d, --description` string — task description
    - `-r, --priority` int — task priority (1 = Low, 2 = Medium, 3 = High). Default: 2 (Medium)
    - `-u, --due` string — due date in `YYYY-MM-DD` format. Default: 7 days from now
  - Example:

    ```bash
    taskmaster add "Write README" -p docs -d "Add README for project" -r 2 -u 2026-01-10
    ```

- `list`
  - List all tasks. Flags:
    - `-p, --project` string — filter by project
  - Example:

    ```bash
    taskmaster list
    taskmaster list -p docs
    ```

- `complete [task-id]`
  - Mark a task complete by ID
  - Example:

    ```bash
    taskmaster complete 1
    ```

- `delete [task-id]`
  - Delete a task by ID
  - Example:

    ```bash
    taskmaster delete 1
    ```

- `time [task-id] [minutes]`
  - Add time (in minutes) spent on the task
  - Example:

    ```bash
    taskmaster time 1 30
    ```

Storage details

- Task data is persisted to a JSON file in your home directory: `$HOME/.taskmaster/tasks.json`.
- The storage implementation lives in `internal/storage` and exposes a simple map-based JSON store.

Project structure

- `cmd/taskmaster` — cobra command definitions and CLI entrypoint
- `internal/task` — task model and helper methods
- `internal/storage` — JSON-backed storage for tasks

Development

- Build all packages:

```bash
cd /home/ahmad/Project/Golang/taskmaster
go build ./...
```

- Run tests:

```bash
go test ./...
```

Notes and troubleshooting

- If the CLI fails to start because it cannot create the storage directory, ensure your user has permission to create `~/.taskmaster`.
- Due dates must be provided in `YYYY-MM-DD` format; the CLI validates the format when adding tasks.

License

- No license file is included in the repository by default. If you want to publish or share the project, add a `LICENSE` file.

Next steps (optional)

- Add richer listing output (table or JSON flag)
- Add tests that cover CLI command behavior
- Add subcommands for projects and reports
