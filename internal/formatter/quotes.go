package formatter

import "regexp"

func fixQuotes(s string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return re.ReplaceAllString(s, "'$1'")
}
