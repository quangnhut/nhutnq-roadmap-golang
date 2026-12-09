package main

import "fmt"

func main() {
	// Declared with var and no value: each gets its type's zero value.
	var i int
	var f float64
	var s string
	var b bool
	var p *int
	var sl []int
	var m map[string]int

	// %v prints the value; %#v prints it as Go syntax (shows types, quotes, nil).
	fmt.Printf("int:     %v\t%#v\n", i, i)
	fmt.Printf("float64: %v\t%#v\n", f, f)
	fmt.Printf("string:  %q\t%#v\n", s, s) // %q so the empty string is visible
	fmt.Printf("bool:    %v\t%#v\n", b, b)
	fmt.Printf("*int:    %v\t%#v\n", p, p)
	fmt.Printf("[]int:   %v\t%#v\tnil? %v\n", sl, sl, sl == nil)
	fmt.Printf("map:     %v\t%#v\tnil? %v\n", m, m, m == nil)

	// The key difference between nil slices and nil maps:
	sl = append(sl, 1) // fine: append allocates a new backing array
	fmt.Println("after append:", sl)

	fmt.Println("read from nil map:", m["missing"]) // fine: returns zero value
	// m["x"] = 1                                   // PANIC: assignment to entry in nil map
	m = make(map[string]int) // must make() it before writing
	m["x"] = 1
	fmt.Println("after make:", m)
}
