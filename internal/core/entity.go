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

// Experience tracks leveling progress.
type Experience struct {
	Level      int
	Current    int
	ToNextLvl  int
}

// NewExperience creates a new experience component starting at level 1.
func NewExperience() *Experience {
	return &Experience{
		Level:     1,
		Current:   0,
		ToNextLvl: 100,
	}
}

// Add adds experience points and returns true if the entity leveled up.
func (exp *Experience) Add(amount int) bool {
	if amount <= 0 {
		return false
	}
	exp.Current += amount
	if exp.Current >= exp.ToNextLvl {
		return true
	}
	return false
}

// LevelUp advances to the next level and returns the new level.
func (exp *Experience) LevelUp() int {
	exp.Level++
	exp.Current -= exp.ToNextLvl
	if exp.Current < 0 {
		exp.Current = 0
	}
	// Increase XP needed for next level by 50%
	exp.ToNextLvl = exp.ToNextLvl + exp.ToNextLvl/2
	return exp.Level
}

// Inventory holds items for an entity.
type Inventory struct {
	Items    []*Entity
	Capacity int
}

// NewInventory creates a new inventory with the given capacity.
func NewInventory(capacity int) *Inventory {
	return &Inventory{
		Items:    make([]*Entity, 0),
		Capacity: capacity,
	}
}

// AddItem adds an item to the inventory. Returns false if full.
func (inv *Inventory) AddItem(item *Entity) bool {
	if len(inv.Items) >= inv.Capacity {
		return false
	}
	inv.Items = append(inv.Items, item)
	return true
}

// RemoveItem removes an item by ID. Returns the item or nil if not found.
func (inv *Inventory) RemoveItem(id EntityID) *Entity {
	for i, item := range inv.Items {
		if item.ID == id {
			inv.Items = append(inv.Items[:i], inv.Items[i+1:]...)
			return item
		}
	}
	return nil
}

// GetItem returns an item by ID or nil if not found.
func (inv *Inventory) GetItem(id EntityID) *Entity {
	for _, item := range inv.Items {
		if item.ID == id {
			return item
		}
	}
	return nil
}

// IsFull returns true if the inventory is at capacity.
func (inv *Inventory) IsFull() bool {
	return len(inv.Items) >= inv.Capacity
}

// Count returns the number of items in the inventory.
func (inv *Inventory) Count() int {
	return len(inv.Items)
}

// ItemEffect represents the effect of a consumable item.
type ItemEffect struct {
	HealAmount    int
	DamageAmount  int
	AttackBonus   int
	DefenseBonus  int
}

// Consumable marks an entity as a consumable item with effects.
type Consumable struct {
	Effect ItemEffect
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
	Experience *Experience
	Inventory  *Inventory
	Consumable *Consumable
	AI         *AIComponent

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

// WithExperience adds an experience component to the entity.
func (e *Entity) WithExperience() *Entity {
	e.Experience = NewExperience()
	return e
}

// WithInventory adds an inventory component to the entity.
func (e *Entity) WithInventory(capacity int) *Entity {
	e.Inventory = NewInventory(capacity)
	return e
}

// WithConsumable adds a consumable component to the entity.
func (e *Entity) WithConsumable(effect ItemEffect) *Entity {
	e.Consumable = &Consumable{Effect: effect}
	return e
}

// WithAI adds an AI component to the entity.
func (e *Entity) WithAI(ai *AIComponent) *Entity {
	e.AI = ai
	return e
}

// WithDefaultAI adds a default AI component (chase behavior).
func (e *Entity) WithDefaultAI() *Entity {
	e.AI = NewAIComponent()
	if e.Position != nil {
		e.AI.HomeX = e.Position.X
		e.AI.HomeY = e.Position.Y
	}
	return e
}

// GainExperience adds experience and handles leveling up.
// Returns true if the entity leveled up, along with the new level.
func (e *Entity) GainExperience(amount int) (bool, int) {
	if e.Experience == nil {
		return false, 0
	}
	if e.Experience.Add(amount) {
		newLevel := e.Experience.LevelUp()
		// Increase stats on level up
		if e.Stats != nil {
			e.Stats.MaxHealth += 10
			e.Stats.Health += 10
			e.Stats.Attack += 2
			e.Stats.Defense += 1
		}
		return true, newLevel
	}
	return false, e.Experience.Level
}

// PickupItem attempts to add an item to this entity's inventory.
// Returns true if successful, false if inventory is full or entity has no inventory.
func (e *Entity) PickupItem(item *Entity) bool {
	if e.Inventory == nil {
		return false
	}
	return e.Inventory.AddItem(item)
}

// UseItem uses a consumable item from inventory by ID.
// Returns true if the item was used, false if not found or not consumable.
func (e *Entity) UseItem(itemID EntityID) bool {
	if e.Inventory == nil {
		return false
	}
	item := e.Inventory.GetItem(itemID)
	if item == nil || item.Consumable == nil {
		return false
	}

	// Apply item effects
	effect := item.Consumable.Effect
	if e.Stats != nil {
		if effect.HealAmount > 0 {
			e.Heal(effect.HealAmount)
		}
		if effect.DamageAmount > 0 {
			e.TakeDamage(effect.DamageAmount)
		}
		e.Stats.Attack += effect.AttackBonus
		e.Stats.Defense += effect.DefenseBonus
	}

	// Remove the item after use
	e.Inventory.RemoveItem(itemID)
	return true
}

// DropItem removes an item from inventory and returns it.
// Returns nil if not found or entity has no inventory.
func (e *Entity) DropItem(itemID EntityID) *Entity {
	if e.Inventory == nil {
		return nil
	}
	return e.Inventory.RemoveItem(itemID)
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
