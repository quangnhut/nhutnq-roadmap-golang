package main

import (
	"fmt"
	"os"
)

func main() {
	// os.Args[0] is the program itself; user arguments start at index 1.
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: greet <name>")
		os.Exit(1)
	}

	name := os.Args[1]
	fmt.Printf("Hello, %s!\n", name)
}
