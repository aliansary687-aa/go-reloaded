package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// main.go

func main() {
	// 1. Check that exactly 2 arguments were provided (input and output file)
	//    If not, print usage message and return
	if len(os.Args) != 3 {
		fmt.Println("Error : Invalid number of arguments")
		return
	}
	// 2. Read the input file into a string
	inputFile := os.Args[1]
	inputText, err := readFile(inputFile)
	if err != nil {
		fmt.Println(" Error reading file : ", err)
		return

	}

	// 3. (Transformations will go here in later milestones)
	finalText := processText(inputText)
	// 4. Write the result string to the output file
	outputFile := os.Args[2]
	err = writeFile(outputFile, finalText)
	if err != nil {
		fmt.Println("error writing file :", err)
		return
	}

}

func readFile(filename string) (string, error) {
	// Read the file
	// Convert the result to a string and return it
	data, err := os.ReadFile(filename)
	return string(data), err
}

func processText(text string) string {
	// 1. Split text into words using strings.Fields
	words := strings.Fields(text)

	// 2. Run processModifiers (hex, bin, up, low, cap, numbered variants)
	processedWords := processModifiers(words)

	// 3. Run fixPunctuation
	processedWords = fixPunctuation(processedWords)

	// 4. Run fixQuotes
	processedWords = fixQuotes(processedWords)

	// 5. Run fixArticles
	processedWords = fixArticles(processedWords)

	// 6. Join words back into a string with single spaces between them
	//    Return the result
	return strings.Join(processedWords, " ")
}

func writeFile(filename string, content string) error {
	// Write the content to the file with appropriate permissions
	err := os.WriteFile(filename, []byte(content), 0664)
	return err
}
func hexToDecimal(s string) string {
	// Parse s as a base-16 integer
	// If parsing fails, return s unchanged
	// Convert the result back to a decimal string and return it
	parsedNum, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(parsedNum, 10)
}

func binToDecimal(s string) string {
	// Parse s as a base-2 integer
	// If parsing fails, return s unchanged
	// Convert the result back to a decimal string and return it
	parsedNum, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(parsedNum, 10)
}
func processModifiers(words []string) []string {
	result := make([]string, 0, len(words))

	for i := 0; i < len(words); i++ {
		// Check if current word is a modifier: (hex), (bin), (up), (low), (cap)
		// If it is a modifier:
		//   - Apply the correct transformation to the last word in result
		//   - Do NOT add the modifier itself to result
		// If it is not a modifier:
		//   - Append it to result as-is
		currentWord := words[i]
		switch currentWord {
		case "(hex)":

			if len(result) > 0 {
				lastIdx := len(result) - 1
				result[lastIdx] = hexToDecimal(result[lastIdx])
			}

		case "(bin)":

			if len(result) > 0 {
				lastIdx := len(result) - 1
				result[lastIdx] = binToDecimal(result[lastIdx])
			}

		case "(up)":

			if len(result) > 0 {
				lastIdx := len(result) - 1
				result[lastIdx] = strings.ToUpper(result[lastIdx])
			}

		case "(low)":

			if len(result) > 0 {
				lastIdx := len(result) - 1
				result[lastIdx] = strings.ToLower(result[lastIdx])
			}

		case "(cap)":

			if len(result) > 0 {
				lastIdx := len(result) - 1
				result[lastIdx] = capitalize(result[lastIdx])
				// deprecated
			}

		case "(up,", "(low,", "(cap,":

			if i+1 < len(words) {
				numStr := strings.TrimSuffix(words[i+1], ")")
				count, err := strconv.Atoi(numStr)

				if err != nil {

					result = append(result, currentWord)
					continue

				}
				if count <= 0 {
					i++
					continue
				}
				if count > len(result) {
					count = len(result)
				}
				startIdx := len(result) - count
				for j := startIdx; j < len(result); j++ {
					switch currentWord {
					case "(up,":

						result[j] = strings.ToUpper(result[j])

					case "(low,":

						result[j] = strings.ToLower(result[j])

					case "(cap,":

						result[j] = capitalize(result[j])

					}

				}
				i++

			} else {
				result = append(result, currentWord)
			}

		default:

			result = append(result, currentWord)

		}

	}
	return result
}
func fixPunctuation(words []string) []string {
	result := make([]string, 0, len(words))
	for _, word := range words {
		if len(result) > 0 {
			punctuation := ""
			remainingWord := ""
			for j, char := range word {

				if strings.ContainsRune("!:;,.?", char) {
					punctuation += string(char)
				} else {
					remainingWord += word[j:]
					break
				}
			}
			if punctuation != "" {
				lastIdx := len(result) - 1
				result[lastIdx] = result[lastIdx] + punctuation

				if remainingWord != "" {
					result = append(result, remainingWord)
				}
			} else {
				result = append(result, word)
			}
		} else {
			result = append(result, word)
		}

	}

	return result
}
func fixQuotes(words []string) []string {
	// Iterate through words
	// Track whether you are currently inside an open quote or not
	// When you find a standalone ':
	//   If no quote is open: mark the NEXT word as starting with '
	//   If a quote is open: attach ' to the END of the previous word, close the quote
	// Return the cleaned result ' i ali '
	result := make([]string, 0, len(words))
	quoteCount := 0
	pendingQuote := ""
	for _, word := range words {
		if word == "'" {
			quoteCount++
			if quoteCount%2 != 0 {
				pendingQuote = "'"
			} else {
				if len(result) > 0 {
					lastIdx := len(result) - 1
					result[lastIdx] = result[lastIdx] + "'"
				} else {
					result = append(result, "'")
				}
			}
		} else {
			if pendingQuote == "'" {
				result = append(result, pendingQuote+word)
				pendingQuote = ""
			} else {
				result = append(result, word)
			}
		}

	}
	return result

}
func fixArticles(words []string) []string {
	// Copy the words slice so you do not modify the original

	// Iterate through the copy (up to len-1 so you can always look ahead)
	// If current word is "a" or "A":
	//   Check if the next word starts with a vowel or 'h' (upper or lower)
	//   If yes: replace with "an" or "An" to match the original casing

	// Return the updated slice

	result := make([]string, 0, len(words))
	vowels := "aeiouhAEIOUH"
	for i := 0; i < len(words); i++ {
		currentWord := words[i]
		switch currentWord {
		case "a", "A":
			if i < len(words)-1 {
				nextWord := words[i+1]
				if len(nextWord) > 0 {
					firstChar := nextWord[0]
					if strings.ContainsRune(vowels, rune(firstChar)) {
						if currentWord == "a" {
							result = append(result, "an")
						} else {
							result = append(result, "An")
						}
					} else {
						result = append(result, currentWord)
					}

				} else {
					result = append(result, currentWord)
				}
			} else {
				result = append(result, currentWord)
			}
		default:

			result = append(result, currentWord)

		}
	}
	return result
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)

	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}
