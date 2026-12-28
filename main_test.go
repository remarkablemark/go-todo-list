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
		{name: "add todo", in: "add\nBuy eggs\nexit", want: "Added todo: Buy eggs"},
		{name: "list todos", in: "list\nexit", want: "Todos: [Buy eggs]"},
		{name: "help", in: "help\nexit", want: "Available commands:"},
		{name: "exit", in: "exit", want: "Goodbye!"},
		{name: "unknown", in: "unknown\nexit", want: "Unknown command: unknown"},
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
