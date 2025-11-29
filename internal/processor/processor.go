package processor

import (
	"go-reloaded/internal/formatter"
)

func Process(text string) string {
	text = formatter.HandleModifiers(text)
	text = formatter.FixQuotes(text)
	text = formatter.FixPunctuation(text)
	text = formatter.FixAAn(text)
	return text
}
