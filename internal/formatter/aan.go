package formatter

import (
	"strings"
)

func ProcessAAn(line string) string {
	words := strings.Fields(line)

	for i := 0; i < len(words)-1; i++ {
		current := strings.ToLower(words[i])
		next := strings.ToLower(words[i+1])

		if current == "a" {
			if startsWithVowelOrH(next) {
				words[i] = "an"
			}
		} else if current == "A" {
			if startsWithVowelOrH(next) {
				words[i] = "An"
			}
		}
	}

	return strings.Join(words, " ")
}

func startsWithVowelOrH(word string) bool {
	if len(word) == 0 {
		return false
	}

	firstChar := strings.ToLower(string(word[0]))
	vowels := []string{"a", "e", "i", "o", "u", "h"}

	for _, v := range vowels {
		if firstChar == v {
			return true
		}
	}

	return false
}
