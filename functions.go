package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func normalizeModifiers(text string) string {
	runes := []rune(text)
	var result []rune
	for i := 0; i < len(runes); {
		if runes[i] != '(' {
			result = append(result, runes[i])
			i++
			continue
		}
		if len(result) > 0 && result[len(result)-1] != ' ' {
			result = append(result, ' ')
		}
		j := i + 1
		for j < len(runes) && runes[j] != ')' {
			j++
		}
		if j == len(runes) {
			result = append(result, runes[i:]...)
			break
		}
		content := make([]rune, 0, j-i)
		for k := i + 1; k < j; k++ {
			if !unicode.IsSpace(runes[k]) {
				content = append(content, runes[k])
			}
		}
		c := string(content)
		switch {
		case c == "hex", c == "bin", c == "low", c == "up", c == "cap":
			result = append(result, '(')
			result = append(result, content...)
			result = append(result, ')')
		case strings.HasPrefix(c, "up,"),
			strings.HasPrefix(c, "low,"),
			strings.HasPrefix(c, "cap,"):
			idx := strings.IndexRune(c, ',')
			if idx != -1 {
				cmd := c[:idx]
				num := c[idx+1:]

				if _, err := strconv.Atoi(num); err == nil {
					result = append(result, '(')
					result = append(result, []rune(cmd)...)
					result = append(result, ',', ' ')
					result = append(result, []rune(num)...)
					result = append(result, ')')

				} else {
					result = append(result, runes[i:j+1]...)

				}
			}
		default:
			result = append(result, runes[i:j+1]...)
		}
		i = j + 1

	}
	return string(result)
}

func formatPunctuation(text string) string {
	var result []rune
	runes := []rune(text)
	puncs := ":;.,!?"
	for i := 0; i < len(runes); i++ {
		if strings.ContainsRune(puncs, runes[i]) {
			for len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}
			result = append(result, runes[i])
			if i+1 < len(runes) && !strings.ContainsRune(puncs, runes[i+1]) && runes[i+1] != ' ' && runes[i+1] != '\'' && runes[i+1] != '"' { // len(runes) not (result)
				result = append(result, ' ')
			}
		} else {

			result = append(result, runes[i])
		}
	}
	return string(result)

}

func formatSpecificQuote(text string, quote rune) string {
	var result []rune
	runes := []rune(text)
	open := false
	for i := 0; i < len(runes); i++ {
		if runes[i] == quote {
			if !open {
				result = append(result, quote)
				for i+1 < len(runes) && runes[i+1] == ' ' {
					i++
				}
				open = true
			} else {
				for len(result) > 0 && result[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
				result = append(result, quote)
				open = false
			}
		} else {

			result = append(result, runes[i])
		}
	}
	return string(result)
}

func formatQuotes(text string) string {
	text = formatSpecificQuote(text, '\'')
	text = formatSpecificQuote(text, '"')
	return text
}
func applyModifiers(words []string) []string {
	var result []string
	for i := 0; i < len(words); i++ {
		w := words[i]

		if strings.HasPrefix(w, "(up,") || strings.HasPrefix(w, "(low,") || strings.HasPrefix(w, "(cap,") {
			if i+1 < len(words) {
				nextWord := words[i+1]
				closeIdx := strings.Index(nextWord, ")")
				if closeIdx != -1 {
					numStr := nextWord[:closeIdx]
					punct := nextWord[closeIdx+1:]
					count, err := strconv.Atoi(numStr)
					if err == nil && count > 0 {
						if count > len(result) {
							count = len(result)
						}
						start := len(result) - count
						for j := start; j < len(result); j++ {
							if strings.Contains(w, "up") {
								result[j] = strings.ToUpper(result[j])
							} else if strings.Contains(w, "low") {
								result[j] = strings.ToLower(result[j])
							} else {
								result[j] = capitalize(result[j])
							}
						}
						if punct != "" && len(result) > 0 {
							result[len(result)-1] += punct
						}
						i++
						continue
					}
				}
			}
			result = append(result, w)
		} else if strings.HasPrefix(w, "(") && strings.Contains(w, ")") {
			closeIdx := strings.Index(w, ")")
			mod := w[:closeIdx+1]
			punct := w[closeIdx+1:]

			if len(result) > 0 {
				switch mod {
				case "(hex)":
					result[len(result)-1] = hexToDecimal(result[len(result)-1])
				case "(bin)":
					result[len(result)-1] = binToDecimal(result[len(result)-1])
				case "(up)":
					result[len(result)-1] = strings.ToUpper(result[len(result)-1])
				case "(low)":
					result[len(result)-1] = strings.ToLower(result[len(result)-1])
				case "(cap)":
					result[len(result)-1] = capitalize(result[len(result)-1])
				}
				if punct != "" {
					result[len(result)-1] += punct
				}
			}
		} else {
			result = append(result, w)
		}
	}
	return result
}

func fixArticles(words []string) []string {
	var result []string
	vowels := "aeiouhAEIOUH"
	for i := 0; i < len(words); i++ {
		w := words[i]
		if w == "a" || w == "A" || w == "an" || w == "An" {
			if i+1 < len(words) {
				nextWord := words[i+1]
				if len(nextWord) > 0 {
					firstLetter := -1
					for j, r := range nextWord {
						if unicode.IsLetter(r) {
							firstLetter = j
							break
						}
					}
					if firstLetter != -1 {
						if strings.ContainsRune(vowels, rune(nextWord[firstLetter])) {
							if w == "a" || w == "an" {
								w = "an"
							} else {
								w = "an"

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
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

func processText(text string) string {
	text = normalizeModifiers(text)

	text = formatPunctuation(text)
	text = formatQuotes(text)

	words := strings.Fields(text)

	words = applyModifiers(words)
	words = fixArticles(words)

	return strings.Join(words, " ")
}
