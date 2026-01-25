package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDirection_DeltaX(t *testing.T) {
	tests := []struct {
		name     string
		dir      Direction
		expected int
	}{
		{"none", DirNone, 0},
		{"up", DirUp, 0},
		{"down", DirDown, 0},
		{"left", DirLeft, -1},
		{"right", DirRight, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.dir.DeltaX())
		})
	}
}

func TestDirection_DeltaY(t *testing.T) {
	tests := []struct {
		name     string
		dir      Direction
		expected int
	}{
		{"none", DirNone, 0},
		{"up", DirUp, -1},
		{"down", DirDown, 1},
		{"left", DirLeft, 0},
		{"right", DirRight, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.dir.DeltaY())
		})
	}
}

func TestGetDirection(t *testing.T) {
	tests := []struct {
		name     string
		action   Action
		expected Direction
	}{
		{"move up", ActionMoveUp, DirUp},
		{"move down", ActionMoveDown, DirDown},
		{"move left", ActionMoveLeft, DirLeft},
		{"move right", ActionMoveRight, DirRight},
		{"none", ActionNone, DirNone},
		{"confirm", ActionConfirm, DirNone},
		{"cancel", ActionCancel, DirNone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, GetDirection(tt.action))
		})
	}
}

func TestIsMovementAction(t *testing.T) {
	tests := []struct {
		name     string
		action   Action
		expected bool
	}{
		{"move up", ActionMoveUp, true},
		{"move down", ActionMoveDown, true},
		{"move left", ActionMoveLeft, true},
		{"move right", ActionMoveRight, true},
		{"none", ActionNone, false},
		{"confirm", ActionConfirm, false},
		{"cancel", ActionCancel, false},
		{"pause", ActionPause, false},
		{"inventory", ActionInventory, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsMovementAction(tt.action))
		})
	}
}

func TestIsCombatAction(t *testing.T) {
	tests := []struct {
		name     string
		action   Action
		expected bool
	}{
		// Arrange: combat actions should return true
		{"attack is combat action", ActionAttack, true},
		{"defend is combat action", ActionDefend, true},
		{"flee is combat action", ActionFlee, true},
		{"special is combat action", ActionSpecial, true},

		// Arrange: non-combat actions should return false
		{"none is not combat action", ActionNone, false},
		{"move up is not combat action", ActionMoveUp, false},
		{"move down is not combat action", ActionMoveDown, false},
		{"move left is not combat action", ActionMoveLeft, false},
		{"move right is not combat action", ActionMoveRight, false},
		{"confirm is not combat action", ActionConfirm, false},
		{"cancel is not combat action", ActionCancel, false},
		{"pause is not combat action", ActionPause, false},
		{"inventory is not combat action", ActionInventory, false},
		{"pickup is not combat action", ActionPickup, false},
		{"use item is not combat action", ActionUseItem, false},
		{"drop item is not combat action", ActionDropItem, false},
		{"equip item is not combat action", ActionEquipItem, false},
		{"wait is not combat action", ActionWait, false},
		{"stairs up is not combat action", ActionUseStairsUp, false},
		{"stairs down is not combat action", ActionUseStairsDown, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			result := IsCombatAction(tt.action)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStairActions(t *testing.T) {
	// Verify stair actions are distinct and not movement actions
	t.Run("stairs up is not movement action", func(t *testing.T) {
		assert.False(t, IsMovementAction(ActionUseStairsUp))
	})

	t.Run("stairs down is not movement action", func(t *testing.T) {
		assert.False(t, IsMovementAction(ActionUseStairsDown))
	})

	t.Run("stair actions have expected values", func(t *testing.T) {
		// Verify actions exist and are different
		assert.NotEqual(t, ActionUseStairsUp, ActionUseStairsDown)
		assert.NotEqual(t, ActionUseStairsUp, ActionNone)
		assert.NotEqual(t, ActionUseStairsDown, ActionNone)
	})
}
