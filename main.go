package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	if err := addTodo(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func addTodo(in io.Reader, out io.Writer) error {
	fmt.Print("Add todo: ")

	reader := bufio.NewReader(in)
	todo, err := reader.ReadString('\n')

	if err != nil && err != io.EOF {
		return err
	}

	if _, err := fmt.Fprintf(out, "Todo added: %s", todo); err != nil {
		return err
	}

	return nil
}
