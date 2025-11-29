package app

import (
	"os"

	"go-reloaded/internal/formatter"
	"go-reloaded/internal/validation"
)

func Run() {
	validation.CheckArgs()

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		os.Exit(1)
	}

	text := string(data)
	text = formatter.Process(text)

	os.WriteFile(os.Args[2], []byte(text), 0o644)
}
