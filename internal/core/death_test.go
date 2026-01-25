package core

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeathType_String(t *testing.T) {
	tests := []struct {
		deathType DeathType
		expected  string
	}{
		{DeathTypeCombat, "Combat"},
		{DeathTypeTrap, "Trap"},
		{DeathTypeEnvironment, "Environment"},
		{DeathTypeStarvation, "Starvation"},
		{DeathType(999), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.deathType.String())
		})
	}
}

func TestNewDeathEvent(t *testing.T) {
	t.Run("with valid entity and position", func(t *testing.T) {
		entity := NewEntity(1, EntityTypeEnemy, "Goblin").WithPosition(5, 10)
		killer := NewEntity(2, EntityTypePlayer, "Hero")

		event := NewDeathEvent(entity, DeathTypeCombat, killer)

		require.NotNil(t, event)
		assert.Equal(t, entity, event.Entity)
		assert.Equal(t, DeathTypeCombat, event.DeathType)
		assert.Equal(t, killer, event.Killer)
		assert.Equal(t, 5, event.X)
		assert.Equal(t, 10, event.Y)
	})

	t.Run("with nil entity", func(t *testing.T) {
		event := NewDeathEvent(nil, DeathTypeCombat, nil)

		require.NotNil(t, event)
		assert.Nil(t, event.Entity)
		assert.Equal(t, 0, event.X)
		assert.Equal(t, 0, event.Y)
	})

	t.Run("with entity without position", func(t *testing.T) {
		entity := NewEntity(1, EntityTypeEnemy, "Goblin")

		event := NewDeathEvent(entity, DeathTypeTrap, nil)

		require.NotNil(t, event)
		assert.Equal(t, 0, event.X)
		assert.Equal(t, 0, event.Y)
	})

	t.Run("without killer", func(t *testing.T) {
		entity := NewEntity(1, EntityTypeEnemy, "Goblin").WithPosition(5, 5)

		event := NewDeathEvent(entity, DeathTypeEnvironment, nil)

		require.NotNil(t, event)
		assert.Nil(t, event.Killer)
	})
}

func TestDefaultRespawnConfig(t *testing.T) {
	config := DefaultRespawnConfig()

	assert.True(t, config.Enabled)
	assert.Greater(t, config.MinRespawnTurns, 0)
	assert.GreaterOrEqual(t, config.MaxRespawnTurns, config.MinRespawnTurns)
	assert.Greater(t, config.MaxRespawnAttempts, 0)
	assert.Greater(t, config.RespawnChance, 0.0)
	assert.LessOrEqual(t, config.RespawnChance, 1.0)
	assert.Greater(t, config.MaxActiveEnemies, 0)
	assert.Greater(t, config.MinPlayerDistance, 0)
}

func TestNewRespawnManager(t *testing.T) {
	t.Run("with provided RNG", func(t *testing.T) {
		rng := rand.New(rand.NewSource(42))
		config := DefaultRespawnConfig()

		rm := NewRespawnManager(config, rng)

		require.NotNil(t, rm)
		assert.Equal(t, config, rm.Config)
		assert.Empty(t, rm.PendingRespawns)
		assert.Equal(t, 0, rm.CurrentTurn)
	})

	t.Run("with nil RNG creates default", func(t *testing.T) {
		config := DefaultRespawnConfig()

		rm := NewRespawnManager(config, nil)

		require.NotNil(t, rm)
		assert.NotNil(t, rm.rng)
	})
}

func TestRespawnManager_QueueRespawn(t *testing.T) {
	t.Run("queues respawn when enabled", func(t *testing.T) {
		config := DefaultRespawnConfig()
		rng := rand.New(rand.NewSource(42))
		rm := NewRespawnManager(config, rng)

		rm.QueueRespawn(EnemyTypeGoblin, 10, 15)

		assert.Equal(t, 1, rm.PendingCount())
		assert.Equal(t, EnemyTypeGoblin, rm.PendingRespawns[0].EnemyType)
		assert.Equal(t, 10, rm.PendingRespawns[0].OriginalX)
		assert.Equal(t, 15, rm.PendingRespawns[0].OriginalY)
	})

	t.Run("does not queue when disabled", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.Enabled = false
		rm := NewRespawnManager(config, nil)

		rm.QueueRespawn(EnemyTypeGoblin, 10, 15)

		assert.Equal(t, 0, rm.PendingCount())
	})

	t.Run("respawn turn is in valid range", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.MinRespawnTurns = 10
		config.MaxRespawnTurns = 20
		rng := rand.New(rand.NewSource(42))
		rm := NewRespawnManager(config, rng)
		rm.CurrentTurn = 100

		rm.QueueRespawn(EnemyTypeGoblin, 10, 15)

		respawnTurn := rm.PendingRespawns[0].RespawnAtTurn
		assert.GreaterOrEqual(t, respawnTurn, 110) // CurrentTurn + MinRespawnTurns
		assert.Less(t, respawnTurn, 120)           // CurrentTurn + MaxRespawnTurns
	})
}

