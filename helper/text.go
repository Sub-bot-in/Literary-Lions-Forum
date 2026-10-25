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
// It keeps the first lines with text, cuts long lines, and adds ellipsis.
func Preview(s string, maxLines, maxRunes int) []string {
	var lines []string
	for _, line := range Lines(s) {
		if line != "" {
			lines = append(lines, line)
		}
	}
	more := len(lines) > maxLines
	if more {
		lines = lines[:maxLines]
	}
	for i, line := range lines {
		r := []rune(line)
		if len(r) > maxRunes {
			lines[i] = string(r[:maxRunes]) + "…"
		} else if more && i == len(lines)-1 {
			lines[i] += "…"
		}
	}
	return lines
}
