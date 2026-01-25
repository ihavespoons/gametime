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

// Tests for combat with equipment bonuses
func TestCalculateDamage_WithEquipment(t *testing.T) {
	t.Run("attacker with weapon bonus", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 10, 5).
			WithEquipment()
		sword := NewEntity(2, EntityTypeItem, "Sword")
		sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}
		attacker.Equipment.SetSlot(EquipSlotWeapon, sword)

		defender := NewEntity(3, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

		// With weapon: attack = 10 + 5 = 15, defense = 4
		// Damage = 15 - 4/2 = 15 - 2 = 13
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 13, damage)
	})

	t.Run("defender with armor bonus", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		defender := NewEntity(2, EntityTypeEnemy, "Goblin").
			WithStats(100, 5, 4).
			WithEquipment()
		armor := NewEntity(3, EntityTypeItem, "Chainmail")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 6}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Defense = 4 + 6 = 10
		// Damage = 10 - 10/2 = 10 - 5 = 5
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 5, damage)
	})

	t.Run("both attacker and defender with equipment", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 10, 5).
			WithEquipment()
		sword := NewEntity(2, EntityTypeItem, "Sword")
		sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 10}
		attacker.Equipment.SetSlot(EquipSlotWeapon, sword)

		defender := NewEntity(3, EntityTypeEnemy, "Knight").
			WithStats(100, 8, 6).
			WithEquipment()
		armor := NewEntity(4, EntityTypeItem, "Plate Armor")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 8}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Attack = 10 + 10 = 20, Defense = 6 + 8 = 14
		// Damage = 20 - 14/2 = 20 - 7 = 13
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 13, damage)
	})

	t.Run("high armor reduces to minimum damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 5, 5)

		defender := NewEntity(2, EntityTypeEnemy, "Tank").
			WithStats(100, 5, 10).
			WithEquipment()
		armor := NewEntity(3, EntityTypeItem, "Mythic Armor")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 40}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Attack = 5, Defense = 10 + 40 = 50
		// Damage = 5 - 50/2 = 5 - 25 = -20, minimum is 1
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 1, damage)
	})

	t.Run("multiple equipment pieces stacking", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 10, 5).
			WithEquipment()

		// Add multiple equipment pieces
		sword := NewEntity(2, EntityTypeItem, "Sword")
		sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}
		attacker.Equipment.SetSlot(EquipSlotWeapon, sword)

		gauntlets := NewEntity(3, EntityTypeItem, "Power Gauntlets")
		gauntlets.Equippable = &Equippable{Slot: EquipSlotHands, AttackBonus: 3}
		attacker.Equipment.SetSlot(EquipSlotHands, gauntlets)

		ring := NewEntity(4, EntityTypeItem, "Ring of Might")
		ring.Equippable = &Equippable{Slot: EquipSlotAccessory, AttackBonus: 2}
		attacker.Equipment.SetSlot(EquipSlotAccessory, ring)

		defender := NewEntity(5, EntityTypeEnemy, "Goblin").WithStats(100, 5, 0)

		// Attack = 10 + 5 + 3 + 2 = 20, Defense = 0
		// Damage = 20 - 0 = 20
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 20, damage)
	})
}

func TestAttack_WithEquipment(t *testing.T) {
	t.Run("attack with equipped weapon", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 10, 5).
			WithEquipment()
		sword := NewEntity(2, EntityTypeItem, "Great Sword")
		sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 8}
		attacker.Equipment.SetSlot(EquipSlotWeapon, sword)

		defender := NewEntity(3, EntityTypeEnemy, "Goblin").WithStats(50, 5, 4)

		result := Attack(attacker, defender)

		// Attack = 10 + 8 = 18, Defense = 4
		// Damage = 18 - 4/2 = 18 - 2 = 16
		assert.Equal(t, 16, result.Damage)
		assert.Equal(t, 34, defender.Stats.Health) // 50 - 16 = 34
		assert.False(t, result.DefenderDied)
	})

	t.Run("attack with equipment that kills", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 15, 5).
			WithEquipment()
		sword := NewEntity(2, EntityTypeItem, "Excalibur")
		sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 20}
		attacker.Equipment.SetSlot(EquipSlotWeapon, sword)

		defender := NewEntity(3, EntityTypeEnemy, "Goblin").WithStats(20, 5, 4)

		result := Attack(attacker, defender)

		// Attack = 15 + 20 = 35, Defense = 4
		// Damage = 35 - 4/2 = 35 - 2 = 33
		assert.Equal(t, 33, result.Damage)
		assert.True(t, result.DefenderDied)
		assert.False(t, defender.IsAlive())
	})
}

