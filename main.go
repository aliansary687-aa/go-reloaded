package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {

	if len(os.Args) != 3 {
		fmt.Println("Error : Invalid number of arguments")
		return
	}

	inputFile := os.Args[1]
	inputText, err := readFile(inputFile)
	if err != nil {
		fmt.Println(" Error reading file : ", err)
		return

	}

	finalText := processText(inputText)

	outputFile := os.Args[2]
	err = writeFile(outputFile, finalText)
	if err != nil {
		fmt.Println("error writing file :", err)
		return
	}

}

func readFile(filename string) (string, error) {

	data, err := os.ReadFile(filename)
	return string(data), err
}

func processText(text string) string {

	words := strings.Fields(text)

	processedWords := processModifiers(words)

	processedWords = fixPunctuation(processedWords)

	processedWords = fixQuotes(processedWords)

	processedWords = fixArticles(processedWords)

	return strings.Join(processedWords, " ")
}

func writeFile(filename string, content string) error {
	err := os.WriteFile(filename, []byte(content), 0664)
	return err
}
func hexToDecimal(s string) string {

	parsedNum, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(parsedNum, 10)
}

func binToDecimal(s string) string {

	parsedNum, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(parsedNum, 10)
}
func processModifiers(words []string) []string {
	result := make([]string, 0, len(words))

	for i := 0; i < len(words); i++ {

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
					result = append(result, "''")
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
