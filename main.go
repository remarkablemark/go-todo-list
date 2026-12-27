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

func todoList(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)

	fmt.Println("Welcome to todo list!")
	fmt.Println("Type 'help' for commands or 'exit' to quit.")

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			return scanner.Err()
		}

		input := strings.TrimSpace(scanner.Text())

		switch input {
		case "":
			continue

		case "add":
			fmt.Print("Add todo: ")

			if !scanner.Scan() {
				return scanner.Err()
			}

			todo := strings.TrimSpace(scanner.Text())
			if _, err := fmt.Fprintf(out, "Added todo: %s\n", todo); err != nil {
				return err
			}

		case "exit", "quit":
			if _, err := fmt.Fprintln(out, "Goodbye!"); err != nil {
				return err
			}
			return nil

		case "help":
			fmt.Println("Available commands:")
			fmt.Println("  add - Add a todo item")
			fmt.Println("  help - Show commands")
			fmt.Println("  exit - Quit the terminal")

		default:
			fmt.Println("Unknown command:", input)
		}
	}
}
