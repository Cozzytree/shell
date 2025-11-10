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

	reader := bufio.NewReader(os.Stdin)
	commad, err := reader.ReadBytes('\n')
	if err != nil {
		log.Fatal("error reading line", err)
	}
	fmt.Printf("%s: command not found\n", string(commad[:len(commad)-1]))
}
