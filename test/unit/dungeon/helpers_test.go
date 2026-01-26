// Package dungeon_test provides test helpers for the dungeon package tests.
package dungeon_test

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/dungeon"
)

// NewDungeonFixture creates a standard dungeon for testing.
func NewDungeonFixture(t *testing.T) *dungeon.Dungeon {
	t.Helper()
	config := dungeon.DefaultConfig()
	gen := dungeon.NewGenerator(config, 12345) // Fixed seed for reproducibility
	return gen.GenerateDungeon()
}

// NewLevelFixture creates a single dungeon level for testing.
func NewLevelFixture(t *testing.T) *dungeon.Level {
	t.Helper()
	config := dungeon.DefaultConfig()
	gen := dungeon.NewGenerator(config, 12345)
	return gen.GenerateLevel(0)
}

// NewSmallLevelFixture creates a small dungeon level for quick tests.
func NewSmallLevelFixture(t *testing.T) *dungeon.Level {
	t.Helper()
	config := dungeon.GeneratorConfig{
		Width:       15,
		Height:      12,
		MinRoomSize: 3,
		MaxRoomSize: 5,
		MaxRooms:    4,
		RoomPadding: 1,
		NumLevels:   1,
	}
	gen := dungeon.NewGenerator(config, 12345)
	return gen.GenerateLevel(0)
}
