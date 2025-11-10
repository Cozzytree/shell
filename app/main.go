package main

import (
	"fmt"
	"log"
	"os"

	"github.com/codecrafters-io/shell-starter-go/internal/shell"
)

func main() {
	s := shell.NewShell(os.Stdout)

	fmt.Fprint(os.Stdout, "$ ")

	for {
		command, err := s.ReadCommand()
		if err != nil {
			log.Fatal("error reading line", err)
		}

		if command == "exit 0" {
			os.Exit(0)
		} else {
			fmt.Fprintf(os.Stderr, "%s: command not found\n", command)
			fmt.Fprintf(os.Stdout, "$ ")
		}
	}
}
