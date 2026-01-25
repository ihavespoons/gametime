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
	Strength  int // Base strength that contributes to physical damage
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

// PlayerStats provides a consolidated view of all player statistics.
// This struct is used for UI display and stat queries.
type PlayerStats struct {
	// Core stats
	Health       int
	MaxHealth    int
	Attack       int
	Defense      int
	Strength     int

	// Effective stats (including equipment bonuses)
	EffectiveHealth    int
	EffectiveMaxHealth int
	EffectiveAttack    int
	EffectiveDefense   int

	// Level and experience
	Level         int
	Experience    int
	ExpToNextLvl  int
	ExpPercentage float64
}

// GetPlayerStats returns a consolidated view of all player statistics.
// Returns nil if the entity doesn't have the required components.
func (e *Entity) GetPlayerStats() *PlayerStats {
	if e.Stats == nil {
		return nil
	}

	ps := &PlayerStats{
		Health:             e.Stats.Health,
		MaxHealth:          e.Stats.MaxHealth,
		Attack:             e.Stats.Attack,
		Defense:            e.Stats.Defense,
		Strength:           e.Stats.Strength,
		EffectiveHealth:    e.Stats.Health,
		EffectiveMaxHealth: e.GetEffectiveMaxHealth(),
		EffectiveAttack:    e.GetTotalAttack(),
		EffectiveDefense:   e.GetTotalDefense(),
	}

	// Add experience info if available
	if e.Experience != nil {
		ps.Level = e.Experience.Level
		ps.Experience = e.Experience.Current
		ps.ExpToNextLvl = e.Experience.ToNextLvl
		if ps.ExpToNextLvl > 0 {
			ps.ExpPercentage = float64(ps.Experience) / float64(ps.ExpToNextLvl) * 100.0
		}
	}

	return ps
}

// GetHealthPercentage returns the current health as a percentage of effective max health.
func (e *Entity) GetHealthPercentage() float64 {
	maxHealth := e.GetEffectiveMaxHealth()
	if maxHealth <= 0 {
		return 0.0
	}
	if e.Stats == nil {
		return 0.0
	}
	return float64(e.Stats.Health) / float64(maxHealth) * 100.0
}

// GetExperiencePercentage returns the current experience progress as a percentage.
func (e *Entity) GetExperiencePercentage() float64 {
	if e.Experience == nil || e.Experience.ToNextLvl <= 0 {
		return 0.0
	}
	return float64(e.Experience.Current) / float64(e.Experience.ToNextLvl) * 100.0
}

// GetLevel returns the entity's current level, or 1 if no experience component.
func (e *Entity) GetLevel() int {
	if e.Experience == nil {
		return 1
	}
	return e.Experience.Level
}

// GetStrength returns the entity's strength stat, or 0 if no stats.
func (e *Entity) GetStrength() int {
	if e.Stats == nil {
		return 0
	}
	return e.Stats.Strength
}

