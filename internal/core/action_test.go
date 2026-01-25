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
		{"attack", ActionAttack, true},
		{"defend", ActionDefend, true},
		{"flee", ActionFlee, true},
		{"special", ActionSpecial, true},
		{"none", ActionNone, false},
		{"move up", ActionMoveUp, false},
		{"move down", ActionMoveDown, false},
		{"confirm", ActionConfirm, false},
		{"cancel", ActionCancel, false},
		{"pause", ActionPause, false},
		{"inventory", ActionInventory, false},
		{"pickup", ActionPickup, false},
		{"use item", ActionUseItem, false},
		{"drop item", ActionDropItem, false},
		{"equip item", ActionEquipItem, false},
		{"wait", ActionWait, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsCombatAction(tt.action))
		})
	}
}
