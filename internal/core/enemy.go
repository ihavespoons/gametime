package core

// EnemyType represents different kinds of enemies with preset stats.
type EnemyType int

const (
	// EnemyTypeRat is a weak, fast enemy.
	EnemyTypeRat EnemyType = iota
	// EnemyTypeGoblin is a common low-level enemy.
	EnemyTypeGoblin
	// EnemyTypeSkeleton is an undead enemy with moderate stats.
	EnemyTypeSkeleton
	// EnemyTypeOrc is a stronger enemy with high attack.
	EnemyTypeOrc
	// EnemyTypeTroll is a tough enemy with high health.
	EnemyTypeTroll
	// EnemyTypeDragon is a boss-type enemy.
	EnemyTypeDragon
)

// EnemyDefinition defines the properties of an enemy type.
type EnemyDefinition struct {
	Name      string
	Glyph     rune
	R, G, B   uint8
	MaxHealth int
	Attack    int
	Defense   int
	MinLevel  int // Minimum dungeon depth this enemy can spawn on
}

// EnemyDefinitions maps enemy types to their definitions.
var EnemyDefinitions = map[EnemyType]EnemyDefinition{
	EnemyTypeRat: {
		Name:      "Rat",
		Glyph:     'r',
		R:         139,
		G:         69,
		B:         19,
		MaxHealth: 15,
		Attack:    3,
		Defense:   1,
		MinLevel:  0,
	},
	EnemyTypeGoblin: {
		Name:      "Goblin",
		Glyph:     'g',
		R:         0,
		G:         255,
		B:         0,
		MaxHealth: 25,
		Attack:    5,
		Defense:   2,
		MinLevel:  0,
	},
	EnemyTypeSkeleton: {
		Name:      "Skeleton",
		Glyph:     's',
		R:         255,
		G:         255,
		B:         255,
		MaxHealth: 30,
		Attack:    6,
		Defense:   3,
		MinLevel:  1,
	},
	EnemyTypeOrc: {
		Name:      "Orc",
		Glyph:     'o',
		R:         100,
		G:         100,
		B:         100,
		MaxHealth: 45,
		Attack:    8,
		Defense:   4,
		MinLevel:  2,
	},
	EnemyTypeTroll: {
		Name:      "Troll",
		Glyph:     'T',
		R:         0,
		G:         128,
		B:         0,
		MaxHealth: 80,
		Attack:    10,
		Defense:   6,
		MinLevel:  3,
	},
	EnemyTypeDragon: {
		Name:      "Dragon",
		Glyph:     'D',
		R:         255,
		G:         0,
		B:         0,
		MaxHealth: 150,
		Attack:    15,
		Defense:   10,
		MinLevel:  4,
	},
}

// GetEnemyTypesForLevel returns all enemy types that can spawn at the given depth.
// Returns a deterministically ordered slice for reproducibility.
func GetEnemyTypesForLevel(depth int) []EnemyType {
	// Define order explicitly for deterministic results
	allTypes := []EnemyType{
		EnemyTypeRat,
		EnemyTypeGoblin,
		EnemyTypeSkeleton,
		EnemyTypeOrc,
		EnemyTypeTroll,
		EnemyTypeDragon,
	}

	var types []EnemyType
	for _, enemyType := range allTypes {
		if def, ok := EnemyDefinitions[enemyType]; ok && depth >= def.MinLevel {
			types = append(types, enemyType)
		}
	}
	return types
}

// CreateEnemy creates a new enemy entity of the specified type.
func (em *EntityManager) CreateEnemy(enemyType EnemyType, x, y int) *Entity {
	def, ok := EnemyDefinitions[enemyType]
	if !ok {
		// Default to goblin if unknown type
		def = EnemyDefinitions[EnemyTypeGoblin]
	}

	enemy := em.CreateEntity(EntityTypeEnemy, def.Name).
		WithPosition(x, y).
		WithStats(def.MaxHealth, def.Attack, def.Defense).
		WithRenderable(def.Glyph, def.R, def.G, def.B, 255).
		WithBlocksMovement(true).
		WithDefaultAI()

	// Set home position for AI
	if enemy.AI != nil {
		enemy.AI.HomeX = x
		enemy.AI.HomeY = y
	}

	return enemy
}
