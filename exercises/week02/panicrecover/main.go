package main

import "fmt"

// When to panic:
//   - OK: a real programmer bug that should never happen (impossible state),
//     or a failure during startup in main (e.g. regexp.MustCompile on a constant).
//   - NOT OK: anything that can fail in normal use: bad input, missing file,
//     network down, record not found. Return an error instead.
//   - Libraries should not panic across their API: callers can't plan for it.

// safeDivide turns the runtime panic from integer division by zero into an error.
// recover only works inside a deferred function, and only in the panicking goroutine.
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("safeDivide(%d, %d): %v", a, b, r) // named return lets defer set err
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(safeDivide(10, 2))
	fmt.Println(safeDivide(1, 0))
	fmt.Println("program still running")
}
