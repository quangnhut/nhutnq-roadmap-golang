package main

import "fmt"

// stats returns the min, max and average of nums.
// Named returns document what each float64 means. With no input it returns
// all zeros and ok=false, so the caller can tell "empty" from "all zeros".
func stats(nums ...float64) (min, max, avg float64, ok bool) {
	if len(nums) == 0 {
		return // naked return: sends back the named values (all zero values here)
	}

	min, max = nums[0], nums[0]
	sum := 0.0
	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		sum += n
	}
	avg = sum / float64(len(nums)) // len is an int: convert explicitly, Go never does it for you
	return min, max, avg, true     // explicit return is clearer than a naked one in longer functions
}

func main() {
	// 1. Literal arguments
	mn, mx, avg, _ := stats(3, 1, 4, 1, 5)
	fmt.Printf("literals: min=%v max=%v avg=%.2f\n", mn, mx, avg)

	// 2. Spread an existing slice with ...
	data := []float64{2.5, 9, -1, 7}
	mn, mx, avg, _ = stats(data...)
	fmt.Printf("slice:    min=%v max=%v avg=%.2f\n", mn, mx, avg)

	// 3. No arguments
	if _, _, _, ok := stats(); !ok {
		fmt.Println("empty:    no numbers given")
	}
}
