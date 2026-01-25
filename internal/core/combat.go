package core

// CombatResult represents the outcome of a combat interaction.
type CombatResult struct {
	Attacker     *Entity
	Defender     *Entity
	Damage       int
	DefenderDied bool
	Message      string
}

// CalculateDamage computes damage dealt from attacker to defender.
// Uses the formula: damage = max(1, attack - defense/2)
// Includes equipment bonuses when available.
func CalculateDamage(attacker, defender *Entity) int {
	if attacker.Stats == nil || defender.Stats == nil {
		return 0
	}

	// Use total attack and defense (includes equipment bonuses)
	attack := attacker.GetTotalAttack()
	defense := defender.GetTotalDefense()

	damage := attack - defense/2
	if damage < 1 {
		damage = 1 // Minimum damage
	}
	return damage
}

// Attack performs a combat interaction between attacker and defender.
// Returns the result of the combat.
func Attack(attacker, defender *Entity) CombatResult {
	result := CombatResult{
		Attacker: attacker,
		Defender: defender,
	}

	if attacker.Stats == nil || defender.Stats == nil {
		result.Message = "Invalid combat participants"
		return result
	}

	if !attacker.IsAlive() {
		result.Message = attacker.Name + " cannot attack (dead)"
		return result
	}

	if !defender.IsAlive() {
		result.Message = defender.Name + " is already dead"
		return result
	}

	result.Damage = CalculateDamage(attacker, defender)
	defender.TakeDamage(result.Damage)

	if !defender.IsAlive() {
		result.DefenderDied = true
		result.Message = attacker.Name + " attacks " + defender.Name + " for " +
			Itoa(result.Damage) + " damage, killing them!"
	} else {
		result.Message = attacker.Name + " attacks " + defender.Name + " for " +
			Itoa(result.Damage) + " damage (" + Itoa(defender.Stats.Health) + " HP remaining)"
	}

	return result
}

// ExperienceForKill calculates experience gained for killing an entity.
// Base formula: 10 * enemy level + enemy attack + enemy defense
func ExperienceForKill(enemy *Entity) int {
	if enemy.Stats == nil {
		return 10
	}

	level := 1
	if enemy.Experience != nil {
		level = enemy.Experience.Level
	}

	return 10*level + enemy.Stats.Attack + enemy.Stats.Defense
}

// Itoa is a simple integer to string converter
func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	if negative {
		digits = append([]byte{'-'}, digits...)
	}

	return string(digits)
}
