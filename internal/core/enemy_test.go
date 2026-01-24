package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnemyDefinitions(t *testing.T) {
	tests := []struct {
		name      string
		enemyType EnemyType
		wantName  string
		wantGlyph rune
	}{
		{"Rat", EnemyTypeRat, "Rat", 'r'},
		{"Goblin", EnemyTypeGoblin, "Goblin", 'g'},
		{"Skeleton", EnemyTypeSkeleton, "Skeleton", 's'},
		{"Orc", EnemyTypeOrc, "Orc", 'o'},
		{"Troll", EnemyTypeTroll, "Troll", 'T'},
		{"Dragon", EnemyTypeDragon, "Dragon", 'D'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			def, ok := EnemyDefinitions[tt.enemyType]
			require.True(t, ok, "Enemy type should exist in definitions")
			assert.Equal(t, tt.wantName, def.Name)
			assert.Equal(t, tt.wantGlyph, def.Glyph)
			assert.Greater(t, def.MaxHealth, 0, "MaxHealth should be positive")
			assert.Greater(t, def.Attack, 0, "Attack should be positive")
			assert.GreaterOrEqual(t, def.Defense, 0, "Defense should be non-negative")
		})
	}
}

func TestGetEnemyTypesForLevel(t *testing.T) {
	tests := []struct {
		name       string
		depth      int
		wantMinLen int
		shouldHave []EnemyType
		shouldNot  []EnemyType
	}{
		{
			name:       "Level 0 has basic enemies",
			depth:      0,
			wantMinLen: 2, // Rat and Goblin
			shouldHave: []EnemyType{EnemyTypeRat, EnemyTypeGoblin},
			shouldNot:  []EnemyType{EnemyTypeSkeleton, EnemyTypeOrc, EnemyTypeTroll, EnemyTypeDragon},
		},
		{
			name:       "Level 1 adds Skeleton",
			depth:      1,
			wantMinLen: 3,
			shouldHave: []EnemyType{EnemyTypeRat, EnemyTypeGoblin, EnemyTypeSkeleton},
			shouldNot:  []EnemyType{EnemyTypeOrc, EnemyTypeTroll, EnemyTypeDragon},
		},
		{
			name:       "Level 2 adds Orc",
			depth:      2,
			wantMinLen: 4,
			shouldHave: []EnemyType{EnemyTypeRat, EnemyTypeGoblin, EnemyTypeSkeleton, EnemyTypeOrc},
			shouldNot:  []EnemyType{EnemyTypeTroll, EnemyTypeDragon},
		},
		{
			name:       "Level 4 has all enemies",
			depth:      4,
			wantMinLen: 6,
			shouldHave: []EnemyType{EnemyTypeRat, EnemyTypeGoblin, EnemyTypeSkeleton, EnemyTypeOrc, EnemyTypeTroll, EnemyTypeDragon},
			shouldNot:  []EnemyType{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			types := GetEnemyTypesForLevel(tt.depth)
			assert.GreaterOrEqual(t, len(types), tt.wantMinLen)

			typeSet := make(map[EnemyType]bool)
			for _, et := range types {
				typeSet[et] = true
			}

			for _, et := range tt.shouldHave {
				assert.True(t, typeSet[et], "Should have enemy type: %v", et)
			}
			for _, et := range tt.shouldNot {
				assert.False(t, typeSet[et], "Should not have enemy type: %v", et)
			}
		})
	}
}

func TestCreateEnemy(t *testing.T) {
	em := NewEntityManager()

	tests := []struct {
		name      string
		enemyType EnemyType
		x, y      int
	}{
		{"Create Goblin", EnemyTypeGoblin, 5, 5},
		{"Create Rat", EnemyTypeRat, 10, 10},
		{"Create Dragon", EnemyTypeDragon, 15, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enemy := em.CreateEnemy(tt.enemyType, tt.x, tt.y)

			require.NotNil(t, enemy)
			assert.Equal(t, EntityTypeEnemy, enemy.Type)
			assert.NotEmpty(t, enemy.Name)

			// Check position
			require.NotNil(t, enemy.Position)
			assert.Equal(t, tt.x, enemy.Position.X)
			assert.Equal(t, tt.y, enemy.Position.Y)

			// Check stats
			require.NotNil(t, enemy.Stats)
			assert.Greater(t, enemy.Stats.MaxHealth, 0)
			assert.Equal(t, enemy.Stats.MaxHealth, enemy.Stats.Health)

			// Check renderable
			require.NotNil(t, enemy.Renderable)

			// Check AI
			require.NotNil(t, enemy.AI)
			assert.Equal(t, tt.x, enemy.AI.HomeX)
			assert.Equal(t, tt.y, enemy.AI.HomeY)

			// Check blocking
			assert.True(t, enemy.BlocksMovement)
		})
	}
}

func TestEnemyStatsMatch(t *testing.T) {
	em := NewEntityManager()

	for enemyType, def := range EnemyDefinitions {
		t.Run(def.Name, func(t *testing.T) {
			enemy := em.CreateEnemy(enemyType, 0, 0)

			require.NotNil(t, enemy)
			require.NotNil(t, enemy.Stats)

			assert.Equal(t, def.MaxHealth, enemy.Stats.MaxHealth)
			assert.Equal(t, def.Attack, enemy.Stats.Attack)
			assert.Equal(t, def.Defense, enemy.Stats.Defense)
			assert.Equal(t, def.Name, enemy.Name)

			require.NotNil(t, enemy.Renderable)
			assert.Equal(t, def.Glyph, enemy.Renderable.Glyph)
		})
	}
}
