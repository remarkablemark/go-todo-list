package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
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
		fmt.Println("  del  - Delete a todo")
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

	case "list", "show":
		if hasTodos, err := checkTodos(out); !hasTodos || err != nil {
			if !hasTodos {
				return true, nil
			}

			return false, err
		}

		if err := listTodos(out); err != nil {
			return false, err
		}

		return true, nil

	case "del", "delete":
		if hasTodos, err := checkTodos(out); !hasTodos || err != nil {
			if !hasTodos {
				return true, nil
			}

			return false, err
		}

		if err := listTodos(out); err != nil {
			return false, err
		}

		fmt.Print("Enter a number: ")

		if !scanner.Scan() {
			return false, scanner.Err()
		}

		if err := deleteTodo(scanner.Text(), out); err != nil {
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
	if _, err := fmt.Fprintln(out, "Added:", todo); err != nil {
		return err
	}

	return nil
}

// listTodos lists todos.
func listTodos(out io.Writer) error {
	if _, err := fmt.Fprintln(out, "Todos:"); err != nil {
		return err
	}

	for i, todo := range todos {
		if _, err := fmt.Fprintf(out, "%d. %s\n", i+1, todo); err != nil {
			return err
		}
	}

	return nil
}

// deleteTodo deletes a todo.
func deleteTodo(number string, out io.Writer) error {
	number = strings.TrimSpace(number)

	if number == "" {
		return nil
	}

	num, err := strconv.Atoi(number)
	if err != nil {
		return err
	}

	todo := todos[num-1]
	todos = slices.Delete(todos, num-1, num)

	if _, err := fmt.Fprintln(out, "Deleted:", todo); err != nil {
		return err
	}

	return nil
}

// checkTodos checks if there are todos.
func checkTodos(out io.Writer) (bool, error) {
	if len(todos) > 0 {
		return true, nil
	}

	if _, err := fmt.Fprintln(out, "There are no todos"); err != nil {
		return false, err
	}

	return false, nil
}
