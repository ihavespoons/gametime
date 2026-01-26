package core

// ItemCategory represents the broad category of an item.
type ItemCategory int

const (
	ItemCategoryConsumable ItemCategory = iota
	ItemCategoryWeapon
	ItemCategoryArmor
	ItemCategoryAccessory
	ItemCategoryMisc
)

// EquipmentSlot represents where an item can be equipped.
type EquipmentSlot int

const (
	EquipSlotNone EquipmentSlot = iota
	EquipSlotWeapon
	EquipSlotHead
	EquipSlotBody
	EquipSlotHands
	EquipSlotFeet
	EquipSlotAccessory
)

// String returns a human-readable name for the equipment slot.
func (s EquipmentSlot) String() string {
	switch s {
	case EquipSlotWeapon:
		return "Weapon"
	case EquipSlotHead:
		return "Head"
	case EquipSlotBody:
		return "Body"
	case EquipSlotHands:
		return "Hands"
	case EquipSlotFeet:
		return "Feet"
	case EquipSlotAccessory:
		return "Accessory"
	default:
		return "None"
	}
}

// ItemRarity represents the rarity tier of an item.
type ItemRarity int

const (
	RarityCommon ItemRarity = iota
	RarityUncommon
	RarityRare
	RarityEpic
	RarityLegendary
)

// String returns a human-readable name for the rarity.
func (r ItemRarity) String() string {
	switch r {
	case RarityCommon:
		return "Common"
	case RarityUncommon:
		return "Uncommon"
	case RarityRare:
		return "Rare"
	case RarityEpic:
		return "Epic"
	case RarityLegendary:
		return "Legendary"
	default:
		return "Unknown"
	}
}

// ItemType is a unique identifier for different item types.
type ItemType int

const (
	// Consumables
	ItemTypeHealthPotion ItemType = iota
	ItemTypeManaPotion
	ItemTypeStrengthPotion
	ItemTypeDefensePotion
	ItemTypeFood

	// Weapons
	ItemTypeDagger
	ItemTypeSword
	ItemTypeAxe
	ItemTypeMace
	ItemTypeStaff

	// Armor - Head
	ItemTypeLeatherCap
	ItemTypeIronHelm
	ItemTypeSteelHelm

	// Armor - Body
	ItemTypeClothRobe
	ItemTypeLeatherArmor
	ItemTypeChainmail
	ItemTypePlateMail

	// Armor - Hands
	ItemTypeLeatherGloves
	ItemTypeIronGauntlets

	// Armor - Feet
	ItemTypeLeatherBoots
	ItemTypeIronBoots

	// Accessories
	ItemTypeRing
	ItemTypeAmulet

	// Misc
	ItemTypeGold
	ItemTypeGem
	ItemTypeKey
)

// ItemDefinition defines the properties of an item type.
type ItemDefinition struct {
	Name        string
	Description string
	Category    ItemCategory
	Slot        EquipmentSlot
	Rarity      ItemRarity
	Glyph       rune
	R, G, B     uint8
	Value       int // Gold value
	Stackable   bool
	MaxStack    int

	// Stats for equipment
	AttackBonus  int
	DefenseBonus int
	HealthBonus  int

	// Effect for consumables
	HealAmount   int
	DamageAmount int
	TempAttack   int // Temporary attack boost
	TempDefense  int // Temporary defense boost

	// Level requirements
	MinLevel   int // Minimum player level to use
	MinDepth   int // Minimum dungeon depth to spawn
	DropWeight int // Weight for loot table (higher = more common)
}

