package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateDamage(t *testing.T) {
	// Damage formula: attack + strength/2 - defense/2
	// WithStats sets strength = attack by default
	tests := []struct {
		name           string
		attackerAtk    int
		defenderDef    int
		expectedDamage int
	}{
		{"normal damage", 10, 4, 13},  // 10 + 10/2 - 4/2 = 10 + 5 - 2 = 13
		{"high defense", 10, 30, 1},   // 10 + 10/2 - 30/2 = 10 + 5 - 15 = 0, minimum 1
		{"zero defense", 10, 0, 15},   // 10 + 10/2 - 0/2 = 15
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

func TestCalculateDamage_WithExplicitStrength(t *testing.T) {
	// Test with explicitly set strength values
	tests := []struct {
		name           string
		attack         int
		strength       int
		defenderDef    int
		expectedDamage int
	}{
		{"strength bonus adds damage", 10, 20, 4, 18},   // 10 + 20/2 - 4/2 = 10 + 10 - 2 = 18
		{"low strength less damage", 10, 2, 4, 9},       // 10 + 2/2 - 4/2 = 10 + 1 - 2 = 9
		{"zero strength attack only", 10, 0, 4, 8},      // 10 + 0/2 - 4/2 = 10 - 2 = 8
		{"high strength high damage", 10, 40, 0, 30},    // 10 + 40/2 - 0 = 30
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attacker := NewEntity(1, EntityTypePlayer, "Attacker").WithFullStats(100, tt.attack, 0, tt.strength)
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
		// Damage: attack + strength/2 - defense/2 = 10 + 10/2 - 4/2 = 10 + 5 - 2 = 13
		assert.Equal(t, 13, result.Damage)
		assert.False(t, result.DefenderDied)
		assert.Equal(t, 87, defender.Stats.Health)
		assert.Contains(t, result.Message, "Hero attacks Goblin")
		assert.Contains(t, result.Message, "13 damage")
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

	// Normal damage: attack + strength/2 - defense/2 = 10 + 10/2 - 4/2 = 10 + 5 - 2 = 13
	normalDamage := CalculateDamageWithModifiers(attacker, defender, false)
	assert.Equal(t, 13, normalDamage)

	// Defending reduces damage by 50%: 13 / 2 = 6
	defendingDamage := CalculateDamageWithModifiers(attacker, defender, true)
	assert.Equal(t, 6, defendingDamage)
}

func TestAttackWithModifiers(t *testing.T) {
	attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
	defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 4)

	// Normal attack: damage = 10 + 10/2 - 4/2 = 13
	result := AttackWithModifiers(attacker, defender, false)
	assert.False(t, result.WasBlocked)
	assert.Equal(t, 13, result.Damage)

	// Restore defender
	defender.Stats.Health = 100

	// Attack while defending: 13 / 2 = 6
	result = AttackWithModifiers(attacker, defender, true)
	assert.True(t, result.WasBlocked)
	assert.Equal(t, 6, result.Damage)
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

		// With weapon: attack = 10 + 5 = 15, strength = 10, defense = 4
		// Damage = 15 + 10/2 - 4/2 = 15 + 5 - 2 = 18
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 18, damage)
	})

	t.Run("defender with armor bonus", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)

		defender := NewEntity(2, EntityTypeEnemy, "Goblin").
			WithStats(100, 5, 4).
			WithEquipment()
		armor := NewEntity(3, EntityTypeItem, "Chainmail")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 6}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Attack = 10, Strength = 10, Defense = 4 + 6 = 10
		// Damage = 10 + 10/2 - 10/2 = 10 + 5 - 5 = 10
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 10, damage)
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

		// Attack = 10 + 10 = 20, Strength = 10, Defense = 6 + 8 = 14
		// Damage = 20 + 10/2 - 14/2 = 20 + 5 - 7 = 18
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 18, damage)
	})

	t.Run("high armor reduces to minimum damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 5, 5)

		defender := NewEntity(2, EntityTypeEnemy, "Tank").
			WithStats(100, 5, 10).
			WithEquipment()
		armor := NewEntity(3, EntityTypeItem, "Mythic Armor")
		armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 40}
		defender.Equipment.SetSlot(EquipSlotBody, armor)

		// Attack = 5, Strength = 5, Defense = 10 + 40 = 50
		// Damage = 5 + 5/2 - 50/2 = 5 + 2 - 25 = -18, minimum is 1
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

		// Attack = 10 + 5 + 3 + 2 = 20, Strength = 10, Defense = 0
		// Damage = 20 + 10/2 - 0 = 25
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 25, damage)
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

		// Attack = 10 + 8 = 18, Strength = 10, Defense = 4
		// Damage = 18 + 10/2 - 4/2 = 18 + 5 - 2 = 21
		assert.Equal(t, 21, result.Damage)
		assert.Equal(t, 29, defender.Stats.Health) // 50 - 21 = 29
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

		// Attack = 15 + 20 = 35, Strength = 15, Defense = 4
		// Damage = 35 + 15/2 - 4/2 = 35 + 7 - 2 = 40
		assert.Equal(t, 40, result.Damage)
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
		// Attack = 18, Strength = 10, Defense = 4
		// Damage = 18 + 10/2 - 4/2 = 18 + 5 - 2 = 21
		assert.Equal(t, 21, result.Damage)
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

		// Attack = 15, Strength = 15, Defense = 10 + 10 = 20
		// Base damage = 15 + 15/2 - 20/2 = 15 + 7 - 10 = 12
		// Defending: 12 / 2 = 6
		result := AttackWithModifiers(attacker, defender, true)
		assert.Equal(t, 6, result.Damage)
		assert.True(t, result.WasBlocked)
	})
}

