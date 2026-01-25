package util

import (
	"strings"
	"unicode"
)

// Truncate shortens a string to maxLen characters, adding suffix if truncated
func Truncate(s string, maxLen int, suffix string) string {
	if maxLen <= 0 {
		return ""
	}
	if len(s) <= maxLen {
		return s
	}
	if len(suffix) >= maxLen {
		return suffix[:maxLen]
	}
	return s[:maxLen-len(suffix)] + suffix
}

// Capitalize returns a string with the first letter uppercased
func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// PadLeft pads a string on the left with a specified character to reach length
func PadLeft(s string, length int, pad rune) string {
	if len(s) >= length {
		return s
	}
	return strings.Repeat(string(pad), length-len(s)) + s
}

// PadRight pads a string on the right with a specified character to reach length
func PadRight(s string, length int, pad rune) string {
	if len(s) >= length {
		return s
	}
	return s + strings.Repeat(string(pad), length-len(s))
}

// IsEmpty returns true if the string is empty or contains only whitespace
func IsEmpty(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}
