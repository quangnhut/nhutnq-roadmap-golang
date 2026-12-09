package main

import (
	"errors"
	"fmt"
)

// ValidationError carries data, not just text. Any type with
// Error() string satisfies the built-in error interface.
type ValidationError struct {
	Field, Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid field %q: %s", e.Field, e.Reason)
}

func validateUser(name string, age int) error {
	if name == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Reason: "must be 0-150"}
	}
	return nil
}

func createUser(name string, age int) error {
	if err := validateUser(name, age); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func main() {
	for _, tc := range []struct {
		name string
		age  int
	}{{"Lan", 20}, {"", 20}, {"An", 200}} {
		err := createUser(tc.name, tc.age)
		if err == nil {
			fmt.Printf("%q, %d: ok\n", tc.name, tc.age)
			continue
		}

		var ve *ValidationError
		if errors.As(err, &ve) { // finds the *ValidationError in the chain and fills ve
			fmt.Printf("%q, %d: 400 Bad Request, field=%s reason=%s\n", tc.name, tc.age, ve.Field, ve.Reason)
		} else {
			fmt.Printf("%q, %d: 500, %v\n", tc.name, tc.age, err)
		}
	}
}
