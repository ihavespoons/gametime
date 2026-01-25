package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCombatActionType_String(t *testing.T) {
	tests := []struct {
		actionType CombatActionType
		expected   string
	}{
		{CombatActionNone, "None"},
		{CombatActionAttack, "Attack"},
		{CombatActionDefend, "Defend"},
		{CombatActionUseItem, "Use Item"},
		{CombatActionFlee, "Flee"},
		{CombatActionWait, "Wait"},
		{CombatActionMove, "Move"},
		{CombatActionSpecial, "Special"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.actionType.String())
		})
	}
}

func TestNewCombatAction(t *testing.T) {
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	action := NewCombatAction(CombatActionAttack, actor)

	assert.NotNil(t, action)
	assert.Equal(t, CombatActionAttack, action.Type)
	assert.Equal(t, actor, action.Actor)
	assert.Nil(t, action.Target)
	assert.Equal(t, 0, action.Priority)
}

func TestCombatAction_WithTarget(t *testing.T) {
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	target := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	action := NewCombatAction(CombatActionAttack, actor).WithTarget(target)

	assert.Equal(t, target, action.Target)
}

func TestCombatAction_WithItem(t *testing.T) {
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	item := NewEntity(2, EntityTypeItem, "Potion")

	action := NewCombatAction(CombatActionUseItem, actor).WithItem(item)

	assert.Equal(t, item, action.Item)
}

func TestCombatAction_WithPosition(t *testing.T) {
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

	action := NewCombatAction(CombatActionMove, actor).WithPosition(5, 10)

	assert.Equal(t, 5, action.TargetX)
	assert.Equal(t, 10, action.TargetY)
}

func TestCombatAction_IsValid(t *testing.T) {
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	target := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)
	item := NewEntity(3, EntityTypeItem, "Potion")

	t.Run("none action is invalid", func(t *testing.T) {
		action := NewCombatAction(CombatActionNone, actor)
		assert.False(t, action.IsValid())
	})

	t.Run("attack without target is invalid", func(t *testing.T) {
		action := NewCombatAction(CombatActionAttack, actor)
		assert.False(t, action.IsValid())
	})

	t.Run("attack with target is valid", func(t *testing.T) {
		action := NewCombatAction(CombatActionAttack, actor).WithTarget(target)
		assert.True(t, action.IsValid())
	})

	t.Run("attack with dead target is invalid", func(t *testing.T) {
		target.Stats.Health = 0
		action := NewCombatAction(CombatActionAttack, actor).WithTarget(target)
		assert.False(t, action.IsValid())
		target.Stats.Health = 50 // Restore
	})

	t.Run("use item without item is invalid", func(t *testing.T) {
		action := NewCombatAction(CombatActionUseItem, actor)
		assert.False(t, action.IsValid())
	})

	t.Run("use item with item is valid", func(t *testing.T) {
		action := NewCombatAction(CombatActionUseItem, actor).WithItem(item)
		assert.True(t, action.IsValid())
	})

	t.Run("defend is valid", func(t *testing.T) {
		action := NewCombatAction(CombatActionDefend, actor)
		assert.True(t, action.IsValid())
	})

	t.Run("wait is valid", func(t *testing.T) {
		action := NewCombatAction(CombatActionWait, actor)
		assert.True(t, action.IsValid())
	})

	t.Run("dead actor makes action invalid", func(t *testing.T) {
		actor.Stats.Health = 0
		action := NewCombatAction(CombatActionDefend, actor)
		assert.False(t, action.IsValid())
		actor.Stats.Health = 100 // Restore
	})

	t.Run("nil actor makes action invalid", func(t *testing.T) {
		action := NewCombatAction(CombatActionDefend, nil)
		assert.False(t, action.IsValid())
	})
}

func TestNewActionQueue(t *testing.T) {
	aq := NewActionQueue()

	assert.NotNil(t, aq)
	assert.Empty(t, aq.Actions)
	assert.True(t, aq.IsEmpty())
	assert.Equal(t, 0, aq.Count())
}

func TestActionQueue_EnqueueDequeue(t *testing.T) {
	aq := NewActionQueue()
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	action1 := NewCombatAction(CombatActionAttack, actor)
	action2 := NewCombatAction(CombatActionDefend, actor)

	aq.Enqueue(action1)
	aq.Enqueue(action2)

	assert.Equal(t, 2, aq.Count())
	assert.False(t, aq.IsEmpty())

	// Dequeue should return in FIFO order
	first := aq.Dequeue()
	assert.Equal(t, CombatActionAttack, first.Type)

	second := aq.Dequeue()
	assert.Equal(t, CombatActionDefend, second.Type)

	assert.True(t, aq.IsEmpty())
	assert.Nil(t, aq.Dequeue())
}

