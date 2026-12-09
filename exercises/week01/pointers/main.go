package main

import "fmt"

// double gets a copy of x: changing it does not affect the caller.
func double(x int) {
	x *= 2
}

// doublePtr gets a copy of the address; *x reaches the caller's variable.
func doublePtr(x *int) {
	*x *= 2
}

func main() {
	n := 5

	double(n)
	fmt.Println("after double(n):     ", n) // 5

	doublePtr(&n)                           // &n = address of n
	fmt.Println("after doublePtr(&n): ", n) // 10
}
