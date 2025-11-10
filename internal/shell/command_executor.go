package shell

import (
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
		// dir, err := os.Getwd()
		// if err != nil {
		// 	fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		// 	break
		// }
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
	case "echo":
		buff := make([]byte, 1)
		for _, arg := range cmd.Args {
			arg = strings.TrimPrefix(arg, "'")
			arg = strings.TrimSuffix(arg, "'")
			buff = append(buff, fmt.Appendf(nil, "%s ", arg)...)
		}
		buff = append(buff, '\n')
		outPutChan <- buff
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
			// outPutByte := fmt.Appendf(nil,
			// 	"Program was passed %d args (including program name).\n",
			// 	len(cmd.Args)+1,
			// )

			// outPutByte = append(outPutByte, fmt.Appendf(nil, "Arg #0 (program name): %s\n", cmd.Name)...)
			// for i, a := range cmd.Args {
			// 	outPutByte = append(outPutByte, fmt.Appendf(nil, "Arg #%d: %s\n", i+1, a)...)
			// }

			execCmd := exec.Command(fullPath, cmd.Args...)
			// Override the first argument to be the program name only
			execCmd.Args = append([]string{cmd.Name}, cmd.Args...)

			execCmd.Stdout = os.Stdout
			execCmd.Stderr = os.Stderr
			err := execCmd.Run()
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			}
			// outPutByte = append(outPutByte, output...)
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
