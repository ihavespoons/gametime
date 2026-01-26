package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ihavespoons/gametime/internal/core"
)

// MouseState tracks mouse button states
type MouseState struct {
	X, Y             int
	LeftPressed      bool
	LeftJustPressed  bool
	LeftJustReleased bool
	RightPressed     bool
	RightJustPressed bool
	prevLeftPressed  bool
	prevRightPressed bool
}

// InputHandler processes keyboard and mouse input and converts it to game actions.
type InputHandler struct {
	// Track which keys were pressed last frame to detect new presses
	prevKeys map[ebiten.Key]bool
	// For testing: allows injecting an action
	testAction *core.Action
	// Mouse state
	Mouse MouseState
}

// NewInputHandler creates a new input handler.
func NewInputHandler() *InputHandler {
	return &InputHandler{
		prevKeys: make(map[ebiten.Key]bool),
	}
}

// SetTestAction sets an action to be returned by GetAction (for testing).
func (ih *InputHandler) SetTestAction(action core.Action) {
	ih.testAction = &action
}

// ClearTestAction clears any test action.
func (ih *InputHandler) ClearTestAction() {
	ih.testAction = nil
}

// IsKeyJustPressed returns true if the key was pressed this frame but not last frame.
func (ih *InputHandler) IsKeyJustPressed(key ebiten.Key) bool {
	current := ebiten.IsKeyPressed(key)
	prev := ih.prevKeys[key]
	return current && !prev
}

// Update should be called at the end of each frame to track key states.
func (ih *InputHandler) Update() {
	// Track common game keys
	keys := []ebiten.Key{
		ebiten.KeyUp, ebiten.KeyDown, ebiten.KeyLeft, ebiten.KeyRight,
		ebiten.KeyW, ebiten.KeyA, ebiten.KeyS, ebiten.KeyD,
		ebiten.KeySpace, ebiten.KeyEnter, ebiten.KeyEscape,
		ebiten.KeyI, ebiten.KeyP, ebiten.KeyG, ebiten.KeyU, ebiten.KeyQ,
		ebiten.KeyE, ebiten.KeyPeriod,
		// Combat keys
		ebiten.KeyF, ebiten.KeyR, ebiten.KeyX,
		// UI navigation keys
		ebiten.KeyTab,
		// Stairs keys (< and > require Shift)
		ebiten.KeyComma, ebiten.KeyShift,
	}
	for _, key := range keys {
		ih.prevKeys[key] = ebiten.IsKeyPressed(key)
	}

	// Update mouse state
	ih.updateMouseState()
}

// updateMouseState updates the mouse button and position states
func (ih *InputHandler) updateMouseState() {
	// Get current mouse position
	ih.Mouse.X, ih.Mouse.Y = ebiten.CursorPosition()

	// Track left mouse button
	leftPressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	ih.Mouse.LeftJustPressed = leftPressed && !ih.Mouse.prevLeftPressed
	ih.Mouse.LeftJustReleased = !leftPressed && ih.Mouse.prevLeftPressed
	ih.Mouse.LeftPressed = leftPressed
	ih.Mouse.prevLeftPressed = leftPressed

	// Track right mouse button
	rightPressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	ih.Mouse.RightJustPressed = rightPressed && !ih.Mouse.prevRightPressed
	ih.Mouse.RightPressed = rightPressed
	ih.Mouse.prevRightPressed = rightPressed
}

// GetMousePosition returns the current mouse cursor position
func (ih *InputHandler) GetMousePosition() (int, int) {
	return ih.Mouse.X, ih.Mouse.Y
}

// IsLeftMouseJustPressed returns true if the left mouse button was just pressed this frame
func (ih *InputHandler) IsLeftMouseJustPressed() bool {
	return ih.Mouse.LeftJustPressed
}

// IsLeftMouseJustReleased returns true if the left mouse button was just released this frame
func (ih *InputHandler) IsLeftMouseJustReleased() bool {
	return ih.Mouse.LeftJustReleased
}

// IsLeftMousePressed returns true if the left mouse button is currently pressed
func (ih *InputHandler) IsLeftMousePressed() bool {
	return ih.Mouse.LeftPressed
}

// IsRightMouseJustPressed returns true if the right mouse button was just pressed this frame
func (ih *InputHandler) IsRightMouseJustPressed() bool {
	return ih.Mouse.RightJustPressed
}

