# Go-Reloaded

It's a simple text completion/editing/auto-correction tool written in Go  

Make sure your Go version is **1.22** or above

### Program start:

1. Clone project:  
```bash
git clone https://01.tomorrow-school.ai/git/gsg/go-reloaded.git

2. Open directory:

Bash
cd go-reloaded

Start with command:

Bash
go run . <your-input-file> <output-filename>

For example:
Bash
go run . sample.txt result.txt

Project structure:

cmd/go-reloaded — main.go file (entry point)
internal — application logic
• app — application running pipeline
• formatter — all text processing (modifiers, a/an, punctuation, quotes)
• validation — argument validation
pkg/stringutils — utility/helper functions (ready for future use)

Features

(hex) / (bin) → converts to decimal
(up) / (low) / (cap) + numbered versions (cap, 6)
Full support for attached modifiers: foolishness(cap, 6)
Smart punctuation: ..., ?!, removes extra spaces
Proper single quotes: ' hello ' → 'hello'
Automatic a → an before vowels (a apple → an apple)

Example output (from subject)

It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.

Made by Gulnur Sanbayeva.