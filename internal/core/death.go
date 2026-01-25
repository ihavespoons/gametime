package core

import "math/rand"

// DeathType represents how an entity died.
type DeathType int

const (
	// DeathTypeCombat is death from combat damage.
	DeathTypeCombat DeathType = iota
	// DeathTypeTrap is death from a trap.
	DeathTypeTrap
	// DeathTypeEnvironment is death from environmental hazards.
	DeathTypeEnvironment
	// DeathTypeStarvation is death from lack of food/resources.
	DeathTypeStarvation
)

// String returns a human-readable name for the death type.
func (d DeathType) String() string {
	switch d {
	case DeathTypeCombat:
		return "Combat"
	case DeathTypeTrap:
		return "Trap"
	case DeathTypeEnvironment:
		return "Environment"
	case DeathTypeStarvation:
		return "Starvation"
	default:
		return "Unknown"
	}
}

// DeathEvent represents the death of an entity.
type DeathEvent struct {
	Entity    *Entity
	DeathType DeathType
	Killer    *Entity // nil if not killed by another entity
	X, Y      int     // Position where the entity died
}

// NewDeathEvent creates a new death event.
func NewDeathEvent(entity *Entity, deathType DeathType, killer *Entity) *DeathEvent {
	x, y := 0, 0
	if entity != nil && entity.Position != nil {
		x = entity.Position.X
		y = entity.Position.Y
	}
	return &DeathEvent{
		Entity:    entity,
		DeathType: deathType,
		Killer:    killer,
		X:         x,
		Y:         y,
	}
}

// RespawnConfig configures respawn behavior for enemies.
type RespawnConfig struct {
	Enabled              bool    // Whether respawning is enabled
	MinRespawnTurns      int     // Minimum turns before respawn
	MaxRespawnTurns      int     // Maximum turns before respawn
	MaxRespawnAttempts   int     // Max attempts to find valid spawn position
	RespawnChance        float64 // Chance per eligible respawn (0-1)
	MaxActiveEnemies     int     // Maximum number of active enemies on the level
	MinPlayerDistance    int     // Minimum distance from player for respawn
	RespawnNearOriginal  bool    // If true, prefer spawning near original death location
	RespawnRadius        int     // Radius around original location for respawn
}

// DefaultRespawnConfig returns a default respawn configuration.
func DefaultRespawnConfig() RespawnConfig {
	return RespawnConfig{
		Enabled:              true,
		MinRespawnTurns:      20,
		MaxRespawnTurns:      50,
		MaxRespawnAttempts:   10,
		RespawnChance:        0.5, // 50% chance per respawn check
		MaxActiveEnemies:     20,
		MinPlayerDistance:    5,
		RespawnNearOriginal:  true,
		RespawnRadius:        5,
	}
}

// RespawnEntry tracks a pending respawn.
type RespawnEntry struct {
	EnemyType     EnemyType
	OriginalX     int
	OriginalY     int
	RespawnAtTurn int
	Attempts      int
}

// RespawnManager manages enemy respawning.
type RespawnManager struct {
	Config          RespawnConfig
	PendingRespawns []*RespawnEntry
	CurrentTurn     int
	rng             *rand.Rand
}

// NewRespawnManager creates a new respawn manager.
func NewRespawnManager(config RespawnConfig, rng *rand.Rand) *RespawnManager {
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}
	return &RespawnManager{
		Config:          config,
		PendingRespawns: make([]*RespawnEntry, 0),
		CurrentTurn:     0,
		rng:             rng,
	}
}

// QueueRespawn adds an enemy to the respawn queue.
func (rm *RespawnManager) QueueRespawn(enemyType EnemyType, x, y int) {
	if !rm.Config.Enabled {
		return
	}

	respawnDelay := rm.Config.MinRespawnTurns
	if rm.Config.MaxRespawnTurns > rm.Config.MinRespawnTurns {
		respawnDelay += rm.rng.Intn(rm.Config.MaxRespawnTurns - rm.Config.MinRespawnTurns)
	}

	entry := &RespawnEntry{
		EnemyType:     enemyType,
		OriginalX:     x,
		OriginalY:     y,
		RespawnAtTurn: rm.CurrentTurn + respawnDelay,
		Attempts:      0,
	}

	rm.PendingRespawns = append(rm.PendingRespawns, entry)
}

// QueueRespawnFromEntity adds an enemy respawn based on a death event.
func (rm *RespawnManager) QueueRespawnFromEntity(event *DeathEvent) {
	if event == nil || event.Entity == nil {
		return
	}
	if event.Entity.Type != EntityTypeEnemy {
		return
	}

	// Determine enemy type from name
	enemyType := GetEnemyTypeFromName(event.Entity.Name)
	rm.QueueRespawn(enemyType, event.X, event.Y)
}

// GetEnemyTypeFromName returns the enemy type for a given name.
func GetEnemyTypeFromName(name string) EnemyType {
	for enemyType, def := range EnemyDefinitions {
		if def.Name == name {
			return enemyType
		}
	}
	return EnemyTypeGoblin // Default fallback
}

