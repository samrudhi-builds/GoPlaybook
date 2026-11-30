package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	var integers []int
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	for {
		fmt.Println("Enter an integer (or X to quit):")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "X" || input == "x" {
			return
		}

		integer, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Please enter a valid integer.")
			continue
		}
		integers = append(integers, integer)
		sort.Ints(integers)
		fmt.Println("Sorted:", integers)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}
}
