package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func CommandExecutor(cmd ParsedCommand, outPutChan chan<- []byte) {
	switch cmd.Name {
	case "type":
		if len(cmd.Args) > 0 {
			subCmd := cmd.Args[0]
			// e := builtins[subCmd]
			// if e {
			// 	outPutChan <- fmt.Appendf(nil, "%s is a shell builtin\n", subCmd)
			// } else {
			path, ok := findProgram(subCmd)
			if ok {
				outPutChan <- fmt.Appendf(nil, "%s is %s\n", subCmd, path)
			} else {
				outPutChan <- fmt.Appendf(nil, "%s: not found\n", subCmd)
			}
			// }
		}
	// case "echo":
	// 	outPutChan <- fmt.Appendf(nil, "%s\n", strings.Join(cmd.Args, " "))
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
		_, ok := findProgram(cmd.Name)
		if ok {
			outPutByte := fmt.Appendf(nil,
				"Program was passed %d args (including program name).\n",
				len(cmd.Args)+1,
			)
			outPutByte = append(outPutByte, fmt.Appendf(nil, "Arg #0 (program name): %s\n", cmd.Name)...)
			for i, a := range cmd.Args {
				outPutByte = append(outPutByte, fmt.Appendf(nil, "Arg #%d: %s\n", i+1, a)...)
			}

			// cmd := exec.Command(fullPath, cmd.Args...)
			// output, err := cmd.CombinedOutput()
			// if err != nil {
			// 	fmt.Fprintf(os.Stderr, "error: %v\n", err)
			// }

			// outPutChan <- output
			outPutChan <- outPutByte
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
