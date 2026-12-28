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

		fmt.Println("  add  - Add a todo")
		fmt.Println("  list - List todos")
		fmt.Println("  help - Show commands")
		fmt.Println("  exit - Quit the terminal")

		return true, nil

	case "add":
		fmt.Print("Add todo: ")

		if !scanner.Scan() {
			return false, scanner.Err()
		}

		if err := addTodo(scanner.Text(), out); err != nil {
			return false, err
		}

		return true, nil

	case "list":
		if err := listTodos(out); err != nil {
			return false, err
		}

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
func addTodo(todo string, out io.Writer) error {
	todo = strings.TrimSpace(todo)

	if todo == "" {
		return nil
	}

	todos = append(todos, todo)
	if _, err := fmt.Fprintln(out, "Added todo:", todo); err != nil {
		return err
	}

	return nil
}

// listTodos list todos.
func listTodos(out io.Writer) error {
	if _, err := fmt.Fprintln(out, "Todos:", todos); err != nil {
		return err
	}

	return nil
}
