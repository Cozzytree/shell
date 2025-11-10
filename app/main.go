package main

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/internal/shell"
)

func main() {
	if len(os.Args) > 1 {
		// Non-interactive mode (CodeCrafters test)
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
		return
	}

	s := shell.NewShell(os.Stdout)
	s.Run()
}
