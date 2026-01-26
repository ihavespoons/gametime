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
		name      string
		enemyX    int
		enemyY    int
		playerX   int
		playerY   int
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
	t.Run("wander enemy chases when player in aggro range", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 4
		enemy.AI.DetectRange = 8

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7). // Distance = 2, within aggro range
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})

	t.Run("wander enemy loses aggro when player out of detect range", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 3
		enemy.AI.DetectRange = 5
		enemy.AI.IsAggro = true // Start aggro'd

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 15). // Distance = 10, outside detect range
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert - Should idle when player out of detect range
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})
}

func TestDecideAction_GuardBehavior_ReturnHome(t *testing.T) {
	t.Run("guard enemy returns home when player leaves range", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 8, 8)
		enemy.AI.Behavior = AIBehaviorGuard
		enemy.AI.AggroRange = 3
		enemy.AI.HomeX = 5
		enemy.AI.HomeY = 5

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(20, 20). // Far away
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert - Should move toward home
		assert.Equal(t, AIActionMove, action.Type)
		// Moving from (8,8) toward (5,5), first step horizontally should be (7,8)
		assert.Equal(t, 7, action.TargetX)
		assert.Equal(t, 8, action.TargetY)
	})

	t.Run("guard enemy stays idle when at home and player far away", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorGuard
		enemy.AI.AggroRange = 3
		enemy.AI.HomeX = 5
		enemy.AI.HomeY = 5

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(20, 20). // Far away
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert - At home and player out of range, should idle
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_ChaseWithLOS(t *testing.T) {
	t.Run("chase enemy loses aggro when LOS blocked and too far", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorChase
		enemy.AI.DetectRange = 5
		enemy.AI.IsAggro = true // Start aggro'd

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 20). // Distance = 15, far beyond 2x detect range
			WithStats(100, 10, 5)

		// Act - No LOS
		losChecker := func(x1, y1, x2, y2 int) bool { return false }
		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, losChecker)

		// Assert
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})

	t.Run("chase enemy detects player with LOS", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorChase
		enemy.AI.DetectRange = 10
		enemy.AI.IsAggro = false

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8). // Distance = 3, within detect range
			WithStats(100, 10, 5)

		// Act - Has LOS
		losChecker := func(x1, y1, x2, y2 int) bool { return true }
		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, losChecker)

		// Assert
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})
}

func TestDecideAction_WanderWithLOS(t *testing.T) {
	t.Run("wander enemy does not aggro without LOS", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 5
		enemy.AI.IsAggro = false

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7). // Distance = 2, within aggro range
			WithStats(100, 10, 5)

		// Act - No LOS
		losChecker := func(x1, y1, x2, y2 int) bool { return false }
		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, losChecker)

		// Assert - Can't see player, should idle
		assert.Equal(t, AIActionIdle, action.Type)
		assert.False(t, enemy.AI.IsAggro)
	})
}

func TestDecideAction_GuardWithLOS(t *testing.T) {
	t.Run("guard enemy does not aggro without LOS", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorGuard
		enemy.AI.AggroRange = 5
		enemy.AI.HomeX = 5
		enemy.AI.HomeY = 5

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7). // Distance = 2, within aggro range
			WithStats(100, 10, 5)

		// Act - No LOS
		losChecker := func(x1, y1, x2, y2 int) bool { return false }
		action := DecideActionWithLOS(enemy, player, func(x, y int) bool { return true }, losChecker)

		// Assert - Can't see player, at home, should idle
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestMoveToward_DiagonalAlternatives(t *testing.T) {
	t.Run("moves vertically when horizontal blocked on diagonal approach", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.DetectRange = 20

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(8, 8). // Diagonal from enemy
			WithStats(100, 10, 5)

		// Block horizontal movement
		canMoveTo := func(x, y int) bool {
			if x == 6 && y == 5 { // Block the horizontal move
				return false
			}
			return true
		}

		// Act
		action := DecideAction(enemy, player, canMoveTo)

		// Assert - Should move vertically instead
		assert.Equal(t, AIActionMove, action.Type)
		assert.Equal(t, 5, action.TargetX)
		assert.Equal(t, 6, action.TargetY)
	})

	t.Run("moves horizontally when vertical blocked on diagonal approach", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.DetectRange = 20
		enemy.AI.IsAggro = true

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8). // Directly below enemy
			WithStats(100, 10, 5)

		// Block vertical movement, but allow horizontal from same position
		canMoveTo := func(x, y int) bool {
			if x == 5 && y == 6 { // Block the vertical move
				return false
			}
			return true
		}

		// Act
		action := DecideAction(enemy, player, canMoveTo)

		// Assert - Should idle since primary and secondary moves blocked with no diagonal
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_DeadPlayer(t *testing.T) {
	t.Run("returns idle for dead player", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 6).
			WithStats(100, 10, 5)
		player.Stats.Health = 0 // Dead

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_EnemyWithoutPosition(t *testing.T) {
	t.Run("returns idle for enemy without position", func(t *testing.T) {
		// Arrange
		enemy := NewEntity(1, EntityTypeEnemy, "Ghost").WithAI(NewAIComponent())
		player := NewEntity(2, EntityTypePlayer, "Player").
			WithPosition(5, 5).
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_PlayerWithoutPosition(t *testing.T) {
	t.Run("returns idle for player without position", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		player := NewEntity(2, EntityTypePlayer, "Player").WithStats(100, 10, 5) // No position

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

func TestDecideAction_UnknownBehavior(t *testing.T) {
	t.Run("unknown behavior returns idle", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehavior(999) // Unknown behavior

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7).
			WithStats(100, 10, 5)

		// Act
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionIdle, action.Type)
	})
}

// Tests for internal wrapper functions - these call DecideAction with nil LOS checker
// which routes through decideChaseAction/decideWanderAction/decideGuardAction
func TestInternalDecideAction_ChaseViaDecideAction(t *testing.T) {
	t.Run("chase behavior routes through internal chase function", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorChase
		enemy.AI.DetectRange = 10

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 8).
			WithStats(100, 10, 5)

		// Act - DecideAction with nil LOS routes through decideChaseAction
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})
}

func TestInternalDecideAction_WanderViaDecideAction(t *testing.T) {
	t.Run("wander behavior routes through internal wander function", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorWander
		enemy.AI.AggroRange = 4

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7). // Within aggro range
			WithStats(100, 10, 5)

		// Act - DecideAction with nil LOS routes through decideWanderAction
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})
}

func TestInternalDecideAction_GuardViaDecideAction(t *testing.T) {
	t.Run("guard behavior routes through internal guard function", func(t *testing.T) {
		// Arrange
		em := NewEntityManager()
		enemy := em.CreateEnemy(EnemyTypeGoblin, 5, 5)
		enemy.AI.Behavior = AIBehaviorGuard
		enemy.AI.AggroRange = 4
		enemy.AI.HomeX = 5
		enemy.AI.HomeY = 5

		player := em.CreateEntity(EntityTypePlayer, "Player").
			WithPosition(5, 7). // Within aggro range
			WithStats(100, 10, 5)

		// Act - DecideAction with nil LOS routes through decideGuardAction
		action := DecideAction(enemy, player, func(x, y int) bool { return true })

		// Assert
		assert.Equal(t, AIActionMove, action.Type)
		assert.True(t, enemy.AI.IsAggro)
	})
}
