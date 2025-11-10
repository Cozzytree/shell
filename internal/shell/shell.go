package shell

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

var builtins = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
}

type Shell struct {
	reader *bufio.Reader
	input  *CommmandReader
	output any
}

func NewShell(r io.Reader) *Shell {
	return &Shell{
		input: InitCommandReader(r),
	}
}

func (s *Shell) Run() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		line, err := s.input.Read()
		if err != nil {
			log.Fatal(err)
		}

		parseCmd := ParseCommand(line)

		switch parseCmd.Name {
		case "type":
			if len(parseCmd.Args) > 0 {
				subCmd := parseCmd.Args[0]
				e := builtins[subCmd]
				if e {
					fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", subCmd)
				} else {
					fmt.Fprintf(os.Stdout, "%s: not found\n", subCmd)
				}
			}
		case "echo":
			fmt.Fprintf(os.Stdout, "%s\n", strings.Join(parseCmd.Args, " "))
		case "exit":
			if len(parseCmd.Args) == 1 {
				code, err := strconv.Atoi(parseCmd.Args[0])
				if err != nil {
					os.Exit(0)
				} else {
					os.Exit(code)
				}
			} else {
				os.Exit(0)
			}
		default:
			fmt.Fprintf(os.Stderr, "%s: command not found\n", parseCmd.Name)
		}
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
