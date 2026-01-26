// Package integration contains integration tests for the game.
package integration

import (
	"testing"

	"github.com/ihavespoons/gametime/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestInventoryPickupWorkflow tests picking up items from the ground.
func TestInventoryPickupWorkflow(t *testing.T) {
	em := core.NewEntityManager()

	// Create player with inventory
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10)

	// Create items on the ground
	sword := em.CreateItem(core.ItemTypeSword, 5, 5)
	potion := em.CreateItem(core.ItemTypeHealthPotion, 5, 5)

	require.NotNil(t, sword)
	require.NotNil(t, potion)

	// Verify items are in entity manager
	items := em.GetItemsAt(5, 5)
	assert.Len(t, items, 2)

	// Pick up sword
	success := em.AddToInventory(player.ID, sword.ID)
	assert.True(t, success)
	assert.Equal(t, 1, player.Inventory.Count())
	assert.Nil(t, sword.Position) // Item position cleared when in inventory

	// Pick up potion
	success = em.AddToInventory(player.ID, potion.ID)
	assert.True(t, success)
	assert.Equal(t, 2, player.Inventory.Count())

	// Verify items at position decreased (though we need to check entity manager)
	// After pickup, items should have nil positions
	assert.Nil(t, sword.Position)
	assert.Nil(t, potion.Position)
}

// TestInventoryStackableItems tests stacking of stackable items.
func TestInventoryStackableItems(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10)

	// Create gold stacks
	gold1 := em.CreateItemWithStack(core.ItemTypeGold, 5, 5, 50)
	gold2 := em.CreateItemWithStack(core.ItemTypeGold, 5, 5, 30)

	require.NotNil(t, gold1)
	require.NotNil(t, gold2)
	assert.Equal(t, 50, gold1.Item.StackCount)
	assert.Equal(t, 30, gold2.Item.StackCount)

	// Pick up first gold stack
	success := em.AddToInventory(player.ID, gold1.ID)
	assert.True(t, success)
	assert.Equal(t, 1, player.Inventory.Count())

	// Pick up second gold stack - should combine with first
	success = em.AddToInventory(player.ID, gold2.ID)
	assert.True(t, success)

	// Should still be 1 stack
	assert.Equal(t, 1, player.Inventory.Count())

	// Combined stack should have 80 gold
	goldInInventory := player.Inventory.Items[0]
	assert.Equal(t, 80, goldInInventory.Item.StackCount)
}

// TestInventoryFullRejection tests that full inventory rejects new items.
func TestInventoryFullRejection(t *testing.T) {
	em := core.NewEntityManager()

	// Create player with small inventory
	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(2)

	// Fill inventory
	item1 := em.CreateItem(core.ItemTypeSword, 5, 5)
	item2 := em.CreateItem(core.ItemTypeDagger, 5, 5)
	item3 := em.CreateItem(core.ItemTypeAxe, 5, 5)

	em.AddToInventory(player.ID, item1.ID)
	em.AddToInventory(player.ID, item2.ID)

	assert.True(t, player.Inventory.IsFull())

	// Try to add third item - should fail
	success := em.AddToInventory(player.ID, item3.ID)
	assert.False(t, success)
	assert.Equal(t, 2, player.Inventory.Count())

	// Item3 should still have its position
	assert.NotNil(t, item3.Position)
}

// TestEquipmentWorkflow tests equipping and unequipping items.
func TestEquipmentWorkflow(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10).
		WithEquipment()

	// Create equippable items
	sword := em.CreateItem(core.ItemTypeSword, 5, 5)
	helmet := em.CreateItem(core.ItemTypeIronHelm, 5, 5)
	armor := em.CreateItem(core.ItemTypeChainmail, 5, 5)

	// Add to inventory
	em.AddToInventory(player.ID, sword.ID)
	em.AddToInventory(player.ID, helmet.ID)
	em.AddToInventory(player.ID, armor.ID)

	assert.Equal(t, 3, player.Inventory.Count())

	// Record base stats
	baseAttack := player.Stats.Attack
	baseDefense := player.Stats.Defense

	// Equip sword
	oldItem, success := player.EquipItem(sword.ID)
	assert.True(t, success)
	assert.Nil(t, oldItem)
	assert.Equal(t, 2, player.Inventory.Count())

	// Attack should increase from equipment bonus
	assert.Greater(t, player.GetTotalAttack(), baseAttack)

	// Equip helmet and armor
	player.EquipItem(helmet.ID)
	player.EquipItem(armor.ID)

	assert.Equal(t, 0, player.Inventory.Count())

	// Defense should increase from equipment bonuses
	assert.Greater(t, player.GetTotalDefense(), baseDefense)

	// Verify equipment slots are filled
	assert.NotNil(t, player.Equipment.Weapon)
	assert.NotNil(t, player.Equipment.Head)
	assert.NotNil(t, player.Equipment.Body)
}

