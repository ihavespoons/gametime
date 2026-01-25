package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		maxLen int
		suffix string
		want   string
	}{
		{"shorter than max", "hello", 10, "...", "hello"},
		{"exact length", "hello", 5, "...", "hello"},
		{"needs truncation", "hello world", 8, "...", "hello..."},
		{"empty string", "", 5, "...", ""},
		{"zero length", "hello", 0, "...", ""},
		{"suffix longer than max", "hello", 2, "...", ".."},
		{"no suffix", "hello world", 5, "", "hello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Truncate(tt.s, tt.maxLen, tt.suffix)
			assert.Equal(t, tt.want, got, "Truncate(%q, %d, %q)", tt.s, tt.maxLen, tt.suffix)
		})
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"lowercase", "hello", "Hello"},
		{"already capitalized", "Hello", "Hello"},
		{"all uppercase", "HELLO", "HELLO"},
		{"empty string", "", ""},
		{"single char", "h", "H"},
		{"unicode", "ello", "Ello"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Capitalize(tt.s)
			assert.Equal(t, tt.want, got, "Capitalize(%q)", tt.s)
		})
	}
}

func TestPadLeft(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		pad    rune
		want   string
	}{
		{"shorter", "42", 5, '0', "00042"},
		{"exact length", "hello", 5, ' ', "hello"},
		{"longer", "hello world", 5, ' ', "hello world"},
		{"empty string", "", 3, 'x', "xxx"},
		{"single char pad", "a", 3, '-', "--a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PadLeft(tt.s, tt.length, tt.pad)
			assert.Equal(t, tt.want, got, "PadLeft(%q, %d, %q)", tt.s, tt.length, tt.pad)
		})
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		pad    rune
		want   string
	}{
		{"shorter", "hi", 5, '-', "hi---"},
		{"exact length", "hello", 5, ' ', "hello"},
		{"longer", "hello world", 5, ' ', "hello world"},
		{"empty string", "", 3, 'x', "xxx"},
		{"single char pad", "a", 3, '-', "a--"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PadRight(tt.s, tt.length, tt.pad)
			assert.Equal(t, tt.want, got, "PadRight(%q, %d, %q)", tt.s, tt.length, tt.pad)
		})
	}
}

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"empty string", "", true},
		{"only spaces", "   ", true},
		{"only tabs", "\t\t", true},
		{"mixed whitespace", "  \t\n  ", true},
		{"has content", "hello", false},
		{"content with spaces", "  hello  ", false},
		{"single char", "a", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsEmpty(tt.s)
			assert.Equal(t, tt.want, got, "IsEmpty(%q)", tt.s)
		})
	}
}

// Benchmarks
func BenchmarkTruncate(b *testing.B) {
	s := "The quick brown fox jumps over the lazy dog"
	for i := 0; i < b.N; i++ {
		Truncate(s, 20, "...")
	}
}

func BenchmarkCapitalize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Capitalize("hello world")
	}
}
