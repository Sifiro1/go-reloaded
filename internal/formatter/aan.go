package formatter

import "strings"

func fixAAn(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			if i+1 >= len(words) {
				continue
			}
			next := strings.ToLower(words[i+1])
			if len(next) > 0 && strings.ContainsAny(next[:1], "aeiouhAEIOUH") {
				if words[i] == "a" {
					words[i] = "an"
				} else {
					words[i] = "An"
				}
			}
		}
	}
	return strings.Join(words, " ")
}
