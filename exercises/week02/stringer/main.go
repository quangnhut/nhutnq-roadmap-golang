package main

import "fmt"

type Rect struct{ W, H float64 }

// Circle has no String method, for comparison.
type Circle struct{ R float64 }

// String makes Rect satisfy fmt.Stringer (interface { String() string }).
// fmt checks for that interface and uses it when printing with %v or Println.
func (r Rect) String() string {
	return fmt.Sprintf("Rect %gx%g", r.W, r.H)
}

func main() {
	r := Rect{W: 3, H: 4}
	c := Circle{R: 2}

	fmt.Println(r)         // Rect 3x4: uses String()
	fmt.Println(c)         // {2}: default struct format
	fmt.Printf("%+v\n", c) // {R:2}: field names
	fmt.Printf("%#v\n", r) // main.Rect{W:3, H:4}: %#v ignores String()
}
