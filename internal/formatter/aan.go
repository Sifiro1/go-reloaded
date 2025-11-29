package formatter

import (
	"regexp"
	"strings"
)

func fixAAn(s string) string {
	re := regexp.MustCompile(`\b(a|A)\b\s+(\b[aeiouhAEIOUH]\w*)`)
	return re.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "a ") || strings.HasPrefix(m, "a\t") {
			return "an" + m[1:]
		}
		return "An" + m[1:]
	})
}
