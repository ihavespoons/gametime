package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateDamage(t *testing.T) {
	tests := []struct {
		name           string
		attackerAtk    int
		defenderDef    int
		expectedDamage int
	}{
		{"normal damage", 10, 4, 8},   // 10 - 4/2 = 8
		{"high defense", 10, 20, 1},   // 10 - 20/2 = 0, minimum 1
		{"zero defense", 10, 0, 10},   // 10 - 0/2 = 10
		{"minimum damage", 5, 100, 1}, // Ensure minimum of 1
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attacker := NewEntity(1, EntityTypePlayer, "Attacker").WithStats(100, tt.attackerAtk, 0)
			defender := NewEntity(2, EntityTypeEnemy, "Defender").WithStats(100, 0, tt.defenderDef)

			damage := CalculateDamage(attacker, defender)
			assert.Equal(t, tt.expectedDamage, damage)
		})
	}
}

func TestCalculateDamage_NilStats(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Attacker")
	defender := NewEntity(2, EntityTypeEnemy, "Defender").WithStats(100, 0, 5)

	assert.Equal(t, 0, CalculateDamage(attacker, defender))
	assert.Equal(t, 0, CalculateDamage(defender, attacker))
}

func TestAttack(t *testing.T) {
	t.Run("successful attack without kill", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

		result := Attack(attacker, defender)

		assert.Equal(t, attacker, result.Attacker)
		assert.Equal(t, defender, result.Defender)
		assert.Equal(t, 8, result.Damage) // 10 - 4/2 = 8
		assert.False(t, result.DefenderDied)
		assert.Equal(t, 92, defender.Stats.Health)
		assert.Contains(t, result.Message, "Hero attacks Goblin")
		assert.Contains(t, result.Message, "8 damage")
	})

	t.Run("attack that kills defender", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 50, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(10, 5, 4)

		result := Attack(attacker, defender)

		assert.True(t, result.DefenderDied)
		assert.False(t, defender.IsAlive())
		assert.Contains(t, result.Message, "killing them")
	})

	t.Run("attack with nil stats", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero")
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)

		result := Attack(attacker, defender)

		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "Invalid")
	})

	t.Run("dead attacker cannot attack", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		attacker.Stats.Health = 0
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)

		result := Attack(attacker, defender)

		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "cannot attack")
	})

	t.Run("cannot attack dead defender", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)
		defender.Stats.Health = 0

		result := Attack(attacker, defender)

		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "already dead")
	})
}

func TestExperienceForKill(t *testing.T) {
	t.Run("enemy without stats", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Ghost")
		assert.Equal(t, 10, ExperienceForKill(enemy))
	})

	t.Run("enemy with stats", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)
		// 10 * 1 + 8 + 4 = 22
		assert.Equal(t, 22, ExperienceForKill(enemy))
	})

	t.Run("high level enemy", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Dragon").WithStats(500, 30, 20).WithExperience()
		enemy.Experience.Level = 10
		// 10 * 10 + 30 + 20 = 150
		assert.Equal(t, 150, ExperienceForKill(enemy))
	})
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{42, "42"},
		{-5, "-5"},
		{12345, "12345"},
		{-999, "-999"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, Itoa(tt.input))
		})
	}
}