func TestCombatState_GetCurrentActor(t *testing.T) {
	t.Run("returns current entity from turn order", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)
		cs.StartCombat([]*Entity{player, enemy})

		// Act
		current := cs.GetCurrentActor()

		// Assert
		assert.NotNil(t, current)
	})

	t.Run("returns nil when turn order is empty", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()

		// Act
		current := cs.GetCurrentActor()

		// Assert
		assert.Nil(t, current)
	})
}

func TestCombatState_AddMessage_Truncation(t *testing.T) {
	t.Run("truncates messages beyond 50", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()

		// Act - Add 55 messages
		for i := 0; i < 55; i++ {
			cs.AddMessage(Itoa(i))
		}

		// Assert - Only last 50 messages kept
		assert.Equal(t, 50, len(cs.Messages))
		assert.Equal(t, "5", cs.Messages[0])  // First message should be "5"
		assert.Equal(t, "54", cs.Messages[49]) // Last message should be "54"
	})
}

func TestCombatState_GetRecentMessages_AllMessages(t *testing.T) {
	t.Run("returns all messages when count exceeds message count", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		cs.AddMessage("Message 1")
		cs.AddMessage("Message 2")
		cs.AddMessage("Message 3")

		// Act
		recent := cs.GetRecentMessages(10)

		// Assert
		assert.Equal(t, 3, len(recent))
		assert.Equal(t, "Message 1", recent[0])
		assert.Equal(t, "Message 3", recent[2])
	})

	t.Run("returns exact count when count equals message count", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		cs.AddMessage("Message 1")
		cs.AddMessage("Message 2")

		// Act
		recent := cs.GetRecentMessages(2)

		// Assert
		assert.Equal(t, 2, len(recent))
	})
}

func TestCombatPhase_String_Unknown(t *testing.T) {
	t.Run("unknown phase returns Unknown string", func(t *testing.T) {
		// Arrange
		unknownPhase := CombatPhase(999)

		// Act
		result := unknownPhase.String()

		// Assert
		assert.Equal(t, "Unknown", result)
	})
}