func TestCombatWithFullEquipmentSet(t *testing.T) {
	t.Run("fully equipped player vs enemy", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Knight").
			WithStats(100, 10, 10).
			WithEquipment()

		// Equip full set
		weapon := NewEntity(10, EntityTypeItem, "Longsword")
		weapon.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}
		player.Equipment.SetSlot(EquipSlotWeapon, weapon)

		helmet := NewEntity(11, EntityTypeItem, "Iron Helm")
		helmet.Equippable = &Equippable{Slot: EquipSlotHead, DefenseBonus: 2}
		player.Equipment.SetSlot(EquipSlotHead, helmet)

		armor := NewEntity(12, EntityTypeItem, "Iron Armor")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 5}
		player.Equipment.SetSlot(EquipSlotBody, armor)

		gauntlets := NewEntity(13, EntityTypeItem, "Iron Gauntlets")
		gauntlets.Equippable = &Equippable{Slot: EquipSlotHands, DefenseBonus: 1, AttackBonus: 1}
		player.Equipment.SetSlot(EquipSlotHands, gauntlets)

		boots := NewEntity(14, EntityTypeItem, "Iron Boots")
		boots.Equippable = &Equippable{Slot: EquipSlotFeet, DefenseBonus: 2}
		player.Equipment.SetSlot(EquipSlotFeet, boots)

		amulet := NewEntity(15, EntityTypeItem, "Amulet of Power")
		amulet.Equippable = &Equippable{Slot: EquipSlotAccessory, AttackBonus: 2, HealthBonus: 20}
		player.Equipment.SetSlot(EquipSlotAccessory, amulet)

		// Verify total bonuses
		assert.Equal(t, 8, player.Equipment.GetTotalAttackBonus())   // 5 + 1 + 2
		assert.Equal(t, 10, player.Equipment.GetTotalDefenseBonus()) // 2 + 5 + 1 + 2
		assert.Equal(t, 20, player.Equipment.GetTotalHealthBonus())

		// Total attack = 10 + 8 = 18
		// Total defense = 10 + 10 = 20
		assert.Equal(t, 18, player.GetTotalAttack())
		assert.Equal(t, 20, player.GetTotalDefense())
		assert.Equal(t, 120, player.GetEffectiveMaxHealth())

		// Combat test
		enemy := NewEntity(2, EntityTypeEnemy, "Orc").WithStats(100, 8, 4)

		result := Attack(player, enemy)
		// Damage = 18 - 4/2 = 18 - 2 = 16
		assert.Equal(t, 16, result.Damage)
	})
}

func TestAttackWithModifiers_AndEquipment(t *testing.T) {
	t.Run("defending with armor reduces damage significantly", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypeEnemy, "Orc").WithStats(100, 15, 5)

		defender := NewEntity(2, EntityTypePlayer, "Knight").
			WithStats(100, 10, 10).
			WithEquipment()
		armor := NewEntity(3, EntityTypeItem, "Heavy Armor")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 10}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Defense = 10 + 10 = 20
		// Base damage = 15 - 20/2 = 15 - 10 = 5
		// Defending: 5 / 2 = 2 (minimum 1 not applied, 2 >= 1)
		result := AttackWithModifiers(attacker, defender, true)
		assert.Equal(t, 2, result.Damage)
		assert.True(t, result.WasBlocked)
	})
}

func TestCombatState_GetCurrentActor(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)

	// Empty combat state
	assert.Nil(t, cs.GetCurrentActor())

	// Start combat
	cs.StartCombat([]*Entity{player, enemy})
	actor := cs.GetCurrentActor()
	assert.NotNil(t, actor)
}

func TestCombatState_AddMessage_Overflow(t *testing.T) {
	cs := NewCombatState()

	// Add more than 50 messages to trigger overflow
	for i := 0; i < 60; i++ {
		cs.AddMessage("Message " + Itoa(i))
	}

	// Should only keep last 50 messages
	assert.Equal(t, 50, len(cs.Messages))
	// First message should be "Message 10" (messages 0-9 were trimmed)
	assert.Equal(t, "Message 10", cs.Messages[0])
}

func TestCombatState_GetRecentMessages_MoreThanAvailable(t *testing.T) {
	cs := NewCombatState()
	cs.AddMessage("First")
	cs.AddMessage("Second")

	// Request more messages than available
	messages := cs.GetRecentMessages(10)
	assert.Equal(t, 2, len(messages))
	assert.Equal(t, "First", messages[0])
	assert.Equal(t, "Second", messages[1])
}

func TestCombatPhase_StringUnknown(t *testing.T) {
	unknownPhase := CombatPhase(999)
	assert.Equal(t, "Unknown", unknownPhase.String())
}

