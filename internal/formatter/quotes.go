package formatter

import (
	"regexp"
	"strings"
)

func ProcessQuotes(line string) string {
	// Сначала обработаем одинарные кавычки
	line = processSingleQuotes(line)

	// Затем двойные кавычки
	line = processDoubleQuotes(line)

	return line
}

func processSingleQuotes(line string) string {
	// Ищем все пары одинарных кавычек
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)

	return re.ReplaceAllStringFunc(line, func(match string) string {
		// Извлекаем содержимое между кавычками
		content := match[1 : len(match)-1]
		content = strings.TrimSpace(content)
		return "'" + content + "'"
	})
}

func processDoubleQuotes(line string) string {
	// Ищем все пары двойных кавычек
	re := regexp.MustCompile(`"\s*(.*?)\s*"`)

	return re.ReplaceAllStringFunc(line, func(match string) string {
		// Извлекаем содержимое между кавычками
		content := match[1 : len(match)-1]
		content = strings.TrimSpace(content)
		return "\"" + content + "\""
	})
}
