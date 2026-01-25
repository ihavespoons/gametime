package testutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInRange(t *testing.T) {
	tests := []struct {
		name       string
		value      int
		min        int
		max        int
		want       bool
	}{
		{"within range", 5, 0, 10, true},
		{"at min", 0, 0, 10, true},
		{"at max", 10, 0, 10, true},
		{"below min", -1, 0, 10, false},
		{"above max", 11, 0, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InRange(tt.value, tt.min, tt.max)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPoint(t *testing.T) {
	t.Run("NewPoint creates correct point", func(t *testing.T) {
		p := NewPoint(3, 5)
		assert.Equal(t, 3, p.X)
		assert.Equal(t, 5, p.Y)
	})

	t.Run("Equals returns true for same points", func(t *testing.T) {
		p1 := NewPoint(3, 5)
		p2 := NewPoint(3, 5)
		assert.True(t, p1.Equals(p2))
	})

	t.Run("Equals returns false for different points", func(t *testing.T) {
		p1 := NewPoint(3, 5)
		p2 := NewPoint(5, 3)
		assert.False(t, p1.Equals(p2))
	})
}

func TestRect(t *testing.T) {
	t.Run("NewRect creates correct rectangle", func(t *testing.T) {
		r := NewRect(1, 2, 10, 20)
		assert.Equal(t, 1, r.X)
		assert.Equal(t, 2, r.Y)
		assert.Equal(t, 10, r.Width)
		assert.Equal(t, 20, r.Height)
	})

	t.Run("Contains identifies points inside rectangle", func(t *testing.T) {
		r := NewRect(0, 0, 10, 10)
		tests := []struct {
			name  string
			point Point
			want  bool
		}{
			{"inside", NewPoint(5, 5), true},
			{"origin", NewPoint(0, 0), true},
			{"edge right", NewPoint(9, 5), true},
			{"edge bottom", NewPoint(5, 9), true},
			{"outside right", NewPoint(10, 5), false},
			{"outside bottom", NewPoint(5, 10), false},
			{"outside left", NewPoint(-1, 5), false},
			{"outside top", NewPoint(5, -1), false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := r.Contains(tt.point)
				assert.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("Intersects detects overlapping rectangles", func(t *testing.T) {
		r1 := NewRect(0, 0, 10, 10)
		tests := []struct {
			name  string
			other Rect
			want  bool
		}{
			{"overlapping", NewRect(5, 5, 10, 10), true},
			{"same rect", NewRect(0, 0, 10, 10), true},
			{"inside", NewRect(2, 2, 5, 5), true},
			{"containing", NewRect(-5, -5, 20, 20), true},
			{"adjacent right", NewRect(10, 0, 10, 10), false},
			{"adjacent bottom", NewRect(0, 10, 10, 10), false},
			{"separated", NewRect(20, 20, 10, 10), false},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got := r1.Intersects(tt.other)
				assert.Equal(t, tt.want, got)
			})
		}
	})
}

func TestAssertPanic(t *testing.T) {
	// This tests that AssertPanic correctly identifies panicking functions
	// We use a mock testing.T to verify behavior
	t.Run("detects panic", func(t *testing.T) {
		panicker := func() {
			panic("test panic")
		}
		// If this doesn't detect the panic, the test will fail
		AssertPanic(t, panicker, "should have panicked")
	})
}

func TestAssertNoPanic(t *testing.T) {
	t.Run("accepts non-panicking function", func(t *testing.T) {
		safe := func() {
			// does nothing
		}
		AssertNoPanic(t, safe, "should not panic")
	})
}

func TestAssertInRange(t *testing.T) {
	tests := []struct {
		name  string
		value int
		min   int
		max   int
	}{
		{"value within range", 5, 0, 10},
		{"value at minimum", 0, 0, 10},
		{"value at maximum", 10, 0, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			// (test case values are already set in the struct)

			// Act & Assert
			// AssertInRange should not fail for values in range
			AssertInRange(t, tt.value, tt.min, tt.max, "test_value")
		})
	}
}
