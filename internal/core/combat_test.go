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

// Tests for CombatPhase
func TestCombatPhase_String(t *testing.T) {
	tests := []struct {
		phase    CombatPhase
		expected string
	}{
		{CombatPhaseNone, "None"},
		{CombatPhaseInitiative, "Initiative"},
		{CombatPhasePlayerTurn, "Player Turn"},
		{CombatPhaseEnemyTurn, "Enemy Turn"},
		{CombatPhaseExecution, "Execution"},
		{CombatPhaseResolution, "Resolution"},
		{CombatPhaseVictory, "Victory"},
		{CombatPhaseDefeat, "Defeat"},
		{CombatPhaseFlee, "Flee"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.phase.String())
		})
	}
}

// Tests for CombatState
func TestNewCombatState(t *testing.T) {
	cs := NewCombatState()

	assert.NotNil(t, cs)
	assert.Equal(t, CombatPhaseNone, cs.Phase)
	assert.NotNil(t, cs.TurnOrder)
	assert.NotNil(t, cs.ActionQueue)
	assert.Empty(t, cs.Combatants)
	assert.Empty(t, cs.Messages)
	assert.NotNil(t, cs.DefendingEntities)
}

func TestCombatState_StartCombat(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})

	assert.Equal(t, CombatPhasePlayerTurn, cs.Phase)
	assert.Equal(t, 2, len(cs.Combatants))
	assert.Equal(t, 2, cs.TurnOrder.Count())
	assert.NotEmpty(t, cs.Messages)
}

func TestCombatState_EndCombat(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})
	cs.EndCombat()

	assert.Equal(t, CombatPhaseNone, cs.Phase)
	assert.Empty(t, cs.Combatants)
	assert.True(t, cs.TurnOrder.IsEmpty())
}

func TestCombatState_IsActive(t *testing.T) {
	cs := NewCombatState()

	assert.False(t, cs.IsActive())

	cs.Phase = CombatPhasePlayerTurn
	assert.True(t, cs.IsActive())

	cs.Phase = CombatPhaseVictory
	assert.False(t, cs.IsActive())

	cs.Phase = CombatPhaseDefeat
	assert.False(t, cs.IsActive())
}

func TestCombatState_DefendingEntities(t *testing.T) {
	cs := NewCombatState()

	cs.SetDefending(1)
	assert.True(t, cs.IsDefending(1))
	assert.False(t, cs.IsDefending(2))

	cs.ClearDefending()
	assert.False(t, cs.IsDefending(1))
}

func TestCombatState_RemoveCombatant(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})
	assert.Equal(t, 2, len(cs.Combatants))

	cs.RemoveCombatant(enemy.ID)
	assert.Equal(t, 1, len(cs.Combatants))
	assert.Equal(t, 1, cs.TurnOrder.Count())
}

func TestCombatState_GetLivingEnemies(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy1 := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)
	enemy2 := NewEntity(3, EntityTypeEnemy, "Orc").WithStats(80, 10, 6)

	cs.StartCombat([]*Entity{player, enemy1, enemy2})

	enemies := cs.GetLivingEnemies()
	assert.Equal(t, 2, len(enemies))

	// Kill one enemy
	enemy1.Stats.Health = 0
	enemies = cs.GetLivingEnemies()
	assert.Equal(t, 1, len(enemies))
}

func TestCombatState_CheckCombatEnd(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})

	// Combat not ended
	assert.False(t, cs.CheckCombatEnd(player))

	// Player dies - defeat
	player.Stats.Health = 0
	assert.True(t, cs.CheckCombatEnd(player))
	assert.Equal(t, CombatPhaseDefeat, cs.Phase)

	// Reset
	cs.Phase = CombatPhasePlayerTurn
	player.Stats.Health = 100

	// All enemies die - victory
	enemy.Stats.Health = 0
	assert.True(t, cs.CheckCombatEnd(player))
	assert.Equal(t, CombatPhaseVictory, cs.Phase)
}

func TestCombatState_AddMessage(t *testing.T) {
	cs := NewCombatState()

	cs.AddMessage("Test message 1")
	cs.AddMessage("Test message 2")

	assert.Equal(t, 2, len(cs.Messages))

	recent := cs.GetRecentMessages(1)
	assert.Equal(t, 1, len(recent))
	assert.Equal(t, "Test message 2", recent[0])
}

