package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ========================================
// Element Table Tests
// ========================================

func TestLoadElementTable_Success(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)
	assert.NotNil(t, table)

	// Verify structure
	assert.NotNil(t, table.Modifiers)
	assert.NotEmpty(t, table.Modifiers)
}

func TestLoadElementTable_FireVsWater(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Fire vs Water Level 1 should be 90% (weak)
	mod := table.GetModifier("Fire", "Water", 1)
	assert.InDelta(t, 0.9, mod, 0.01, "Fire vs Water Lv1 should be 90%%")
}

func TestLoadElementTable_WaterVsFire(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Water vs Fire Level 1 should be 150% (strong)
	mod := table.GetModifier("Water", "Fire", 1)
	assert.InDelta(t, 1.5, mod, 0.01, "Water vs Fire Lv1 should be 150%%")
}

func TestLoadElementTable_FireVsEarth(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Fire vs Earth Level 1 should be 150% (strong)
	mod := table.GetModifier("Fire", "Earth", 1)
	assert.InDelta(t, 1.5, mod, 0.01, "Fire vs Earth Lv1 should be 150%%")
}

func TestLoadElementTable_SameElement(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Same element vs same element should be very low (25%)
	// Water vs Water Level 1
	mod := table.GetModifier("Water", "Water", 1)
	assert.InDelta(t, 0.25, mod, 0.01, "Water vs Water should be 25%%")

	// Fire vs Fire Level 1
	mod = table.GetModifier("Fire", "Fire", 1)
	assert.InDelta(t, 0.25, mod, 0.01, "Fire vs Fire should be 25%%")
}

func TestLoadElementTable_NeutralVsGhost(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Neutral vs Ghost should be 90%
	mod := table.GetModifier("Neutral", "Ghost", 1)
	assert.InDelta(t, 0.9, mod, 0.01, "Neutral vs Ghost Lv1 should be 90%%")
}

func TestLoadElementTable_AllLevels(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Test Fire vs Earth across all 4 levels
	level1 := table.GetModifier("Fire", "Earth", 1)
	level2 := table.GetModifier("Fire", "Earth", 2)
	level3 := table.GetModifier("Fire", "Earth", 3)
	level4 := table.GetModifier("Fire", "Earth", 4)

	assert.Greater(t, level1, 1.0, "Fire vs Earth should be strong")
	assert.GreaterOrEqual(t, level2, level1, "Higher levels should be >= lower levels")
	assert.GreaterOrEqual(t, level3, level2)
	assert.GreaterOrEqual(t, level4, level3)

	t.Logf("Fire vs Earth: Lv1=%.2f, Lv2=%.2f, Lv3=%.2f, Lv4=%.2f",
		level1, level2, level3, level4)
}

func TestElementTable_GetModifier_InvalidLevel(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Level 0 should return 1.0 (neutral)
	mod := table.GetModifier("Fire", "Water", 0)
	assert.Equal(t, 1.0, mod)

	// Level 5 should return 1.0 (neutral)
	mod = table.GetModifier("Fire", "Water", 5)
	assert.Equal(t, 1.0, mod)
}

func TestElementTable_GetModifier_InvalidElement(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Invalid attack element
	mod := table.GetModifier("InvalidElement", "Fire", 1)
	assert.Equal(t, 1.0, mod)

	// Invalid defense element
	mod = table.GetModifier("Fire", "InvalidElement", 1)
	assert.Equal(t, 1.0, mod)
}

func TestElementTable_Validate(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	warnings := table.Validate()

	// Real rAthena file should have no warnings
	if len(warnings) > 0 {
		t.Logf("Element table validation warnings: %d", len(warnings))
		for _, warning := range warnings {
			t.Logf("  - %s", warning)
		}
	}

	// Should have all 10 elements
	assert.Len(t, table.Modifiers, 10, "Should have 10 attack elements")
}