// GetTotalStrength returns base strength plus any equipment bonuses.
// Note: Currently equipment doesn't have strength bonus, but this is extensible.
func (e *Entity) GetTotalStrength() int {
	if e.Stats == nil {
		return 0
	}
	// Future: add equipment strength bonuses here
	return e.Stats.Strength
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

// Sprite contains sprite-based rendering information for textured entities.
type Sprite struct {
	SpriteSheet string // Name/path of the sprite sheet
	SpriteX     int    // X position in sprite sheet (in tiles)
	SpriteY     int    // Y position in sprite sheet (in tiles)
	Width       int    // Width in pixels
	Height      int    // Height in pixels
	// Animation support
	AnimationFrames   int     // Number of frames in animation (1 = static)
	AnimationSpeed    float64 // Frames per second
	CurrentFrame      int     // Current animation frame
	AnimationTimer    float64 // Timer for animation progression
	FlipHorizontal    bool    // Flip sprite horizontally
	FlipVertical      bool    // Flip sprite vertically
}

// Velocity represents movement speed and direction.
type Velocity struct {
	DX    int     // Horizontal movement per turn (-1, 0, 1 typically)
	DY    int     // Vertical movement per turn (-1, 0, 1 typically)
	Speed float64 // Movement speed multiplier (1.0 = normal)
}

// Item contains data for entities that can be picked up or used.
type Item struct {
	Stackable  bool   // Can this item stack?
	StackCount int    // Current stack count
	MaxStack   int    // Maximum stack size
	Value      int    // Gold/currency value
	UseEffect  string // Effect when used (e.g., "heal", "damage", "buff")
	EffectPower int   // Power of the effect
}

// EntityType identifies the kind of entity.
type EntityType int

const (
	EntityTypePlayer EntityType = iota
	EntityTypeEnemy
	EntityTypeItem
	EntityTypeNPC        // Non-hostile characters
	EntityTypeProjectile // Arrows, spells, etc.
	EntityTypeEffect     // Visual effects, particles
	EntityTypeTrap       // Hidden or visible traps
	EntityTypeContainer  // Chests, barrels, etc.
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
	Sprite     *Sprite
	Velocity   *Velocity
	AI         *AIComponent
	Inventory  *Inventory
	Item       *Item
	Experience *Experience
	Consumable *Consumable
	Equipment  *Equipment  // For entities that can equip items (player, NPCs)
	Equippable *Equippable // For items that can be equipped

	// Flags
	BlocksMovement bool
	BlocksSight    bool // Whether this entity blocks line of sight
	IsHidden       bool // Whether this entity is hidden/invisible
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
// For backwards compatibility, strength defaults to attack value.
func (e *Entity) WithStats(maxHealth, attack, defense int) *Entity {
	e.Stats = &Stats{
		MaxHealth: maxHealth,
		Health:    maxHealth,
		Attack:    attack,
		Defense:   defense,
		Strength:  attack, // Default strength to attack for backwards compatibility
	}
	return e
}

// WithFullStats adds stats component with explicit strength value.
func (e *Entity) WithFullStats(maxHealth, attack, defense, strength int) *Entity {
	e.Stats = &Stats{
		MaxHealth: maxHealth,
		Health:    maxHealth,
		Attack:    attack,
		Defense:   defense,
		Strength:  strength,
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

// WithBlocksSight sets whether this entity blocks line of sight.
func (e *Entity) WithBlocksSight(blocks bool) *Entity {
	e.BlocksSight = blocks
	return e
}

// WithHidden sets whether this entity is hidden/invisible.
func (e *Entity) WithHidden(hidden bool) *Entity {
	e.IsHidden = hidden
	return e
}

// WithSprite adds a sprite component to the entity.
func (e *Entity) WithSprite(sheet string, spriteX, spriteY, width, height int) *Entity {
	e.Sprite = &Sprite{
		SpriteSheet:     sheet,
		SpriteX:         spriteX,
		SpriteY:         spriteY,
		Width:           width,
		Height:          height,
		AnimationFrames: 1,
		AnimationSpeed:  0,
		CurrentFrame:    0,
		AnimationTimer:  0,
	}
	return e
}

// WithAnimation configures animation for an entity's sprite.
func (e *Entity) WithAnimation(frames int, speed float64) *Entity {
	if e.Sprite != nil {
		e.Sprite.AnimationFrames = frames
		e.Sprite.AnimationSpeed = speed
	}
	return e
}

// WithSpriteFlip sets horizontal/vertical flip for the sprite.
func (e *Entity) WithSpriteFlip(horizontal, vertical bool) *Entity {
	if e.Sprite != nil {
		e.Sprite.FlipHorizontal = horizontal
		e.Sprite.FlipVertical = vertical
	}
	return e
}

// WithVelocity adds a velocity component to the entity.
func (e *Entity) WithVelocity(dx, dy int, speed float64) *Entity {
	e.Velocity = &Velocity{
		DX:    dx,
		DY:    dy,
		Speed: speed,
	}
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

// WithItem adds an item component to the entity.
func (e *Entity) WithItem(value int, useEffect string, effectPower int) *Entity {
	e.Item = &Item{
		Stackable:   false,
		StackCount:  1,
		MaxStack:    1,
		Value:       value,
		UseEffect:   useEffect,
		EffectPower: effectPower,
	}
	return e
}

// WithStackable makes an item stackable.
func (e *Entity) WithStackable(maxStack int) *Entity {
	if e.Item != nil {
		e.Item.Stackable = true
		e.Item.MaxStack = maxStack
	}
	return e
}

// WithConsumable adds a consumable component to the entity.
func (e *Entity) WithConsumable(effect ItemEffect) *Entity {
	e.Consumable = &Consumable{Effect: effect}
	return e
}

// WithEquipment adds an equipment component to the entity.
func (e *Entity) WithEquipment() *Entity {
	e.Equipment = NewEquipment()
	return e
}

// WithEquippable makes an item equippable.
func (e *Entity) WithEquippable(slot EquipmentSlot, attackBonus, defenseBonus, healthBonus int) *Entity {
	e.Equippable = &Equippable{
		Slot:         slot,
		AttackBonus:  attackBonus,
		DefenseBonus: defenseBonus,
		HealthBonus:  healthBonus,
	}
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
			e.Stats.Strength += 2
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

// EquipItem equips an item from inventory to the appropriate slot.
// Returns the previously equipped item (or nil), and true if successful.
func (e *Entity) EquipItem(itemID EntityID) (*Entity, bool) {
	if e.Inventory == nil || e.Equipment == nil {
		return nil, false
	}

	item := e.Inventory.GetItem(itemID)
	if item == nil || item.Equippable == nil {
		return nil, false
	}

	slot := item.Equippable.Slot
	if slot == EquipSlotNone {
		return nil, false
	}

	// Remove from inventory
	e.Inventory.RemoveItem(itemID)

	// Unequip current item in slot (if any) and add to inventory
	previousItem := e.Equipment.ClearSlot(slot)
	if previousItem != nil {
		e.Inventory.AddItem(previousItem)
	}

	// Equip new item
	e.Equipment.SetSlot(slot, item)

	return previousItem, true
}

// UnequipItem unequips an item from a slot and adds it to inventory.
// Returns true if successful.
func (e *Entity) UnequipItem(slot EquipmentSlot) bool {
	if e.Inventory == nil || e.Equipment == nil {
		return false
	}

	item := e.Equipment.GetSlot(slot)
	if item == nil {
		return false
	}

	// Check if inventory has space
	if e.Inventory.IsFull() {
		return false
	}

	// Remove from equipment and add to inventory
	e.Equipment.ClearSlot(slot)
	e.Inventory.AddItem(item)

	return true
}

// GetTotalAttack returns base attack plus equipment bonuses.
func (e *Entity) GetTotalAttack() int {
	if e.Stats == nil {
		return 0
	}
	bonus := 0
	if e.Equipment != nil {
		bonus = e.Equipment.GetTotalAttackBonus()
	}
	return e.Stats.Attack + bonus
}

// GetTotalDefense returns base defense plus equipment bonuses.
func (e *Entity) GetTotalDefense() int {
	if e.Stats == nil {
		return 0
	}
	bonus := 0
	if e.Equipment != nil {
		bonus = e.Equipment.GetTotalDefenseBonus()
	}
	return e.Stats.Defense + bonus
}

// GetEffectiveMaxHealth returns base max health plus equipment bonuses.
func (e *Entity) GetEffectiveMaxHealth() int {
	if e.Stats == nil {
		return 0
	}
	bonus := 0
	if e.Equipment != nil {
		bonus = e.Equipment.GetTotalHealthBonus()
	}
	return e.Stats.MaxHealth + bonus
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

// GetEntitiesWithAI returns all entities that have an AI component.
func (em *EntityManager) GetEntitiesWithAI() []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.AI != nil {
			result = append(result, e)
		}
	}
	return result
}

// GetEntitiesWithInventory returns all entities that have an inventory.
func (em *EntityManager) GetEntitiesWithInventory() []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Inventory != nil {
			result = append(result, e)
		}
	}
	return result
}

// GetVisibleEntitiesAt returns all non-hidden entities at the given position.
func (em *EntityManager) GetVisibleEntitiesAt(x, y int) []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Position != nil && e.Position.X == x && e.Position.Y == y && !e.IsHidden {
			result = append(result, e)
		}
	}
	return result
}

// GetItemsAt returns all item entities at the given position.
func (em *EntityManager) GetItemsAt(x, y int) []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Position != nil && e.Position.X == x && e.Position.Y == y && e.Type == EntityTypeItem {
			result = append(result, e)
		}
	}
	return result
}

