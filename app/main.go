package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	// TODO: Uncomment the code below to pass the first stage
	fmt.Fprint(os.Stdout, "$ ")

	for {
		reader := bufio.NewReader(os.Stdin)
		commad, err := reader.ReadBytes('\n')
		if err != nil {
			log.Fatal("error reading line", err)
		}

		if string(commad[:len(commad)-1]) == "exit 0" {
			os.Exit(0)
		} else {
			fmt.Fprintf(os.Stderr, "%s: command not found\n", string(commad[:len(commad)-1]))
			fmt.Fprintf(os.Stdout, "$ ")
		}
	}
}
