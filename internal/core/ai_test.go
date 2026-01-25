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

func TestDecideAction_WanderBehavior(t *testing.T) {
	t.Run("wander aggro when player close and visible", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 5
		enemy.AI.DetectRange = 8

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8).
			WithStats(100, 10, 5)

		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Player is 3 tiles away, within aggro range - should chase
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})

	t.Run("wander idle when player far", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 3
		enemy.AI.DetectRange = 5
		enemy.AI.IsAggro = false

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 15).
			WithStats(100, 10, 5)

		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Player is 10 tiles away, outside detect range - should idle
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})

	t.Run("wander loses aggro when player moves out of detect range", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 3
		enemy.AI.DetectRange = 5
		enemy.AI.IsAggro = true // Start aggro

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 20).
			WithStats(100, 10, 5)

		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Player moved far away, should lose aggro
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})
}

func TestDecideAction_GuardBehaviorReturnToHome(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 7, 7)
	enemy.AI.Behavior = AIBehaviorGuard
	enemy.AI.AggroRange = 3
	enemy.AI.HomeX = 5
	enemy.AI.HomeY = 5
	enemy.AI.IsAggro = false

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(15, 15).
		WithStats(100, 10, 5)

	action := DecideAction(enemy, player, func(x, y int) bool { return true })

	// Enemy is away from home and not aggro, should return home
	assert.Equal(t, AIActionMove, action.Type)
	// Should move toward home position (5,5)
	assert.Equal(t, 6, action.TargetX) // Moving left toward home
}

func TestDecideAction_WithLOSChecker(t *testing.T) {
	t.Run("chase behavior with LOS blocked", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorChase
		enemy.AI.DetectRange = 20
		enemy.AI.IsAggro = false

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8).
			WithStats(100, 10, 5)

		// LOS checker that always returns false (blocked)
		blockedLOS := func(x1, y1, x2, y2 int) bool { return false }

		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, blockedLOS)

		// Player within range but LOS blocked - should not aggro
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})

	t.Run("guard behavior with LOS blocked loses aggro", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorGuard
		enemy.AI.AggroRange = 5
		enemy.AI.HomeX = 5
		enemy.AI.HomeY = 5
		enemy.AI.IsAggro = true // Start aggro

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8).
			WithStats(100, 10, 5)

		// LOS blocked
		blockedLOS := func(x1, y1, x2, y2 int) bool { return false }

		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, blockedLOS)

		// Should lose aggro when LOS blocked
		assert.False(t, enemy.AI.IsAggro)
		// Should idle since at home
		assert.Equal(t, AIActionIdle, action.Type)
	})

	t.Run("wander behavior with LOS blocked", func(t *testing.T) {
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 5
		enemy.AI.DetectRange = 10
		enemy.AI.IsAggro = true

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8).
			WithStats(100, 10, 5)

		// LOS blocked
		blockedLOS := func(x1, y1, x2, y2 int) bool { return false }

		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, blockedLOS)

		// Should lose aggro when LOS blocked
		assert.False(t, enemy.AI.IsAggro)
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestMoveToward_DiagonalBlocked(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	enemy.AI.DetectRange = 20

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(8, 8).
		WithStats(100, 10, 5)

	// Block horizontal movement, allow vertical
	canMoveTo := func(x, y int) bool {
		// Block horizontal (x=6) but allow vertical (y=6)
		return x == 5 && y == 6
	}

	action := DecideAction(enemy, player, canMoveTo)

	// Should try vertical movement when horizontal is blocked
	assert.Equal(t, AIActionMove, action.Type)
	assert.Equal(t, 5, action.TargetX)
	assert.Equal(t, 6, action.TargetY)
}

func TestDecideAction_DeadPlayer(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 6).
		WithStats(100, 10, 5)
	player.Stats.Health = 0 // Dead player

	action := DecideAction(enemy, player, func(x, y int) bool { return true })

	// Should not attack dead player
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestDecideAction_EnemyMissingComponents(t *testing.T) {
	t.Run("enemy without position", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Ghost")
		enemy.AI = NewAIComponent()
		// No position set

		player := NewEntity(2, EntityTypePlayer, "Hero").WithPosition(5, 5)
		player.Stats = &Stats{Health: 100, MaxHealth: 100}

		action := DecideAction(enemy, player, func(x, y int) bool { return true })
		assert.Equal(t, AIActionIdle, action.Type)
	})

	t.Run("enemy without AI component", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Rock")
		enemy.Position = &Position{X: 5, Y: 5}
		// No AI component

		player := NewEntity(2, EntityTypePlayer, "Hero").WithPosition(6, 5)
		player.Stats = &Stats{Health: 100, MaxHealth: 100}

		action := DecideAction(enemy, player, func(x, y int) bool { return true })
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_UnknownBehavior(t *testing.T) {
	em := NewEntityManager()
	enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
	enemy.AI.Behavior = AIBehavior(999) // Unknown behavior

	player := em.CreateEntity(EntityTypePlayer, "Player").
		WithPosition(5, 8).
		WithStats(100, 10, 5)

	action := DecideAction(enemy, player, func(x, y int) bool { return true })

	// Unknown behavior should result in idle
	assert.Equal(t, AIActionIdle, action.Type)
}

func TestSign(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"positive", 5, 1},
		{"negative", -5, -1},
		{"zero", 0, 0},
		{"large positive", 1000, 1},
		{"large negative", -1000, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, sign(tt.input))
		})
	}
}
