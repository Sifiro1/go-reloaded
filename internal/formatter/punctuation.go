package formatter

import (
	"regexp"
)

func fixPunctuation(s string) string {
	s = regexp.MustCompile(`\s+([.,!?;:])`).ReplaceAllString(s, "$1")
	s = regexp.MustCompile(`\.\s*\.\s*\.`).ReplaceAllString(s, "...")
	return s
}
