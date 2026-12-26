# go-todo-list

🐹 Go to-do list.

## Requirements

- [Go](https://go.dev/dl/) 1.27+

## Setup

Clone the repository:

```sh
git clone https://github.com/remarkablemark/go-todo-list.git
cd go-todo-list
```

## Usage

Run the program:

```sh
go run .
# Hello, world!

go run . Name
# Hello, Name!
```

Or build and run the binary:

```sh
make build
./bin/go-todo-list Name
```

## Commands

Run the program (`make run ARGS=Name` passes an argument):

```sh
make run
```
Build the binary at `bin/go-todo-list`:

```sh
make build
```

Run tests with the race detector and coverage:

```sh
make test
```

Run [golangci-lint](https://golangci-lint.run/):

```sh
make lint
```

Format the code with `go fmt`:

```sh
make fmt
```

Remove build artifacts:

```sh
make clean
```

## License

[MIT](LICENSE)
