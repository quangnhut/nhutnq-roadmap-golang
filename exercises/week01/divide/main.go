package main

import (
	"errors"
	"fmt"
)

// ErrDivByZero is a sentinel error: callers can compare against it with errors.Is.
var ErrDivByZero = errors.New("division by zero")

// divide returns a/b, or an error when b is zero.
// Convention: the error is always the last return value.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

func main() {
	pairs := [][2]float64{{10, 2}, {1, 0}, {7, 3}}

	for _, p := range pairs {
		result, err := divide(p[0], p[1])
		if err != nil {
			fmt.Printf("%v / %v: error: %v\n", p[0], p[1], err)
			continue // handle the error first, then move on: keeps the happy path unindented
		}
		fmt.Printf("%v / %v = %.3f\n", p[0], p[1], result)
	}

	// Checking for a specific error:
	if _, err := divide(1, 0); errors.Is(err, ErrDivByZero) {
		fmt.Println("caught ErrDivByZero with errors.Is")
	}
}