// GetEntitiesInRange returns all entities within a given range of a position.
func (em *EntityManager) GetEntitiesInRange(x, y, rangeVal int) []*Entity {
	var result []*Entity
	for _, e := range em.entities {
		if e.Position != nil {
			dx := e.Position.X - x
			dy := e.Position.Y - y
			// Using Chebyshev distance (max of abs differences)
			if abs(dx) <= rangeVal && abs(dy) <= rangeVal {
				result = append(result, e)
			}
		}
	}
	return result
}

// abs returns the absolute value of an integer.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// AddToInventory adds an item to an entity's inventory with smart stacking.
// Returns true if the item was fully added, false if inventory is full.
func (em *EntityManager) AddToInventory(entityID, itemID EntityID) bool {
	entity := em.GetEntity(entityID)
	item := em.GetEntity(itemID)
	if entity == nil || item == nil || entity.Inventory == nil {
		return false
	}

	// Handle stackable items
	if item.Item != nil && item.Item.Stackable {
		remaining := item.Item.StackCount

		// First try to stack with existing items
		for _, existing := range entity.Inventory.Items {
			if existing != nil && existing.Name == item.Name && existing.Item != nil && existing.Item.Stackable {
				spaceAvailable := existing.Item.MaxStack - existing.Item.StackCount
				if spaceAvailable > 0 {
					toAdd := remaining
					if toAdd > spaceAvailable {
						toAdd = spaceAvailable
					}
					existing.Item.StackCount += toAdd
					remaining -= toAdd
					if remaining <= 0 {
						// Fully stacked, remove the picked up item
						em.RemoveEntity(itemID)
						return true
					}
				}
			}
		}

		// If we have remaining items and inventory has space, add as new stack
		if remaining > 0 && !entity.Inventory.IsFull() {
			item.Item.StackCount = remaining
			if entity.Inventory.AddItem(item) {
				item.Position = nil
				return true
			}
		}

		// If some was stacked but not all, update and return true (partial success is still success)
		if remaining < item.Item.StackCount {
			item.Item.StackCount = remaining
			return true
		}

		return false
	}

	// Non-stackable items: check if inventory is full
	if entity.Inventory.IsFull() {
		return false
	}

	if entity.Inventory.AddItem(item) {
		// Remove position from item (it's in inventory now)
		item.Position = nil
		return true
	}
	return false
}

