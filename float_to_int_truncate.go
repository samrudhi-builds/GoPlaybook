package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	var input string
	fmt.Println("Enter a floating-point number:")
	if _, err := fmt.Scan(&input); err != nil {
		fmt.Fprintln(os.Stderr, "Enter a finite floating-point number.")
		os.Exit(1)
	}

	value, err := strconv.ParseFloat(input, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		fmt.Fprintln(os.Stderr, "Enter a finite floating-point number.")
		os.Exit(1)
	}

	truncated := math.Trunc(value)
	limit := math.Ldexp(1, strconv.IntSize-1)
	if truncated < -limit || truncated >= limit {
		fmt.Fprintln(os.Stderr, "Integer result is out of range.")
		os.Exit(1)
	}

	fmt.Printf("Truncated integer: %d\n", int(truncated))
}
