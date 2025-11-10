package main

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/internal/shell"
)

func main() {
	// Non-interactive mode (CodeCrafters test)
	if len(os.Args) > 1 {
		cmd := shell.ParsedCommand{
			Name: os.Args[1],
			Args: os.Args[2:],
		}

		outputChan := make(chan []byte, 1)
		go func() {
			shell.CommandExecutor(cmd, outputChan)
			close(outputChan)
		}()

		for data := range outputChan {
			fmt.Fprintf(os.Stdout, "%s", data)
		}
		return // ✅ Exit after one command, don’t run shell loop
	}

	s := shell.NewShell(os.Stdout)
	s.Run()
}
