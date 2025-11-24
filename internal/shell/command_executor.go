package shell

import (
	"fmt"
	"log"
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
				fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", cmd.Args[0])
				// outPutChan <- fmt.Appendf(nil, "%s is a shell builtin\n", cmd.Args[0])
			} else {

				subCmd := cmd.Args[0]

				path, ok := findProgram(subCmd)
				if ok {
					fmt.Fprintf(os.Stdout, "%s is %s\n", subCmd, path)
					// outPutChan <- fmt.Appendf(nil, "%s is %s\n", subCmd, path)
				} else {
					fmt.Fprintf(os.Stdout, "%s: not found\n", subCmd)
					// outPutChan <- fmt.Appendf(nil, "%s: not found\n", subCmd)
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
			fmt.Fprintf(os.Stdout, "%s\n", dir)
			// outPutChan <- fmt.Appendf(nil, "%s\n", dir)
		}

	// case "echo":
	// 	buff := make([]byte, 1)
	// 	for _, arg := range cmd.Args {
	// 		arg = strings.TrimPrefix(arg, "'")
	// 		arg = strings.TrimSuffix(arg, "'")
	// 		buff = append(buff, fmt.Appendf(nil, "%s ", arg)...)
	// 	}
	// 	buff = append(buff, '\n')
	// 	// outPutChan <- buff
	// 	fmt.Fprint(os.Stdin, string(buff))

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
			redirectIndex := -1
			redirectOp := ""
			redirectFile := ""

			// find redirect
			for i, a := range cmd.Args {
				if a == ">" || a == ">>" || a == "1>" || a == "2>" || a == "1>>" || a == "2>>" {
					redirectIndex = i
					redirectOp = a
					break
				}
			}

			// prepare redirection
			if redirectIndex != -1 {
				if redirectIndex+1 >= len(cmd.Args) {
					fmt.Fprintf(os.Stderr, "missing file for redirection\n")
					return
				}

				redirectFile = cmd.Args[redirectIndex+1]

				if err := ensureDirForFile(redirectFile); err != nil {
					log.Printf("failed to create dirs: %v", err)
					return
				}

				// remove redirect tokens
				cmd.Args = append(cmd.Args[:redirectIndex], cmd.Args[redirectIndex+2:]...)
			}

			// Open file if redirecting
			var outFile *os.File
			if redirectIndex != -1 {
				flags := os.O_CREATE | os.O_WRONLY
				if redirectOp == ">>" || redirectOp == "1>>" || redirectOp == "2>>" {
					flags |= os.O_APPEND
				} else {
					flags |= os.O_TRUNC
				}

				f, err := os.OpenFile(redirectFile, flags, 0644)
				if err != nil {
					log.Printf("failed to open file: %v", err)
					return
				}

				outFile = f
				defer f.Close()
			}

			// Build argv, always: argv[0] = user-typed name
			argv := append([]string{cmd.Name}, cmd.Args...)
			// Execute command
			execCmd := exec.Command(fullPath)
			execCmd.Args = argv

			// redirectFlag := cmd.Args[redirectIndex]

			switch redirectOp {
			case ">", "1>":
				// redirect stdout only
				if outFile != nil {
					execCmd.Stdout = outFile
				} else {
					execCmd.Stdout = os.Stdout
				}
				execCmd.Stderr = os.Stderr

			case ">>", "1>>":
				// append stdout only
				if outFile != nil {
					execCmd.Stdout = outFile
				}
				execCmd.Stderr = os.Stderr

			case "2>":
				// redirect stderr only
				if outFile != nil {
					execCmd.Stderr = outFile
				} else {
					execCmd.Stderr = os.Stderr
				}
				execCmd.Stdout = os.Stdout

			case "2>>":
				// append stderr only
				if outFile != nil {
					execCmd.Stderr = outFile
				} else {
					execCmd.Stderr = os.Stderr
				}
				execCmd.Stdout = os.Stdout

			default:
				execCmd.Stdout = os.Stdout
				execCmd.Stderr = os.Stderr
			}

			_ = execCmd.Run()
		} else {
			fmt.Fprintf(os.Stdout, "%s: command not found\n", cmd.Name)
		}
	}
}

func ensureDirForFile(path string) error {
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0755)
}

func listExecutableFiles() []string {
	paths := os.Getenv("PATH")
	return strings.Split(paths, string(os.PathListSeparator))
}

func findProgram(programName string) (string, bool) {
	for _, dir := range listExecutableFiles() {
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
	// for dir := range strings.SplitSeq(paths, string(os.PathListSeparator)) {
	// 	full := filepath.Join(dir, programName)
	// 	stat, err := os.Stat(full)
	// 	if err != nil {
	// 		continue
	// 	}
	// 	mode := stat.Mode()
	// 	if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
	// 		continue
	// 	}
	// 	if mode&0111 != 0 { // executable for someone
	// 		return full, true
	// 	}
	// }
	return "", false
}