// RemoveFromInventory removes an item from an entity's inventory.
func (em *EntityManager) RemoveFromInventory(entityID, itemID EntityID) bool {
	entity := em.GetEntity(entityID)
	if entity == nil || entity.Inventory == nil {
		return false
	}

	return entity.Inventory.RemoveItem(itemID) != nil
}

// DropItem removes an item from inventory and places it at the entity's position.
func (em *EntityManager) DropItem(entityID, itemID EntityID) bool {
	entity := em.GetEntity(entityID)
	if entity == nil || entity.Position == nil || entity.Inventory == nil {
		return false
	}

	item := entity.Inventory.RemoveItem(itemID)
	if item == nil {
		return false
	}

	item.Position = &Position{X: entity.Position.X, Y: entity.Position.Y}
	return true
}

// DropItemQuantity drops a specific quantity from a stack and places it at the entity's position.
// If quantity >= stack count, drops the entire stack.
func (em *EntityManager) DropItemQuantity(entityID, itemID EntityID, quantity int) bool {
	entity := em.GetEntity(entityID)
	if entity == nil || entity.Position == nil || entity.Inventory == nil {
		return false
	}

	item := entity.Inventory.GetItem(itemID)
	if item == nil {
		return false
	}

	// If not stackable or dropping all, use regular drop
	if item.Item == nil || !item.Item.Stackable || quantity >= item.Item.StackCount {
		return em.DropItem(entityID, itemID)
	}

	// Split the stack
	if quantity <= 0 {
		return false
	}

	// Reduce the original stack
	item.Item.StackCount -= quantity

	// Create a new item entity for the dropped portion
	// Find the item type by matching the name
	var newItem *Entity
	for itemType, def := range ItemDefinitions {
		if def.Name == item.Name {
			newItem = em.CreateItemWithStack(itemType, entity.Position.X, entity.Position.Y, quantity)
			break
		}
	}

	return newItem != nil
}

// UpdateAnimation advances animation state for all entities with sprites.
func (em *EntityManager) UpdateAnimation(deltaTime float64) {
	for _, e := range em.entities {
		if e.Sprite != nil && e.Sprite.AnimationFrames > 1 && e.Sprite.AnimationSpeed > 0 {
			e.Sprite.AnimationTimer += deltaTime
			frameTime := 1.0 / e.Sprite.AnimationSpeed
			for e.Sprite.AnimationTimer >= frameTime {
				e.Sprite.AnimationTimer -= frameTime
				e.Sprite.CurrentFrame = (e.Sprite.CurrentFrame + 1) % e.Sprite.AnimationFrames
			}
		}
	}
}

// CreateItem creates a new item entity from an ItemType definition.
func (em *EntityManager) CreateItem(itemType ItemType, x, y int) *Entity {
	def, ok := ItemDefinitions[itemType]
	if !ok {
		return nil
	}

	item := em.CreateEntity(EntityTypeItem, def.Name).
		WithPosition(x, y).
		WithRenderable(def.Glyph, def.R, def.G, def.B, 255).
		WithItem(def.Value, "", 0)

	// Set stackable properties
	if def.Stackable {
		item.WithStackable(def.MaxStack)
	}

	// Add consumable component if applicable
	if def.Category == ItemCategoryConsumable {
		item.WithConsumable(ItemEffect{
			HealAmount:   def.HealAmount,
			DamageAmount: def.DamageAmount,
			AttackBonus:  def.TempAttack,
			DefenseBonus: def.TempDefense,
		})
	}

	// Add equippable component if applicable
	if def.Slot != EquipSlotNone {
		item.WithEquippable(def.Slot, def.AttackBonus, def.DefenseBonus, def.HealthBonus)
	}

	return item
}

// CreateItemWithStack creates a stackable item with a specified stack count.
func (em *EntityManager) CreateItemWithStack(itemType ItemType, x, y int, stackCount int) *Entity {
	item := em.CreateItem(itemType, x, y)
	if item != nil && item.Item != nil && item.Item.Stackable {
		if stackCount > item.Item.MaxStack {
			stackCount = item.Item.MaxStack
		}
		item.Item.StackCount = stackCount
	}
	return item
}
