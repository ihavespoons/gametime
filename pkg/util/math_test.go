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

// Benchmark example
func BenchmarkManhattanDistance(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ManhattanDistance(0, 0, 100, 100)
	}
}
