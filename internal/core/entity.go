// Package core provides core game systems without graphics dependencies.
package core

// EntityID uniquely identifies an entity in the game world.
type EntityID uint64

// Position represents a tile-based position on the game map.
type Position struct {
	X int
	Y int
}

// Stats represents combat and character statistics.
type Stats struct {
	MaxHealth int
	Health    int
	Attack    int
	Defense   int
}

// Renderable contains information needed to render an entity.
type Renderable struct {
	Glyph      rune
	R, G, B, A uint8
}

// EntityType identifies the kind of entity.
type EntityType int

const (
	EntityTypePlayer EntityType = iota
	EntityTypeEnemy
	EntityTypeItem
)

// Entity represents a game object with optional components.
type Entity struct {
	ID   EntityID
	Type EntityType
	Name string

	// Components - nil means entity doesn't have this component
	Position   *Position
	Stats      *Stats
	Renderable *Renderable

	// Flags
	BlocksMovement bool
}

// NewEntity creates a new entity with a unique ID.
func NewEntity(id EntityID, entityType EntityType, name string) *Entity {
	return &Entity{
		ID:   id,
		Type: entityType,
		Name: name,
	}
}

// WithPosition adds a position component to the entity.
func (e *Entity) WithPosition(x, y int) *Entity {
	e.Position = &Position{X: x, Y: y}
	return e
}

// WithStats adds stats component to the entity.
func (e *Entity) WithStats(maxHealth, attack, defense int) *Entity {
	e.Stats = &Stats{
		MaxHealth: maxHealth,
		Health:    maxHealth,
		Attack:    attack,
		Defense:   defense,
	}
	return e
}

// WithRenderable adds rendering info to the entity.
func (e *Entity) WithRenderable(glyph rune, r, g, b, a uint8) *Entity {
	e.Renderable = &Renderable{
		Glyph: glyph,
		R:     r,
		G:     g,
		B:     b,
		A:     a,
	}
	return e
}

// WithBlocksMovement sets whether this entity blocks movement.
func (e *Entity) WithBlocksMovement(blocks bool) *Entity {
	e.BlocksMovement = blocks
	return e
}

// IsAlive returns true if the entity has stats and health > 0.
func (e *Entity) IsAlive() bool {
	return e.Stats != nil && e.Stats.Health > 0
}

// TakeDamage reduces the entity's health by the given amount.
func (e *Entity) TakeDamage(amount int) {
	if e.Stats == nil {
		return
	}
	e.Stats.Health -= amount
	if e.Stats.Health < 0 {
		e.Stats.Health = 0
	}
}

// Heal increases the entity's health by the given amount, up to max.
func (e *Entity) Heal(amount int) {
	if e.Stats == nil {
		return
	}
	e.Stats.Health += amount
	if e.Stats.Health > e.Stats.MaxHealth {
		e.Stats.Health = e.Stats.MaxHealth
	}
}

// EntityManager handles entity storage and lookup.
type EntityManager struct {
	entities map[EntityID]*Entity
	nextID   EntityID
}

// NewEntityManager creates a new entity manager.
func NewEntityManager() *EntityManager {
	return &EntityManager{
		entities: make(map[EntityID]*Entity),
		nextID:   1,
	}
}

// CreateEntity creates a new entity with a unique ID.
func (em *EntityManager) CreateEntity(entityType EntityType, name string) *Entity {
	id := em.nextID
	em.nextID++
	entity := NewEntity(id, entityType, name)
	em.entities[id] = entity
	return entity
}

// GetEntity returns an entity by ID, or nil if not found.
func (em *EntityManager) GetEntity(id EntityID) *Entity {
	return em.entities[id]
}

// RemoveEntity removes an entity from the manager.
func (em *EntityManager) RemoveEntity(id EntityID) {
	delete(em.entities, id)
}

// GetEntities returns all entities.
func (em *EntityManager) GetEntities() []*Entity {
	result := make([]*Entity, 0, len(em.entities))
	for _, e := range em.entities {
		result = append(result, e)
	}
	return result
}

// GetEntitiesAt returns all entities at the given position.
func (em *EntityManager) GetEntitiesAt(x, y int) []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Position != nil && e.Position.X == x && e.Position.Y == y {
			result = append(result, e)
		}
	}
	return result
}

// GetBlockingEntityAt returns the first entity that blocks movement at the given position.
func (em *EntityManager) GetBlockingEntityAt(x, y int) *Entity {
	for _, e := range em.entities {
		if e.Position != nil && e.Position.X == x && e.Position.Y == y && e.BlocksMovement {
			return e
		}
	}
	return nil
}

// GetEntitiesByType returns all entities of the given type.
func (em *EntityManager) GetEntitiesByType(entityType EntityType) []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Type == entityType {
			result = append(result, e)
		}
	}
	return result
}

// Count returns the total number of entities.
func (em *EntityManager) Count() int {
	return len(em.entities)
}
