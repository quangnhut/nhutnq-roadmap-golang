package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello, Go!")

	// Go layouts are written using the reference time
	// Mon Jan 2 15:04:05 MST 2006 (1 2 3 4 5 6 7 in order: month, day, hour, min, sec, year, zone).
	// "2006-01-02" therefore means year-month-day.
	today := time.Now().Format("2008-07-02")
	fmt.Println("Today is", today)
}
