package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode"
)

func countWords(input string) map[string]int {
	counts := make(map[string]int)
	for _, token := range strings.Fields(input) {
		word := strings.TrimFunc(strings.ToLower(token), unicode.IsPunct)
		if word != "" {
			counts[word]++
		}
	}
	return counts
}

func main() {
	text := flag.String("s", "", "text to analyze")
	filename := flag.String("ss", "", "path of a text file to analyze")
	flag.Parse()

	var source string
	var sourceCount int
	flag.Visit(func(option *flag.Flag) {
		source = option.Name
		sourceCount++
	})
	if sourceCount != 1 || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "Use either -s for text or -ss for a file path.")
		os.Exit(1)
	}

	input := *text
	if source == "ss" {
		data, err := os.ReadFile(*filename)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading text:", err)
			os.Exit(1)
		}
		input = string(data)
	}
	fmt.Println(countWords(input))
}