func TestActionQueue_Peek(t *testing.T) {
	aq := NewActionQueue()
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	action := NewCombatAction(CombatActionAttack, actor)

	assert.Nil(t, aq.Peek())

	aq.Enqueue(action)
	peeked := aq.Peek()

	assert.NotNil(t, peeked)
	assert.Equal(t, CombatActionAttack, peeked.Type)
	assert.Equal(t, 1, aq.Count()) // Peek shouldn't remove
}

func TestActionQueue_Clear(t *testing.T) {
	aq := NewActionQueue()
	actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

	aq.Enqueue(NewCombatAction(CombatActionAttack, actor))
	aq.Enqueue(NewCombatAction(CombatActionDefend, actor))

	aq.Clear()

	assert.True(t, aq.IsEmpty())
	assert.Equal(t, 0, aq.Count())
}

func TestActionQueue_EnqueueNil(t *testing.T) {
	aq := NewActionQueue()
	aq.Enqueue(nil)
	assert.True(t, aq.IsEmpty())
}

func TestActionQueue_RemoveActionsFor(t *testing.T) {
	aq := NewActionQueue()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	aq.Enqueue(NewCombatAction(CombatActionAttack, player))
	aq.Enqueue(NewCombatAction(CombatActionAttack, enemy))
	aq.Enqueue(NewCombatAction(CombatActionDefend, player))

	assert.Equal(t, 3, aq.Count())

	aq.RemoveActionsFor(player.ID)

	assert.Equal(t, 1, aq.Count())
	assert.Equal(t, enemy, aq.Peek().Actor)
}

func TestActionQueue_GetActionsFor(t *testing.T) {
	aq := NewActionQueue()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	aq.Enqueue(NewCombatAction(CombatActionAttack, player))
	aq.Enqueue(NewCombatAction(CombatActionAttack, enemy))
	aq.Enqueue(NewCombatAction(CombatActionDefend, player))

	playerActions := aq.GetActionsFor(player.ID)
	assert.Equal(t, 2, len(playerActions))

	enemyActions := aq.GetActionsFor(enemy.ID)
	assert.Equal(t, 1, len(enemyActions))
}

func TestActionQueue_HasActionFor(t *testing.T) {
	aq := NewActionQueue()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

	aq.Enqueue(NewCombatAction(CombatActionAttack, player))

	assert.True(t, aq.HasActionFor(player.ID))
	assert.False(t, aq.HasActionFor(enemy.ID))
}

func TestCombatAction_WithPriority(t *testing.T) {
	t.Run("sets priority on action", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionAttack, actor).WithPriority(10)

		// Assert
		assert.Equal(t, 10, action.Priority)
	})

	t.Run("priority can be negative", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionDefend, actor).WithPriority(-5)

		// Assert
		assert.Equal(t, -5, action.Priority)
	})

	t.Run("priority can be chained with other builders", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		target := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(50, 8, 4)

		// Act
		action := NewCombatAction(CombatActionAttack, actor).
			WithTarget(target).
			WithPriority(5)

		// Assert
		assert.Equal(t, 5, action.Priority)
		assert.Equal(t, target, action.Target)
	})
}

func TestCombatAction_IsValid_MoveAction(t *testing.T) {
	t.Run("move action is valid with alive actor", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionMove, actor).WithPosition(5, 5)

		// Assert
		assert.True(t, action.IsValid())
	})

	t.Run("move action is valid without explicit position", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionMove, actor)

		// Assert
		assert.True(t, action.IsValid())
	})
}

func TestCombatAction_IsValid_FleeAction(t *testing.T) {
	t.Run("flee action is valid with alive actor", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionFlee, actor)

		// Assert
		assert.True(t, action.IsValid())
	})
}

func TestCombatAction_IsValid_SpecialAction(t *testing.T) {
	t.Run("special action is valid with alive actor", func(t *testing.T) {
		// Arrange
		actor := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		// Act
		action := NewCombatAction(CombatActionSpecial, actor)

		// Assert
		assert.True(t, action.IsValid())
	})
}

func TestCombatActionType_String_Unknown(t *testing.T) {
	t.Run("unknown action type returns Unknown string", func(t *testing.T) {
		// Arrange
		unknownType := CombatActionType(999)

		// Act
		result := unknownType.String()

		// Assert
		assert.Equal(t, "Unknown", result)
	})
}