func TestAttackWithModifiers_InvalidCombatants(t *testing.T) {
	t.Run("returns invalid message for nil attacker stats", func(t *testing.T) {
		// Arrange
		attacker := NewEntity(1, EntityTypePlayer, "Hero") // No stats
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)

		// Act
		result := AttackWithModifiers(attacker, defender, false)

		// Assert
		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "Invalid")
	})

	t.Run("returns invalid message for nil defender stats", func(t *testing.T) {
		// Arrange
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin") // No stats

		// Act
		result := AttackWithModifiers(attacker, defender, false)

		// Assert
		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "Invalid")
	})

	t.Run("returns message for dead attacker", func(t *testing.T) {
		// Arrange
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		attacker.Stats.Health = 0
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)

		// Act
		result := AttackWithModifiers(attacker, defender, false)

		// Assert
		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "cannot attack")
	})

	t.Run("returns message for dead defender", func(t *testing.T) {
		// Arrange
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(100, 5, 5)
		defender.Stats.Health = 0

		// Act
		result := AttackWithModifiers(attacker, defender, false)

		// Assert
		assert.Equal(t, 0, result.Damage)
		assert.Contains(t, result.Message, "already dead")
	})
}

func TestAttackWithModifiers_KillWithDefending(t *testing.T) {
	t.Run("kill message includes blocked when defending", func(t *testing.T) {
		// Arrange
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 50, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(5, 5, 4)

		// Act
		result := AttackWithModifiers(attacker, defender, true)

		// Assert
		assert.True(t, result.DefenderDied)
		assert.True(t, result.WasBlocked)
		assert.Contains(t, result.Message, "blocked")
		assert.Contains(t, result.Message, "killing")
	})
}

func TestExecuteCombatAction_FleeAction(t *testing.T) {
	t.Run("flee action returns flee message", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		action := NewCombatAction(CombatActionFlee, player)

		// Act
		result := ExecuteCombatAction(action, cs)

		// Assert
		assert.Contains(t, result.Message, "flee")
	})
}

func TestExecuteCombatAction_UseItem(t *testing.T) {
	t.Run("use item action with invalid item returns failure message", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		item := NewEntity(2, EntityTypeItem, "Potion")
		action := NewCombatAction(CombatActionUseItem, player).WithItem(item)

		// Act
		result := ExecuteCombatAction(action, cs)

		// Assert
		assert.Contains(t, result.Message, "failed")
	})
}

func TestExecuteCombatAction_AttackWithoutTarget(t *testing.T) {
	t.Run("attack action without target returns no target message", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		action := NewCombatAction(CombatActionAttack, player) // No target

		// Act
		result := ExecuteCombatAction(action, cs)

		// Assert
		assert.Contains(t, result.Message, "no target")
	})
}

func TestExecuteCombatAction_UnknownAction(t *testing.T) {
	t.Run("unknown action type returns does nothing message", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		action := &CombatAction{
			Type:  CombatActionType(999), // Unknown type
			Actor: player,
		}

		// Act
		result := ExecuteCombatAction(action, cs)

		// Assert
		assert.Contains(t, result.Message, "does nothing")
	})
}

func TestCalculateDamageWithModifiers_MinimumDamage(t *testing.T) {
	t.Run("defending reduces damage to minimum of 1", func(t *testing.T) {
		// Arrange - High defense attacker vs very high defense defender
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 5, 5)
		defender := NewEntity(2, EntityTypeEnemy, "Tank").WithStats(100, 5, 100)

		// Act - defending should halve already-minimum damage
		damage := CalculateDamageWithModifiers(attacker, defender, true)

		// Assert - minimum damage is 1
		assert.Equal(t, 1, damage)
	})
}

