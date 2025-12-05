package formatter

import (
	"regexp"
)

func fixQuotes(s string) string {
	return regexp.MustCompile(`\s*'\s*(.*?)\s*'\s*`).ReplaceAllString(s, "'$1'")
}
