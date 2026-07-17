# My Contributing Guidelines for go-omni-api

This document outlines my personal development workflow, branch strategy, commit conventions, and pull request process for maintaining **go-omni-api**. It serves as both a reference for my work and a guide for anyone interested in understanding my development approach.

---

## Table of Contents

1. [Development Setup](#development-setup)
2. [Branching Strategy](#branching-strategy)
3. [Commit Conventions](#commit-conventions)
4. [Pull Request Workflow](#pull-request-workflow)
5. [Code Standards](#code-standards)
6. [Testing](#testing)
7. [Documentation](#documentation)
8. [Project Goals](#project-goals)

---

## Development Setup

### Prerequisites

I work with:
- **Go 1.26.4+** ([Install Go](https://golang.org/doc/install))
- **PostgreSQL 13+** (for Ent ORM)
- **Git** 2.30+
- **Make** (for automation)

### My Local Environment

1. **Clone the repository:**
   ```bash
   git clone https://github.com/nxthxnael/go-omni-api.git
   cd go-omni-api
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   go mod tidy
   ```

3. **Set up my environment:**
   ```bash
   cp .env.example .env
   # Configure local database and settings
   ```

4. **Initialize the database:**
   ```bash
   go run ./ent/migrate/main.go
   ```

5. **Verify everything works:**
   ```bash
   go test ./...
   go build -o task-api ./cmd/main.go
   ```

---

## Branching Strategy

I follow **GitHub Flow** tailored for my personal workflow. This keeps things clean and organized while I develop multiple transport layers simultaneously.

### Primary Branch

- **`main`** — My production-ready code. This is what I consider stable and deployable. I never commit directly here; everything goes through pull requests and review.

### My Feature Branches

I create short-lived branches from `main` following this naming pattern:

```
<type>/<scope>-<description>
```

#### Branch Types

- **`feature/`** — New features I'm building (endpoints, transports, capabilities)
- **`fix/`** — Bug fixes
- **`refactor/`** — Code cleanup and restructuring
- **`test/`** — Test coverage improvements
- **`docs/`** — Documentation updates
- **`chore/`** — Dependencies, tooling, build scripts
- **`experiment/`** — Experimental work (not meant for production)

#### Scopes (Aligned with My Architecture)

- **`rest`** — REST API work (Fiber)
- **`grpc`** — gRPC transport layer
- **`websocket`** — WebSocket transport layer
- **`domain`** — Domain logic and business rules
- **`ent`** — Ent ORM schema and migrations
- **`auth`** — Authentication and authorization
- **`middleware`** — Cross-cutting concerns
- **`infra`** — Infrastructure, Docker, deployment
- **`config`** — Configuration management
- **`core`** — Utilities and helpers

#### My Branch Examples

```bash
# Adding new gRPC endpoint for real-time task updates
git checkout -b feature/grpc-task-streaming

# Fixing a nil pointer crash in middleware
git checkout -b fix/rest-middleware-panic

# Expanding test coverage for domain service
git checkout -b test/domain-task-service-coverage

# Exploring a new auth approach
git checkout -b experiment/auth-jwt-middleware

# Refactoring the Ent schema
git checkout -b refactor/ent-schema-optimization

# Upgrading dependencies
git checkout -b chore/deps-update
```

### How I Work with Branches

1. **Create from main:**
   ```bash
   git checkout main
   git pull origin main
   git checkout -b feature/my-feature
   ```

2. **Push to remote:**
   ```bash
   git push -u origin feature/my-feature
   ```

3. **Work and commit frequently:**
   ```bash
   git add .
   git commit -m "feat(grpc): implement task subscription endpoint"
   git push origin feature/my-feature
   ```

4. **Open a self-review PR** (see [Pull Request Workflow](#pull-request-workflow))

5. **Delete after merging:**
   ```bash
   git branch -d feature/my-feature
   git push origin --delete feature/my-feature
   ```

---

## Commit Conventions

I use **Conventional Commits** to keep my git history clean and semantic. Every commit follows this structure:

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Commit Type

One of these types:

- **`feat`** — A new feature or capability I'm adding
- **`fix`** — Fixing a bug
- **`refactor`** — Code cleanup without changing behavior
- **`perf`** — Performance improvements
- **`test`** — Adding or updating tests
- **`docs`** — Documentation changes
- **`chore`** — Dependencies, configuration, tooling
- **`ci`** — CI/CD pipeline updates
- **`style`** — Code formatting (rarely used, handled by go fmt)

### Scope

The area of the codebase:

- `rest` — REST API (Fiber)
- `grpc` — gRPC transport
- `websocket` — WebSocket transport
- `domain` — Domain/business logic
- `ent` — Ent ORM, schema, models
- `auth` — Authentication
- `middleware` — Middleware
- `infra` — Infrastructure
- `config` — Configuration
- `core` — Core utilities
- `db` — Database operations

### Subject Line

- Imperative mood: "add feature" not "added feature"
- Lowercase first letter
- No period
- ~50 characters max
- Specific and descriptive

### Body (When Needed)

- Explains *why* I made the change, not *what* (the diff shows that)
- Reference related issues: `Fixes #123`, `Related to #456`
- Wrapped at 72 characters

### Footer (Optional)

For breaking changes or notes:

```
BREAKING CHANGE: description
Closes #123
```

### My Commit Examples

**A new feature:**
```
feat(grpc): implement bidirectional task streaming

Added task subscription endpoint that allows clients to receive
real-time updates when tasks are created, updated, or deleted.
Uses gRPC server streaming with context cancellation for graceful
shutdown.

Implements requirements from architecture design for async updates.
```

**A bug fix:**
```
fix(rest): handle nil pointer in error middleware

The error handler didn't check for nil context before accessing
headers. This caused panics during timeout scenarios.

Added defensive check and improved error logging for visibility.

Fixes #42
```

**Performance work:**
```
perf(domain): cache validation rule compilation

Pre-compile regex patterns during service initialization instead
of recompiling on every task validation. Reduces CPU overhead
by ~20% under load testing.
```

**Testing:**
```
test(domain): expand task status transition coverage

Added comprehensive tests for all valid and invalid status
transitions. Includes edge cases for concurrent updates.
```

**Refactoring:**
```
refactor(ent): consolidate schema migrations

Merged three separate migration files into one coherent schema
definition for better maintainability and clarity.
```

**Dependencies:**
```
chore(deps): upgrade Fiber to v2.53.0

Updated web framework for security patches and HTTP/2 improvements.
```

---

## Pull Request Workflow

I use pull requests even on this personal project because it gives me:
- A chance to review my own work before merging to main
- Clear history of what changed and why
- A safe testing ground before production
- Better commit organization

### Before Opening a PR

1. **Sync with main:**
   ```bash
   git fetch origin
   git rebase origin/main
   ```

2. **Test locally:**
   ```bash
   go test ./...
   go vet ./...
   go fmt ./...
   ```

3. **Check for accidental files:**
   ```bash
   git diff --cached
   ```

4. **Update docs** if I changed behavior

### Creating the PR

1. **Push my branch:**
   ```bash
   git push origin feature/my-feature
   ```

2. **Open PR with:**
   - **Title:** Clear summary (conventional commit format)
   - **Description:** What, why, and how
   - **Labels:** Relevant tags for tracking

### My PR Description Template

```markdown
## What's happening here?

Brief description of what I'm adding or fixing.

## Why did I do this?

The problem I'm solving or the benefit this provides.

## How did I approach it?

High-level overview of my implementation.

## How should I test this?

Steps to verify the change works as intended.

## Testing Checklist

- [ ] Unit tests added/updated
- [ ] Integration tests added/updated
- [ ] Manual testing completed
- [ ] No breaking changes to existing APIs
- [ ] No new warnings or errors

## Related Issues

Fixes #123
Related to #456

## Notes

Any additional context or gotchas.
```

### My PR Review Process

- **Self-review first:** Check diff for obvious issues
- **Run tests:** Ensure all pass locally
- **Review code quality:** Does it match my standards?
- **Consider architecture:** Does it fit the Clean Architecture?
- **Plan cleanup:** Any tech debt to note?

### Merging

I use **squash and merge** most of the time to keep main's history clean with one commit per feature. Occasionally I use **rebase and merge** for multi-commit features worth preserving.

After merge:
- Delete the feature branch
- Monitor that everything still works
- Deploy if applicable

---

## Code Standards

I maintain these standards to keep my codebase clean and professional.

### Go Style

- **Format:** Run `go fmt ./...` before every commit
- **Lint:** Run the lint target before every commit
  ```bash
  make lint
  ```
  This automatically runs golangci-lint run ./... via my Makefile.
- **Naming:**
  - Packages: lowercase, single word when possible
  - Functions: CamelCase (exported) or camelCase (private)
  - Constants: UPPER_CASE for package-level
  - Avoid single-letter variable names except in loops
- **Error handling:** Always handle explicitly, never ignore
- **Comments:** Document all exported functions and types

### Architecture Respect

I maintain Clean Architecture separation:

- **`cmd/`** — Entry points for each transport
- **`internal/domain/`** — Pure business logic, no external deps
- **`internal/delivery/`** — REST, gRPC, WebSocket handlers
- **`internal/repository/`** — Data access with Ent ORM
- **`internal/middleware/`** — Cross-cutting concerns
- **`config/`** — Configuration
- **`ent/`** — Ent schema and generated code

### Import Organization

I organize imports in three groups:

```go
import (
	"context"        // Standard library
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"  // Third-party
	"entgo.io/ent"

	"github.com/nxthxnael/task-api-go/internal/domain"  // Local
	"github.com/nxthxnael/task-api-go/config"
)
```

---

## Testing

Testing is crucial for confidence in my multi-transport architecture.

### My Testing Standards

- **Domain logic:** 100% coverage (this is the business logic)
- **API handlers:** 80%+ coverage (REST endpoints, gRPC methods)
- **Repositories:** 70%+ coverage (data access)
- **Infrastructure:** As needed (deployment, config)

### Running Tests

```bash
# Everything
go test ./...

# With coverage report
go test -cover ./...

# Specific package
go test ./internal/domain/...

# Verbose output
go test -v ./...

# Detect race conditions
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### My Test Structure

I follow Arrange-Act-Assert:

```go
func TestTaskService_CreateTask_ValidInput(t *testing.T) {
	// Arrange
	service := domain.NewTaskService(mockRepo)
	input := &domain.CreateTaskInput{
		Title:       "Complete API design",
		Description: "Design the REST and gRPC interfaces",
	}

	// Act
	task, err := service.CreateTask(context.Background(), input)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Title != input.Title {
		t.Errorf("title mismatch: got %q, want %q", task.Title, input.Title)
	}
}
```

### Table-Driven Tests

For multiple scenarios, I use table-driven tests:

```go
func TestTaskRepository_GetByID(t *testing.T) {
	tests := []struct {
		name    string
		taskID  string
		want    *domain.Task
		wantErr bool
	}{
		{"valid ID", "task-123", &domain.Task{ID: "task-123"}, false},
		{"invalid ID format", "", nil, true},
		{"non-existent ID", "unknown", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByID(context.Background(), tt.taskID)
			if (err != nil) != tt.wantErr {
				t.Errorf("error mismatch: got %v, want err=%v", err, tt.wantErr)
			}
		})
	}
}
```

---

## Documentation

### What I Document

- **Public functions/types:** Always include doc comments
- **Complex algorithms:** Explain the approach
- **Architecture decisions:** Note *why* I chose an approach
- **API changes:** Update examples and README
- **Setup changes:** Update setup instructions

### Doc Comment Style

```go
// User represents a system user with authentication.
// It implements the domain.Entity interface.
type User struct {
	ID    string
	Email string
}

// CreateTask creates a new task and persists it.
// It returns an error if validation fails or the database is unavailable.
func (s *TaskService) CreateTask(ctx context.Context, input *CreateTaskInput) (*Task, error) {
	// implementation
}
```

### README Maintenance

I update the README when:
- Adding a new transport layer (REST, gRPC, WebSocket)
- Changing architecture significantly
- Adding new dependencies
- Updating setup instructions
- Adding new API endpoints

---

## Project Goals

This project is my demonstration of mastery in Go architecture. Key objectives:

1. **Clean Architecture** — Proper separation of concerns across domain, delivery, and repository layers
2. **Poly-transport design** — Seamlessly swap between REST (Fiber), gRPC, and WebSockets
3. **Production readiness** — Proper error handling, logging, testing, and deployment
4. **Code quality** — High standards for readability, maintainability, and performance
5. **Learning** — Exploring advanced Go patterns, ORM usage, and system design

### What I'm Learning

- Advanced Go patterns and idioms
- Multi-transport architecture
- Ent ORM for database abstraction
- Fiber web framework
- gRPC service design
- Clean Architecture principles in practice
- Infrastructure as Code

---

## My Development Workflow in Practice

A typical day working on this project:

1. **Start work on a feature:**
   ```bash
   git checkout main && git pull origin main
   git checkout -b feature/grpc-new-endpoint
   ```

2. **Make changes and test:**
   ```bash
   go test ./...
   go run ./cmd/grpc/main.go
   ```

3. **Commit with semantic messages:**
   ```bash
   git add .
   git commit -m "feat(grpc): add GetTaskById streaming endpoint"
   ```

4. **Push and open PR:**
   ```bash
   git push origin feature/grpc-new-endpoint
   # Open PR on GitHub
   ```

5. **Review and self-test:**
   - Check diff carefully
   - Verify tests pass
   - Consider edge cases

6. **Merge to main:**
   - Squash and merge for cleaner history
   - Delete feature branch

7. **Deploy or continue:**
   - If stable, consider deployment
   - Otherwise, continue with next feature

---

## Notes for Future Me

- **Keep main stable** — It should always be deployable
- **Test thoroughly** — Don't rush testing, it saves debugging time
- **Document as you go** — Future me will thank you
- **Commit frequently** — Easier to review small changes
- **Refactor often** — Keep the codebase clean
- **Learn from mistakes** — Each issue is a learning opportunity
