package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

func main() {
	// TODO: Uncomment the code below to pass the first stage
	fmt.Fprint(os.Stdout, "$ ")

	for {
		reader := bufio.NewReader(os.Stdin)
		commad, err := reader.ReadBytes('\n')
		if err != nil {
			log.Fatal("error reading line", err)
		}
		fmt.Fprintf(os.Stderr, "%s: command not found\n", string(commad[:len(commad)-1]))
		fmt.Fprintf(os.Stdout, "$ ")
	}
}
