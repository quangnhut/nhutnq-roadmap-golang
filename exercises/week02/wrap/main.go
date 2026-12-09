package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Each layer adds what IT was doing, then wraps the cause with %w.
func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return data, nil
}

func loadConfig(path string) ([]byte, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return data, nil
}

// loadConfigV uses %v instead: the text is the same, but the chain is cut.
func loadConfigV(path string) ([]byte, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %v", err)
	}
	return data, nil
}

func main() {
	_, err := loadConfig("missing.json")
	fmt.Println("wrapped (w): ", err)
	fmt.Println("  is fs.ErrNotExist?", errors.Is(err, fs.ErrNotExist)) // true: chain intact

	_, err = loadConfigV("missing.json")
	fmt.Println("text only (v):", err)
	fmt.Println("  is fs.ErrNotExist?", errors.Is(err, fs.ErrNotExist)) // false: only text survives
}
