package main

import "testing"

func TestGreet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "default", in: "world", want: "Hello, world!"},
		{name: "named", in: "Person", want: "Hello, Person!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := greet(tt.in); got != tt.want {
				t.Errorf("greet(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
