package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Name struct {
	firstName string
	lastName  string
}

func readNames(filename string) ([]Name, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var names []Name
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 2 {
			names = append(names, Name{firstName: parts[0], lastName: parts[1]})
		}
	}
	return names, scanner.Err()
}

func main() {
	fmt.Println("Enter file name:")
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() {
		if err := input.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		} else {
			fmt.Fprintln(os.Stderr, "Enter a file name.")
		}
		os.Exit(1)
	}
	filename := strings.TrimSpace(input.Text())
	if filename == "" {
		fmt.Fprintln(os.Stderr, "Enter a file name.")
		os.Exit(1)
	}

	names, err := readNames(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading names:", err)
		os.Exit(1)
	}
	fmt.Println("Names found in file:")
	for _, name := range names {
		fmt.Printf("First Name: %s, Last Name: %s\n", name.firstName, name.lastName)
	}
}
