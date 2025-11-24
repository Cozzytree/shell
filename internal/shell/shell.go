package shell

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/chzyer/readline"
)

var builtins = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
	"pwd":  true,
	"cd":   true,
}

type Shell struct {
	reader     *bufio.Reader
	input      *CommmandReader
	output     chan []byte
	lineReader *readline.Instance
}

type CommandCompleter struct{}

func (c *CommandCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	input := string(line)

	var matches [][]rune
	for key := range builtins {
		if strings.HasPrefix(key, input) {
			suffix := []rune(key[len(input):])
			suffix = append(suffix, ' ')
			matches = append(matches, suffix)
		}
	}

	if len(matches) == 1 && len(matches[0]) == 0 {
		// exact match → append a space
		return [][]rune{[]rune(" ")}, 0
	}

	if len(matches) > 0 {
		return matches, 0 // append suffix
	}

	// no matches → bell
	fmt.Print("\a")
	return nil, 0
}

var completer = readline.NewPrefixCompleter(
	readline.PcItem("echo"),
	readline.PcItem("exit"),
	readline.PcItem("clear"),
)

func NewShell(r io.Reader) *Shell {
	l, err := readline.NewEx(&readline.Config{
		Prompt:            "\033[31m$\033[0m ",
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
		AutoComplete:      &CommandCompleter{},
	})
	if err != nil {
		log.Printf("err: %v", err)
		os.Exit(1)
	}

	l.CaptureExitSignal()

	return &Shell{
		input:      InitCommandReader(r),
		output:     make(chan []byte),
		lineReader: l,
	}
}

func (s *Shell) Run() {
	defer func() {
		close(s.output)
		s.lineReader.Close()
	}()

	go func() {
		for data := range s.output {
			fmt.Fprintf(os.Stdout, "%s", string(data))
		}
	}()

	for {
		str, err := s.lineReader.Readline()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			log.Fatal(err)
		}

		parseCmd := ParseCommand(str)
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
