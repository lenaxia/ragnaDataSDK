package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBuildDropTables_Success validates that drop table builds correctly
func TestBuildDropTables_Success(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Verify drop table built
	assert.NotNil(t, db.dropIndex)
	assert.NotEmpty(t, db.dropIndex)

	// Verify Jellopy (normalized: "jellopy") has drops
	drops, exists := db.GetMonstersDropping("Jellopy")
	assert.True(t, exists, "Jellopy should have monster drops")
	assert.NotEmpty(t, drops, "Jellopy should have at least one drop source")
}

// TestBuildDropTables_RateConversion validates rate conversion from rAthena format (0-10000) to decimal (0.0-1.0)
func TestBuildDropTables_RateConversion(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Find Poring's Jellopy drop (70% = 7000 in rAthena format)
	drops, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)

	var poringDrop *MonsterDropSource
	for i := range drops {
		if drops[i].MonsterID == 1002 { // Poring
			poringDrop = &drops[i]
			break
		}
	}

	require.NotNil(t, poringDrop, "Poring should drop Jellopy")
	assert.InDelta(t, 0.70, poringDrop.DropRate, 0.001, "70% (7000) should convert to 0.7")
}

// TestBuildDropTables_SortedByRate validates drops are sorted by rate (highest first)
func TestBuildDropTables_SortedByRate(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	drops, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)
	require.NotEmpty(t, drops)

	// Verify drops are sorted by rate (highest first)
	for i := 1; i < len(drops); i++ {
		assert.GreaterOrEqual(t, drops[i-1].DropRate, drops[i].DropRate,
			"Drops should be sorted by rate (highest first)")
	}
}

// TestBuildDropTables_StealProtected validates steal-protected flag is preserved
func TestBuildDropTables_StealProtected(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Find Poring Card (should be steal-protected)
	drops, exists := db.GetMonstersDropping("Poring Card")
	require.True(t, exists, "Poring Card should exist in drop table")
	require.NotEmpty(t, drops)

	// At least one should be steal-protected
	hasStealProtected := false
	for _, drop := range drops {
		if drop.StealProtected {
			hasStealProtected = true
			break
		}
	}
	assert.True(t, hasStealProtected, "Poring Card should be steal-protected")
}

// TestGetMonstersDropping_Found validates successful lookup
func TestGetMonstersDropping_Found(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	drops, exists := db.GetMonstersDropping("Jellopy")
	assert.True(t, exists)
	assert.NotEmpty(t, drops)

	// Verify structure
	for _, drop := range drops {
		assert.Greater(t, drop.MonsterID, 0)
		assert.NotEmpty(t, drop.MonsterName)
		assert.GreaterOrEqual(t, drop.DropRate, 0.0)
		assert.LessOrEqual(t, drop.DropRate, 1.0)
		assert.Greater(t, drop.Amount, 0)
	}
}

// TestGetMonstersDropping_NotFound validates lookup for non-existent item
func TestGetMonstersDropping_NotFound(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Non-existent item
	drops, exists := db.GetMonstersDropping("NonExistentItem")
	assert.False(t, exists)
	assert.Empty(t, drops)
}

// TestGetMonstersDropping_CaseInsensitive validates case-insensitive item name matching
func TestGetMonstersDropping_CaseInsensitive(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// All variations should work
	testCases := []string{"Jellopy", "jellopy", "JELLOPY", "JeLLoPy"}

	for _, testCase := range testCases {
		drops, exists := db.GetMonstersDropping(testCase)
		assert.True(t, exists, "Should find drops for: %s", testCase)
		assert.NotEmpty(t, drops, "Should have drops for: %s", testCase)
	}
}

// TestBuildDropTables_InvalidItemName validates handling of invalid item names
func TestBuildDropTables_InvalidItemName(t *testing.T) {
	db := NewDatabase("re")

	// Add items
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	// Add monster with invalid drop
	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},         // Valid
				{Item: "NonExistentItem", Rate: 1000}, // Invalid
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	// Should not error, but should log warning
	err = db.buildDropTables()
	assert.NoError(t, err, "Invalid drops should be skipped, not error")

	// Jellopy should still have drops
	drops, exists := db.GetMonstersDropping("Jellopy")
	assert.True(t, exists)
	assert.Len(t, drops, 1)
}