// ItemDefinitions maps item types to their definitions.
var ItemDefinitions = map[ItemType]ItemDefinition{
	// Consumables
	ItemTypeHealthPotion: {
		Name:        "Health Potion",
		Description: "Restores 50 health",
		Category:    ItemCategoryConsumable,
		Slot:        EquipSlotNone,
		Rarity:      RarityCommon,
		Glyph:       '!',
		R:           255,
		G:           0,
		B:           0,
		Value:       25,
		Stackable:   true,
		MaxStack:    10,
		HealAmount:  50,
		MinDepth:    0,
		DropWeight:  100,
	},
	ItemTypeManaPotion: {
		Name:        "Mana Potion",
		Description: "Restores 30 mana",
		Category:    ItemCategoryConsumable,
		Slot:        EquipSlotNone,
		Rarity:      RarityCommon,
		Glyph:       '!',
		R:           0,
		G:           0,
		B:           255,
		Value:       30,
		Stackable:   true,
		MaxStack:    10,
		MinDepth:    0,
		DropWeight:  80,
	},
	ItemTypeStrengthPotion: {
		Name:        "Strength Potion",
		Description: "Temporarily increases attack by 5",
		Category:    ItemCategoryConsumable,
		Slot:        EquipSlotNone,
		Rarity:      RarityUncommon,
		Glyph:       '!',
		R:           255,
		G:           165,
		B:           0,
		Value:       50,
		Stackable:   true,
		MaxStack:    5,
		TempAttack:  5,
		MinDepth:    1,
		DropWeight:  40,
	},
	ItemTypeDefensePotion: {
		Name:        "Defense Potion",
		Description: "Temporarily increases defense by 5",
		Category:    ItemCategoryConsumable,
		Slot:        EquipSlotNone,
		Rarity:      RarityUncommon,
		Glyph:       '!',
		R:           0,
		G:           191,
		B:           255,
		Value:       50,
		Stackable:   true,
		MaxStack:    5,
		TempDefense: 5,
		MinDepth:    1,
		DropWeight:  40,
	},
	ItemTypeFood: {
		Name:        "Bread",
		Description: "Restores 20 health",
		Category:    ItemCategoryConsumable,
		Slot:        EquipSlotNone,
		Rarity:      RarityCommon,
		Glyph:       '%',
		R:           210,
		G:           180,
		B:           140,
		Value:       10,
		Stackable:   true,
		MaxStack:    20,
		HealAmount:  20,
		MinDepth:    0,
		DropWeight:  120,
	},

	// Weapons
	ItemTypeDagger: {
		Name:        "Dagger",
		Description: "A small, quick blade",
		Category:    ItemCategoryWeapon,
		Slot:        EquipSlotWeapon,
		Rarity:      RarityCommon,
		Glyph:       '/',
		R:           192,
		G:           192,
		B:           192,
		Value:       30,
		AttackBonus: 3,
		MinDepth:    0,
		DropWeight:  60,
	},
	ItemTypeSword: {
		Name:        "Iron Sword",
		Description: "A reliable blade",
		Category:    ItemCategoryWeapon,
		Slot:        EquipSlotWeapon,
		Rarity:      RarityCommon,
		Glyph:       '/',
		R:           200,
		G:           200,
		B:           200,
		Value:       75,
		AttackBonus: 5,
		MinDepth:    0,
		DropWeight:  50,
	},
	ItemTypeAxe: {
		Name:        "Battle Axe",
		Description: "Heavy and powerful",
		Category:    ItemCategoryWeapon,
		Slot:        EquipSlotWeapon,
		Rarity:      RarityUncommon,
		Glyph:       '/',
		R:           150,
		G:           150,
		B:           150,
		Value:       120,
		AttackBonus: 8,
		MinDepth:    1,
		DropWeight:  35,
	},
	ItemTypeMace: {
		Name:        "Steel Mace",
		Description: "Crushes armor",
		Category:    ItemCategoryWeapon,
		Slot:        EquipSlotWeapon,
		Rarity:      RarityRare,
		Glyph:       '/',
		R:           180,
		G:           180,
		B:           200,
		Value:       200,
		AttackBonus: 10,
		MinDepth:    2,
		DropWeight:  20,
	},
	ItemTypeStaff: {
		Name:        "Arcane Staff",
		Description: "Channels magical energy",
		Category:    ItemCategoryWeapon,
		Slot:        EquipSlotWeapon,
		Rarity:      RarityRare,
		Glyph:       '|',
		R:           148,
		G:           0,
		B:           211,
		Value:       250,
		AttackBonus: 12,
		MinDepth:    3,
		DropWeight:  15,
	},

	// Head Armor
	ItemTypeLeatherCap: {
		Name:         "Leather Cap",
		Description:  "Basic head protection",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotHead,
		Rarity:       RarityCommon,
		Glyph:        '[',
		R:            139,
		G:            90,
		B:            43,
		Value:        20,
		DefenseBonus: 1,
		MinDepth:     0,
		DropWeight:   50,
	},
	ItemTypeIronHelm: {
		Name:         "Iron Helm",
		Description:  "Solid iron protection",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotHead,
		Rarity:       RarityUncommon,
		Glyph:        '[',
		R:            150,
		G:            150,
		B:            150,
		Value:        60,
		DefenseBonus: 2,
		MinDepth:     1,
		DropWeight:   35,
	},
	ItemTypeSteelHelm: {
		Name:         "Steel Helm",
		Description:  "Reinforced steel helmet",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotHead,
		Rarity:       RarityRare,
		Glyph:        '[',
		R:            200,
		G:            200,
		B:            210,
		Value:        150,
		DefenseBonus: 4,
		MinDepth:     2,
		DropWeight:   20,
	},

	// Body Armor
	ItemTypeClothRobe: {
		Name:         "Cloth Robe",
		Description:  "Light and comfortable",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotBody,
		Rarity:       RarityCommon,
		Glyph:        '[',
		R:            100,
		G:            100,
		B:            180,
		Value:        15,
		DefenseBonus: 1,
		MinDepth:     0,
		DropWeight:   60,
	},
	ItemTypeLeatherArmor: {
		Name:         "Leather Armor",
		Description:  "Flexible protection",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotBody,
		Rarity:       RarityCommon,
		Glyph:        '[',
		R:            139,
		G:            90,
		B:            43,
		Value:        50,
		DefenseBonus: 3,
		MinDepth:     0,
		DropWeight:   45,
	},
	ItemTypeChainmail: {
		Name:         "Chainmail",
		Description:  "Interlocking metal rings",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotBody,
		Rarity:       RarityUncommon,
		Glyph:        '[',
		R:            170,
		G:            170,
		B:            170,
		Value:        120,
		DefenseBonus: 5,
		MinDepth:     1,
		DropWeight:   30,
	},
	ItemTypePlateMail: {
		Name:         "Plate Mail",
		Description:  "Heavy plate armor",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotBody,
		Rarity:       RarityRare,
		Glyph:        '[',
		R:            200,
		G:            200,
		B:            200,
		Value:        300,
		DefenseBonus: 8,
		MinDepth:     2,
		DropWeight:   15,
	},

	// Hands
	ItemTypeLeatherGloves: {
		Name:         "Leather Gloves",
		Description:  "Protects your hands",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotHands,
		Rarity:       RarityCommon,
		Glyph:        '[',
		R:            139,
		G:            90,
		B:            43,
		Value:        15,
		DefenseBonus: 1,
		MinDepth:     0,
		DropWeight:   50,
	},
	ItemTypeIronGauntlets: {
		Name:         "Iron Gauntlets",
		Description:  "Heavy hand protection",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotHands,
		Rarity:       RarityUncommon,
		Glyph:        '[',
		R:            150,
		G:            150,
		B:            150,
		Value:        45,
		DefenseBonus: 2,
		AttackBonus:  1,
		MinDepth:     1,
		DropWeight:   30,
	},

	// Feet
	ItemTypeLeatherBoots: {
		Name:         "Leather Boots",
		Description:  "Comfortable footwear",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotFeet,
		Rarity:       RarityCommon,
		Glyph:        '[',
		R:            139,
		G:            90,
		B:            43,
		Value:        15,
		DefenseBonus: 1,
		MinDepth:     0,
		DropWeight:   50,
	},
	ItemTypeIronBoots: {
		Name:         "Iron Boots",
		Description:  "Heavy metal boots",
		Category:     ItemCategoryArmor,
		Slot:         EquipSlotFeet,
		Rarity:       RarityUncommon,
		Glyph:        '[',
		R:            150,
		G:            150,
		B:            150,
		Value:        45,
		DefenseBonus: 2,
		MinDepth:     1,
		DropWeight:   30,
	},

	// Accessories
	ItemTypeRing: {
		Name:        "Ring of Strength",
		Description: "Increases attack power",
		Category:    ItemCategoryAccessory,
		Slot:        EquipSlotAccessory,
		Rarity:      RarityRare,
		Glyph:       '=',
		R:           255,
		G:           215,
		B:           0,
		Value:       200,
		AttackBonus: 3,
		MinDepth:    2,
		DropWeight:  10,
	},
	ItemTypeAmulet: {
		Name:         "Amulet of Protection",
		Description:  "Grants defensive power",
		Category:     ItemCategoryAccessory,
		Slot:         EquipSlotAccessory,
		Rarity:       RarityRare,
		Glyph:        '"',
		R:            0,
		G:            255,
		B:            127,
		Value:        200,
		DefenseBonus: 3,
		HealthBonus:  20,
		MinDepth:     2,
		DropWeight:   10,
	},

	// Misc
	ItemTypeGold: {
		Name:        "Gold",
		Description: "Currency",
		Category:    ItemCategoryMisc,
		Slot:        EquipSlotNone,
		Rarity:      RarityCommon,
		Glyph:       '$',
		R:           255,
		G:           215,
		B:           0,
		Value:       1,
		Stackable:   true,
		MaxStack:    9999,
		MinDepth:    0,
		DropWeight:  150,
	},
	ItemTypeGem: {
		Name:        "Gem",
		Description: "A valuable gemstone",
		Category:    ItemCategoryMisc,
		Slot:        EquipSlotNone,
		Rarity:      RarityUncommon,
		Glyph:       '*',
		R:           138,
		G:           43,
		B:           226,
		Value:       100,
		Stackable:   true,
		MaxStack:    50,
		MinDepth:    1,
		DropWeight:  25,
	},
	ItemTypeKey: {
		Name:        "Dungeon Key",
		Description: "Opens locked doors",
		Category:    ItemCategoryMisc,
		Slot:        EquipSlotNone,
		Rarity:      RarityUncommon,
		Glyph:       'k',
		R:           255,
		G:           223,
		B:           0,
		Value:       50,
		Stackable:   true,
		MaxStack:    10,
		MinDepth:    0,
		DropWeight:  20,
	},
}

