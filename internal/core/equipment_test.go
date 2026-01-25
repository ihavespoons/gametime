package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEquipment(t *testing.T) {
	eq := NewEquipment()
	assert.NotNil(t, eq)
	assert.True(t, eq.IsEmpty())
}

func TestEquipment_GetSetSlot(t *testing.T) {
	eq := NewEquipment()
	weapon := NewEntity(1, EntityTypeItem, "Sword")
	weapon.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}

	// Set and get
	eq.SetSlot(EquipSlotWeapon, weapon)
	assert.Equal(t, weapon, eq.GetSlot(EquipSlotWeapon))
	assert.False(t, eq.IsEmpty())

	// Other slots should be empty
	assert.Nil(t, eq.GetSlot(EquipSlotHead))
	assert.Nil(t, eq.GetSlot(EquipSlotBody))
}

func TestEquipment_ClearSlot(t *testing.T) {
	eq := NewEquipment()
	weapon := NewEntity(1, EntityTypeItem, "Sword")
	weapon.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}

	eq.SetSlot(EquipSlotWeapon, weapon)
	cleared := eq.ClearSlot(EquipSlotWeapon)

	assert.Equal(t, weapon, cleared)
	assert.Nil(t, eq.GetSlot(EquipSlotWeapon))
	assert.True(t, eq.IsEmpty())
}

func TestEquipment_GetTotalBonuses(t *testing.T) {
	eq := NewEquipment()

	weapon := NewEntity(1, EntityTypeItem, "Sword")
	weapon.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}

	armor := NewEntity(2, EntityTypeItem, "Chainmail")
	armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 5}

	amulet := NewEntity(3, EntityTypeItem, "Amulet")
	amulet.Equippable = &Equippable{Slot: EquipSlotAccessory, DefenseBonus: 2, HealthBonus: 20}

	eq.SetSlot(EquipSlotWeapon, weapon)
	eq.SetSlot(EquipSlotBody, armor)
	eq.SetSlot(EquipSlotAccessory, amulet)

	assert.Equal(t, 5, eq.GetTotalAttackBonus())
	assert.Equal(t, 7, eq.GetTotalDefenseBonus())
	assert.Equal(t, 20, eq.GetTotalHealthBonus())
}

func TestEquipment_GetEquippedItems(t *testing.T) {
	eq := NewEquipment()

	weapon := NewEntity(1, EntityTypeItem, "Sword")
	weapon.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}

	armor := NewEntity(2, EntityTypeItem, "Chainmail")
	armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 5}

	eq.SetSlot(EquipSlotWeapon, weapon)
	eq.SetSlot(EquipSlotBody, armor)

	items := eq.GetEquippedItems()
	assert.Len(t, items, 2)
	assert.Contains(t, items, weapon)
	assert.Contains(t, items, armor)
}

func TestEntity_EquipItem(t *testing.T) {
	t.Run("successful equip", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment().
			WithStats(100, 10, 5)

		sword := NewEntity(2, EntityTypeItem, "Sword").
			WithEquippable(EquipSlotWeapon, 5, 0, 0)
		player.Inventory.AddItem(sword)

		previousItem, success := player.EquipItem(sword.ID)
		assert.True(t, success)
		assert.Nil(t, previousItem)
		assert.Equal(t, sword, player.Equipment.Weapon)
		assert.Equal(t, 0, player.Inventory.Count())
	})

	t.Run("equip replaces existing", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment().
			WithStats(100, 10, 5)

		dagger := NewEntity(2, EntityTypeItem, "Dagger").
			WithEquippable(EquipSlotWeapon, 3, 0, 0)
		sword := NewEntity(3, EntityTypeItem, "Sword").
			WithEquippable(EquipSlotWeapon, 5, 0, 0)

		player.Inventory.AddItem(dagger)
		player.EquipItem(dagger.ID)
		player.Inventory.AddItem(sword)

		previousItem, success := player.EquipItem(sword.ID)
		assert.True(t, success)
		assert.Equal(t, dagger, previousItem)
		assert.Equal(t, sword, player.Equipment.Weapon)
		assert.Equal(t, 1, player.Inventory.Count()) // Dagger moved to inventory
	})

	t.Run("no inventory", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").WithEquipment()
		_, success := player.EquipItem(2)
		assert.False(t, success)
	})

	t.Run("no equipment", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").WithInventory(10)
		_, success := player.EquipItem(2)
		assert.False(t, success)
	})

	t.Run("item not in inventory", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment()

		_, success := player.EquipItem(999)
		assert.False(t, success)
	})

	t.Run("item not equippable", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment()

		potion := NewEntity(2, EntityTypeItem, "Potion").
			WithConsumable(ItemEffect{HealAmount: 50})
		player.Inventory.AddItem(potion)

		_, success := player.EquipItem(potion.ID)
		assert.False(t, success)
	})
}

