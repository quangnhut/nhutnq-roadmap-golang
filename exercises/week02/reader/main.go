package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// countBytes works with anything that can Read: strings, files,
// network connections, HTTP bodies...
func countBytes(r io.Reader) (int, error) {
	buf := make([]byte, 8) // small on purpose, so the loop runs several times
	total := 0
	for {
		n, err := r.Read(buf)
		total += n // count n before checking err: Read may return data AND io.EOF
		if errors.Is(err, io.EOF) {
			return total, nil // EOF is the normal end, not a failure
		}
		if err != nil {
			return total, err
		}
	}
}

func main() {
	n, err := countBytes(strings.NewReader("hello"))
	fmt.Println("string:", n, err)

	f, err := os.Open("plans/week-02.md") // run from the repo root
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()

	n, err = countBytes(f)
	fmt.Println("file:  ", n, err)
}
