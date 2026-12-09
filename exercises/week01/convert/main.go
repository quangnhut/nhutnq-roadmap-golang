package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: convert -c <celsius> | -f <fahrenheit>")
		os.Exit(1)
	}

	unit, raw := os.Args[1], os.Args[2]

	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %q is not a number\n", raw)
		os.Exit(1)
	}

	switch unit {
	case "-c":
		fmt.Printf("%.1f°C = %.1f°F\n", value, cToF(value))
	case "-f":
		fmt.Printf("%.1f°F = %.1f°C\n", value, fToC(value))
	default:
		fmt.Fprintf(os.Stderr, "error: unknown unit %q (use -c or -f)\n", unit)
		os.Exit(1)
	}
}

func cToF(c float64) float64 { return c*9/5 + 32 }

func fToC(f float64) float64 { return (f - 32) * 5 / 9 }
