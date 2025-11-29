package formatter

import "regexp"

func fixPunctuation(s string) string {
	re1 := regexp.MustCompile(`\s+([.,!?;:]+)`)
	s = re1.ReplaceAllString(s, "$1")
	re2 := regexp.MustCompile(`([.,!?;:]+)([^\s.,!?;:])`)
	s = re2.ReplaceAllString(s, "$1 $2")
	return s
}