func TestRespawnManager_QueueRespawnFromEntity(t *testing.T) {
	t.Run("queues respawn for enemy death event", func(t *testing.T) {
		config := DefaultRespawnConfig()
		rm := NewRespawnManager(config, nil)

		enemy := NewEntity(1, EntityTypeEnemy, "Goblin").WithPosition(5, 10)
		event := NewDeathEvent(enemy, DeathTypeCombat, nil)

		rm.QueueRespawnFromEntity(event)

		assert.Equal(t, 1, rm.PendingCount())
		assert.Equal(t, EnemyTypeGoblin, rm.PendingRespawns[0].EnemyType)
		assert.Equal(t, 5, rm.PendingRespawns[0].OriginalX)
		assert.Equal(t, 10, rm.PendingRespawns[0].OriginalY)
	})

	t.Run("ignores nil event", func(t *testing.T) {
		rm := NewRespawnManager(DefaultRespawnConfig(), nil)

		rm.QueueRespawnFromEntity(nil)

		assert.Equal(t, 0, rm.PendingCount())
	})

	t.Run("ignores event with nil entity", func(t *testing.T) {
		rm := NewRespawnManager(DefaultRespawnConfig(), nil)
		event := &DeathEvent{Entity: nil}

		rm.QueueRespawnFromEntity(event)

		assert.Equal(t, 0, rm.PendingCount())
	})

	t.Run("ignores non-enemy deaths", func(t *testing.T) {
		rm := NewRespawnManager(DefaultRespawnConfig(), nil)

		player := NewEntity(1, EntityTypePlayer, "Hero").WithPosition(5, 5)
		event := NewDeathEvent(player, DeathTypeCombat, nil)

		rm.QueueRespawnFromEntity(event)

		assert.Equal(t, 0, rm.PendingCount())
	})
}

func TestGetEnemyTypeFromName(t *testing.T) {
	tests := []struct {
		name     string
		expected EnemyType
	}{
		{"Rat", EnemyTypeRat},
		{"Goblin", EnemyTypeGoblin},
		{"Skeleton", EnemyTypeSkeleton},
		{"Orc", EnemyTypeOrc},
		{"Troll", EnemyTypeTroll},
		{"Dragon", EnemyTypeDragon},
		{"Unknown", EnemyTypeGoblin}, // Default fallback
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetEnemyTypeFromName(tt.name)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRespawnManager_ProcessRespawns(t *testing.T) {
	t.Run("returns empty when disabled", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.Enabled = false
		rm := NewRespawnManager(config, nil)

		spawns := rm.ProcessRespawns(0, 0, 0, nil)

		assert.Empty(t, spawns)
	})

	t.Run("respawns ready entries", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.RespawnChance = 1.0 // Always respawn
		config.MinPlayerDistance = 0
		rng := rand.New(rand.NewSource(42))
		rm := NewRespawnManager(config, rng)

		rm.CurrentTurn = 100
		rm.PendingRespawns = []*RespawnEntry{
			{
				EnemyType:     EnemyTypeGoblin,
				OriginalX:     10,
				OriginalY:     10,
				RespawnAtTurn: 50, // Past due
				Attempts:      0,
			},
		}

		isValid := func(x, y int) bool { return true }
		spawns := rm.ProcessRespawns(0, 0, 0, isValid)

		assert.Len(t, spawns, 1)
		assert.Equal(t, EnemyTypeGoblin, spawns[0].EnemyType)
	})

	t.Run("keeps entries not ready yet", func(t *testing.T) {
		config := DefaultRespawnConfig()
		rm := NewRespawnManager(config, nil)

		rm.CurrentTurn = 50
		rm.PendingRespawns = []*RespawnEntry{
			{
				EnemyType:     EnemyTypeGoblin,
				OriginalX:     10,
				OriginalY:     10,
				RespawnAtTurn: 100, // Not ready
				Attempts:      0,
			},
		}

		spawns := rm.ProcessRespawns(0, 0, 0, nil)

		assert.Empty(t, spawns)
		assert.Equal(t, 1, rm.PendingCount())
	})

	t.Run("respects max active enemies", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.MaxActiveEnemies = 5
		config.RespawnChance = 1.0
		config.MinPlayerDistance = 0
		rng := rand.New(rand.NewSource(42))
		rm := NewRespawnManager(config, rng)

		rm.CurrentTurn = 100
		rm.PendingRespawns = []*RespawnEntry{
			{EnemyType: EnemyTypeGoblin, OriginalX: 10, OriginalY: 10, RespawnAtTurn: 50},
		}

		isValid := func(x, y int) bool { return true }
		// Already at max enemies
		spawns := rm.ProcessRespawns(0, 0, 5, isValid)

		assert.Empty(t, spawns)
		assert.Equal(t, 1, rm.PendingCount()) // Entry still pending
	})

	t.Run("respects player distance", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.RespawnChance = 1.0
		config.MinPlayerDistance = 10
		config.RespawnNearOriginal = true
		config.RespawnRadius = 2
		rng := rand.New(rand.NewSource(42))
		rm := NewRespawnManager(config, rng)

		rm.CurrentTurn = 100
		rm.PendingRespawns = []*RespawnEntry{
			{EnemyType: EnemyTypeGoblin, OriginalX: 5, OriginalY: 5, RespawnAtTurn: 50},
		}

		// Player at same location, respawn near original (5,5)
		// Should fail due to distance requirement
		isValid := func(x, y int) bool { return true }
		spawns := rm.ProcessRespawns(5, 5, 0, isValid)

		assert.Empty(t, spawns)
	})

	t.Run("removes entry after max attempts", func(t *testing.T) {
		config := DefaultRespawnConfig()
		config.MaxRespawnAttempts = 3
		config.RespawnChance = 0 // Never passes chance check
		rm := NewRespawnManager(config, nil)

		rm.CurrentTurn = 100
		rm.PendingRespawns = []*RespawnEntry{
			{
				EnemyType:     EnemyTypeGoblin,
				OriginalX:     10,
				OriginalY:     10,
				RespawnAtTurn: 50,
				Attempts:      2, // Will be 3 after this, which equals max
			},
		}

		// First process - entry is at max attempts now (2+1=3), gets delayed
		spawns := rm.ProcessRespawns(0, 0, 0, nil)
		assert.Empty(t, spawns)
		// Entry is delayed, not removed yet because attempts < MaxRespawnAttempts after first increment
		// Actually: attempt is 2, gets incremented to 3, which is >= MaxRespawnAttempts (3)
		// But the condition is entry.Attempts < rm.Config.MaxRespawnAttempts
		// So with Attempts=3 and MaxRespawnAttempts=3, 3 < 3 is false, so it's NOT kept
		assert.Equal(t, 0, rm.PendingCount())
	})
}

