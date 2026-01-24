package database

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDatabase creates a test database with indexed monsters for testing
func setupTestDatabase(t *testing.T) *Database {
	t.Helper()

	db := NewDatabase("re")
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring", Level: 1, HP: 50},
		{ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior", Level: 24, HP: 1200},
		{ID: 1120, AegisName: "GHOSTRING", Name: "Ghostring", Level: 85, HP: 15000},
	}

	err := db.buildMonsterIndices()
	require.NoError(t, err)

	return db
}

// Test 1: buildMonsterIndices() - success with valid monsters
func TestBuildMonsterIndices_Success(t *testing.T) {
	db := NewDatabase("re")

	// Add test monsters
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior"},
		{ID: 1120, AegisName: "GHOSTRING", Name: "Ghostring"},
	}

	err := db.buildMonsterIndices()
	require.NoError(t, err)

	// Verify all three indices built
	assert.Len(t, db.monstersByID, 3, "Should have 3 monsters in ID index")
	assert.Len(t, db.monstersByAegisName, 3, "Should have 3 monsters in AegisName index")
	assert.Len(t, db.monstersByName, 3, "Should have 3 monsters in Name index")

	// Verify pointers point to correct monsters
	poring := db.monstersByID[1002]
	assert.NotNil(t, poring)
	assert.Equal(t, "Poring", poring.Name)

	poring2 := db.monstersByAegisName["PORING"]
	assert.Equal(t, poring, poring2, "Same monster should be in both indices")

	poring3 := db.monstersByName["poring"] // lowercase
	assert.Equal(t, poring, poring3, "Name index should use lowercase key")
}

// Test 2: buildMonsterIndices() - detect duplicate IDs (data corruption)
func TestBuildMonsterIndices_DuplicateID(t *testing.T) {
	db := NewDatabase("re")

	// Add monsters with duplicate ID (data corruption scenario)
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 1002, AegisName: "PORING2", Name: "Poring 2"}, // Duplicate ID!
	}

	err := db.buildMonsterIndices()
	assert.Error(t, err, "Should detect duplicate monster ID")
	assert.Contains(t, err.Error(), "BuildIndices error")
	assert.Contains(t, err.Error(), "Monster ID 1002")
	assert.Contains(t, err.Error(), "duplicate ID")
	assert.Contains(t, err.Error(), "Poring")
	assert.Contains(t, err.Error(), "Poring 2")
}

// Test 3: buildMonsterIndices() - detect duplicate AegisNames
func TestBuildMonsterIndices_DuplicateAegisName(t *testing.T) {
	db := NewDatabase("re")

	// Add monsters with duplicate AegisName
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 1003, AegisName: "PORING", Name: "Poring Clone"}, // Duplicate AegisName!
	}

	err := db.buildMonsterIndices()
	assert.Error(t, err, "Should detect duplicate AegisName")
	assert.Contains(t, err.Error(), "duplicate AegisName")
	assert.Contains(t, err.Error(), "PORING")
}

// Test 4: buildMonsterIndices() - allow duplicate names (event versions)
func TestBuildMonsterIndices_DuplicateNameAllowed(t *testing.T) {
	db := NewDatabase("re")

	// Duplicate names are allowed in real rAthena (event versions)
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 9001, AegisName: "PORING_XMAS", Name: "Poring"}, // Same name, different ID
	}

	err := db.buildMonsterIndices()
	require.NoError(t, err, "Duplicate names should be allowed")

	// First one wins for name lookup
	monster, exists := db.GetMonsterByName("Poring")
	assert.True(t, exists)
	assert.Equal(t, 1002, monster.ID, "Should get first Poring by name")

	// But both are in ID index
	assert.Len(t, db.monstersByID, 2, "Both monsters should be in ID index")

	// And AegisName index
	poring1, _ := db.GetMonsterByAegisName("PORING")
	poring2, _ := db.GetMonsterByAegisName("PORING_XMAS")
	assert.NotEqual(t, poring1.ID, poring2.ID, "Different AegisNames should return different monsters")
}

// Test 5: GetMonsterByID() - found case
func TestGetMonsterByID_Found(t *testing.T) {
	db := setupTestDatabase(t)

	monster, exists := db.GetMonsterByID(1002)
	assert.True(t, exists, "Poring should be found")
	assert.NotNil(t, monster)
	assert.Equal(t, "Poring", monster.Name)
	assert.Equal(t, "PORING", monster.AegisName)
	assert.Equal(t, 1, monster.Level)
}

// Test 6: GetMonsterByID() - not found case
func TestGetMonsterByID_NotFound(t *testing.T) {
	db := setupTestDatabase(t)

	monster, exists := db.GetMonsterByID(99999)
	assert.False(t, exists, "Nonexistent monster should not be found")
	assert.Nil(t, monster)
}

// Test 7: GetMonsterByAegisName() - found case
func TestGetMonsterByAegisName_Found(t *testing.T) {
	db := setupTestDatabase(t)

	monster, exists := db.GetMonsterByAegisName("PORING")
	assert.True(t, exists, "PORING should be found")
	assert.Equal(t, 1002, monster.ID)
	assert.Equal(t, "Poring", monster.Name)
}

