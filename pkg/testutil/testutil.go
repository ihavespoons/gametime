// Package testutil provides common testing utilities for the game.
package testutil

import (
	"testing"
)

// AssertPanic verifies that the given function panics.
// Use this to test code that should panic on invalid input.
func AssertPanic(t *testing.T, f func(), msg string) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic: %s", msg)
		}
	}()
	f()
}

// AssertNoPanic verifies that the given function does not panic.
func AssertNoPanic(t *testing.T, f func(), msg string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %s - %v", msg, r)
		}
	}()
	f()
}

// InRange checks if a value is within the given range [min, max].
func InRange(value, min, max int) bool {
	return value >= min && value <= max
}

// AssertInRange verifies that a value is within the given range.
func AssertInRange(t *testing.T, value, min, max int, name string) {
	t.Helper()
	if !InRange(value, min, max) {
		t.Errorf("%s = %d, want value in range [%d, %d]", name, value, min, max)
	}
}

// Point represents a 2D coordinate for testing.
type Point struct {
	X, Y int
}

// NewPoint creates a new Point.
func NewPoint(x, y int) Point {
	return Point{X: x, Y: y}
}

// Equals checks if two points are equal.
func (p Point) Equals(other Point) bool {
	return p.X == other.X && p.Y == other.Y
}

// Rect represents a rectangle for testing collision and bounds.
type Rect struct {
	X, Y, Width, Height int
}

// NewRect creates a new Rect.
func NewRect(x, y, width, height int) Rect {
	return Rect{X: x, Y: y, Width: width, Height: height}
}

// Contains checks if a point is within the rectangle.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.X+r.Width &&
		p.Y >= r.Y && p.Y < r.Y+r.Height
}

// Intersects checks if two rectangles overlap.
func (r Rect) Intersects(other Rect) bool {
	return r.X < other.X+other.Width &&
		r.X+r.Width > other.X &&
		r.Y < other.Y+other.Height &&
		r.Y+r.Height > other.Y
}
