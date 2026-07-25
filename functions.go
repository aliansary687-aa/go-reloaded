package main

import (
	"fmt"
	"strconv"
	"strings"
)

func applyModifiers(words []string) []string {
	result := make([]string, 0, len(words))
	for i := 0; i < len(words); i++ {
		w := words[i]

		switch w {
		case "(up)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToUpper(result[len(result)-1])

			}
		case "(low)":
			if len(result) > 0 {
				result[len(result)-1] = strings.ToLower(result[len(result)-1])

			}
		case "(hex)":
			if len(result) > 0 {
				result[len(result)-1] = hexToDecimal(result[len(result)-1])

			}
		case "(bin)":
			if len(result) > 0 {
				result[len(result)-1] = binToDecimal(result[len(result)-1])
			}
		case "(cap)":
			if len(result) > 0 {
				result[len(result)-1] = capitalize(result[len(result)-1])

			}
		case "(up,", "(low,", "(cap,":
			if i+1 < len(words) {
				nextWord := words[i+1]
				numStr := strings.TrimSuffix(nextWord, ")")
				count, err := strconv.Atoi(numStr)
				if err != nil || count <= 0 {
					result = append(result, w)
					continue
				}
				if count > len(result) {
					count = len(result)
				}
				start := len(result) - count
				for j := start; j < len(result); j++ {
					switch w {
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
				result = append(result, w)
			}
		default:
			result = append(result, w)
		}
	}

	return result
}
func isPunctuation(s string) bool {
	if len(s) == 0 {
		return false
	}
	puncs := ":;.,!?"
	for _, char := range s {
		if !strings.ContainsRune(puncs, char) {
			return false
		}
	}
	return true
}
func formatPunctuation(words []string) []string {
	result := make([]string, 0, len(words))
	puncs := ":;.,!?"
	for i := 0; i < len(words); i++ {
		currentWord := words[i]
		if isPunctuation(currentWord) {
			if len(result) > 0 {
				lastWord := result[len(result)-1]
				result = result[:len(result)-1]
				result = append(result, lastWord+currentWord)
			} else {
				result = append(result, currentWord)
			}

		} else {
			idx := strings.IndexAny(currentWord, puncs)
			if idx == -1 || idx == len(currentWord)-1 {
				result = append(result, currentWord)
				continue
			} else if idx == 0 {
				if len(result) > 0 {
					lastWord := result[len(result)-1]
					result = result[:len(result)-1]
					result = append(result, lastWord+string(currentWord[0]))
					remaining := currentWord[1:]
					result = append(result, remaining)

				} else {
					result = append(result, currentWord)
				}
			} else {
				withPun := currentWord[:idx+1]
				result = append(result, withPun)
				withoutPun := currentWord[idx+1:]
				result = append(result, withoutPun)
			}

		}

	}
	return result
}
func formatQuotes(words []string) []string {
	result := make([]string, 0, len(words))
	open := false

	for i := 0; i < len(words); i++ {
		if words[i] == "'" {
			if !open {
				if i+1 < len(words) {
					nextWord := words[i+1]
					result = append(result, "'"+nextWord)
					i++
				} else {
					result = append(result, "'")
				}
				open = true
			} else {

				if len(result) > 0 {
					lastWord := result[len(result)-1]
					result = result[:len(result)-1]
					result = append(result, lastWord+"'")

				} else {
					result = append(result, "'")
				}
				open = false
			}
		} else {
			if strings.HasPrefix(words[i], "'") && !strings.HasSuffix(words[i], "'") {
				result = append(result, words[i])
				open = true

			} else if strings.HasSuffix(words[i], "'") && !strings.HasPrefix(words[i], "'") {
				result = append(result, words[i])
				open = false
			} else {
				result = append(result, words[i])
			}

		}
	}
	return result
}

func fixArticles(words []string) []string {
	result := make([]string, 0, len(words))
	vowels := "aeiouhAEIOUH"
	for i := 0; i < len(words); i++ {
		w := words[i]
		if w == "a" || w == "A" || w == "an" || w == "An" {
			if i+1 < len(words) {
				nextWord := words[i+1]
				if len(nextWord) > 0 {
					if strings.ContainsRune(vowels, rune(nextWord[0])) {
						if w == "a" || w == "an" {
							w = "an"
						} else {
							w = "An"

						}
					} else {
						if w == "a" || w == "an" {
							w = "a"
						} else {
							w = "A"
						}
					}

				}

			}
		}

		result = append(result, w)

	}
	return result
}

func hexToDecimal(s string) string {
	parsedNum, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		fmt.Println(" Invalid hexadecimal : ", s)
		return s
	}
	return strconv.FormatInt(parsedNum, 10)
}

func binToDecimal(s string) string {
	parsedNum, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		fmt.Println(" Invalid binary : ", s)
		return s
	}
	return strconv.FormatInt(parsedNum, 10)

}

func capitalize(s string) string {
	if len(s) == 0 {
		return ""
	}

	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func processText(text string) string {

	words := strings.Fields(text)

	words = applyModifiers(words)
	words = formatPunctuation(words)
	words = formatQuotes(words)
	words = fixArticles(words)
	return strings.Join(words, " ")

}