// ProcessRespawns checks and executes pending respawns.
// Returns a list of spawn points for enemies that should respawn.
// The caller is responsible for actually creating the entities.
func (rm *RespawnManager) ProcessRespawns(
	playerX, playerY int,
	currentEnemyCount int,
	isValidSpawn func(x, y int) bool,
) []SpawnPoint {
	if !rm.Config.Enabled {
		return nil
	}

	var spawns []SpawnPoint
	var remaining []*RespawnEntry

	for _, entry := range rm.PendingRespawns {
		// Not ready yet
		if entry.RespawnAtTurn > rm.CurrentTurn {
			remaining = append(remaining, entry)
			continue
		}

		// Check if we're at max enemies
		if currentEnemyCount+len(spawns) >= rm.Config.MaxActiveEnemies {
			remaining = append(remaining, entry)
			continue
		}

		// Chance-based respawn
		if rm.rng.Float64() > rm.Config.RespawnChance {
			entry.Attempts++
			if entry.Attempts < rm.Config.MaxRespawnAttempts {
				// Delay the respawn and try again later
				entry.RespawnAtTurn = rm.CurrentTurn + rm.Config.MinRespawnTurns/2
				remaining = append(remaining, entry)
			}
			continue
		}

		// Find a spawn position
		spawnX, spawnY, found := rm.findSpawnPosition(entry, playerX, playerY, isValidSpawn)
		if !found {
			entry.Attempts++
			if entry.Attempts < rm.Config.MaxRespawnAttempts {
				remaining = append(remaining, entry)
			}
			continue
		}

		// Create spawn point
		spawns = append(spawns, SpawnPoint{
			X:         spawnX,
			Y:         spawnY,
			EnemyType: entry.EnemyType,
		})
	}

	rm.PendingRespawns = remaining
	return spawns
}

// findSpawnPosition finds a valid spawn position for a respawning enemy.
func (rm *RespawnManager) findSpawnPosition(
	entry *RespawnEntry,
	playerX, playerY int,
	isValidSpawn func(x, y int) bool,
) (int, int, bool) {
	// Try to spawn near original position if configured
	if rm.Config.RespawnNearOriginal {
		for i := 0; i < rm.Config.MaxRespawnAttempts; i++ {
			offsetX := rm.rng.Intn(rm.Config.RespawnRadius*2+1) - rm.Config.RespawnRadius
			offsetY := rm.rng.Intn(rm.Config.RespawnRadius*2+1) - rm.Config.RespawnRadius

			x := entry.OriginalX + offsetX
			y := entry.OriginalY + offsetY

			// Check distance from player
			if ManhattanDist(x, y, playerX, playerY) < rm.Config.MinPlayerDistance {
				continue
			}

			// Check if position is valid
			if isValidSpawn != nil && !isValidSpawn(x, y) {
				continue
			}

			return x, y, true
		}
	}

	return 0, 0, false
}

// AdvanceTurn increments the turn counter.
func (rm *RespawnManager) AdvanceTurn() {
	rm.CurrentTurn++
}

// SetTurn sets the current turn number.
func (rm *RespawnManager) SetTurn(turn int) {
	rm.CurrentTurn = turn
}

// PendingCount returns the number of pending respawns.
func (rm *RespawnManager) PendingCount() int {
	return len(rm.PendingRespawns)
}

// Clear removes all pending respawns.
func (rm *RespawnManager) Clear() {
	rm.PendingRespawns = make([]*RespawnEntry, 0)
}

// HandleEnemyDeath processes an enemy death and returns a death event.
// This is a helper function to standardize enemy death handling.
func HandleEnemyDeath(enemy *Entity, killer *Entity) *DeathEvent {
	if enemy == nil {
		return nil
	}
	return NewDeathEvent(enemy, DeathTypeCombat, killer)
}

// HandlePlayerDeath processes player death and returns a death event.
func HandlePlayerDeath(player *Entity, killer *Entity) *DeathEvent {
	if player == nil {
		return nil
	}
	return NewDeathEvent(player, DeathTypeCombat, killer)
}

// DropLootOnDeath determines what loot to drop when an entity dies.
// Returns a list of item types to drop.
func DropLootOnDeath(entity *Entity, rng *rand.Rand) []ItemType {
	if entity == nil || entity.Type != EntityTypeEnemy {
		return nil
	}

	enemyType := GetEnemyTypeFromName(entity.Name)
	table := DefaultEnemyLoot(enemyType)

	// Check if any drop occurs at all
	if rng.Float64() > table.DropChance {
		return nil
	}

	// Calculate total weight for weighted selection
	totalWeight := 0
	for _, entry := range table.Entries {
		totalWeight += entry.Weight
	}

	if totalWeight == 0 {
		return nil
	}

	// Select a random entry based on weight
	var drops []ItemType
	roll := rng.Intn(totalWeight)
	cumulative := 0

	for _, entry := range table.Entries {
		cumulative += entry.Weight
		if roll < cumulative {
			// Determine quantity
			quantity := entry.MinCount
			if entry.MaxCount > entry.MinCount {
				quantity += rng.Intn(entry.MaxCount - entry.MinCount + 1)
			}
			for i := 0; i < quantity; i++ {
				drops = append(drops, entry.ItemType)
			}
			break
		}
	}

	return drops
}

// DeathHandler provides a callback-based interface for handling deaths.
type DeathHandler struct {
	OnEnemyDeath  func(event *DeathEvent)
	OnPlayerDeath func(event *DeathEvent)
}

// NewDeathHandler creates a new death handler with empty callbacks.
func NewDeathHandler() *DeathHandler {
	return &DeathHandler{
		OnEnemyDeath:  func(event *DeathEvent) {},
		OnPlayerDeath: func(event *DeathEvent) {},
	}
}

// HandleDeath processes a death and calls the appropriate callback.
func (dh *DeathHandler) HandleDeath(event *DeathEvent) {
	if event == nil || event.Entity == nil {
		return
	}

	switch event.Entity.Type {
	case EntityTypeEnemy:
		if dh.OnEnemyDeath != nil {
			dh.OnEnemyDeath(event)
		}
	case EntityTypePlayer:
		if dh.OnPlayerDeath != nil {
			dh.OnPlayerDeath(event)
		}
	}
}
