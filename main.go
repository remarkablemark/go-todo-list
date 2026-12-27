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
	reader := bufio.NewReader(in)

	fmt.Println("Welcome to todo list!")
	fmt.Println("Type 'help' for commands or 'exit' to quit.")

	for {
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}

		input = strings.TrimSpace(input)

		switch input {
		case "":
			continue

		case "add":
			fmt.Print("Add todo: ")

			todo, err := reader.ReadString('\n')
			if err != nil {
				return err
			}

			if _, err := fmt.Fprintf(out, "Added todo: %s", todo); err != nil {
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
