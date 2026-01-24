package core

// AIBehavior defines how an enemy decides its actions.
type AIBehavior int

const (
	// AIBehaviorChase moves directly toward the player.
	AIBehaviorChase AIBehavior = iota
	// AIBehaviorWander moves randomly when player is not nearby.
	AIBehaviorWander
	// AIBehaviorGuard stays in place until player gets close.
	AIBehaviorGuard
)

// AIComponent stores AI-related state for an entity.
type AIComponent struct {
	Behavior      AIBehavior
	DetectRange   int // Range at which enemy detects player
	AggroRange    int // Range at which enemy will chase player
	IsAggro       bool
	HomeX, HomeY  int // Original spawn position (for guard behavior)
	WanderRadius  int // How far from home position to wander
}

// NewAIComponent creates a default AI component with chase behavior.
func NewAIComponent() *AIComponent {
	return &AIComponent{
		Behavior:     AIBehaviorChase,
		DetectRange:  8,
		AggroRange:   6,
		WanderRadius: 3,
	}
}

// WithBehavior sets the AI behavior.
func (ai *AIComponent) WithBehavior(behavior AIBehavior) *AIComponent {
	ai.Behavior = behavior
	return ai
}

// WithDetectRange sets the detection range.
func (ai *AIComponent) WithDetectRange(r int) *AIComponent {
	ai.DetectRange = r
	return ai
}

// WithAggroRange sets the aggro range.
func (ai *AIComponent) WithAggroRange(r int) *AIComponent {
	ai.AggroRange = r
	return ai
}

// WithHomePosition sets the home position for guard/wander behaviors.
func (ai *AIComponent) WithHomePosition(x, y int) *AIComponent {
	ai.HomeX = x
	ai.HomeY = y
	return ai
}

// WithWanderRadius sets the wander radius.
func (ai *AIComponent) WithWanderRadius(r int) *AIComponent {
	ai.WanderRadius = r
	return ai
}

// AIAction represents an action the AI wants to take.
type AIAction struct {
	Type   AIActionType
	TargetX, TargetY int
	Target *Entity
}

// AIActionType represents the type of action.
type AIActionType int

const (
	// AIActionIdle means the enemy does nothing.
	AIActionIdle AIActionType = iota
	// AIActionMove means the enemy wants to move.
	AIActionMove
	// AIActionAttack means the enemy wants to attack.
	AIActionAttack
)

// DecideAction determines what action an enemy should take.
// This is the main AI decision function.
func DecideAction(enemy *Entity, player *Entity, canMoveTo func(x, y int) bool) AIAction {
	if enemy == nil || enemy.Position == nil || enemy.AI == nil {
		return AIAction{Type: AIActionIdle}
	}

	if player == nil || player.Position == nil || !player.IsAlive() {
		return AIAction{Type: AIActionIdle}
	}

	enemyX, enemyY := enemy.Position.X, enemy.Position.Y
	playerX, playerY := player.Position.X, player.Position.Y

	// Calculate distance to player
	dist := ManhattanDist(enemyX, enemyY, playerX, playerY)

	// Check if adjacent to player (can attack)
	if dist == 1 {
		return AIAction{
			Type:   AIActionAttack,
			Target: player,
		}
	}

	// Decide based on behavior
	switch enemy.AI.Behavior {
	case AIBehaviorChase:
		return decideChaseAction(enemy, player, dist, canMoveTo)
	case AIBehaviorWander:
		return decideWanderAction(enemy, player, dist, canMoveTo)
	case AIBehaviorGuard:
		return decideGuardAction(enemy, player, dist, canMoveTo)
	default:
		return AIAction{Type: AIActionIdle}
	}
}

func decideChaseAction(enemy, player *Entity, dist int, canMoveTo func(x, y int) bool) AIAction {
	// Always chase the player if within detect range
	if dist <= enemy.AI.DetectRange {
		enemy.AI.IsAggro = true
	}

	if enemy.AI.IsAggro {
		return moveToward(enemy, player.Position.X, player.Position.Y, canMoveTo)
	}

	return AIAction{Type: AIActionIdle}
}

func decideWanderAction(enemy, player *Entity, dist int, canMoveTo func(x, y int) bool) AIAction {
	// Chase if player is close
	if dist <= enemy.AI.AggroRange {
		enemy.AI.IsAggro = true
	} else if dist > enemy.AI.DetectRange {
		enemy.AI.IsAggro = false
	}

	if enemy.AI.IsAggro {
		return moveToward(enemy, player.Position.X, player.Position.Y, canMoveTo)
	}

	// Wander randomly within radius of home
	return AIAction{Type: AIActionIdle} // Wander logic handled externally with randomness
}

func decideGuardAction(enemy, player *Entity, dist int, canMoveTo func(x, y int) bool) AIAction {
	// Only chase if player is very close
	if dist <= enemy.AI.AggroRange {
		enemy.AI.IsAggro = true
		return moveToward(enemy, player.Position.X, player.Position.Y, canMoveTo)
	}

	// Return to home if too far
	homeDist := ManhattanDist(enemy.Position.X, enemy.Position.Y, enemy.AI.HomeX, enemy.AI.HomeY)
	if homeDist > 0 && !enemy.AI.IsAggro {
		return moveToward(enemy, enemy.AI.HomeX, enemy.AI.HomeY, canMoveTo)
	}

	enemy.AI.IsAggro = false
	return AIAction{Type: AIActionIdle}
}

// moveToward returns a move action toward the target position.
func moveToward(enemy *Entity, targetX, targetY int, canMoveTo func(x, y int) bool) AIAction {
	ex, ey := enemy.Position.X, enemy.Position.Y

	// Try to move toward target using simple pathfinding
	dx := sign(targetX - ex)
	dy := sign(targetY - ey)

	// Try horizontal movement first
	if dx != 0 && canMoveTo(ex+dx, ey) {
		return AIAction{Type: AIActionMove, TargetX: ex + dx, TargetY: ey}
	}

	// Try vertical movement
	if dy != 0 && canMoveTo(ex, ey+dy) {
		return AIAction{Type: AIActionMove, TargetX: ex, TargetY: ey + dy}
	}

	// Try diagonal alternatives
	if dx != 0 && dy != 0 {
		// Try moving just vertically if horizontal is blocked
		if canMoveTo(ex, ey+dy) {
			return AIAction{Type: AIActionMove, TargetX: ex, TargetY: ey + dy}
		}
		// Try moving just horizontally if vertical is blocked
		if canMoveTo(ex+dx, ey) {
			return AIAction{Type: AIActionMove, TargetX: ex + dx, TargetY: ey}
		}
	}

	return AIAction{Type: AIActionIdle}
}

// sign returns -1, 0, or 1 based on the sign of n.
func sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}

// ManhattanDist calculates Manhattan distance between two points.
func ManhattanDist(x1, y1, x2, y2 int) int {
	dx := x2 - x1
	dy := y2 - y1
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}