// TestBuildDropTables_AmountDefaultsToOne validates amount defaults to 1 when not specified
func TestBuildDropTables_AmountDefaultsToOne(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000, Amount: 0}, // Amount not specified
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	err = db.buildDropTables()
	require.NoError(t, err)

	drops, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)
	require.Len(t, drops, 1)
	assert.Equal(t, 1, drops[0].Amount, "Amount should default to 1")
}

// TestBuildDropTables_AmountGreaterThanOne validates amount > 1 is preserved
func TestBuildDropTables_AmountGreaterThanOne(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000, Amount: 3}, // Drops 3 at a time
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	err = db.buildDropTables()
	require.NoError(t, err)

	drops, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)
	require.Len(t, drops, 1)
	assert.Equal(t, 3, drops[0].Amount)
}

// TestBuildDropTables_MVPDrops validates MVP drops are flagged correctly
func TestBuildDropTables_MVPDrops(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 999, AegisName: "Rare_Item", Name: "Rare Item", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "MVP_BOSS",
			Name:      "MVP Boss",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000}, // Regular drop
			},
			MvpDrops: []Drop{
				{Item: "Rare_Item", Rate: 10000}, // MVP drop
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	err = db.buildDropTables()
	require.NoError(t, err)

	// Check regular drop
	jellopies, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)
	require.Len(t, jellopies, 1)
	assert.False(t, jellopies[0].IsMVPDrop, "Regular drop should not be flagged as MVP drop")

	// Check MVP drop
	rareItems, exists := db.GetMonstersDropping("Rare Item")
	require.True(t, exists)
	require.Len(t, rareItems, 1)
	assert.True(t, rareItems[0].IsMVPDrop, "MVP drop should be flagged as such")
}

// TestBuildDropTables_MultipleMonsters validates items dropped by multiple monsters
func TestBuildDropTables_MultipleMonsters(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	drops, exists := db.GetMonstersDropping("Jellopy")
	require.True(t, exists)

	// Jellopy is dropped by Poring, Drops, and Lunatic in test data
	assert.GreaterOrEqual(t, len(drops), 3, "Jellopy should be dropped by at least 3 monsters")

	// Verify all expected monsters are present
	monsterNames := make(map[string]bool)
	for _, drop := range drops {
		monsterNames[drop.MonsterName] = true
	}

	assert.True(t, monsterNames["Poring"], "Poring should drop Jellopy")
	assert.True(t, monsterNames["Drops"], "Drops should drop Jellopy")
	assert.True(t, monsterNames["Lunatic"], "Lunatic should drop Jellopy")
}

// TestBuildDropTables_EmptyDropsList validates monsters with no drops don't cause errors
func TestBuildDropTables_EmptyDropsList(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops:     []Drop{}, // Empty drops list
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	// Should not error
	err = db.buildDropTables()
	assert.NoError(t, err)
}

// setupTestDatabaseWithDrops creates a test database with sample drop data
func setupTestDatabaseWithDrops(t *testing.T) *Database {
	t.Helper()

	db := NewDatabase("re")

	// Setup items
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 512, AegisName: "Apple", Name: "Apple", Type: "Healing"},
		{ID: 4001, AegisName: "Poring_Card", Name: "Poring Card", Type: "Card"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	// Setup monsters with drops
	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},                        // 70%
				{Item: "Apple", Rate: 1000},                          // 10%
				{Item: "Poring_Card", Rate: 1, StealProtected: true}, // 0.01%
			},
		},
		{
			ID:        1113,
			AegisName: "DROPS",
			Name:      "Drops",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 3000}, // 30%
				{Item: "Apple", Rate: 5000},   // 50%
			},
		},
		{
			ID:        1063,
			AegisName: "LUNATIC",
			Name:      "Lunatic",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 1250}, // 12.5%
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	// Build drop table
	err = db.buildDropTables()
	require.NoError(t, err)

	return db
}