// TestEquipmentSwapping tests swapping equipped items.
func TestEquipmentSwapping(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10).
		WithEquipment()

	// Create two weapons
	dagger := em.CreateItem(core.ItemTypeDagger, 5, 5)
	sword := em.CreateItem(core.ItemTypeSword, 5, 5)

	// Add both to inventory
	em.AddToInventory(player.ID, dagger.ID)
	em.AddToInventory(player.ID, sword.ID)

	// Equip dagger
	_, success := player.EquipItem(dagger.ID)
	assert.True(t, success)
	assert.Equal(t, player.Equipment.Weapon.Name, "Dagger")
	assert.Equal(t, 1, player.Inventory.Count())

	daggerAttack := player.GetTotalAttack()

	// Equip sword - should replace dagger
	oldItem, success := player.EquipItem(sword.ID)
	assert.True(t, success)
	assert.NotNil(t, oldItem)
	assert.Equal(t, "Dagger", oldItem.Name)
	assert.Equal(t, player.Equipment.Weapon.Name, "Iron Sword")

	// Dagger should be back in inventory
	assert.Equal(t, 1, player.Inventory.Count())
	assert.Equal(t, "Dagger", player.Inventory.Items[0].Name)

	// Sword should give more attack
	assert.Greater(t, player.GetTotalAttack(), daggerAttack)
}

// TestUnequipItem tests unequipping items.
func TestUnequipItem(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10).
		WithEquipment()

	sword := em.CreateItem(core.ItemTypeSword, 5, 5)
	em.AddToInventory(player.ID, sword.ID)
	player.EquipItem(sword.ID)

	assert.Equal(t, 0, player.Inventory.Count())
	assert.NotNil(t, player.Equipment.Weapon)

	attackWithSword := player.GetTotalAttack()

	// Unequip sword
	success := player.UnequipItem(core.EquipSlotWeapon)
	assert.True(t, success)

	// Sword should be in inventory
	assert.Equal(t, 1, player.Inventory.Count())
	assert.Nil(t, player.Equipment.Weapon)

	// Attack should decrease
	assert.Less(t, player.GetTotalAttack(), attackWithSword)
}

// TestUnequipWithFullInventory tests unequipping with full inventory.
func TestUnequipWithFullInventory(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(2).
		WithEquipment()

	// Equip a sword
	sword := em.CreateItem(core.ItemTypeSword, 5, 5)
	em.AddToInventory(player.ID, sword.ID)
	player.EquipItem(sword.ID)

	// Fill inventory
	item1 := em.CreateItem(core.ItemTypeDagger, 5, 5)
	item2 := em.CreateItem(core.ItemTypeAxe, 5, 5)
	em.AddToInventory(player.ID, item1.ID)
	em.AddToInventory(player.ID, item2.ID)

	assert.True(t, player.Inventory.IsFull())

	// Try to unequip - should fail because inventory is full
	success := player.UnequipItem(core.EquipSlotWeapon)
	assert.False(t, success)
	assert.NotNil(t, player.Equipment.Weapon)
}

// TestDropItem tests dropping items from inventory.
func TestDropItem(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10)

	sword := em.CreateItem(core.ItemTypeSword, 0, 0)
	em.AddToInventory(player.ID, sword.ID)

	assert.Equal(t, 1, player.Inventory.Count())
	assert.Nil(t, sword.Position)

	// Drop item
	success := em.DropItem(player.ID, sword.ID)
	assert.True(t, success)
	assert.Equal(t, 0, player.Inventory.Count())

	// Item should now have player's position
	assert.NotNil(t, sword.Position)
	assert.Equal(t, 5, sword.Position.X)
	assert.Equal(t, 5, sword.Position.Y)
}

