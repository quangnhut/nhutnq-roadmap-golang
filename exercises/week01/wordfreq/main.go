package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

type wordCount struct {
	word  string
	count int
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: wordfreq <file>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	counts := make(map[string]int)
	// FieldsFunc splits on every rune that isn't a letter or digit, so
	// punctuation like "-", "[x]" or "`go" doesn't end up counted as a word.
	notWordChar := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	for _, w := range strings.FieldsFunc(strings.ToLower(string(data)), notWordChar) {
		counts[w]++ // missing key reads as 0, so this works on first sight too
	}

	// Maps have no order, so copy into a slice to sort.
	var list []wordCount
	for w, c := range counts {
		list = append(list, wordCount{w, c})
	}
	slices.SortFunc(list, func(a, b wordCount) int {
		if n := cmp.Compare(b.count, a.count); n != 0 { // higher count first
			return n
		}
		return cmp.Compare(a.word, b.word) // ties: alphabetical, so output is stable
	})

	for _, wc := range list[:min(10, len(list))] {
		fmt.Printf("%4d  %s\n", wc.count, wc.word)
	}
}
