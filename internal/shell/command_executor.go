package shell

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func CommandExecutor(cmd ParsedCommand, outPutChan chan<- []byte) {
	switch cmd.Name {
	case "type":
		if len(cmd.Args) > 0 {
			b := builtins[cmd.Args[0]]
			if b {
				outPutChan <- fmt.Appendf(nil, "%s is a shell builtin\n", cmd.Args[0])
			} else {

				subCmd := cmd.Args[0]

				path, ok := findProgram(subCmd)
				if ok {
					outPutChan <- fmt.Appendf(nil, "%s is %s\n", subCmd, path)
				} else {
					outPutChan <- fmt.Appendf(nil, "%s: not found\n", subCmd)
				}
			}
		}
	case "cd":
		if len(cmd.Args) == 0 {
			fmt.Fprintf(os.Stderr, "%s\n", "not enough arguements")
			break
		}

		destination := cmd.Args[0]
		switch destination {
		case "~":
			home := os.Getenv("HOME")
			_ = os.Chdir(home)
		case "/":
			os.Chdir(destination)
		default:
			err := os.Chdir(destination)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %s: No such file or directory\n", cmd.Name, destination)
			}
		}

	case "pwd":
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		} else {
			outPutChan <- fmt.Appendf(nil, "%s\n", dir)
		}
	// case "echo":
	// 	buff := make([]byte, 1)
	// 	for _, arg := range cmd.Args {
	// 		buff = append(buff, fmt.Appendf(nil, "%s ", arg)...)
	// 	}
	// 	buff = append(buff, '\n')
	// 	outPutChan <- buff
	case "exit":
		if len(cmd.Args) == 1 {
			code, err := strconv.Atoi(cmd.Args[0])
			if err != nil {
				os.Exit(0)
			} else {
				os.Exit(code)
			}
		} else {
			os.Exit(0)
		}
	default:
		fullPath, ok := findProgram(cmd.Name)
		if ok {

			pipeArgIndex := -1
			for i, a := range cmd.Args {
				if a == ">" || a == "1>" || a == "2>" || a == "&>" || a == ">>" || a == "1>>" || a == "2>>" {
					pipeArgIndex = i
					break
				}
			}

			var progArgs []string
			var outPutFile string
			var redirectionFound bool = pipeArgIndex != -1
			if redirectionFound {
				progArgs = cmd.Args[:pipeArgIndex]
				if pipeArgIndex+1 <= len(cmd.Args) {
					outPutFile = cmd.Args[pipeArgIndex+1]
				} else {
					// Handle error: redirection operator not followed by a filename
					fmt.Fprintln(os.Stderr, "bash: syntax error: expected file name after '>'")
					return
				}
			} else {
				progArgs = cmd.Args
			}

			execCmd := exec.Command(fullPath, progArgs...)
			execCmd.Args = append([]string{cmd.Name}, progArgs...)

			if redirectionFound {
				dir := filepath.Dir(outPutFile)
				err := os.Mkdir(dir, 0755)
				if err != nil {
					if !errors.Is(err, os.ErrExist) {
						// If directory creation fails (e.g., permission denied), exit.
						fmt.Fprintf(os.Stderr, "bash: cannot create directory for %s: %v\n", outPutFile, err)
						return
					}
				}

				pipe := cmd.Args[pipeArgIndex] // This holds the redirection token (e.g., ">", ">>", "2>")

				// 2. Determine file flags based on the redirection token
				fileFlags := os.O_WRONLY | os.O_CREATE

				if pipe == ">>" || pipe == "1>>" || pipe == "2>>" {
					// Use append mode for '>>' or '1>>'
					fileFlags |= os.O_APPEND
				} else {
					// Use truncate mode for '>', '1>', or '2>' (default behavior)
					fileFlags |= os.O_TRUNC
				}

				f, err := os.OpenFile(outPutFile, fileFlags, 0644)
				if err != nil {
					fmt.Fprintf(os.Stderr, "err: %s\n", err.Error())
					return
				}
				defer f.Close()

				switch string(pipe[0]) {
				case "1", ">":
					execCmd.Stdout = f
					execCmd.Stderr = os.Stderr
				case "2":
					execCmd.Stderr = f
					execCmd.Stdout = os.Stdout
				case "&":
					execCmd.Stderr = f
					execCmd.Stdout = f
				default:
					execCmd.Stdout = f
					execCmd.Stderr = os.Stderr
				}
			} else {
				execCmd.Stderr = os.Stderr
				execCmd.Stdout = os.Stdout
				execCmd.Stdin = os.Stdin
			}

			err := execCmd.Run()
			if err != nil {
				return
			}
		} else {
			outPutChan <- fmt.Appendf(nil, "%s: command not found\n", cmd.Name)
		}
	}
}

func findProgram(programName string) (string, bool) {
	paths := os.Getenv("PATH")
	for dir := range strings.SplitSeq(paths, string(os.PathListSeparator)) {
		full := filepath.Join(dir, programName)
		stat, err := os.Stat(full)
		if err != nil {
			continue
		}
		mode := stat.Mode()
		if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
			continue
		}
		if mode&0111 != 0 { // executable for someone
			return full, true
		}
	}
	return "", false
}
