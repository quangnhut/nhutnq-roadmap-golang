package main

import "fmt"

func main() {
	loopDefers()
	fmt.Println("---")
	argsEvaluatedEarly()
	fmt.Println("---")
	closureSeesLatest()
}

// Deferred calls run when the function returns, in LIFO order (a stack).
func loopDefers() {
	for i := 0; i < 3; i++ {
		defer fmt.Println("loop defer:", i)
	}
	fmt.Println("loop finished")
}

// Arguments to a deferred call are evaluated when the defer line runs,
// not when the call finally happens.
func argsEvaluatedEarly() {
	x := 1
	defer fmt.Println("deferred arg:", x) // x is copied now: prints 1
	x = 2
	fmt.Println("x is now", x)
}

// A deferred closure reads the variable when it runs, so it sees the latest value.
func closureSeesLatest() {
	x := 1
	defer func() { fmt.Println("deferred closure:", x) }() // prints 2
	x = 2
}
