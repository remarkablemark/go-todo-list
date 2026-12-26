package main

import (
	"bytes"
	"testing"
)

func TestAddTodo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "add empty", in: "", want: "Todo added: "},
		{name: "add item", in: "Buy eggs", want: "Todo added: Buy eggs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := bytes.NewBufferString(tt.in)
			var output bytes.Buffer

			if err := addTodo(input, &output); err != nil {
				t.Fatalf("addTodo returned an error: %v", err)
			}

			if got := output.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}