func TestLoadElementTable_InvalidFile(t *testing.T) {
	_, err := LoadElementTable("/nonexistent/file.yml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}

// ========================================
// Size Table Tests
// ========================================

func TestLoadSizeTable_Success(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)
	assert.NotNil(t, table)

	// Verify structure
	assert.NotNil(t, table.Modifiers)
}

func TestLoadSizeTable_KnuckleVsLarge(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Knuckle vs Large should be 75%
	mod := table.GetModifier("Knuckle", "Large")
	assert.InDelta(t, 0.75, mod, 0.01, "Knuckle vs Large should be 75%%")

	// Knuckle vs Small/Medium should be 100% (default)
	modSmall := table.GetModifier("Knuckle", "Small")
	assert.InDelta(t, 1.0, modSmall, 0.01, "Knuckle vs Small should be 100%%")

	modMedium := table.GetModifier("Knuckle", "Medium")
	assert.InDelta(t, 1.0, modMedium, 0.01, "Knuckle vs Medium should be 100%%")
}

func TestLoadSizeTable_WhipVsLarge(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Whip vs Large should be 75%
	mod := table.GetModifier("Whip", "Large")
	assert.InDelta(t, 0.75, mod, 0.01, "Whip vs Large should be 75%%")
}

func TestSizeTable_GetModifier_WeaponNotInTable(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Weapon not in table should default to 1.0 for all sizes
	mod := table.GetModifier("Dagger", "Small")
	assert.Equal(t, 1.0, mod, "Weapon not in table should default to 1.0")

	mod = table.GetModifier("Dagger", "Medium")
	assert.Equal(t, 1.0, mod)

	mod = table.GetModifier("Dagger", "Large")
	assert.Equal(t, 1.0, mod)
}

func TestSizeTable_GetModifier_InvalidSize(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Invalid size should return 1.0
	mod := table.GetModifier("Knuckle", "InvalidSize")
	assert.Equal(t, 1.0, mod)
}

func TestLoadSizeTable_InvalidFile(t *testing.T) {
	_, err := LoadSizeTable("/nonexistent/file.yml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}

// ========================================
// Database Integration Tests
// ========================================

func TestDatabase_LoadModifierTables(t *testing.T) {
	db := NewDatabase("re")

	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Verify element table loaded
	assert.NotNil(t, db.elementTable)

	// Test convenience method
	mod := db.GetElementModifier("Fire", "Water", 1)
	assert.Greater(t, mod, 0.0)
	assert.LessOrEqual(t, mod, 2.0)

	// Verify size table loaded
	assert.NotNil(t, db.sizeTable)

	// Test convenience method
	mod = db.GetSizeModifier("Knuckle", "Large")
	assert.InDelta(t, 0.75, mod, 0.01)
}

func TestDatabase_GetElementModifier_VariousCombinations(t *testing.T) {
	db := NewDatabase("re")
	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Test various element combinations
	testCases := []struct {
		attack  string
		defense string
		level   int
		min     float64
		max     float64
	}{
		{"Fire", "Water", 1, 0.0, 1.0},      // Fire weak vs Water
		{"Water", "Fire", 1, 1.0, 2.0},      // Water strong vs Fire
		{"Neutral", "Neutral", 1, 0.9, 1.1}, // Neutral vs Neutral ~100%
		{"Fire", "Earth", 1, 1.0, 2.0},      // Fire strong vs Earth
	}

	for _, tc := range testCases {
		t.Run(tc.attack+"_vs_"+tc.defense, func(t *testing.T) {
			mod := db.GetElementModifier(tc.attack, tc.defense, tc.level)
			assert.GreaterOrEqual(t, mod, tc.min, "Modifier should be >= min")
			assert.LessOrEqual(t, mod, tc.max, "Modifier should be <= max")
			t.Logf("%s vs %s Lv%d = %.2f", tc.attack, tc.defense, tc.level, mod)
		})
	}
}

func TestDatabase_GetSizeModifier_VariousCombinations(t *testing.T) {
	db := NewDatabase("re")
	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Test size modifiers
	testCases := []struct {
		weapon string
		size   string
	}{
		{"Knuckle", "Small"},
		{"Knuckle", "Medium"},
		{"Knuckle", "Large"},
		{"Dagger", "Small"}, // Not in table, should default to 1.0
	}

	for _, tc := range testCases {
		t.Run(tc.weapon+"_vs_"+tc.size, func(t *testing.T) {
			mod := db.GetSizeModifier(tc.weapon, tc.size)
			assert.GreaterOrEqual(t, mod, 0.0)
			assert.LessOrEqual(t, mod, 2.0)
			t.Logf("%s vs %s = %.2f", tc.weapon, tc.size, mod)
		})
	}
}
