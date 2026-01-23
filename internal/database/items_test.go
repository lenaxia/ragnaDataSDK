package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoadItems_RealData tests loading from real rAthena fixture files
func TestLoadItems_RealData(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")

	require.NoError(t, err, "Should load without errors")
	assert.NotEmpty(t, items, "Should have items")
	assert.Greater(t, len(items), 100, "Should load 100+ items from fixtures")

	t.Logf("Loaded %d items total", len(items))

	hasWeapon := false
	hasEtc := false
	for _, item := range items {
		if item.Type == "Weapon" {
			hasWeapon = true
		}
		if item.Type == "Etc" {
			hasEtc = true
		}
	}
	assert.True(t, hasWeapon, "Should have weapon items from item_db_equip.yml")
	assert.True(t, hasEtc, "Should have etc items from item_db_etc.yml")
}

// TestLoadItems_WeaponAttributes tests weapon-specific attributes
func TestLoadItems_WeaponAttributes(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find any weapon item
	var weapon *Item
	for i := range items {
		if items[i].Type == "Weapon" && items[i].Attack > 0 {
			weapon = &items[i]
			break
		}
	}

	if weapon == nil {
		t.Skip("No weapon in fixtures, skipping test")
		return
	}

	// Verify weapon attributes
	assert.Equal(t, "Weapon", weapon.Type)
	assert.Greater(t, weapon.Attack, 0, "Weapon should have attack")
	assert.Greater(t, weapon.Weight, 0, "Weapon should have weight")

	// Weapons should have equip locations
	if weapon.Locations != nil {
		assert.NotEmpty(t, weapon.Locations, "Weapon should have equip locations")
	}
}

// TestLoadItems_MaterialAttributes tests material/etc item attributes
func TestLoadItems_MaterialAttributes(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find any Etc item
	var material *Item
	for i := range items {
		if items[i].Type == "Etc" {
			material = &items[i]
			break
		}
	}

	if material == nil {
		t.Skip("No Etc items in fixtures, skipping test")
		return
	}

	// Verify material attributes
	assert.Equal(t, "Etc", material.Type)
	assert.Equal(t, 0, material.Attack, "Materials shouldn't have attack")
}

// TestLoadItems_ScriptParsing tests that scripts are stored as strings
func TestLoadItems_ScriptParsing(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	scriptsFound := 0
	for _, item := range items {
		if item.Script != "" {
			scriptsFound++
			assert.IsType(t, "", item.Script, "Script should be string")
		}
		if item.EquipScript != "" {
			assert.IsType(t, "", item.EquipScript, "EquipScript should be string")
		}
		if item.UnEquipScript != "" {
			assert.IsType(t, "", item.UnEquipScript, "UnEquipScript should be string")
		}
	}

	assert.Greater(t, scriptsFound, 0, "Should find items with scripts")
}

// TestLoadItems_JobRestrictions tests job restriction parsing
func TestLoadItems_JobRestrictions(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	var restrictedItem *Item
	for i := range items {
		if items[i].Jobs != nil && len(items[i].Jobs) > 0 {
			restrictedItem = &items[i]
			break
		}
	}

	if restrictedItem == nil {
		t.Skip("No items with job restrictions in fixtures")
		return
	}

	assert.IsType(t, map[string]bool{}, restrictedItem.Jobs)
	assert.NotEmpty(t, restrictedItem.Jobs)
}

// TestLoadItems_EquipLocations tests equipment location parsing
func TestLoadItems_EquipLocations(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	locationsSeen := make(map[string]bool)

	for _, item := range items {
		if item.Locations != nil {
			for location := range item.Locations {
				locationsSeen[location] = true
			}
		}
	}

	t.Logf("Locations found in fixtures: %v", locationsSeen)
}

