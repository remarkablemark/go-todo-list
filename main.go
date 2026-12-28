package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	if err := todoList(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

var todos []string

// todoList runs the interactive application.
func todoList(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)

	fmt.Println("Welcome to todo list!")
	fmt.Println("Type 'help' for commands or 'exit' to quit.")

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			return scanner.Err()
		}

		command := strings.TrimSpace(scanner.Text())

		shouldContinue, err := handleCommand(command, scanner, out)
		if err != nil {
			return err
		}

		if !shouldContinue {
			return nil
		}
	}
}

// handleCommand dispatches and executes commands.
func handleCommand(command string, scanner *bufio.Scanner, out io.Writer) (bool, error) {
	switch command {
	case "exit", "quit":
		if _, err := fmt.Fprintln(out, "Goodbye!"); err != nil {
			return false, err
		}

		return false, nil

	case "help":
		if _, err := fmt.Fprintln(out, "Available commands:"); err != nil {
			return false, err
		}

		fmt.Println("  add - Add a todo")
		fmt.Println("  help - Show commands")
		fmt.Println("  exit - Quit the terminal")

		return true, nil

	case "add":
		fmt.Print("Add todo: ")

		if !scanner.Scan() {
			return false, scanner.Err()
		}

		addTodo(scanner.Text(), out)

		return true, nil

	case "":
		return true, nil

	default:
		if _, err := fmt.Fprintln(out, "Unknown command:", command); err != nil {
			return false, err
		}

		return true, nil
	}
}

// addTodo adds a todo.
func addTodo(todo string, out io.Writer) string {
	todo = strings.TrimSpace(todo)

	if todo != "" {
		todos = append(todos, todo)

		if _, err := fmt.Fprintf(out, "Added todo: %s\n", todo); err != nil {
			return ""
		}

		return todo
	}

	return ""
}
