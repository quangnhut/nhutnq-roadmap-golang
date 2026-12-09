package main

import (
	"fmt"
	"time"
)

// calls counts how many times fibRecursive(1) runs, to show the wasted work.
var calls int

// fibRecursive is short and readable but exponential: fib(n) calls fib(n-1)
// and fib(n-2), and each of those recomputes the same values again and again.
func fibRecursive(n int) int {
	if n == 1 {
		calls++
	}
	if n < 2 {
		return n
	}
	return fibRecursive(n-1) + fibRecursive(n-2)
}

// fibLoop computes each value once: n steps in total.
func fibLoop(n int) int {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b // tuple assignment: both right-hand values are computed first
	}
	return a
}

func main() {
	const n = 40

	start := time.Now()
	r := fibRecursive(n)
	recTime := time.Since(start)

	start = time.Now()
	l := fibLoop(n)
	loopTime := time.Since(start)

	fmt.Printf("recursive: fib(%d) = %d in %v (fibRecursive(1) called %d times)\n", n, r, recTime, calls)
	fmt.Printf("loop:      fib(%d) = %d in %v\n", n, l, loopTime)
	fmt.Printf("loop is about %.0fx faster\n", float64(recTime)/float64(loopTime))
}