// TestUseConsumableItem tests using consumable items.
func TestUseConsumableItem(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10)

	// Create health potion
	potion := em.CreateItem(core.ItemTypeHealthPotion, 0, 0)
	em.AddToInventory(player.ID, potion.ID)

	// Damage player
	player.TakeDamage(60)
	assert.Equal(t, 40, player.Stats.Health)

	// Use potion
	success := player.UseItem(potion.ID)
	assert.True(t, success)

	// Health should be restored
	assert.Greater(t, player.Stats.Health, 40)

	// Potion should be consumed
	assert.Equal(t, 0, player.Inventory.Count())
}

// TestEquipmentBonusesStackCorrectly tests that equipment bonuses add up.
func TestEquipmentBonusesStackCorrectly(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10).
		WithEquipment()

	baseAttack := player.Stats.Attack
	baseDefense := player.Stats.Defense

	// Get equipment with known bonuses
	sword := em.CreateItem(core.ItemTypeSword, 0, 0)     // +5 attack
	helm := em.CreateItem(core.ItemTypeIronHelm, 0, 0)   // +2 defense
	armor := em.CreateItem(core.ItemTypeChainmail, 0, 0) // +5 defense

	em.AddToInventory(player.ID, sword.ID)
	em.AddToInventory(player.ID, helm.ID)
	em.AddToInventory(player.ID, armor.ID)

	// Get expected bonuses from item definitions
	swordBonus := core.ItemDefinitions[core.ItemTypeSword].AttackBonus
	helmBonus := core.ItemDefinitions[core.ItemTypeIronHelm].DefenseBonus
	armorBonus := core.ItemDefinitions[core.ItemTypeChainmail].DefenseBonus

	// Equip all
	player.EquipItem(sword.ID)
	player.EquipItem(helm.ID)
	player.EquipItem(armor.ID)

	// Verify bonuses are correctly summed
	assert.Equal(t, baseAttack+swordBonus, player.GetTotalAttack())
	assert.Equal(t, baseDefense+helmBonus+armorBonus, player.GetTotalDefense())
}

// TestEquipmentAffectsCombat tests that equipment affects combat damage.
func TestEquipmentAffectsCombat(t *testing.T) {
	em := core.NewEntityManager()

	player := em.CreateEntity(core.EntityTypePlayer, "Hero").
		WithPosition(5, 5).
		WithStats(100, 10, 5).
		WithInventory(10).
		WithEquipment()

	enemy := em.CreateEntity(core.EntityTypeEnemy, "Goblin").
		WithStats(30, 5, 2)

	// Calculate damage without equipment
	baseDamage := core.CalculateDamage(player, enemy)

	// Equip weapon
	sword := em.CreateItem(core.ItemTypeSword, 0, 0)
	em.AddToInventory(player.ID, sword.ID)
	player.EquipItem(sword.ID)

	// Calculate damage with equipment
	equippedDamage := core.CalculateDamage(player, enemy)

	// Damage should increase with weapon
	assert.Greater(t, equippedDamage, baseDamage)
}

// TestItemDefinitionsIntegrity verifies item definitions are complete.
func TestItemDefinitionsIntegrity(t *testing.T) {
	// Test that all item types have valid definitions
	itemTypes := []core.ItemType{
		core.ItemTypeHealthPotion,
		core.ItemTypeManaPotion,
		core.ItemTypeDagger,
		core.ItemTypeSword,
		core.ItemTypeLeatherArmor,
		core.ItemTypeChainmail,
		core.ItemTypeGold,
	}

	for _, itemType := range itemTypes {
		def, ok := core.GetItemDefinition(itemType)
		assert.True(t, ok, "Item type %d should have definition", itemType)
		assert.NotEmpty(t, def.Name, "Item should have a name")
		assert.Greater(t, def.DropWeight, 0, "Item should have positive drop weight")
	}
}

// TestGetItemTypesForDepth tests depth-based item filtering.
func TestGetItemTypesForDepth(t *testing.T) {
	// Depth 0 should include basic items
	depth0Items := core.GetItemTypesForDepth(0)
	assert.NotEmpty(t, depth0Items)

	// Depth 0 should include health potion
	hasHealthPotion := false
	for _, itemType := range depth0Items {
		if itemType == core.ItemTypeHealthPotion {
			hasHealthPotion = true
			break
		}
	}
	assert.True(t, hasHealthPotion)

	// Higher depth should include more items
	depth3Items := core.GetItemTypesForDepth(3)
	assert.GreaterOrEqual(t, len(depth3Items), len(depth0Items))
}
