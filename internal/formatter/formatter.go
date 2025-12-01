package formatter

import (
	"strings"
)

func FormatText(input string) string {
	// Split into lines but preserve newline structure
	lines := strings.Split(input, "\n")
	var result []string

	for _, line := range lines {
		if line == "" {
			result = append(result, "")
			continue
		}

		processedLine := ProcessLine(line)
		result = append(result, processedLine)
	}

	return strings.Join(result, "\n")
}

func ProcessLine(line string) string {
	// Process in order: modifiers, quotes, punctuation, a/an
	line = ProcessModifiers(line)
	line = ProcessQuotes(line)
	line = ProcessPunctuation(line)
	line = ProcessAAn(line)
	return line
}
