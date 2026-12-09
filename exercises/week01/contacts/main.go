package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Contact struct {
	Name, Phone, Email string
}

type Book struct {
	contacts map[string]Contact
}

// NewBook must make() the map: writing to a nil map panics.
func NewBook() *Book {
	return &Book{contacts: make(map[string]Contact)}
}

func (b *Book) Add(c Contact) error {
	if c.Name == "" {
		return errors.New("name must not be empty")
	}
	if _, exists := b.contacts[c.Name]; exists {
		return fmt.Errorf("contact %q already exists", c.Name)
	}
	b.contacts[c.Name] = c
	return nil
}

func (b *Book) Find(name string) (Contact, error) {
	c, ok := b.contacts[name]
	if !ok {
		return Contact{}, fmt.Errorf("contact %q not found", name)
	}
	return c, nil
}

func (b *Book) Delete(name string) error {
	if _, ok := b.contacts[name]; !ok {
		return fmt.Errorf("contact %q not found", name)
	}
	delete(b.contacts, name)
	return nil
}

// List returns the contacts sorted by name (maps have no order).
func (b *Book) List() []Contact {
	list := make([]Contact, 0, len(b.contacts))
	for _, c := range b.contacts {
		list = append(list, c)
	}
	slices.SortFunc(list, func(x, y Contact) int { return cmp.Compare(x.Name, y.Name) })
	return list
}

func printContact(c Contact) {
	fmt.Printf("%-10s %-14s %s\n", c.Name, c.Phone, c.Email)
}

func main() {
	book := NewBook()
	in := bufio.NewScanner(os.Stdin)

	// ask prints a prompt and returns the next trimmed line.
	// ok is false when input ends (Ctrl+D, or the end of piped input).
	ask := func(prompt string) (line string, ok bool) {
		fmt.Print(prompt)
		if !in.Scan() {
			return "", false
		}
		return strings.TrimSpace(in.Text()), true
	}

	for {
		line, ok := ask("> ")
		if !ok {
			fmt.Println()
			return
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue // empty line: just prompt again
		}

		cmd, arg := fields[0], strings.Join(fields[1:], " ")
		switch cmd {
		case "add":
			name, _ := ask("Name: ")
			phone, _ := ask("Phone: ")
			email, _ := ask("Email: ")
			c := Contact{Name: name, Phone: phone, Email: email}
			if err := book.Add(c); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("added", c.Name)
			}
		case "list":
			for _, c := range book.List() {
				printContact(c)
			}
		case "find":
			if c, err := book.Find(arg); err != nil {
				fmt.Println("error:", err)
			} else {
				printContact(c)
			}
		case "delete":
			if err := book.Delete(arg); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("deleted", arg)
			}
		case "quit":
			return
		default:
			fmt.Printf("error: unknown command %q (add, list, find <name>, delete <name>, quit)\n", cmd)
		}
	}
}
