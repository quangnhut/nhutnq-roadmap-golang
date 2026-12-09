package main

import "fmt"

// Growth pattern: when append runs out of capacity it allocates a bigger
// array and copies the old elements over. Observed on Go 1.27:
// cap 4 → 8 → 16 → 32, so it doubles for small slices (the first
// allocation is rounded up to 4). Above 256 elements it grows by smaller
// steps. Each regrowth means a new backing array.
func main() {
	var s []int
	for i := 0; i < 20; i++ {
		s = append(s, i)
		fmt.Printf("len=%2d cap=%2d\n", len(s), cap(s))
	}
}