func TestExecuteCombatAction_AttackNoTarget(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

	action := NewCombatAction(CombatActionAttack, player)
	// No target set
	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "no target")
}

func TestExecuteCombatAction_UseItemFailed(t *testing.T) {
	cs := NewCombatState()
	em := NewEntityManager()
	player := em.CreateEntity(EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithInventory(10)

	// Create an item that's not in player's inventory
	nonExistentItem := em.CreateEntity(EntityTypeItem, "Ghost Item")

	action := NewCombatAction(CombatActionUseItem, player)
	action.Item = nonExistentItem

	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "failed")
}

func TestExecuteCombatAction_UseItemNil(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").
		WithStats(100, 10, 5).
		WithInventory(10)

	action := NewCombatAction(CombatActionUseItem, player)
	action.Item = nil

	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "failed")
}

func TestExecuteCombatAction_FleeAction(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

	action := NewCombatAction(CombatActionFlee, player)
	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "flee")
}

func TestExecuteCombatAction_DefaultAction(t *testing.T) {
	cs := NewCombatState()
	player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

	action := NewCombatAction(CombatActionType(999), player) // Unknown action type
	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "nothing")
}

func TestExecuteCombatAction_NilActor(t *testing.T) {
	cs := NewCombatState()

	action := &CombatAction{
		Type:  CombatActionAttack,
		Actor: nil,
	}
	result := ExecuteCombatAction(action, cs)

	assert.Contains(t, result.Message, "Invalid")
}

func TestAttackWithModifiers_NilStats(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero")
	// No stats
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

	result := AttackWithModifiers(attacker, defender, false)
	assert.Contains(t, result.Message, "Invalid")
}

func TestAttackWithModifiers_DeadAttacker(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	attacker.Stats.Health = 0
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

	result := AttackWithModifiers(attacker, defender, false)
	assert.Contains(t, result.Message, "cannot attack")
}

func TestAttackWithModifiers_DeadDefender(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)
	defender.Stats.Health = 0

	result := AttackWithModifiers(attacker, defender, false)
	assert.Contains(t, result.Message, "already dead")
}

func TestAttackWithModifiers_KillWhileDefending(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 50, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(10, 5, 4)

	result := AttackWithModifiers(attacker, defender, true)

	assert.True(t, result.DefenderDied)
	assert.True(t, result.WasBlocked)
	assert.Contains(t, result.Message, "blocked")
	assert.Contains(t, result.Message, "killing")
}

func TestCalculateDamageWithModifiers_MinimumDamage(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 2, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Tank").WithStats(100, 5, 50)

	// Base damage would be 2 - 50/2 = -23, minimum 1
	// Defending: 1 / 2 = 0, but minimum is 1
	damage := CalculateDamageWithModifiers(attacker, defender, true)
	assert.Equal(t, 1, damage) // Minimum damage
}

func TestCalculateFleeChance_EdgeCases(t *testing.T) {
	t.Run("player with nil stats", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero")
		// No stats
		enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 5, 5)

		chance := CalculateFleeChance(player, []*Entity{enemy})
		assert.Equal(t, 0, chance)
	})

	t.Run("empty enemies list", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 10)

		chance := CalculateFleeChance(player, []*Entity{})
		assert.Equal(t, 90, chance) // Max flee chance when no enemies
	})

	t.Run("enemies with nil stats ignored", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 10)
		enemy := NewEntity(2, EntityTypeEnemy, "Ghost")
		// No stats

		chance := CalculateFleeChance(player, []*Entity{enemy})
		// Enemy with nil stats contributes 0 to average, so player has advantage
		assert.Greater(t, chance, 50)
	})

	t.Run("very high enemy defense - low flee chance", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		enemy := NewEntity(2, EntityTypeEnemy, "Speedy").WithStats(50, 5, 100)

		chance := CalculateFleeChance(player, []*Entity{enemy})
		assert.Equal(t, 10, chance) // Minimum flee chance
	})

	t.Run("very high player defense - high flee chance", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 100)
		enemy := NewEntity(2, EntityTypeEnemy, "Slow").WithStats(50, 5, 5)

		chance := CalculateFleeChance(player, []*Entity{enemy})
		assert.Equal(t, 90, chance) // Maximum flee chance
	})
}

func TestCombatState_AdvancePhase_EnemyTurn(t *testing.T) {
	cs := NewCombatState()

	cs.Phase = CombatPhaseEnemyTurn
	cs.AdvancePhase()
	assert.Equal(t, CombatPhaseExecution, cs.Phase)
}
