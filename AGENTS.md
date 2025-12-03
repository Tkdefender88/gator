# AGENTS.md - Gator Project Guide

This document provides essential information for agents working on the gator codebase.

## Project Overview

**Gator** is a CLI-based feed aggregator written in Go. It's a modular command-based application that manages RSS feed subscriptions, with local user configuration and PostgreSQL database integration for persistence.

- **Language**: Go 1.25.0
- **Module**: `github.com/Tkdefender88/gator`
- **Architecture**: Command-based CLI with config management and database integration
- **Database**: PostgreSQL (via docker-compose)

## Project Structure

```
gator/
├── main.go                  # Entry point, command registration, and dispatcher
├── go.mod                   # Go module definition
├── docker-compose.yml       # PostgreSQL service definition
├── sql/
│   └── schema/             # Database migration files (goose format)
│       └── 20251202212318_user.sql
└── internal/
    └── config/
        └── config.go       # Configuration management (JSON-based)
```

## Key Architecture Components

### Command System (main.go)

The application uses a simple command dispatcher pattern:

- **Command struct**: Represents a CLI command with name and arguments
- **Commands struct**: Holds a map of command handlers and implements `Run()` to dispatch
- **Handler functions**: All handlers have signature `func(*State, Command) error`
- **State**: Singleton holding application state (currently config)

Example registration:
```go
commands.Register("login", loginHandler)
```

All command handlers must be registered in `main()` before parsing CLI args.

### Configuration (internal/config/config.go)

- **Config file location**: `~/.gatorconfig.json` (in user home directory)
- **Config format**: JSON with fields `db_url` and `current_user_name`
- **Config struct**:
  ```go
  type Config struct {
    DbURL string `json:"db_url"`
    User  string `json:"current_user_name"`
  }
  ```
- **Reading**: `config.Read()` - reads from home dir, errors if file missing
- **Writing**: `config.SetUser(user string)` - updates User field and persists to JSON
- **Persistence**: File is opened with `O_RDWR|O_TRUNC` flags (truncates and rewrites entire file)

**Gotcha**: Config file must exist before running the app. No auto-initialization.

### Database

- **Engine**: PostgreSQL 15 (via docker-compose)
- **Port**: 5432 (host)
- **Migration tool**: goose (implied by SQL file naming: `YYYYMMDDHHMMSS_description.sql`)
- **Schema**: Currently one migration creating `user` table with UUID primary key, timestamps, and unique name field
- **Volume mapping**: `./db-data/` for persistence, `./init.sql` for initialization script

### No External Dependencies (yet)

Currently using only Go standard library. No third-party packages in `go.mod`.

## Build and Run

### Build
```bash
go build
```
Creates executable named `gator` in current directory.

### Run
```bash
./gator login <username>
```

### Database Setup
```bash
docker-compose up -d
```
Starts PostgreSQL service. Initialize database with custom script or apply migrations via goose CLI.

### Test
No tests currently exist in the codebase.

## Code Patterns and Conventions

### Error Handling
- Use `fmt.Errorf()` with `%w` wrapper for error context
- Always return errors to caller rather than logging internally
- Main function handles final error printing and exit codes

Example:
```go
if err := state.config.SetUser(cmd.Args[0]); err != nil {
    return fmt.Errorf("failed to log user in: %w", err)
}
```

### Command Handlers
- Must check argument count and return error if invalid
- Must return error on any failure (handler prints nothing to stdout on error)
- Success output uses `fmt.Printf()` directly
- Signature: `func(state *State, cmd Command) error`

### File Organization
- **main.go**: Entry point, command registration, CLI arg parsing, error handling
- **internal/config/**: Config management (package-private to avoid external dependencies)
- **sql/schema/**: Database migrations

### Naming Conventions
- Functions: CamelCase (`loginHandler`, `SetUser`, `ReadFile`)
- Constants: PascalCase (`configFileName`)
- Variables: camelCase
- Package names: lowercase, single word

### JSON Handling
- Use struct tags for JSON field mapping: `` `json:"field_name"` ``
- Decode with `json.NewDecoder(bytes.NewReader(data))`
- Encode with `json.NewEncoder(file)`

## Important Gotchas

1. **Config file must exist**: `config.Read()` fails if `~/.gatorconfig.json` doesn't exist. No auto-creation or defaults.

2. **File handle not closed**: In `config.go:46`, the file opened by `os.OpenFile()` is never explicitly closed. This should be deferred in production.

3. **No help command**: CLI errors if no command specified but no built-in `help` command exists yet.

4. **State is reference-based**: `State` holds a pointer to `Config`, so mutations persist to the original.

5. **Error wrapping format**: Use `%w` in `fmt.Errorf()` to preserve error chain; this is the Go idiom.

## Adding New Features

### Adding a Command Handler
1. Write handler function with signature `func(state *State, cmd Command) error`
2. Check argument count and return error if invalid
3. Perform work, return errors if needed
4. Register in `main()` with `commands.Register("cmdname", handlerFunc)`
5. Handler is now accessible via CLI: `./gator cmdname arg1 arg2`

### Adding Configuration Fields
1. Add field to `Config` struct in `internal/config/config.go` with JSON tag
2. Update `config.Read()` and `SetUser()` if needed
3. Access via `state.config.FieldName`

### Database Migrations
1. Create new file in `sql/schema/` with format `YYYYMMDDhhmmss_description.sql`
2. Write SQL with `-- +goose Up` and `-- +goose Down` markers
3. Apply migrations with: `goose postgres "postgres://..." up`

## Development Workflow

1. **Edit code** in `internal/` or `main.go`
2. **Build**: `go build` (catches compile errors)
3. **Test locally**: `./gator <command> <args>`
4. **Database testing**: Start docker-compose, apply migrations, test persistence
5. **No linting configured**: Add `golangci-lint` config if standards needed

## Next Steps (Observations)

- **No package structure**: Everything in main.go or single-file packages. Consider multi-package architecture for feed management.
- **No database querying**: Config talks to PostgreSQL via URL but no actual queries yet. Add database/sql integration when adding feed operations.
- **No tests**: Consider adding unit tests, especially for config management and command handlers.
- **Error on missing config**: Could provide better UX with config initialization script.
- **File handle leak**: Fix the unclosed file in `SetUser()`.
