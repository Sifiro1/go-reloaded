package validation

import (
	"fmt"
	"os"
)

func CheckArgs() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input> <output>")
		os.Exit(1)
	}
}