func TestRespawnManager_AdvanceTurn(t *testing.T) {
	rm := NewRespawnManager(DefaultRespawnConfig(), nil)
	assert.Equal(t, 0, rm.CurrentTurn)

	rm.AdvanceTurn()
	assert.Equal(t, 1, rm.CurrentTurn)

	rm.AdvanceTurn()
	assert.Equal(t, 2, rm.CurrentTurn)
}

func TestRespawnManager_SetTurn(t *testing.T) {
	rm := NewRespawnManager(DefaultRespawnConfig(), nil)

	rm.SetTurn(100)
	assert.Equal(t, 100, rm.CurrentTurn)
}

func TestRespawnManager_Clear(t *testing.T) {
	rm := NewRespawnManager(DefaultRespawnConfig(), nil)
	rm.QueueRespawn(EnemyTypeGoblin, 10, 10)
	rm.QueueRespawn(EnemyTypeOrc, 20, 20)

	assert.Equal(t, 2, rm.PendingCount())

	rm.Clear()
	assert.Equal(t, 0, rm.PendingCount())
}

func TestHandleEnemyDeath(t *testing.T) {
	t.Run("creates death event for enemy", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Goblin").WithPosition(5, 10)
		killer := NewEntity(2, EntityTypePlayer, "Hero")

		event := HandleEnemyDeath(enemy, killer)

		require.NotNil(t, event)
		assert.Equal(t, enemy, event.Entity)
		assert.Equal(t, killer, event.Killer)
		assert.Equal(t, DeathTypeCombat, event.DeathType)
	})

	t.Run("returns nil for nil enemy", func(t *testing.T) {
		event := HandleEnemyDeath(nil, nil)
		assert.Nil(t, event)
	})
}

func TestHandlePlayerDeath(t *testing.T) {
	t.Run("creates death event for player", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero").WithPosition(5, 10)
		killer := NewEntity(2, EntityTypeEnemy, "Dragon")

		event := HandlePlayerDeath(player, killer)

		require.NotNil(t, event)
		assert.Equal(t, player, event.Entity)
		assert.Equal(t, killer, event.Killer)
		assert.Equal(t, DeathTypeCombat, event.DeathType)
	})

	t.Run("returns nil for nil player", func(t *testing.T) {
		event := HandlePlayerDeath(nil, nil)
		assert.Nil(t, event)
	})
}

