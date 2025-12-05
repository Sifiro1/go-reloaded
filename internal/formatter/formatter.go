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

		processedLine := Process(line)
		result = append(result, processedLine)
	}

	return strings.Join(result, "\n")
}
