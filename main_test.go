package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTodoList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "unknown", in: "unknown\nexit", want: "Unknown command: unknown"},
		{name: "exit", in: "exit", want: "Goodbye!"},
		{name: "help", in: "help\nexit", want: "Available commands:"},
		{name: "list 0 todos", in: "list\nexit", want: "There are no todos"},
		{name: "delete 0 todos", in: "del\nexit", want: "There are no todos"},
		{name: "add todo", in: "add\nBuy eggs\nexit", want: "Added: Buy eggs"},
		{name: "list 1 todo", in: "list\nexit", want: "Todos:\n1. Buy eggs"},
		{name: "delete 1 todo", in: "del\n1\nexit", want: "Deleted: Buy eggs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := bytes.NewBufferString(tt.in)
			var output bytes.Buffer

			if err := todoList(input, &output); err != nil {
				t.Fatalf("todoList returned an error: %v", err)
			}

			if got := output.String(); !strings.Contains(got, tt.want) {
				t.Errorf("output = %q, want it to contain %q", got, tt.want)
			}
		})
	}
}
