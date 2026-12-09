package main

import "fmt"

func main() {
	fmt.Println("== b := a[1:3] (shares a's array, spare capacity)")
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]
	// cap(b) = 4: from index 1 to the end of a's array.
	fmt.Println("len(b) =", len(b), "cap(b) =", cap(b))

	b[0] = 99
	fmt.Println("after b[0]=99:     a =", a) // a[1] changed: same array

	b = append(b, 100)
	fmt.Println("after append(100): a =", a) // a[3] overwritten: append used the spare capacity

	fmt.Println("== b := a[1:3:3] (full slice expression caps capacity)")
	a = []int{1, 2, 3, 4, 5}
	b = a[1:3:3]
	fmt.Println("len(b) =", len(b), "cap(b) =", cap(b))

	b[0] = 99
	fmt.Println("after b[0]=99:     a =", a) // still shared: a[1] changes

	b = append(b, 100)
	fmt.Println("after append(100): a =", a) // a untouched: no spare capacity, so append copied to a new array
	fmt.Println("                   b =", b)
}