func TestCalculateFleeChance_EdgeCases(t *testing.T) {
	t.Run("returns capped 90% for very fast player", func(t *testing.T) {
		// Arrange
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 100)
		slowEnemy := NewEntity(2, EntityTypeEnemy, "Slow").WithStats(50, 5, 0)

		// Act
		chance := CalculateFleeChance(player, []*Entity{slowEnemy})

		// Assert - capped at 90
		assert.Equal(t, 90, chance)
	})

	t.Run("returns capped 10% for very slow player", func(t *testing.T) {
		// Arrange
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 0)
		fastEnemy := NewEntity(2, EntityTypeEnemy, "Fast").WithStats(50, 5, 100)

		// Act
		chance := CalculateFleeChance(player, []*Entity{fastEnemy})

		// Assert - capped at 10
		assert.Equal(t, 10, chance)
	})

	t.Run("handles nil enemy stats gracefully", func(t *testing.T) {
		// Arrange
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 10)
		enemy := NewEntity(2, EntityTypeEnemy, "Ghost") // No stats

		// Act
		chance := CalculateFleeChance(player, []*Entity{enemy})

		// Assert - should not panic, enemy with nil stats contributes 0 to average
		assert.Greater(t, chance, 0)
	})

	t.Run("handles empty enemy list", func(t *testing.T) {
		// Arrange
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 10)

		// Act
		chance := CalculateFleeChance(player, []*Entity{})

		// Assert - base 50% + player speed * 5 = 50 + 10*5 = 100, capped at 90
		assert.Equal(t, 90, chance)
	})

	t.Run("handles nil player stats", func(t *testing.T) {
		// Arrange
		player := NewEntity(1, EntityTypePlayer, "Hero") // No stats
		enemy := NewEntity(2, EntityTypeEnemy, "Goblin").WithStats(50, 5, 5)

		// Act
		chance := CalculateFleeChance(player, []*Entity{enemy})

		// Assert
		assert.Equal(t, 0, chance)
	})
}

func TestCombatState_AdvancePhase_EnemyTurn(t *testing.T) {
	t.Run("enemy turn advances to execution", func(t *testing.T) {
		// Arrange
		cs := NewCombatState()
		cs.Phase = CombatPhaseEnemyTurn

		// Act
		cs.AdvancePhase()

		// Assert
		assert.Equal(t, CombatPhaseExecution, cs.Phase)
	})
}

// Edge case tests for combat damage calculations
func TestCalculateDamage_BoundaryConditions(t *testing.T) {
	t.Run("zero attack still deals minimum damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Weak").WithFullStats(100, 0, 0, 0)
		defender := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(100, 0, 0)
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 1, damage) // Minimum damage is 1
	})

	t.Run("very high defense still allows minimum damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 0)
		defender := NewEntity(2, EntityTypeEnemy, "Tank").WithStats(100, 0, 1000)
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 1, damage)
	})

	t.Run("equal attack and defense deals some damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 0)
		defender := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(100, 0, 10)
		// 10 + 10/2 - 10/2 = 10
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 10, damage)
	})

	t.Run("large strength bonus increases damage", func(t *testing.T) {
		attacker := NewEntity(1, EntityTypePlayer, "Strong").WithFullStats(100, 10, 0, 100)
		defender := NewEntity(2, EntityTypeEnemy, "Enemy").WithStats(100, 0, 0)
		// 10 + 100/2 - 0 = 60
		damage := CalculateDamage(attacker, defender)
		assert.Equal(t, 60, damage)
	})
}

