package main

import (
	"fmt"
	"math"
)

type Rect struct{ W, H float64 }

type Circle struct{ R float64 }

// Value receivers: these methods only read the struct, and the structs are small.
func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

func main() {
	r := Rect{W: 3, H: 4}
	c := Circle{R: 2}

	fmt.Printf("%-14s %8s %10s\n", "shape", "area", "perimeter")
	fmt.Printf("%-14s %8.2f %10.2f\n", "Rect 3x4", r.Area(), r.Perimeter())
	fmt.Printf("%-14s %8.2f %10.2f\n", "Circle r=2", c.Area(), c.Perimeter())
}
