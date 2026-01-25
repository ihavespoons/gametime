package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClamp(t *testing.T) {
	tests := []struct {
		name       string
		value      int
		min        int
		max        int
		want       int
	}{
		{"within range", 5, 0, 10, 5},
		{"below min", -5, 0, 10, 0},
		{"above max", 15, 0, 10, 10},
		{"at min", 0, 0, 10, 0},
		{"at max", 10, 0, 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clamp(tt.value, tt.min, tt.max)
			assert.Equal(t, tt.want, got, "Clamp(%d, %d, %d)", tt.value, tt.min, tt.max)
		})
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"positive", 5, 5},
		{"negative", -5, 5},
		{"zero", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Abs(tt.x)
			assert.Equal(t, tt.want, got, "Abs(%d)", tt.x)
		})
	}
}

func TestManhattanDistance(t *testing.T) {
	tests := []struct {
		name           string
		x1, y1, x2, y2 int
		want           int
	}{
		{"same point", 0, 0, 0, 0, 0},
		{"horizontal", 0, 0, 5, 0, 5},
		{"vertical", 0, 0, 0, 5, 5},
		{"diagonal", 0, 0, 3, 4, 7},
		{"negative coords", -2, -3, 2, 3, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ManhattanDistance(tt.x1, tt.y1, tt.x2, tt.y2)
			assert.Equal(t, tt.want, got, "ManhattanDistance(%d, %d, %d, %d)", tt.x1, tt.y1, tt.x2, tt.y2)
		})
	}
}

// Edge case tests for Clamp
func TestClamp_EdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		value      int
		min        int
		max        int
		want       int
	}{
		{"min equals max", 5, 10, 10, 10},
		{"value equals min equals max", 10, 10, 10, 10},
		{"negative range", -50, -100, -10, -50},
		{"value below negative min", -150, -100, -10, -100},
		{"value above negative max", 0, -100, -10, -10},
		{"zero range at zero", 0, 0, 0, 0},
		{"large positive values", 1000000, 500000, 2000000, 1000000},
		{"large value above max", 3000000, 500000, 2000000, 2000000},
		{"min greater than max returns min", 5, 20, 10, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clamp(tt.value, tt.min, tt.max)
			assert.Equal(t, tt.want, got, "Clamp(%d, %d, %d)", tt.value, tt.min, tt.max)
		})
	}
}

// Edge case tests for Abs
func TestAbs_EdgeCases(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{"large positive", 2147483647, 2147483647},
		{"large negative", -2147483647, 2147483647},
		{"one", 1, 1},
		{"negative one", -1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Abs(tt.x)
			assert.Equal(t, tt.want, got, "Abs(%d)", tt.x)
		})
	}
}

// Edge case tests for ManhattanDistance
func TestManhattanDistance_EdgeCases(t *testing.T) {
	tests := []struct {
		name           string
		x1, y1, x2, y2 int
		want           int
	}{
		{"large positive coordinates", 1000, 1000, 2000, 2000, 2000},
		{"large negative coordinates", -1000, -1000, -2000, -2000, 2000},
		{"mixed large coordinates", -1000, 1000, 1000, -1000, 4000},
		{"one axis only x", 0, 0, 100, 0, 100},
		{"one axis only y", 0, 0, 0, 100, 100},
		{"reverse direction same distance", 10, 20, 5, 15, 10},
		{"symmetric points", 5, 5, -5, -5, 20},
		{"adjacent horizontal", 0, 0, 1, 0, 1},
		{"adjacent vertical", 0, 0, 0, 1, 1},
		{"adjacent diagonal", 0, 0, 1, 1, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ManhattanDistance(tt.x1, tt.y1, tt.x2, tt.y2)
			assert.Equal(t, tt.want, got, "ManhattanDistance(%d, %d, %d, %d)", tt.x1, tt.y1, tt.x2, tt.y2)
		})
	}
}

// Benchmark example
func BenchmarkManhattanDistance(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ManhattanDistance(0, 0, 100, 100)
	}
}
