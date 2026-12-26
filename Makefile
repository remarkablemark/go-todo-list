BINARY := go-todo-list
ARGS   ?=
GO     ?= go

.PHONY: build run test lint fmt clean

build:
	$(GO) build -o bin/$(BINARY) .

run:
	$(GO) run . $(ARGS)

test:
	$(GO) test -race -cover ./...

lint:
	$(GO) tool golangci-lint run

fmt:
	$(GO) fmt ./...

clean:
	rm -rf bin
