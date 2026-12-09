package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

// repository layer: returns the sentinel itself.
func findUser(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "Nhut", nil
}

// service layer: wraps with context.
func getProfile(id int) (string, error) {
	name, err := findUser(id)
	if err != nil {
		return "", fmt.Errorf("get profile %d: %w", id, err)
	}
	return name, nil
}

// handler layer: wraps again, then maps errors to HTTP-style status codes.
func handle(id int) {
	name, err := getProfile(id)
	if err != nil {
		err = fmt.Errorf("handle request: %w", err)
		fmt.Println("error:", err)
		fmt.Println("  err == ErrNotFound:", err == ErrNotFound) // false: err is the outer wrapper

		if errors.Is(err, ErrNotFound) { // true: Is unwraps layer by layer
			fmt.Println("  → 404 Not Found")
		} else {
			fmt.Println("  → 500 Internal Server Error")
		}
		return
	}
	fmt.Println("→ 200 OK:", name)
}

func main() {
	handle(1)
	handle(42)
}