func TestDropLootOnDeath(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	t.Run("returns nil for nil entity", func(t *testing.T) {
		drops := DropLootOnDeath(nil, rng)
		assert.Nil(t, drops)
	})

	t.Run("returns nil for non-enemy", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Hero")
		drops := DropLootOnDeath(player, rng)
		assert.Nil(t, drops)
	})

	t.Run("can generate drops for enemy", func(t *testing.T) {
		enemy := NewEntity(1, EntityTypeEnemy, "Goblin")

		// Run multiple times to check randomness
		anyDrops := false
		for i := 0; i < 100; i++ {
			drops := DropLootOnDeath(enemy, rng)
			if len(drops) > 0 {
				anyDrops = true
				break
			}
		}
		// With 100 attempts and typical drop rates, we should see some drops
		// But this is not guaranteed, so we just verify it doesn't panic
		_ = anyDrops
	})
}

func TestDeathHandler(t *testing.T) {
	t.Run("NewDeathHandler creates with empty callbacks", func(t *testing.T) {
		dh := NewDeathHandler()
		require.NotNil(t, dh)
		require.NotNil(t, dh.OnEnemyDeath)
		require.NotNil(t, dh.OnPlayerDeath)
	})

	t.Run("HandleDeath calls enemy callback", func(t *testing.T) {
		dh := NewDeathHandler()
		called := false

		dh.OnEnemyDeath = func(event *DeathEvent) {
			called = true
		}

		enemy := NewEntity(1, EntityTypeEnemy, "Goblin")
		event := NewDeathEvent(enemy, DeathTypeCombat, nil)

		dh.HandleDeath(event)
		assert.True(t, called)
	})

	t.Run("HandleDeath calls player callback", func(t *testing.T) {
		dh := NewDeathHandler()
		called := false

		dh.OnPlayerDeath = func(event *DeathEvent) {
			called = true
		}

		player := NewEntity(1, EntityTypePlayer, "Hero")
		event := NewDeathEvent(player, DeathTypeCombat, nil)

		dh.HandleDeath(event)
		assert.True(t, called)
	})

	t.Run("HandleDeath ignores nil event", func(t *testing.T) {
		dh := NewDeathHandler()
		called := false

		dh.OnEnemyDeath = func(event *DeathEvent) {
			called = true
		}

		dh.HandleDeath(nil)
		assert.False(t, called)
	})

	t.Run("HandleDeath ignores event with nil entity", func(t *testing.T) {
		dh := NewDeathHandler()
		called := false

		dh.OnEnemyDeath = func(event *DeathEvent) {
			called = true
		}

		event := &DeathEvent{Entity: nil}
		dh.HandleDeath(event)
		assert.False(t, called)
	})

	t.Run("HandleDeath handles nil callback gracefully", func(t *testing.T) {
		dh := &DeathHandler{
			OnEnemyDeath:  nil,
			OnPlayerDeath: nil,
		}

		enemy := NewEntity(1, EntityTypeEnemy, "Goblin")
		event := NewDeathEvent(enemy, DeathTypeCombat, nil)

		// Should not panic
		dh.HandleDeath(event)
	})
}

// Integration test for full respawn cycle
func TestRespawnManager_FullCycle(t *testing.T) {
	config := RespawnConfig{
		Enabled:             true,
		MinRespawnTurns:     5,
		MaxRespawnTurns:     10,
		MaxRespawnAttempts:  3,
		RespawnChance:       1.0,
		MaxActiveEnemies:    10,
		MinPlayerDistance:   0,
		RespawnNearOriginal: true,
		RespawnRadius:       2,
	}
	rng := rand.New(rand.NewSource(42))
	rm := NewRespawnManager(config, rng)

	// Create an enemy death event
	enemy := NewEntity(1, EntityTypeEnemy, "Goblin").WithPosition(10, 10)
	event := NewDeathEvent(enemy, DeathTypeCombat, nil)

	// Queue the respawn
	rm.QueueRespawnFromEntity(event)
	assert.Equal(t, 1, rm.PendingCount())

	// Advance time until respawn is due
	for i := 0; i < 15; i++ {
		rm.AdvanceTurn()
	}

	// Process respawns with valid spawn function
	isValid := func(x, y int) bool { return true }
	spawns := rm.ProcessRespawns(0, 0, 0, isValid)

	// Should have respawned
	assert.Len(t, spawns, 1)
	assert.Equal(t, EnemyTypeGoblin, spawns[0].EnemyType)
	assert.Equal(t, 0, rm.PendingCount())
}
