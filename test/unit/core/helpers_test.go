// Package core_test provides test helpers for the core package tests.
package core_test

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
)

// NewStateManagerFixture creates a standard state manager for testing.
func NewStateManagerFixture(t *testing.T) *core.StateManager {
	t.Helper()
	return core.NewStateManager()
}

// NewEntityManagerFixture creates a standard entity manager for testing.
func NewEntityManagerFixture(t *testing.T) *core.EntityManager {
	t.Helper()
	return core.NewEntityManager()
}

// NewPlayerFixture creates a standard player entity for testing.
func NewPlayerFixture(t *testing.T, em *core.EntityManager) *core.Entity {
	t.Helper()
	player := em.CreateEntity(core.EntityTypePlayer, "test_player")
	player.WithPosition(5, 5)
	player.WithStats(100, 10, 5)
	return player
}

// NewEnemyFixture creates a standard enemy entity for testing.
func NewEnemyFixture(t *testing.T, em *core.EntityManager) *core.Entity {
	t.Helper()
	enemy := em.CreateEntity(core.EntityTypeEnemy, "test_enemy")
	enemy.WithPosition(10, 10)
	enemy.WithStats(50, 8, 3)
	return enemy
}
