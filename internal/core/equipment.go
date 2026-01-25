package core

// Equipment holds currently equipped items for an entity.
type Equipment struct {
	Weapon    *Entity
	Head      *Entity
	Body      *Entity
	Hands     *Entity
	Feet      *Entity
	Accessory *Entity
}

// NewEquipment creates a new empty equipment set.
func NewEquipment() *Equipment {
	return &Equipment{}
}

// GetSlot returns the equipped item for a given slot, or nil if empty.
func (eq *Equipment) GetSlot(slot EquipmentSlot) *Entity {
	switch slot {
	case EquipSlotWeapon:
		return eq.Weapon
	case EquipSlotHead:
		return eq.Head
	case EquipSlotBody:
		return eq.Body
	case EquipSlotHands:
		return eq.Hands
	case EquipSlotFeet:
		return eq.Feet
	case EquipSlotAccessory:
		return eq.Accessory
	default:
		return nil
	}
}

// SetSlot sets the equipped item for a given slot.
func (eq *Equipment) SetSlot(slot EquipmentSlot, item *Entity) {
	switch slot {
	case EquipSlotWeapon:
		eq.Weapon = item
	case EquipSlotHead:
		eq.Head = item
	case EquipSlotBody:
		eq.Body = item
	case EquipSlotHands:
		eq.Hands = item
	case EquipSlotFeet:
		eq.Feet = item
	case EquipSlotAccessory:
		eq.Accessory = item
	}
}

// ClearSlot removes the item from a given slot and returns it.
func (eq *Equipment) ClearSlot(slot EquipmentSlot) *Entity {
	item := eq.GetSlot(slot)
	eq.SetSlot(slot, nil)
	return item
}

// GetTotalAttackBonus returns the sum of attack bonuses from all equipped items.
func (eq *Equipment) GetTotalAttackBonus() int {
	total := 0
	slots := []*Entity{eq.Weapon, eq.Head, eq.Body, eq.Hands, eq.Feet, eq.Accessory}
	for _, item := range slots {
		if item != nil && item.Equippable != nil {
			total += item.Equippable.AttackBonus
		}
	}
	return total
}

// GetTotalDefenseBonus returns the sum of defense bonuses from all equipped items.
func (eq *Equipment) GetTotalDefenseBonus() int {
	total := 0
	slots := []*Entity{eq.Weapon, eq.Head, eq.Body, eq.Hands, eq.Feet, eq.Accessory}
	for _, item := range slots {
		if item != nil && item.Equippable != nil {
			total += item.Equippable.DefenseBonus
		}
	}
	return total
}

// GetTotalHealthBonus returns the sum of health bonuses from all equipped items.
func (eq *Equipment) GetTotalHealthBonus() int {
	total := 0
	slots := []*Entity{eq.Weapon, eq.Head, eq.Body, eq.Hands, eq.Feet, eq.Accessory}
	for _, item := range slots {
		if item != nil && item.Equippable != nil {
			total += item.Equippable.HealthBonus
		}
	}
	return total
}

// GetEquippedItems returns a list of all equipped items.
func (eq *Equipment) GetEquippedItems() []*Entity {
	var items []*Entity
	slots := []*Entity{eq.Weapon, eq.Head, eq.Body, eq.Hands, eq.Feet, eq.Accessory}
	for _, item := range slots {
		if item != nil {
			items = append(items, item)
		}
	}
	return items
}

// IsEmpty returns true if no items are equipped.
func (eq *Equipment) IsEmpty() bool {
	return eq.Weapon == nil && eq.Head == nil && eq.Body == nil &&
		eq.Hands == nil && eq.Feet == nil && eq.Accessory == nil
}

// Equippable marks an item as equippable with stats.
type Equippable struct {
	Slot         EquipmentSlot
	AttackBonus  int
	DefenseBonus int
	HealthBonus  int
}