// Test 8: GetMonsterByAegisName() - case sensitive
func TestGetMonsterByAegisName_CaseSensitive(t *testing.T) {
	db := setupTestDatabase(t)

	// Correct case - should work
	monster, exists := db.GetMonsterByAegisName("PORING")
	assert.True(t, exists, "PORING (uppercase) should be found")
	assert.NotNil(t, monster)

	// Wrong case - should NOT work (AegisName is case-sensitive)
	monster, exists = db.GetMonsterByAegisName("poring")
	assert.False(t, exists, "poring (lowercase) should NOT be found - AegisName is case-sensitive")
	assert.Nil(t, monster)

	// Another wrong case
	monster, exists = db.GetMonsterByAegisName("Poring")
	assert.False(t, exists, "Poring (mixed case) should NOT be found")
	assert.Nil(t, monster)
}

// Test 9: GetMonsterByName() - case insensitive (5 variations)
func TestGetMonsterByName_CaseInsensitive(t *testing.T) {
	db := setupTestDatabase(t)

	testCases := []struct {
		name         string
		input        string
		shouldFind   bool
		expectedName string
	}{
		{"Original case", "Poring", true, "Poring"},
		{"lowercase", "poring", true, "Poring"},
		{"UPPERCASE", "PORING", true, "Poring"},
		{"MixedCase", "PoRiNg", true, "Poring"},
		{"WeirdCase", "pOrInG", true, "Poring"},
		{"With spaces", "Orc Warrior", true, "Orc Warrior"},
		{"Spaces lowercase", "orc warrior", true, "Orc Warrior"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			monster, exists := db.GetMonsterByName(tc.input)
			if tc.shouldFind {
				assert.True(t, exists, "Should find monster with name: %s", tc.input)
				assert.NotNil(t, monster)
				assert.Equal(t, tc.expectedName, monster.Name, "Original name should be preserved")
			} else {
				assert.False(t, exists, "Should not find: %s", tc.input)
			}
		})
	}
}

// Test 10: GetMonsterByName() - not found
func TestGetMonsterByName_NotFound(t *testing.T) {
	db := setupTestDatabase(t)

	monster, exists := db.GetMonsterByName("Nonexistent Monster")
	assert.False(t, exists)
	assert.Nil(t, monster)

	monster, exists = db.GetMonsterByName("Dragon")
	assert.False(t, exists)
	assert.Nil(t, monster)
}

// Test 11: GetMonsterCount()
func TestGetMonsterCount(t *testing.T) {
	db := setupTestDatabase(t)

	count := db.GetMonsterCount()
	assert.Equal(t, 3, count, "Should have 3 monsters")

	// Empty database
	emptyDB := NewDatabase("re")
	count = emptyDB.GetMonsterCount()
	assert.Equal(t, 0, count, "Empty database should have 0 monsters")
}

// Test 12: GetAllMonsters() - returns copy
func TestGetAllMonsters_ReturnsCopy(t *testing.T) {
	db := setupTestDatabase(t)

	monsters := db.GetAllMonsters()
	assert.Len(t, monsters, 3, "Should return all 3 monsters")

	// Verify it's a copy - modifications don't affect database
	monsters[0].Name = "Modified Name"
	monsters[0].HP = 99999

	// Original should be unchanged
	original, _ := db.GetMonsterByID(1002)
	assert.Equal(t, "Poring", original.Name, "Original name should be unchanged")
	assert.Equal(t, 50, original.HP, "Original HP should be unchanged")
}

// Test 13: Concurrent reads (100 goroutines)
func TestDatabase_ConcurrentReads(t *testing.T) {
	db := setupTestDatabase(t)

	// Launch 100 concurrent readers
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Perform various lookups concurrently
			db.GetMonsterByID(1002)
			db.GetMonsterByName("Poring")
			db.GetMonsterByAegisName("PORING")
			db.GetMonsterCount()
			db.GetAllMonsters()
		}()
	}

	wg.Wait()
	// If we got here without deadlock or panic, thread safety works
	assert.True(t, true, "Concurrent reads completed without issues")
}

// Test 14: Race detector test
func TestDatabase_RaceDetector(t *testing.T) {
	// Run with: go test -race
	// This test verifies there are NO race conditions during normal concurrent read operations
	// after the database is fully initialized.

	db := NewDatabase("re")

	// Initialize the database FIRST (single-threaded)
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior"},
	}
	err := db.buildMonsterIndices()
	require.NoError(t, err)

	// NOW test concurrent reads (this should have NO race conditions)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				db.GetMonsterCount()
				db.GetMonsterByID(1002)
				db.GetMonsterByName("Poring")
				db.GetMonsterByAegisName("PORING")
				db.GetAllMonsters()
			}
		}()
	}

	wg.Wait()
	// Race detector will catch any issues with concurrent reads
}

// Test 15: Clear and rebuild indices
func TestBuildMonsterIndices_ClearsOldIndices(t *testing.T) {
	db := NewDatabase("re")

	// Build first set of indices
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
	}
	err := db.buildMonsterIndices()
	require.NoError(t, err)
	assert.Len(t, db.monstersByID, 1)

	// Replace monsters and rebuild
	db.monsters = []Monster{
		{ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior"},
		{ID: 1120, AegisName: "GHOSTRING", Name: "Ghostring"},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	// Old indices should be cleared
	assert.Len(t, db.monstersByID, 2, "Should have 2 monsters after rebuild")
	_, exists := db.GetMonsterByID(1002)
	assert.False(t, exists, "Old monster (Poring) should not exist after rebuild")

	// New monsters should be present
	_, exists = db.GetMonsterByID(1023)
	assert.True(t, exists, "New monster (Orc Warrior) should exist")
}