// GetAction returns the current action based on keyboard input.
// Returns ActionNone if no action key was just pressed.
func (ih *InputHandler) GetAction() core.Action {
	// For testing purposes
	if ih.testAction != nil {
		action := *ih.testAction
		ih.testAction = nil
		return action
	}

	// Movement - Arrow keys
	if ih.IsKeyJustPressed(ebiten.KeyUp) {
		return core.ActionMoveUp
	}
	if ih.IsKeyJustPressed(ebiten.KeyDown) {
		return core.ActionMoveDown
	}
	if ih.IsKeyJustPressed(ebiten.KeyLeft) {
		return core.ActionMoveLeft
	}
	if ih.IsKeyJustPressed(ebiten.KeyRight) {
		return core.ActionMoveRight
	}

	// Movement - WASD
	if ih.IsKeyJustPressed(ebiten.KeyW) {
		return core.ActionMoveUp
	}
	if ih.IsKeyJustPressed(ebiten.KeyS) {
		return core.ActionMoveDown
	}
	if ih.IsKeyJustPressed(ebiten.KeyA) {
		return core.ActionMoveLeft
	}
	if ih.IsKeyJustPressed(ebiten.KeyD) {
		return core.ActionMoveRight
	}

	// Confirm/Action
	if ih.IsKeyJustPressed(ebiten.KeySpace) || ih.IsKeyJustPressed(ebiten.KeyEnter) {
		return core.ActionConfirm
	}

	// Cancel/Escape
	if ih.IsKeyJustPressed(ebiten.KeyEscape) {
		return core.ActionCancel
	}

	// Pause
	if ih.IsKeyJustPressed(ebiten.KeyP) {
		return core.ActionPause
	}

	// Inventory
	if ih.IsKeyJustPressed(ebiten.KeyI) {
		return core.ActionInventory
	}

	// Pickup item (G key - for "get")
	if ih.IsKeyJustPressed(ebiten.KeyG) {
		return core.ActionPickup
	}

	// Use item (U key)
	if ih.IsKeyJustPressed(ebiten.KeyU) {
		return core.ActionUseItem
	}

	// Drop item (Q key)
	if ih.IsKeyJustPressed(ebiten.KeyQ) {
		return core.ActionDropItem
	}

	// Equip item (E key)
	if ih.IsKeyJustPressed(ebiten.KeyE) {
		return core.ActionEquipItem
	}

	// Wait/Skip turn (. key - roguelike convention)
	if ih.IsKeyJustPressed(ebiten.KeyPeriod) {
		return core.ActionWait
	}

	// Combat-specific actions
	// Attack (F key - for "fight")
	if ih.IsKeyJustPressed(ebiten.KeyF) {
		return core.ActionAttack
	}

	// Defend (R key - for "ready defense")
	if ih.IsKeyJustPressed(ebiten.KeyR) {
		return core.ActionDefend
	}

	// Flee (X key - for "exit")
	if ih.IsKeyJustPressed(ebiten.KeyX) {
		return core.ActionFlee
	}

	// Stair usage - < (Shift+Comma) for up, > (Shift+Period) for down
	// Traditional roguelike convention
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		if ih.IsKeyJustPressed(ebiten.KeyComma) {
			return core.ActionUseStairsUp
		}
		if ih.IsKeyJustPressed(ebiten.KeyPeriod) {
			return core.ActionUseStairsDown
		}
	}

	return core.ActionNone
}

// GetInventoryAction returns action for inventory/equipment context.
func (ih *InputHandler) GetInventoryAction() core.Action {
	// For testing purposes
	if ih.testAction != nil {
		action := *ih.testAction
		ih.testAction = nil
		return action
	}

	// Movement - Arrow keys
	if ih.IsKeyJustPressed(ebiten.KeyUp) {
		return core.ActionMoveUp
	}
	if ih.IsKeyJustPressed(ebiten.KeyDown) {
		return core.ActionMoveDown
	}
	if ih.IsKeyJustPressed(ebiten.KeyLeft) {
		return core.ActionMoveLeft
	}
	if ih.IsKeyJustPressed(ebiten.KeyRight) {
		return core.ActionMoveRight
	}

	// Close inventory
	if ih.IsKeyJustPressed(ebiten.KeyI) || ih.IsKeyJustPressed(ebiten.KeyEscape) {
		return core.ActionInventory
	}

	// Switch mode (Tab)
	if ih.IsKeyJustPressed(ebiten.KeyTab) {
		return core.ActionSwitchMode
	}

	// Use item
	if ih.IsKeyJustPressed(ebiten.KeyU) {
		return core.ActionUseItem
	}

	// Equip item
	if ih.IsKeyJustPressed(ebiten.KeyE) {
		return core.ActionEquipItem
	}

	// Unequip item (R key)
	if ih.IsKeyJustPressed(ebiten.KeyR) {
		return core.ActionUnequipItem
	}

	// Drop item
	if ih.IsKeyJustPressed(ebiten.KeyQ) {
		return core.ActionDropItem
	}

	return core.ActionNone
}

// GetCombatAction returns action for combat context.
// In combat, some actions have different meanings.
func (ih *InputHandler) GetCombatAction() core.Action {
	// For testing purposes
	if ih.testAction != nil {
		action := *ih.testAction
		ih.testAction = nil
		return action
	}

	// Attack - Space/Enter or F key
	if ih.IsKeyJustPressed(ebiten.KeySpace) || ih.IsKeyJustPressed(ebiten.KeyEnter) || ih.IsKeyJustPressed(ebiten.KeyF) {
		return core.ActionAttack
	}

	// Defend - R key
	if ih.IsKeyJustPressed(ebiten.KeyR) {
		return core.ActionDefend
	}

	// Use item - U key
	if ih.IsKeyJustPressed(ebiten.KeyU) {
		return core.ActionUseItem
	}

	// Flee - X or Escape key
	if ih.IsKeyJustPressed(ebiten.KeyX) || ih.IsKeyJustPressed(ebiten.KeyEscape) {
		return core.ActionFlee
	}

	// Inventory - I key
	if ih.IsKeyJustPressed(ebiten.KeyI) {
		return core.ActionInventory
	}

	// Wait/Skip turn
	if ih.IsKeyJustPressed(ebiten.KeyPeriod) {
		return core.ActionWait
	}

	return core.ActionNone
}
