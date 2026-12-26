# go-template

🐹 Go project template.

## Requirements

- [Go](https://go.dev/dl/) 1.27+

## Setup

Clone the repository:

```sh
git clone https://github.com/remarkablemark/go-template.git
cd go-template
```

Update the module path to match your repository:

```sh
go mod edit -module github.com/<username>/<repository>
```

Optionally, rename the `BINARY` value in the [Makefile](Makefile):

```sh
sed -i '' -e 's/go-template/my-project/g' Makefile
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
./bin/go-template Name
```

## Commands

Run the program (`make run ARGS=Name` passes an argument):

```sh
make run
```
Build the binary at `bin/go-template`:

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
