package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAIComponent(t *testing.T) {
	ai := NewAIComponent()

	assert.Equal(t, AIBehaviorChase, ai.Behavior)
	assert.Equal(t, 8, ai.DetectRange)
	assert.Equal(t, 6, ai.AggroRange)
	assert.Equal(t, 3, ai.WanderRadius)
	assert.False(t, ai.IsAggro)
}

func TestAIComponentBuilders(t *testing.T) {
	ai := NewAIComponent().
		WithBehavior(AIBehaviorGuard).
		WithDetectRange(10).
		WithAggroRange(4).
		WithHomePosition(5, 5).
		WithWanderRadius(2)

	assert.Equal(t, AIBehaviorGuard, ai.Behavior)
	assert.Equal(t, 10, ai.DetectRange)
	assert.Equal(t, 4, ai.AggroRange)
	assert.Equal(t, 5, ai.HomeX)
	assert.Equal(t, 5, ai.HomeY)
	assert.Equal(t, 2, ai.WanderRadius)
}

func TestDecideAction_NilEnemy(t *testing.T) {
	player := &Entity{Position: &Position{X: 5, Y: 5}}
	action := DecideAction(nil, player, func(x, y int) bool { return true })
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestDecideAction_NilPlayer(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	action := DecideAction(enemy, nil, func(x, y int) bool { return true })
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestDecideAction_AdjacentAttack(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 6).
		WithStats(100, 10, 5)

	action := DecideAction(enemy, player, func(x, y int) bool { return true })

	assert.Equal(t, AIActionAttack, action.Type)
	assert.Equal(t, player, action.Target)
}

func TestDecideAction_ChasePlayer(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	enemy.AI.DetectRange = 10

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 8).
		WithStats(100, 10, 5)

	canMoveTo := func(x, y int) bool { return true }
	action := DecideAction(enemy, player, canMoveTo)

	// Should move toward player
	assert.Equal(t, AIActionMove, action.Type)
	// Should move in the direction of the player (down)
	assert.Equal(t, 5, action.TargetX)
	assert.Equal(t, 6, action.TargetY)
}

func TestDecideAction_OutOfRange(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	enemy.AI.DetectRange = 3
	enemy.AI.IsAggro = false

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 15).
		WithStats(100, 10, 5)

	action := DecideAction(enemy, player, func(x, y int) bool { return true })

	// Too far away, should idle
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestDecideAction_BlockedPath(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 8).
		WithStats(100, 10, 5)

	// Block all adjacent tiles
	canMoveTo := func(x, y int) bool { return false }
	action := DecideAction(enemy, player, canMoveTo)

	// Can't move, should idle
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestDecideAction_GuardBehavior(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	enemy.AI.Behavior = AIBehaviorGuard
	enemy.AI.AggroRange = 3

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 10).
		WithStats(100, 10, 5)

	// Player is outside aggro range (distance = 5)
	action := DecideAction(enemy, player, func(x, y int) bool { return true })
	assert.Equal(t, AIActionIdle, action.Type)

	// Move player within aggro range
	player.Position.Y = 7 // distance = 2
	action = DecideAction(enemy, player, func(x, y int) bool { return true })
	assert.Equal(t, AIActionMove, action.Type)
	assert.True(t, enemy.AI.IsAggro)
}

func TestManhattanDist(t *testing.T) {
	tests := []struct {
		name     string
		x1, y1   int
		x2, y2   int
		expected int
	}{
		{"Same point", 5, 5, 5, 5, 0},
		{"Horizontal", 0, 0, 5, 0, 5},
		{"Vertical", 0, 0, 0, 5, 5},
		{"Diagonal", 0, 0, 3, 4, 7},
		{"Negative coords", -5, -5, 5, 5, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ManhattanDist(tt.x1, tt.y1, tt.x2, tt.y2)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDecideAction_MoveTowardPlayer(t *testing.T) {
	tests := []struct {
		name     string
		enemyX   int
		enemyY   int
		playerX  int
		playerY  int
		expectedX int
		expectedY int
	}{
		{"Move right", 5, 5, 8, 5, 6, 5},
		{"Move left", 5, 5, 2, 5, 4, 5},
		{"Move down", 5, 5, 5, 8, 5, 6},
		{"Move up", 5, 5, 5, 2, 5, 4},
		{"Move diagonal prefers horizontal", 5, 5, 8, 8, 6, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			em := NewEntityManager()
			enemy := em.CreateEnemy(EnemyTypeGoblin, tt.enemyX, tt.enemyY)
			enemy.AI.DetectRange = 20

			player := em.CreateEntity(EntityTypePlayer, "Player").
				WithPosition(tt.playerX, tt.playerY).
				WithStats(100, 10, 5)

			action := DecideAction(enemy, player, func(x, y int) bool { return true })

			require.Equal(t, AIActionMove, action.Type)
			assert.Equal(t, tt.expectedX, action.TargetX)
			assert.Equal(t, tt.expectedY, action.TargetY)
		})
	}
}
