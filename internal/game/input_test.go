package game

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
)

func TestNewInputHandler(t *testing.T) {
	ih := NewInputHandler()

	assert.NotNil(t, ih)
	assert.NotNil(t, ih.prevKeys)
	assert.Nil(t, ih.testAction)
}

func TestInputHandler_SetTestAction(t *testing.T) {
	ih := NewInputHandler()

	ih.SetTestAction(core.ActionMoveUp)

	assert.NotNil(t, ih.testAction)
	assert.Equal(t, core.ActionMoveUp, *ih.testAction)
}

func TestInputHandler_ClearTestAction(t *testing.T) {
	ih := NewInputHandler()

	ih.SetTestAction(core.ActionMoveUp)
	ih.ClearTestAction()

	assert.Nil(t, ih.testAction)
}

func TestInputHandler_GetAction_WithTestAction(t *testing.T) {
	tests := []struct {
		name           string
		testAction     core.Action
		expectedAction core.Action
	}{
		{"movement up", core.ActionMoveUp, core.ActionMoveUp},
		{"movement down", core.ActionMoveDown, core.ActionMoveDown},
		{"movement left", core.ActionMoveLeft, core.ActionMoveLeft},
		{"movement right", core.ActionMoveRight, core.ActionMoveRight},
		{"confirm", core.ActionConfirm, core.ActionConfirm},
		{"cancel", core.ActionCancel, core.ActionCancel},
		{"pause", core.ActionPause, core.ActionPause},
		{"inventory", core.ActionInventory, core.ActionInventory},
		{"pickup", core.ActionPickup, core.ActionPickup},
		{"use item", core.ActionUseItem, core.ActionUseItem},
		{"drop item", core.ActionDropItem, core.ActionDropItem},
		{"equip item", core.ActionEquipItem, core.ActionEquipItem},
		{"wait", core.ActionWait, core.ActionWait},
		{"attack", core.ActionAttack, core.ActionAttack},
		{"defend", core.ActionDefend, core.ActionDefend},
		{"flee", core.ActionFlee, core.ActionFlee},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ih := NewInputHandler()
			ih.SetTestAction(tt.testAction)

			action := ih.GetAction()
			assert.Equal(t, tt.expectedAction, action)

			// Test action should be cleared after use
			assert.Nil(t, ih.testAction)
		})
	}
}

func TestInputHandler_GetAction_ReturnsNoneWithoutInput(t *testing.T) {
	ih := NewInputHandler()

	// Without any test action set and no key pressed, should return ActionNone
	action := ih.GetAction()
	assert.Equal(t, core.ActionNone, action)
}

func TestInputHandler_GetCombatAction_WithTestAction(t *testing.T) {
	tests := []struct {
		name           string
		testAction     core.Action
		expectedAction core.Action
	}{
		{"attack", core.ActionAttack, core.ActionAttack},
		{"defend", core.ActionDefend, core.ActionDefend},
		{"use item", core.ActionUseItem, core.ActionUseItem},
		{"flee", core.ActionFlee, core.ActionFlee},
		{"inventory", core.ActionInventory, core.ActionInventory},
		{"wait", core.ActionWait, core.ActionWait},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ih := NewInputHandler()
			ih.SetTestAction(tt.testAction)

			action := ih.GetCombatAction()
			assert.Equal(t, tt.expectedAction, action)

			// Test action should be cleared after use
			assert.Nil(t, ih.testAction)
		})
	}
}

func TestInputHandler_GetCombatAction_ReturnsNoneWithoutInput(t *testing.T) {
	ih := NewInputHandler()

	action := ih.GetCombatAction()
	assert.Equal(t, core.ActionNone, action)
}

func TestInputHandler_TestActionConsumedOnce(t *testing.T) {
	ih := NewInputHandler()

	// Set a test action
	ih.SetTestAction(core.ActionMoveUp)

	// First call should return the test action
	action1 := ih.GetAction()
	assert.Equal(t, core.ActionMoveUp, action1)

	// Second call should return ActionNone (test action was consumed)
	action2 := ih.GetAction()
	assert.Equal(t, core.ActionNone, action2)
}

func TestInputHandler_Update(t *testing.T) {
	ih := NewInputHandler()

	// Just verify that Update doesn't panic
	// The actual key tracking depends on Ebiten runtime which isn't available in unit tests
	ih.Update()

	// prevKeys should still exist
	assert.NotNil(t, ih.prevKeys)
}

func TestInputHandler_IsKeyJustPressed(t *testing.T) {
	ih := NewInputHandler()

	// Since we can't simulate actual key presses without Ebiten runtime,
	// we verify the logic by checking that it returns false by default
	// (no key pressed and no previous state)
	pressed := ih.IsKeyJustPressed(0) // Using key 0 as placeholder
	assert.False(t, pressed)
}
