package main

import "fmt"

func main() {
	for i := 1; i <= 100; i++ {
		// A switch with no value works like a clean if/else-if chain.
		// Cases are checked top to bottom, so the most specific one goes first:
		// if i%3 came first, 15 would print "Fizz" and never reach "FizzBuzz".
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
