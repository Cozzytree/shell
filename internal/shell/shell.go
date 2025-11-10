package shell

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

var builtins = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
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
			log.Fatal(err)
		}

		parseCmd := ParseCommand(line)
		CommandExecutor(parseCmd, s.output)

		// switch parseCmd.Name {
		// case "type":
		// 	if len(parseCmd.Args) > 0 {
		// 		subCmd := parseCmd.Args[0]
		// 		e := builtins[subCmd]
		// 		if e {
		// 			s.output <- fmt.Appendf(nil, "%s is a shell builtin\n", subCmd)
		// 		} else {
		// 			paths := os.Getenv("PATH")
		// 			found := false
		// 			for dir := range strings.SplitSeq(paths, string(os.PathListSeparator)) {
		// 				full := filepath.Join(dir, subCmd)
		// 				stat, err := os.Stat(full)
		// 				if err != nil {
		// 					continue
		// 				}
		// 				mode := stat.Mode()
		// 				if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
		// 					continue
		// 				}
		// 				if mode&0111 != 0 { // executable for someone
		// 					found = true
		// 					s.output <- fmt.Appendf(nil, "%s is %s\n", subCmd, full)
		// 					break
		// 				}
		// 			}

		// 			if !found {
		// 				s.output <- fmt.Appendf(nil, "%s: not found\n", subCmd)
		// 			}
		// 		}
		// 	}
		// case "echo":
		// 	s.output <- fmt.Appendf(nil, "%s\n", strings.Join(parseCmd.Args, ""))
		// case "exit":
		// 	if len(parseCmd.Args) == 1 {
		// 		code, err := strconv.Atoi(parseCmd.Args[0])
		// 		if err != nil {
		// 			os.Exit(0)
		// 		} else {
		// 			os.Exit(code)
		// 		}
		// 	} else {
		// 		os.Exit(0)
		// 	}
		// default:
		// 	s.output <- fmt.Appendf(nil, "%s: command not found\n", parseCmd.Name)
		// }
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
