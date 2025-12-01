package formatter

import (
	"regexp"
	"strings"
)

func ProcessPunctuation(line string) string {
	// Handle groups of punctuation (..., !?, etc.)
	groupPattern := `\s*(\.{3,}|[!?]{2,}|[!?.]+)\s*`
	line = regexp.MustCompile(groupPattern).ReplaceAllStringFunc(line, func(match string) string {
		return strings.TrimSpace(match)
	})

	// Handle single punctuation marks
	punctuations := []string{",", ".", "!", "?", ":", ";"}
	for _, p := range punctuations {
		// Remove space before and add after (except for groups)
		pattern := `\s*` + regexp.QuoteMeta(p) + `\s*`
		re := regexp.MustCompile(pattern)
		line = re.ReplaceAllStringFunc(line, func(match string) string {
			if strings.Contains(match, "...") || strings.Contains(match, "!!") ||
				strings.Contains(match, "??") || strings.Contains(match, "!?") ||
				strings.Contains(match, "?!") {
				return strings.TrimSpace(match)
			}
			return p + " "
		})
	}

	// Clean up multiple spaces
	line = regexp.MustCompile(`\s+`).ReplaceAllString(line, " ")

	return strings.TrimSpace(line)
}