// Edge case tests for CombatState operations
func TestCombatState_EdgeCases(t *testing.T) {
	t.Run("StartCombat with nil participants", func(t *testing.T) {
		cs := NewCombatState()
		cs.StartCombat([]*Entity{nil, nil})
		assert.Len(t, cs.Combatants, 0)
	})

	t.Run("StartCombat with dead participants", func(t *testing.T) {
		cs := NewCombatState()
		dead := NewEntity(1, EntityTypeEnemy, "Dead").WithStats(100, 10, 5)
		dead.Stats.Health = 0
		alive := NewEntity(2, EntityTypePlayer, "Alive").WithStats(100, 10, 5)
		cs.StartCombat([]*Entity{dead, alive})
		assert.Len(t, cs.Combatants, 1)
		assert.Equal(t, alive, cs.Combatants[0])
	})

	t.Run("GetRecentMessages with count larger than messages", func(t *testing.T) {
		cs := NewCombatState()
		cs.AddMessage("Message 1")
		cs.AddMessage("Message 2")
		messages := cs.GetRecentMessages(10)
		assert.Len(t, messages, 2)
	})

	t.Run("GetRecentMessages with zero count", func(t *testing.T) {
		cs := NewCombatState()
		cs.AddMessage("Message 1")
		messages := cs.GetRecentMessages(0)
		assert.Len(t, messages, 0)
	})

	t.Run("AddMessage respects 50 message limit", func(t *testing.T) {
		cs := NewCombatState()
		for i := 0; i < 60; i++ {
			cs.AddMessage(Itoa(i))
		}
		assert.Len(t, cs.Messages, 50)
		// First message should be "10" (first 10 were trimmed)
		assert.Equal(t, "10", cs.Messages[0])
	})

	t.Run("RemoveCombatant for non-existent combatant", func(t *testing.T) {
		cs := NewCombatState()
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		cs.StartCombat([]*Entity{player})
		cs.RemoveCombatant(999) // Should not panic
		assert.Len(t, cs.Combatants, 1)
	})

	t.Run("CheckCombatEnd with nil player", func(t *testing.T) {
		cs := NewCombatState()
		enemy := NewEntity(1, EntityTypeEnemy, "Enemy").WithStats(100, 10, 5)
		cs.StartCombat([]*Entity{enemy})
		ended := cs.CheckCombatEnd(nil)
		assert.True(t, ended)
		assert.Equal(t, CombatPhaseDefeat, cs.Phase)
	})

	t.Run("IsActive returns false for terminal phases", func(t *testing.T) {
		cs := NewCombatState()

		cs.Phase = CombatPhaseNone
		assert.False(t, cs.IsActive())

		cs.Phase = CombatPhaseVictory
		assert.False(t, cs.IsActive())

		cs.Phase = CombatPhaseDefeat
		assert.False(t, cs.IsActive())

		cs.Phase = CombatPhaseFlee
		assert.False(t, cs.IsActive())
	})

	t.Run("IsActive returns true for active phases", func(t *testing.T) {
		cs := NewCombatState()

		cs.Phase = CombatPhasePlayerTurn
		assert.True(t, cs.IsActive())

		cs.Phase = CombatPhaseEnemyTurn
		assert.True(t, cs.IsActive())

		cs.Phase = CombatPhaseExecution
		assert.True(t, cs.IsActive())
	})

	t.Run("GetLivingEnemies filters dead enemies", func(t *testing.T) {
		cs := NewCombatState()
		alive := NewEntity(1, EntityTypeEnemy, "Alive").WithStats(100, 10, 5)
		dead := NewEntity(2, EntityTypeEnemy, "Dead").WithStats(100, 10, 5)
		dead.Stats.Health = 0
		cs.Combatants = []*Entity{alive, dead}
		living := cs.GetLivingEnemies()
		assert.Len(t, living, 1)
		assert.Equal(t, alive, living[0])
	})

	t.Run("GetLivingEnemies excludes non-enemy types", func(t *testing.T) {
		cs := NewCombatState()
		enemy := NewEntity(1, EntityTypeEnemy, "Enemy").WithStats(100, 10, 5)
		player := NewEntity(2, EntityTypePlayer, "Player").WithStats(100, 10, 5)
		cs.Combatants = []*Entity{enemy, player}
		living := cs.GetLivingEnemies()
		assert.Len(t, living, 1)
	})

	t.Run("ClearDefending resets all defending flags", func(t *testing.T) {
		cs := NewCombatState()
		cs.SetDefending(1)
		cs.SetDefending(2)
		assert.True(t, cs.IsDefending(1))
		assert.True(t, cs.IsDefending(2))
		cs.ClearDefending()
		assert.False(t, cs.IsDefending(1))
		assert.False(t, cs.IsDefending(2))
	})
}

