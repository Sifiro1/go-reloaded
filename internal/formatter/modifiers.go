package formatter

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	hexRegex = regexp.MustCompile(`([0-9A-Fa-f]+)\s*\(hex\)`)
	binRegex = regexp.MustCompile(`([01]+)\s*\(bin\)`)
	upRegex  = regexp.MustCompile(`\(up(?:,\s*(\d+))?\)`)
	lowRegex = regexp.MustCompile(`\(low(?:,\s*(\d+))?\)`)
	capRegex = regexp.MustCompile(`\(cap(?:,\s*(\d+))?\)`)
)

func ProcessModifiers(line string) string {
	// Process hex
	line = processHex(line)

	// Process bin
	line = processBin(line)

	// Process (up)
	line = processWordModifier(line, upRegex, strings.ToUpper)

	// Process (low)
	line = processWordModifier(line, lowRegex, strings.ToLower)

	// Process (cap)
	line = processWordModifier(line, capRegex, func(s string) string {
		if len(s) > 0 {
			return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
		}
		return s
	})

	return line
}

func processHex(line string) string {
	return hexRegex.ReplaceAllStringFunc(line, func(s string) string {
		// Убираем "(hex)" и берем число
		parts := strings.Split(s, "(")
		if len(parts) > 0 {
			hexStr := strings.TrimSpace(parts[0])
			dec, err := strconv.ParseInt(hexStr, 16, 64)
			if err == nil {
				return strconv.FormatInt(dec, 10)
			}
		}
		return s
	})
}

func processBin(line string) string {
	return binRegex.ReplaceAllStringFunc(line, func(s string) string {
		// Убираем "(bin)" и берем число
		parts := strings.Split(s, "(")
		if len(parts) > 0 {
			binStr := strings.TrimSpace(parts[0])
			dec, err := strconv.ParseInt(binStr, 2, 64)
			if err == nil {
				return strconv.FormatInt(dec, 10)
			}
		}
		return s
	})
}

func processWordModifier(line string, pattern *regexp.Regexp, modifier func(string) string) string {
	// Ищем все совпадения
	for {
		loc := pattern.FindStringSubmatchIndex(line)
		if loc == nil {
			break
		}

		start, end := loc[0], loc[1]

		// Извлекаем количество слов для модификации
		count := 1
		if len(loc) > 2 && loc[2] != -1 && loc[3] != -1 {
			countStr := line[loc[2]:loc[3]]
			if n, err := strconv.Atoi(countStr); err == nil {
				count = n
			}
		}

		// Берем текст до модификатора
		before := line[:start]
		words := strings.Fields(before)

		if len(words) >= count {
			// Модифицируем нужное количество слов
			modifiedStart := len(words) - count
			for i := modifiedStart; i < len(words); i++ {
				words[i] = modifier(words[i])
			}

			// Собираем строку заново
			line = strings.Join(words, " ") + line[end:]
		} else {
			// Если слов недостаточно, просто удаляем модификатор
			line = before + line[end:]
		}
	}

	return line
}
