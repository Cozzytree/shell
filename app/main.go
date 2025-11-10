package main

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/internal/shell"
)

func main() {
	s := shell.NewShell(os.Stdout)
	s.Run()
}
