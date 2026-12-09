package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// describe inspects the concrete type stored in v.
// In each case, x already has that case's type.
func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d (doubled: %d)", x, x*2)
	case string:
		return fmt.Sprintf("string %q with %d bytes", x, len(x))
	case Shape: // matches any type that satisfies Shape
		return fmt.Sprintf("shape %T with area %.2f", x, x.Area())
	default:
		return fmt.Sprintf("something else: %T", x)
	}
}

func main() {
	for _, v := range []any{42, "hello", Circle{R: 1}, nil, 3.14} {
		fmt.Println(describe(v))
	}

	// A single type assertion uses the comma-ok form to avoid a panic.
	var v any = "go"
	if s, ok := v.(string); ok {
		fmt.Println("assertion ok:", s)
	}
	if _, ok := v.(int); !ok {
		fmt.Println("v is not an int")
	}
}
