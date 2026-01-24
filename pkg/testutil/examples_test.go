package testutil_test

import (
	"testing"

	"github.com/ihavespoons/gametime/pkg/testutil"
	"github.com/stretchr/testify/assert"
)

// TestPatternTableDriven demonstrates the table-driven test pattern.
// This is the preferred way to write tests with multiple test cases.
func TestPatternTableDriven(t *testing.T) {
	tests := []struct {
		name string
		x, y int
		want testutil.Point
	}{
		{"positive coordinates", 3, 5, testutil.Point{X: 3, Y: 5}},
		{"negative coordinates", -2, -4, testutil.Point{X: -2, Y: -4}},
		{"zero coordinates", 0, 0, testutil.Point{X: 0, Y: 0}},
		{"mixed coordinates", -1, 5, testutil.Point{X: -1, Y: 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testutil.NewPoint(tt.x, tt.y)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestPatternSubtests demonstrates how to group related tests using subtests.
func TestPatternSubtests(t *testing.T) {
	t.Run("Point operations", func(t *testing.T) {
		t.Run("creation", func(t *testing.T) {
			p := testutil.NewPoint(5, 10)
			assert.Equal(t, 5, p.X)
			assert.Equal(t, 10, p.Y)
		})

		t.Run("equality", func(t *testing.T) {
			p1 := testutil.NewPoint(5, 10)
			p2 := testutil.NewPoint(5, 10)
			assert.True(t, p1.Equals(p2))
		})
	})

	t.Run("Rect operations", func(t *testing.T) {
		t.Run("creation", func(t *testing.T) {
			r := testutil.NewRect(0, 0, 10, 20)
			assert.Equal(t, 10, r.Width)
			assert.Equal(t, 20, r.Height)
		})

		t.Run("contains point", func(t *testing.T) {
			r := testutil.NewRect(0, 0, 10, 10)
			assert.True(t, r.Contains(testutil.NewPoint(5, 5)))
			assert.False(t, r.Contains(testutil.NewPoint(15, 15)))
		})
	})
}

// BenchmarkRectContains demonstrates how to write benchmark tests.
func BenchmarkRectContains(b *testing.B) {
	for i := 0; i < b.N; i++ {
		r := testutil.NewRect(0, 0, 100, 100)
		p := testutil.NewPoint(50, 50)
		r.Contains(p)
	}
}

// TestPatternParallel demonstrates how to run tests in parallel.
func TestPatternParallel(t *testing.T) {
	tests := []struct {
		name string
		p    testutil.Point
		r    testutil.Rect
		want bool
	}{
		{"inside", testutil.NewPoint(5, 5), testutil.NewRect(0, 0, 10, 10), true},
		{"outside", testutil.NewPoint(15, 15), testutil.NewRect(0, 0, 10, 10), false},
		{"edge", testutil.NewPoint(0, 0), testutil.NewRect(0, 0, 10, 10), true},
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // run subtests in parallel
			got := tt.r.Contains(tt.p)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestPatternSetupTeardown demonstrates setup and teardown pattern.
func TestPatternSetupTeardown(t *testing.T) {
	// Setup - runs before each test
	setup := func() testutil.Rect {
		return testutil.NewRect(0, 0, 100, 100)
	}

	t.Run("test with setup", func(t *testing.T) {
		rect := setup()
		assert.Equal(t, 100, rect.Width)
	})

	t.Run("another test with setup", func(t *testing.T) {
		rect := setup()
		assert.True(t, rect.Contains(testutil.NewPoint(50, 50)))
	})
}
