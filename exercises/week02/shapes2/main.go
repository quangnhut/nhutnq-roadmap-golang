package main

import (
	"fmt"
	"math"
)

// Shape is satisfied by any type that has these two methods.
// Rect and Circle never mention Shape: satisfaction is implicit.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

type Circle struct{ R float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

func main() {
	shapes := []Shape{Rect{W: 3, H: 4}, Circle{R: 2}, Rect{W: 1, H: 1}}

	total := 0.0
	for _, s := range shapes {
		fmt.Printf("%-12T area=%6.2f perimeter=%6.2f\n", s, s.Area(), s.Perimeter())
		total += s.Area()
	}
	fmt.Printf("total area = %.2f\n", total)
}
