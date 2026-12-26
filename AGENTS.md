# AGENTS.md

Development guidelines for this Go project template (Go 1.27+)

## Quick Start

```sh
make run
make test
make lint
```

## Commands

```sh
make build  # Build bin/go-template
make run    # Run the program
make test   # Run go test -race -cover ./...
make lint   # Run go tool golangci-lint run
make fmt    # Run go fmt ./...
make clean  # Remove bin/
```

## Code Style

- Format Go code with `gofmt`
- Prefer the standard library over adding runtime dependencies
- Run `go mod tidy` after changing dependencies
- Keep main concise; put testable logic in small functions
- Keep changes focused and avoid editing generated files by hand

## Testing

- Add or update tests when changing behavior
- Prefer table-driven tests
- Use `t.Parallel()` when tests are independent and don't mutate shared state

## Commit Messages

- Follow Conventional Commits `<type>[optional scope]: <description>`

## Project Structure

```
.
├── .github/workflows/  # CI workflows (test, lint, commitlint)
├── .golangci.yml       # golangci-lint configuration
├── main.go             # Program entry point
├── main_test.go        # Unit tests
├── Makefile            # Development commands
├── go.mod              # Module and tool dependency definition
└── go.sum              # Dependency checksums
```

## Quality Checks

```sh
make fmt && make lint && make test
```
