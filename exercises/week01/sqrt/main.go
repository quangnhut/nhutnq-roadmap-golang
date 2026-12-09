package main

import (
	"fmt"
	"math"
)

// Sqrt finds the square root of x with Newton's method and returns the
// result and the number of steps it took.
func Sqrt(x float64) (float64, int) {
	z := 1.0
	steps := 0
	for {
		steps++
		next := z - (z*z-x)/(2*z)
		if math.Abs(next-z) < 1e-10 {
			return next, steps
		}
		z = next
	}
}

func main() {
	for _, x := range []float64{2, 9, 100, 12345} {
		got, steps := Sqrt(x)
		fmt.Printf("x=%-6v mine=%.10f  math.Sqrt=%.10f  diff=%.1e  steps=%d\n",
			x, got, math.Sqrt(x), math.Abs(got-math.Sqrt(x)), steps)
	}
}
