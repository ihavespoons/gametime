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

// EnemySpriteInfo contains sprite rendering information for an enemy.
type EnemySpriteInfo struct {
	SpriteSheet      string  // Name/path of the sprite sheet
	SpriteX, SpriteY int     // Position in sprite sheet grid (in tiles)
	Width, Height    int     // Sprite dimensions in pixels
	AnimationFrames  int     // Number of animation frames (1 = static)
	AnimationSpeed   float64 // Frames per second
}

// EnemyDefinition defines the properties of an enemy type.
type EnemyDefinition struct {
	Name      string
	Glyph     rune
	R, G, B   uint8
	MaxHealth int
	Attack    int
	Defense   int
	MinLevel  int              // Minimum dungeon depth this enemy can spawn on
	Sprite    *EnemySpriteInfo // Optional sprite info (nil = use glyph/color only)
}

// RPG spritesheet frame dimensions (spritesheets are 48x64 with 4 columns x 4 rows)
const (
	RPGSpriteWidth  = 12 // Each frame is 12 pixels wide
	RPGSpriteHeight = 16 // Each frame is 16 pixels tall
)

// EnemyDefinitions maps enemy types to their definitions.
// Sprite sheets are loaded at runtime; glyph/color is used as fallback.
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "ninja", // Using ninja sprite for rat (small, quick)
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "thief", // Using thief sprite for goblin
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "darkknight", // Using dark knight for skeleton
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "berserker", // Using berserker for orc
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "gladiator", // Using gladiator for troll
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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
		Sprite: &EnemySpriteInfo{
			SpriteSheet:     "demon", // Using demon sprite for dragon
			SpriteX:         0,
			SpriteY:         0,
			Width:           RPGSpriteWidth,
			Height:          RPGSpriteHeight,
			AnimationFrames: 4, // Use first row (4 frames)
			AnimationSpeed:  8,
		},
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

	// Add sprite if defined
	if def.Sprite != nil {
		enemy.WithSprite(
			def.Sprite.SpriteSheet,
			def.Sprite.SpriteX,
			def.Sprite.SpriteY,
			def.Sprite.Width,
			def.Sprite.Height,
		)
		if def.Sprite.AnimationFrames > 1 {
			enemy.WithAnimation(def.Sprite.AnimationFrames, def.Sprite.AnimationSpeed)
		}
	}

	// Set home position for AI
	if enemy.AI != nil {
		enemy.AI.HomeX = x
		enemy.AI.HomeY = y
	}

	return enemy
}