func TestCombatState_AdvancePhase(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 20, 10)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})
	assert.Equal(t, CombatPhasePlayerTurn, cs.Phase)

	// Player turn -> Execution
	cs.AdvancePhase()
	assert.Equal(t, CombatPhaseExecution, cs.Phase)

	// Execution -> Resolution
	cs.AdvancePhase()
	assert.Equal(t, CombatPhaseResolution, cs.Phase)

	// Resolution advances turn order
	cs.AdvancePhase()
	// Should move to next entity's turn
	current := cs.TurnOrder.GetCurrentEntity()
	if current.Type == EntityTypePlayer {
		assert.Equal(t, CombatPhasePlayerTurn, cs.Phase)
	} else {
		assert.Equal(t, CombatPhaseEnemyTurn, cs.Phase)
	}
}

// Tests for damage modifiers
func TestCalculateDamageWithModifiers(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

	// Normal damage
	normalDamage := CalculateDamageWithModifiers(attacker, defender, false)
	assert.Equal(t, 8, normalDamage) // 10 - 4/2 = 8

	// Defending reduces damage by 50%
	defendingDamage := CalculateDamageWithModifiers(attacker, defender, true)
	assert.Equal(t, 4, defendingDamage) // 8 / 2 = 4
}

func TestAttackWithModifiers(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

	// Normal attack
	result := AttackWithModifiers(attacker, defender, false)
	assert.False(t, result.WasBlocked)
	assert.Equal(t, 8, result.Damage)

	// Restore defender
	defender.Stats.Health = 100

	// Attack while defending
	result = AttackWithModifiers(attacker, defender, true)
	assert.True(t, result.WasBlocked)
	assert.Equal(t, 4, result.Damage)
	assert.Contains(t, result.Message, "blocked")
}

func TestCalculateFleeChance(t *testing.T) {
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 10) // Defense 10
	slowEnemy := NewEntity(2, EntityTypeEnemy, "Slow").WithStats(50, 5, 2)  // Defense 2
	fastEnemy := NewEntity(3, EntityTypeEnemy, "Fast").WithStats(50, 5, 20) // Defense 20

	// Player faster than enemy - higher flee chance
	chance := CalculateFleeChance(player, []*Entity{slowEnemy})
	assert.Greater(t, chance, 50)

	// Player slower than enemy - lower flee chance
	chance = CalculateFleeChance(player, []*Entity{fastEnemy})
	assert.Less(t, chance, 50)

	// Nil player
	assert.Equal(t, 0, CalculateFleeChance(nil, []*Entity{slowEnemy}))
}

func TestTotalExperienceForCombat(t *testing.T) {
	enemy1 := NewEntity(1, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4) // 22 XP
	enemy2 := NewEntity(2, EntityTypeEnemy, "Orc").WithStats(80, 10, 5)   // 25 XP

	total := TotalExperienceForCombat([]*Entity{enemy1, enemy2})
	assert.Equal(t, 47, total)
}

func TestExecuteCombatAction(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 8, 4)

	cs.StartCombat([]*Entity{player, enemy})

	t.Run("attack action", func(t *testing.T) {
		enemy.Stats.Health = 100
		action := NewCombatAction(CombatActionAttack, player).WithTarget(enemy)
		result := ExecuteCombatAction(action, cs)

		assert.Greater(t, result.Damage, 0)
		assert.Contains(t, result.Message, "attacks")
	})

	t.Run("defend action", func(t *testing.T) {
		action := NewCombatAction(CombatActionDefend, player)
		result := ExecuteCombatAction(action, cs)

		assert.True(t, cs.IsDefending(player.ID))
		assert.Contains(t, result.Message, "defensive")
	})

	t.Run("wait action", func(t *testing.T) {
		action := NewCombatAction(CombatActionWait, player)
		result := ExecuteCombatAction(action, cs)

		assert.Contains(t, result.Message, "waits")
	})

	t.Run("nil action", func(t *testing.T) {
		result := ExecuteCombatAction(nil, cs)
		assert.Contains(t, result.Message, "Invalid")
	})
}
