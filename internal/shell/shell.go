package shell

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

var builtins = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
	"pwd":  true,
	"cd":   true,
}

type Shell struct {
	reader *bufio.Reader
	input  *CommmandReader
	output chan []byte
}

func NewShell(r io.Reader) *Shell {
	return &Shell{
		input:  InitCommandReader(r),
		output: make(chan []byte),
	}
}

func (s *Shell) Run() {
	defer func() {
		close(s.output)
	}()

	go func() {
		for data := range s.output {
			fmt.Fprintf(os.Stdout, "%s", string(data))
		}
	}()

	for {
		s.output <- []byte("$ ")
		line, err := s.input.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			log.Fatal(err)
		}

		parseCmd := ParseCommand(line)
		CommandExecutor(parseCmd, s.output)
	}
}

func trimLine(line []byte) string {
	n := len(line)
	if n > 0 && line[n-1] == '\n' {
		n--
	}
	if n > 0 && line[n-1] == '\r' {
		n--
	}

	return string(line[:n])
}