func TestEntity_UnequipItem(t *testing.T) {
	t.Run("successful unequip", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment()

		sword := NewEntity(2, EntityTypeItem, "Sword").
			WithEquippable(EquipSlotWeapon, 5, 0, 0)
		player.Equipment.SetSlot(EquipSlotWeapon, sword)

		success := player.UnequipItem(EquipSlotWeapon)
		assert.True(t, success)
		assert.Nil(t, player.Equipment.Weapon)
		assert.Equal(t, 1, player.Inventory.Count())
	})

	t.Run("slot empty", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(10).
			WithEquipment()

		success := player.UnequipItem(EquipSlotWeapon)
		assert.False(t, success)
	})

	t.Run("inventory full", func(t *testing.T) {
		player := NewEntity(1, EntityTypePlayer, "Player").
			WithInventory(1).
			WithEquipment()

		sword := NewEntity(2, EntityTypeItem, "Sword").
			WithEquippable(EquipSlotWeapon, 5, 0, 0)
		player.Equipment.SetSlot(EquipSlotWeapon, sword)

		// Fill inventory
		filler := NewEntity(3, EntityTypeItem, "Filler")
		player.Inventory.AddItem(filler)

		success := player.UnequipItem(EquipSlotWeapon)
		assert.False(t, success)
		assert.Equal(t, sword, player.Equipment.Weapon) // Still equipped
	})
}

func TestEntity_GetTotalAttack(t *testing.T) {
	player := NewEntity(1, EntityTypePlayer, "Player").
		WithStats(100, 10, 5).
		WithEquipment()

	// Base attack
	assert.Equal(t, 10, player.GetTotalAttack())

	// With weapon
	sword := NewEntity(2, EntityTypeItem, "Sword")
	sword.Equippable = &Equippable{Slot: EquipSlotWeapon, AttackBonus: 5}
	player.Equipment.SetSlot(EquipSlotWeapon, sword)
	assert.Equal(t, 15, player.GetTotalAttack())
}

func TestEntity_GetTotalDefense(t *testing.T) {
	player := NewEntity(1, EntityTypePlayer, "Player").
		WithStats(100, 10, 5).
		WithEquipment()

	// Base defense
	assert.Equal(t, 5, player.GetTotalDefense())

	// With armor
	armor := NewEntity(2, EntityTypeItem, "Chainmail")
	armor.Equippable = &Equippable{Slot: EquipSlotBody, DefenseBonus: 5}
	player.Equipment.SetSlot(EquipSlotBody, armor)
	assert.Equal(t, 10, player.GetTotalDefense())
}

func TestEntity_GetEffectiveMaxHealth(t *testing.T) {
	player := NewEntity(1, EntityTypePlayer, "Player").
		WithStats(100, 10, 5).
		WithEquipment()

	// Base max health
	assert.Equal(t, 100, player.GetEffectiveMaxHealth())

	// With health bonus
	amulet := NewEntity(2, EntityTypeItem, "Amulet")
	amulet.Equippable = &Equippable{Slot: EquipSlotAccessory, HealthBonus: 20}
	player.Equipment.SetSlot(EquipSlotAccessory, amulet)
	assert.Equal(t, 120, player.GetEffectiveMaxHealth())
}
