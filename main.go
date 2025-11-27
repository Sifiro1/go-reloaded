package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) != 3 {
		return
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println(err)
		return
	}

	text := string(data)
	result := process(text)

	err = os.WriteFile(outputFile, []byte(result), 0o644)
	if err != nil {
		fmt.Println(err)
	}
}

func process(text string) string {
	// Шаг 1: Обработка модификаторов
	words := strings.Fields(text)
	var resultWords []string
	reMod := regexp.MustCompile(`^\((low|up|cap|hex|bin)(?:,(\d+))?\)$`)

	for _, word := range words {
		if reMod.MatchString(word) {
			sub := reMod.FindStringSubmatch(word)
			typ := sub[1]
			num := 1
			if sub[2] != "" {
				num, _ = strconv.Atoi(sub[2])
			}

			if typ == "hex" || typ == "bin" {
				if len(resultWords) > 0 {
					prev := resultWords[len(resultWords)-1]
					resultWords[len(resultWords)-1] = convertNumber(prev, typ)
				}
			} else {
				for j := 1; j <= num && len(resultWords) >= j; j++ {
					idx := len(resultWords) - j
					resultWords[idx] = applyCase(resultWords[idx], typ)
				}
			}
			// Не добавляем модификатор
		} else {
			resultWords = append(resultWords, word)
		}
	}

	modifiedText := strings.Join(resultWords, " ")

	// Шаг 2: Исправление кавычек
	modifiedText = fixQuotes(modifiedText)

	// Шаг 3: Исправление пунктуации
	modifiedText = fixPunctuation(modifiedText)

	// Шаг 4: Исправление a/an
	modifiedText = fixAan(modifiedText)

	return modifiedText
}

func convertNumber(s string, typ string) string {
	base := 16
	if typ == "bin" {
		base = 2
	}
	n, err := strconv.ParseInt(s, base, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(n, 10)
}

func applyCase(w string, typ string) string {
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

func fixQuotes(s string) string {
	reQuote := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return reQuote.ReplaceAllStringFunc(s, func(m string) string {
		sub := reQuote.FindStringSubmatch(m)
		return "'" + sub[1] + "'"
	})
}

func fixPunctuation(s string) string {
	re1 := regexp.MustCompile(`\s+([.,!?;:]+)`)
	s = re1.ReplaceAllString(s, `$1`)

	re2 := regexp.MustCompile(`([.,!?;:]+)([^\s.,!?;:])`)
	s = re2.ReplaceAllString(s, `$1 $2`)

	return s
}

func fixAan(s string) string {
	reAan := regexp.MustCompile(`\b(a|A)\b\s+(\b[aeiouhAEIOUH]\w*)`)
	return reAan.ReplaceAllStringFunc(s, func(m string) string {
		sub := reAan.FindStringSubmatch(m)
		art := sub[1]
		word := sub[2]
		an := "an"
		if art == "A" {
			an = "An"
		}
		return an + " " + word
	})
}
