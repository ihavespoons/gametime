package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemDefinitions_AllHaveRequiredFields(t *testing.T) {
	for itemType, def := range ItemDefinitions {
		t.Run(def.Name, func(t *testing.T) {
			assert.NotEmpty(t, def.Name, "Item %d should have a name", itemType)
			assert.NotZero(t, def.Glyph, "Item %s should have a glyph", def.Name)
			assert.GreaterOrEqual(t, def.Value, 0, "Item %s should have non-negative value", def.Name)
		})
	}
}

func TestItemDefinitions_ConsumablesHaveEffects(t *testing.T) {
	// Test consumables that have implemented effects
	consumableTypes := []ItemType{
		ItemTypeHealthPotion,
		ItemTypeStrengthPotion,
		ItemTypeDefensePotion,
		ItemTypeFood,
	}

	for _, itemType := range consumableTypes {
		def, ok := ItemDefinitions[itemType]
		assert.True(t, ok, "Item type %d should have a definition", itemType)
		assert.Equal(t, ItemCategoryConsumable, def.Category, "Item %s should be consumable", def.Name)
		assert.Equal(t, EquipSlotNone, def.Slot, "Consumable %s should have no equip slot", def.Name)

		hasEffect := def.HealAmount > 0 || def.DamageAmount > 0 || def.TempAttack > 0 || def.TempDefense > 0
		assert.True(t, hasEffect, "Consumable %s should have at least one effect", def.Name)
	}

	// Mana Potion is a placeholder for future mana system
	manaDef, ok := ItemDefinitions[ItemTypeManaPotion]
	assert.True(t, ok)
	assert.Equal(t, ItemCategoryConsumable, manaDef.Category)
}

func TestItemDefinitions_EquipmentHasSlots(t *testing.T) {
	equipmentTypes := []ItemType{
		ItemTypeDagger, ItemTypeSword, ItemTypeAxe, ItemTypeMace, ItemTypeStaff,
		ItemTypeLeatherCap, ItemTypeIronHelm, ItemTypeSteelHelm,
		ItemTypeClothRobe, ItemTypeLeatherArmor, ItemTypeChainmail, ItemTypePlateMail,
		ItemTypeLeatherGloves, ItemTypeIronGauntlets,
		ItemTypeLeatherBoots, ItemTypeIronBoots,
		ItemTypeRing, ItemTypeAmulet,
	}

	for _, itemType := range equipmentTypes {
		def, ok := ItemDefinitions[itemType]
		assert.True(t, ok, "Item type %d should have a definition", itemType)
		assert.NotEqual(t, EquipSlotNone, def.Slot, "Equipment %s should have an equip slot", def.Name)

		hasStat := def.AttackBonus > 0 || def.DefenseBonus > 0 || def.HealthBonus > 0
		assert.True(t, hasStat, "Equipment %s should have at least one stat bonus", def.Name)
	}
}

func TestGetItemTypesForDepth(t *testing.T) {
	tests := []struct {
		depth    int
		minCount int
	}{
		{depth: 0, minCount: 10},
		{depth: 1, minCount: 15},
		{depth: 3, minCount: 20},
	}

	for _, tt := range tests {
		t.Run(Itoa(tt.depth), func(t *testing.T) {
			types := GetItemTypesForDepth(tt.depth)
			assert.GreaterOrEqual(t, len(types), tt.minCount, "Depth %d should have at least %d item types", tt.depth, tt.minCount)
		})
	}
}

func TestEquipmentSlot_String(t *testing.T) {
	tests := []struct {
		slot     EquipmentSlot
		expected string
	}{
		{EquipSlotNone, "None"},
		{EquipSlotWeapon, "Weapon"},
		{EquipSlotHead, "Head"},
		{EquipSlotBody, "Body"},
		{EquipSlotHands, "Hands"},
		{EquipSlotFeet, "Feet"},
		{EquipSlotAccessory, "Accessory"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.slot.String())
		})
	}
}

func TestItemRarity_String(t *testing.T) {
	tests := []struct {
		rarity   ItemRarity
		expected string
	}{
		{RarityCommon, "Common"},
		{RarityUncommon, "Uncommon"},
		{RarityRare, "Rare"},
		{RarityEpic, "Epic"},
		{RarityLegendary, "Legendary"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.rarity.String())
		})
	}
}

func TestGetItemDefinition(t *testing.T) {
	t.Run("existing item", func(t *testing.T) {
		def, ok := GetItemDefinition(ItemTypeHealthPotion)
		assert.True(t, ok)
		assert.Equal(t, "Health Potion", def.Name)
	})

	t.Run("non-existing item", func(t *testing.T) {
		_, ok := GetItemDefinition(ItemType(9999))
		assert.False(t, ok)
	})
}
