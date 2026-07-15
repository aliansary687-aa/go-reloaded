package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Error : Invalid number of arguments . Usage : go run . [input.txt] [output.txt]")
		return
	}

	inputFile := os.Args[1]
	inputText, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	finalText := processText(string(inputText))

	outputFile := os.Args[2]
	err = os.WriteFile(outputFile, []byte(finalText), 0664)
	if err != nil {
		fmt.Println("error writing file:", err)
		return
	}
}
