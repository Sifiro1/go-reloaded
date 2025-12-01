package main

import (
	"fmt"
	"os"

	"go-reloaded/internal/formatter"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	input := string(content)
	formatted := formatter.FormatText(input)

	err = os.WriteFile(outputFile, []byte(formatted), 0o644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}

	fmt.Printf("File %s processed successfully. Output saved to %s\n", inputFile, outputFile)
}