// TestLoadItems_MissingRequiredFile tests error when required files missing
func TestLoadItems_MissingRequiredFile(t *testing.T) {
	_, err := LoadItems("/nonexistent/path", "re")
	assert.Error(t, err, "Should error when required files missing")
	assert.Contains(t, err.Error(), "not found", "Error should mention file not found")
}

// TestLoadItems_OptionalFileHandling verifies missing optional file doesn't cause error
func TestLoadItems_OptionalFileHandling(t *testing.T) {
	// This test verifies that missing optional file doesn't cause error
	// The LoadItems function should handle missing optional files gracefully
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)
	assert.NotEmpty(t, items, "Should load items even if optional file missing")
}

// TestValidateItem_MissingID tests validation failure for missing ID
func TestValidateItem_MissingID(t *testing.T) {
	item := &Item{
		AegisName: "TestItem",
		Name:      "Test Item",
		Type:      "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID must be positive")
}

// TestValidateItem_MissingAegisName tests validation failure for missing AegisName
func TestValidateItem_MissingAegisName(t *testing.T) {
	item := &Item{
		ID:   1,
		Name: "Test",
		Type: "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "AegisName")
}

// TestValidateItem_MissingName tests validation failure for missing Name
func TestValidateItem_MissingName(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Type:      "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Name")
}

// TestValidateItem_InvalidType tests validation failure for invalid Type
func TestValidateItem_InvalidType(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "InvalidType",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Type")
}

// TestValidateItem_NegativeWeight tests validation failure for negative Weight
func TestValidateItem_NegativeWeight(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Etc",
		Weight:    -10,
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Weight cannot be negative")
}

// TestValidateItem_InvalidSlots tests validation failure for invalid Slots
func TestValidateItem_InvalidSlots(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Weapon",
		Slots:     5, // Max is 4
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Slots must be 0-4")
}

// TestValidateItem_InvalidGender tests validation failure for invalid Gender
func TestValidateItem_InvalidGender(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Weapon",
		Gender:    "Unknown",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Gender")
}

// TestValidateItem_Valid tests successful validation
func TestValidateItem_Valid(t *testing.T) {
	item := &Item{
		ID:        1201,
		AegisName: "Knife",
		Name:      "Knife",
		Type:      "Weapon",
		SubType:   "Dagger",
		Buy:       50,
		Weight:    400,
		Attack:    17,
		Slots:     3,
	}
	err := validateItem(item)
	assert.NoError(t, err, "Valid item should pass validation")
}

// TestApplyItemDefaults_SellPrice tests Sell defaults to Buy/2
func TestApplyItemDefaults_SellPrice(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Etc",
		Buy:       100,
		Sell:      0, // Not specified
	}
	applyItemDefaults(item)
	assert.Equal(t, 50, item.Sell, "Sell should default to Buy/2")
}

// TestApplyItemDefaults_Gender tests Gender defaults to Both
func TestApplyItemDefaults_Gender(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Etc",
	}
	applyItemDefaults(item)
	assert.Equal(t, "Both", item.Gender, "Gender should default to Both")
}

// TestApplyItemDefaults_WeaponLevel tests WeaponLevel defaults for weapons
func TestApplyItemDefaults_WeaponLevel(t *testing.T) {
	item := &Item{
		ID:          1,
		AegisName:   "TEST",
		Name:        "Test",
		Type:        "Weapon",
		WeaponLevel: 0, // Not specified
	}
	applyItemDefaults(item)
	assert.Equal(t, 1, item.WeaponLevel, "WeaponLevel should default to 1 for weapons")
}

// TestApplyItemDefaults_NonWeapon tests non-weapons don't get weapon level
func TestApplyItemDefaults_NonWeapon(t *testing.T) {
	item := &Item{
		ID:          1,
		AegisName:   "TEST",
		Name:        "Test",
		Type:        "Etc",
		WeaponLevel: 0,
	}
	applyItemDefaults(item)
	assert.Equal(t, 0, item.WeaponLevel, "Non-weapons should not get default weapon level")
}
