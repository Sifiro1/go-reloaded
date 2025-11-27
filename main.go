package main

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	modSeparate = regexp.MustCompile(`^\((up|low|cap|hex|bin)(?:,\s*(\d+))?\)$`)
	modAttached = regexp.MustCompile(`^(.*?)\((up|low|cap|hex|bin)(?:,\s*(\d+))?\)$`)
)

func main() {
	if len(os.Args) != 3 {
		return
	}
	data, _ := os.ReadFile(os.Args[1])
	result := process(string(data))
	os.WriteFile(os.Args[2], []byte(result), 0o644)
}

func process(text string) string {
	tokens := strings.Fields(text)
	var result []string

	i := 0
	for i < len(tokens) {
		token := tokens[i]

		// 1. Модификатор прилип к слову: hello(cap,3)  или word(hex)
		if m := modAttached.FindStringSubmatch(token); m != nil {
			word := m[1]
			typ := m[2]
			n := 1
			if m[3] != "" {
				n, _ = strconv.Atoi(m[3])
			}
			result = append(result, word)
			apply(&result, typ, n)
			i++
			continue
		}

		// 2. Модификатор отдельно: (up)  (low, 5)
		if modSeparate.MatchString(token) {
			m := modSeparate.FindStringSubmatch(token)
			typ := m[1]
			n := 1
			if m[2] != "" {
				n, _ = strconv.Atoi(m[2])
			}
			apply(&result, typ, n)
			i++
			continue
		}

		// 3. Обычное слово
		result = append(result, token)
		i++
	}

	text = strings.Join(result, " ")
	text = fixQuotes(text)
	text = fixPunctuation(text)
	text = fixAAn(text)

	return text
}

func apply(words *[]string, typ string, count int) {
	if len(*words) == 0 {
		return
	}

	if typ == "hex" || typ == "bin" {
		last := (*words)[len(*words)-1]
		clean := stripPunctuation(last)
		num := convert(clean, typ)
		(*words)[len(*words)-1] = num + last[len(clean):]
		return
	}

	// up / low / cap
	for j := 1; j <= count && len(*words) >= j; j++ {
		idx := len(*words) - j
		old := (*words)[idx]
		clean := stripPunctuation(old)
		newWord := changeCase(clean, typ)
		(*words)[idx] = newWord + old[len(clean):]
	}
}

func stripPunctuation(s string) string {
	return strings.TrimRight(s, ".,!?;:'\"")
}

func convert(s, typ string) string {
	base := 16
	if typ == "bin" {
		base = 2
	}
	if n, err := strconv.ParseInt(s, base, 64); err == nil {
		return strconv.FormatInt(n, 10)
	}
	return s
}

func changeCase(s, typ string) string {
	switch typ {
	case "up":
		return strings.ToUpper(s)
	case "low":
		return strings.ToLower(s)
	case "cap":
		if s == "" {
			return s
		}
		r := []rune(s)
		r[0] = unicode.ToUpper(r[0])
		for i := 1; i < len(r); i++ {
			r[i] = unicode.ToLower(r[i])
		}
		return string(r)
	default:
		return s
	}
}

func fixQuotes(s string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return re.ReplaceAllString(s, "'$1'")
}

func fixPunctuation(s string) string {
	// Убираем пробелы перед знаками
	s = regexp.MustCompile(`\s+([.,!?:;])`).ReplaceAllString(s, "$1")
	// Добавляем пробел после знаков
	s = regexp.MustCompile(`([.,!?:;])([^\s])`).ReplaceAllString(s, "$1 $2")
	// Чиним ...
	s = regexp.MustCompile(`\.\s+\.\s+\.`).ReplaceAllString(s, "...")
	s = regexp.MustCompile(`\s+\.\.\.`).ReplaceAllString(s, "...")
	return s
}

func fixAAn(s string) string {
	words := strings.Fields(s)
	vowels := "aeiouAEIOU"
	var res []string

	for i := 0; i < len(words); i++ {
		word := words[i]
		if (word == "a" || word == "A") && i+1 < len(words) {
			next := words[i+1]
			if len(next) > 0 && strings.ContainsRune(vowels, rune(next[0])) {
				if word == "a" {
					res = append(res, "an")
				} else {
					res = append(res, "An")
				}
			} else {
				res = append(res, word) // A house → остаётся A house
			}
		} else {
			res = append(res, word)
		}
	}
	return strings.Join(res, " ")
}
