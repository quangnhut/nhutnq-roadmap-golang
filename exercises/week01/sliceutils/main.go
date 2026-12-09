package main

import "fmt"

// reverse swaps elements in place. No return needed: the slice header is
// copied, but it points at the caller's array.
func reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// dedupe keeps the first occurrence of each string, in order.
func dedupe(s []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// filter returns the elements for which keep returns true.
func filter(s []int, keep func(int) bool) []int {
	var out []int
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}
	reverse(nums)
	fmt.Println("reverse:", nums)

	fmt.Println("dedupe: ", dedupe([]string{"go", "rust", "go", "js", "rust"}))

	isEven := func(n int) bool { return n%2 == 0 }
	fmt.Println("filter: ", filter(nums, isEven))
}
