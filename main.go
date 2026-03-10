package main

import (
	"fmt"
	"os"
	"strings"

	// importing our custom transform package
	"go-reloaded/transform"
)

func main() {
	// the program needs exactly 2 arguments: input file and output file
	// if not, show usage instructions and exit
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		os.Exit(1)
	}

	// store the input and output file names from the arguments
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// read all the text from the input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	// convert the file bytes into a string we can work with
	text := string(data)

	// apply all transformations in order:

	// 1. handle (up), (low), (cap) and their numbered versions like (up, 2)
	text = transform.ApplyCaseTransforms(text)

	// 2. handle (hex) and (bin) — convert numbers to decimal
	text = transform.ApplyNumberTransforms(text)

	// 3. fix punctuation spacing (.,!?:; should stick to previous word)
	text = transform.FixPunctuation(text)

	// 4. fix single quotes — ' word ' becomes 'word'
	text = transform.FixQuotes(text)

	// 5. fix "a" to "an" before words starting with vowel or h
	text = transform.FixArticles(text)

	// remove any leading or trailing spaces from the final result
	text = strings.TrimSpace(text)

	// write the final result to the output file
	err = os.WriteFile(outputFile, []byte(text+"\n"), 0o644)
	if err != nil {
		fmt.Printf("Error writing file %s: %v\n", outputFile, err)
		os.Exit(1)
	}
}