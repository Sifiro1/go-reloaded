package formatter

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Ловим любой модификатор: (low, 3), ( cap , 6 ), word(low, 3), word ( low , 6 )
var modifierRe = regexp.MustCompile(`\s*\(\s*(up|low|cap|hex|bin)\s*(?:,\s*(\d+)\s*)?\)\s*$`)

func Process(text string) string {
	tokens := strings.Fields(text)
	var result []string

	i := 0
	for i < len(tokens) {
		token := tokens[i]

		// 1. Прилипший модификатор: THE(low, 3) или foolishness(cap, 6)
		if modifierRe.MatchString(token) {
			// Отрезаем модификатор, оставляем только слово
			word := modifierRe.ReplaceAllString(token, "")
			matches := modifierRe.FindStringSubmatch(token)
			typ := matches[1]
			count := 1
			if matches[2] != "" {
				count, _ = strconv.Atoi(matches[2])
			}

			result = append(result, word)
			applyModifier(&result, typ, count)
			i++
			continue
		}

		// 2. Отдельный модификатор: (low, 3)
		if i+1 < len(tokens) && modifierRe.MatchString(tokens[i+1]) {
			result = append(result, token)

			matches := modifierRe.FindStringSubmatch(tokens[i+1])
			typ := matches[1]
			count := 1
			if matches[2] != "" {
				count, _ = strconv.Atoi(matches[2])
			}

			applyModifier(&result, typ, count)
			i += 2
			continue
		}

		// 3. Обычное слово
		result = append(result, token)
		i++
	}

	// Используем новую переменную — чтобы не было ошибки :=
	resultText := strings.Join(result, " ")
	resultText = fixQuotes(resultText)
	resultText = fixPunctuation(resultText)
	resultText = fixAAn(resultText)

	return resultText
}

func applyModifier(words *[]string, typ string, count int) {
	if len(*words) == 0 {
		return
	}

	if typ == "hex" || typ == "bin" {
		idx := len(*words) - 1
		word := (*words)[idx]
		clean := strings.TrimRight(word, ".,!?;:'\"")
		base := 16
		if typ == "bin" {
			base = 2
		}
		if num, err := strconv.ParseInt(clean, base, 64); err == nil {
			(*words)[idx] = strconv.FormatInt(num, 10) + word[len(clean):]
		}
		return
	}

	for j := 1; j <= count && len(*words) >= j; j++ {
		idx := len(*words) - j
		word := (*words)[idx]
		clean := strings.TrimRight(word, ".,!?;:'\"")

		switch typ {
		case "up":
			clean = strings.ToUpper(clean)
		case "low":
			clean = strings.ToLower(clean)
		case "cap":
			if len(clean) > 0 {
				r := []rune(clean)
				r[0] = unicode.ToUpper(r[0])
				clean = string(r[:1]) + strings.ToLower(string(r[1:]))
			}
		}

		(*words)[idx] = clean + word[len(clean):]
	}
}
