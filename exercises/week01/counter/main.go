package main

import "fmt"

// makeCounter returns a closure. Each call to makeCounter creates a new
// count variable, and the returned function keeps that variable alive.
func makeCounter() func() int {
	count := 0
	return func() int {
		count++ // the closure captures the variable itself, not a copy
		return count
	}
}

// makeCounterFrom is the bonus: start and step are captured too.
func makeCounterFrom(start, step int) func() int {
	next := start
	return func() int {
		current := next
		next += step
		return current
	}
}

func main() {
	a := makeCounter()
	b := makeCounter()

	fmt.Println("a:", a(), a(), a()) // 1 2 3
	fmt.Println("b:", b())           // 1: b has its own count
	fmt.Println("a:", a())           // 4: a kept counting

	evens := makeCounterFrom(0, 2)
	countdown := makeCounterFrom(10, -3)
	fmt.Println("evens:", evens(), evens(), evens())                 // 0 2 4
	fmt.Println("countdown:", countdown(), countdown(), countdown()) // 10 7 4
}