// GetItemTypesForDepth returns all item types that can spawn at the given dungeon depth.
func GetItemTypesForDepth(depth int) []ItemType {
	// Define order explicitly for deterministic results
	allTypes := []ItemType{
		ItemTypeHealthPotion, ItemTypeManaPotion, ItemTypeStrengthPotion, ItemTypeDefensePotion, ItemTypeFood,
		ItemTypeDagger, ItemTypeSword, ItemTypeAxe, ItemTypeMace, ItemTypeStaff,
		ItemTypeLeatherCap, ItemTypeIronHelm, ItemTypeSteelHelm,
		ItemTypeClothRobe, ItemTypeLeatherArmor, ItemTypeChainmail, ItemTypePlateMail,
		ItemTypeLeatherGloves, ItemTypeIronGauntlets,
		ItemTypeLeatherBoots, ItemTypeIronBoots,
		ItemTypeRing, ItemTypeAmulet,
		ItemTypeGold, ItemTypeGem, ItemTypeKey,
	}

	var types []ItemType
	for _, itemType := range allTypes {
		if def, ok := ItemDefinitions[itemType]; ok && depth >= def.MinDepth {
			types = append(types, itemType)
		}
	}
	return types
}

// GetDefinition returns the definition for an item type.
func GetItemDefinition(itemType ItemType) (ItemDefinition, bool) {
	def, ok := ItemDefinitions[itemType]
	return def, ok
}