// Edge case tests for ExecuteCombatAction
func TestExecuteCombatAction_EdgeCases(t *testing.T) {
	t.Run("nil action returns invalid message", func(t *testing.T) {
		result := ExecuteCombatAction(nil, NewCombatState())
		assert.Contains(t, result.Message, "Invalid")
	})

	t.Run("action with nil actor returns invalid message", func(t *testing.T) {
		action := &CombatAction{Type: CombatActionAttack, Actor: nil}
		result := ExecuteCombatAction(action, NewCombatState())
		assert.Contains(t, result.Message, "Invalid")
	})

	t.Run("defend action without combat state", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		action := NewCombatAction(CombatActionDefend, player)
		result := ExecuteCombatAction(action, nil)
		assert.Contains(t, result.Message, "defensive stance")
	})

	t.Run("wait action returns wait message", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithStats(100, 10, 5)
		action := NewCombatAction(CombatActionWait, player)
		result := ExecuteCombatAction(action, NewCombatState())
		assert.Contains(t, result.Message, "waits")
	})

	t.Run("use item with valid consumable", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").
			WithStats(100, 10, 5).
			WithInventory(10)
		player.Stats.Health = 50

		potion := NewEntity(2, EntityTypeItem, "Health Potion").
			WithConsumable(ItemEffect{HealAmount: 25})
		player.Inventory.AddItem(potion)

		action := NewCombatAction(CombatActionUseItem, player).WithItem(potion)
		result := ExecuteCombatAction(action, NewCombatState())
		assert.Contains(t, result.Message, "uses Health Potion")
		assert.Equal(t, 75, player.Stats.Health)
	})
}

// Edge case tests for TotalExperienceForCombat
func TestTotalExperienceForCombat_EdgeCases(t *testing.T) {
	t.Run("empty enemy list returns zero", func(t *testing.T) {
		xp := TotalExperienceForCombat([]*Entity{})
		assert.Equal(t, 0, xp)
	})

	t.Run("single enemy returns correct XP", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)
		xp := TotalExperienceForCombat([]*Entity{enemy})
		assert.Equal(t, 22, xp) // 10*1 + 8 + 4
	})

	t.Run("multiple enemies sums XP correctly", func(t *testing.T) {
		enemy1 := NewEntity(1, EntityTypeEnemy, "Goblin").WithStats(50, 8, 4)
		enemy2 := NewEntity(2, EntityTypeEnemy, "Orc").WithStats(80, 12, 6)
		xp := TotalExperienceForCombat([]*Entity{enemy1, enemy2})
		assert.Equal(t, 50, xp) // 22 + 28 (10*1 + 12 + 6)
	})
}

// Edge case tests for CombatPhase.String
func TestCombatPhase_String_EdgeCases(t *testing.T) {
	t.Run("unknown phase returns Unknown", func(t *testing.T) {
		unknownPhase := CombatPhase(999)
		assert.Equal(t, "Unknown", unknownPhase.String())
	})
}

// Edge case tests for Itoa
func TestItoa_EdgeCases(t *testing.T) {
	t.Run("single digit numbers", func(t *testing.T) {
		assert.Equal(t, "0", Itoa(0))
		assert.Equal(t, "1", Itoa(1))
		assert.Equal(t, "9", Itoa(9))
	})

	t.Run("negative single digit", func(t *testing.T) {
		assert.Equal(t, "-1", Itoa(-1))
		assert.Equal(t, "-9", Itoa(-9))
	})

	t.Run("large numbers", func(t *testing.T) {
		assert.Equal(t, "1000000", Itoa(1000000))
		assert.Equal(t, "-1000000", Itoa(-1000000))
	})

	t.Run("boundary values", func(t *testing.T) {
		assert.Equal(t, "10", Itoa(10))
		assert.Equal(t, "100", Itoa(100))
		assert.Equal(t, "-10", Itoa(-10))
	})
}
