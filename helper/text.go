package helper

import (
	"strings"
	"unicode"
)

// Lines cuts one long text into a list of lines. Templates need that list
// to put each line in its own <p> or <br>.
func Lines(s string) []string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRightFunc(line, unicode.IsSpace)
	}
	return lines
}

// Preview makes the short text ("preview") for a post card on '/forum'.
func Preview(s string, maxLines, maxRunes int) []string {
	var lines []string
	lines = append(lines, Lines(s)...)

	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for i, line := range lines {
		if r := []rune(line); len(r) > maxRunes {
			lines[i] = string(r[:maxRunes])
		}
	}
	return lines
}
