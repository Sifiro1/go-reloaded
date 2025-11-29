package formatter

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var modRe = regexp.MustCompile(`^\((low|up|cap|hex|bin)(?:,(\d+))?\)$`)

func Process(text string) string {
	words := strings.Fields(text)
	var result []string

	for _, word := range words {
		if modRe.MatchString(word) {
			sub := modRe.FindStringSubmatch(word)
			typ := sub[1]
			num := 1
			if sub[2] != "" {
				num, _ = strconv.Atoi(sub[2])
			}

			if typ == "hex" || typ == "bin" {
				if len(result) > 0 {
					prev := result[len(result)-1]
					result[len(result)-1] = convertNumber(prev, typ)
				}
			} else {
				// ←←← ИСПОЛЬЗУЕМ num, а не n!
				for j := 1; j <= num && len(result) >= j; j++ {
					idx := len(result) - j
					result[idx] = applyCase(result[idx], typ)
				}
			}
			continue // ← не добавляем модификатор в текст
		}
		result = append(result, word)
	}

	text = strings.Join(result, " ")
	text = fixQuotes(text)
	text = fixPunctuation(text)
	text = fixAAn(text)
	return text
}

func convertNumber(s, typ string) string {
	base := 16
	if typ == "bin" {
		base = 2
	}
	num, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(num, 10)
}

func applyCase(w, typ string) string {
	switch typ {
	case "low":
		return strings.ToLower(w)
	case "up":
		return strings.ToUpper(w)
	case "cap":
		return capitalize(w)
	}
	return w
}

func capitalize(w string) string {
	if len(w) == 0 {
		return ""
	}
	r := []rune(w)
	r[0] = unicode.ToUpper(r[0])
	for i := 1; i < len(r); i++ {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}
