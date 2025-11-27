package main

import (
	"testing"
)

func TestProcess(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "basic cap and up",
			input: `it (cap) was the best of times , it was the worst of times (up)`,
			want:  `It was the best of times, it was the worst of TIMES`,
		},
		{
			name:  "hex and bin conversion",
			input: `We have  FF (hex) files and 1010 (bin) users`,
			want:  `We have 255 files and 10 users`,
		},
		{
			name:  "cap with number",
			input: `it was the age of foolishness (cap, 6)`,
			want:  `It Was The Age Of Foolishness`,
		},
		{
			name:  "low with number",
			input: `IT WAS THE (low, 3) winter of despair`,
			want:  `it was the winter of despair`,
		},
		{
			name:  "punctuation fixing",
			input: `Hello   ,  world !  Can you hear me   ?`,
			want:  `Hello, world! Can you hear me?`,
		},
		{
			name:  "ellipsis and multiple punctuation",
			input: `Wait   ...   really   !?!`,
			want:  `Wait... really?!?`,
		},
		{
			name:  "quotes fixing",
			input: `He said : ' hello world ' and left`,
			want:  `He said: 'hello world' and left`,
		},
		{
			name:  "multiple words in quotes",
			input: `As she said : ' I love Go ' !`,
			want:  `As she said: 'I love Go'!`,
		},
		{
			name:  "a vs an",
			input: `There was a apple and a hourglass`,
			want:  `There was an apple and an hourglass`,
		},
		{
			name:  "A vs An (capital)",
			input: `A eagle flew over A house`,
			want:  `An eagle flew over A house`,
		},
		{
			name:  "full example from subject",
			input: `There is no greater agony than bearing a untold story inside you.`,
			want:  `There is no greater agony than bearing an untold story inside you.`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := process(tt.input)
			if got != tt.want {
				t.Errorf("\nGot:  %q\nWant: %q", got, tt.want)
			}
		})
	}
}
