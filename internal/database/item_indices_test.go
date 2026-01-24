package database

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestItemDatabase creates a test database with indexed items for testing
func setupTestItemDatabase(t *testing.T) *Database {
	t.Helper()

	db := NewDatabase("re")
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger", Attack: 17},
		{ID: 1101, AegisName: "Sword", Name: "Sword", Type: "Weapon", SubType: "Sword", Attack: 25},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc", SubType: "", Weight: 10},
		{ID: 4001, AegisName: "Poring_Card", Name: "Poring Card", Type: "Card", SubType: ""},
	}

	err := db.buildItemIndices()
	require.NoError(t, err)

	return db
}

// Test 1: buildItemIndices() - success with valid items
func TestBuildItemIndices_Success(t *testing.T) {
	db := NewDatabase("re")

	// Add test items
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		{ID: 1101, AegisName: "Sword", Name: "Sword", Type: "Weapon", SubType: "Sword"},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc", SubType: ""},
		{ID: 4001, AegisName: "Poring_Card", Name: "Poring Card", Type: "Card", SubType: ""},
	}

	err := db.buildItemIndices()
	require.NoError(t, err)

	// Verify all three main indices built
	assert.Len(t, db.itemsByID, 4, "Should have 4 items in ID index")
	assert.Len(t, db.itemsByAegisName, 4, "Should have 4 items in AegisName index")
	assert.Len(t, db.itemsByName, 4, "Should have 4 items in Name index")

	// Verify pointers point to correct items
	knife := db.itemsByID[1201]
	assert.NotNil(t, knife)
	assert.Equal(t, "Knife", knife.Name)

	knife2 := db.itemsByAegisName["Knife"]
	assert.Equal(t, knife, knife2, "Same item should be in both indices")

	knife3 := db.itemsByName["knife"] // lowercase
	assert.Equal(t, knife, knife3, "Name index should use lowercase key")
}

// Test 2: buildItemIndices() - detect duplicate IDs (data corruption)
func TestBuildItemIndices_DuplicateID(t *testing.T) {
	db := NewDatabase("re")

	// Add items with duplicate ID (data corruption scenario)
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife"},
		{ID: 1201, AegisName: "Knife2", Name: "Knife 2"}, // Duplicate ID!
	}

	err := db.buildItemIndices()
	assert.Error(t, err, "Should detect duplicate item ID")
	assert.Contains(t, err.Error(), "BuildIndices error")
	assert.Contains(t, err.Error(), "Item ID 1201")
	assert.Contains(t, err.Error(), "duplicate ID")
	assert.Contains(t, err.Error(), "Knife")
	assert.Contains(t, err.Error(), "Knife 2")
}

// Test 3: buildItemIndices() - detect duplicate AegisNames
func TestBuildItemIndices_DuplicateAegisName(t *testing.T) {
	db := NewDatabase("re")

	// Add items with duplicate AegisName
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife"},
		{ID: 1202, AegisName: "Knife", Name: "Knife Clone"}, // Duplicate AegisName!
	}

	err := db.buildItemIndices()
	assert.Error(t, err, "Should detect duplicate AegisName")
	assert.Contains(t, err.Error(), "duplicate AegisName")
	assert.Contains(t, err.Error(), "Knife")
}

// Test 4: buildItemIndices() - allow duplicate names (quest versions)
func TestBuildItemIndices_DuplicateNameAllowed(t *testing.T) {
	db := NewDatabase("re")

	// Duplicate names are allowed in real rAthena (quest versions)
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy"},
		{ID: 9001, AegisName: "Jellopy_Quest", Name: "Jellopy"}, // Same name, different ID
	}

	err := db.buildItemIndices()
	require.NoError(t, err, "Duplicate names should be allowed")

	// First one wins for name lookup
	item, exists := db.GetItemByName("Jellopy")
	assert.True(t, exists)
	assert.Equal(t, 909, item.ID, "Should get first Jellopy by name")

	// But both are in ID index
	assert.Len(t, db.itemsByID, 2, "Both items should be in ID index")

	// And AegisName index
	jelly1, _ := db.GetItemByAegisName("Jellopy")
	jelly2, _ := db.GetItemByAegisName("Jellopy_Quest")
	assert.NotEqual(t, jelly1.ID, jelly2.ID, "Different AegisNames should return different items")
}

// Test 5: GetItemByID() - found case
func TestGetItemByID_Found(t *testing.T) {
	db := setupTestItemDatabase(t)

	item, exists := db.GetItemByID(1201)
	assert.True(t, exists, "Knife should be found")
	assert.NotNil(t, item)
	assert.Equal(t, "Knife", item.Name)
	assert.Equal(t, "Knife", item.AegisName)
	assert.Equal(t, 17, item.Attack)
}

// Test 6: GetItemByID() - not found case
func TestGetItemByID_NotFound(t *testing.T) {
	db := setupTestItemDatabase(t)

	item, exists := db.GetItemByID(99999)
	assert.False(t, exists, "Nonexistent item should not be found")
	assert.Nil(t, item)
}

// Test 7: GetItemByAegisName() - found case
func TestGetItemByAegisName_Found(t *testing.T) {
	db := setupTestItemDatabase(t)

	item, exists := db.GetItemByAegisName("Knife")
	assert.True(t, exists, "Knife should be found")
	assert.Equal(t, 1201, item.ID)
	assert.Equal(t, "Knife", item.Name)
}

// Test 8: GetItemByAegisName() - case sensitive
func TestGetItemByAegisName_CaseSensitive(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Correct case - should work
	item, exists := db.GetItemByAegisName("Knife")
	assert.True(t, exists, "Knife (PascalCase) should be found")
	assert.NotNil(t, item)

	// Wrong case - should NOT work (AegisName is case-sensitive)
	item, exists = db.GetItemByAegisName("knife")
	assert.False(t, exists, "knife (lowercase) should NOT be found - AegisName is case-sensitive")
	assert.Nil(t, item)

	// Another wrong case
	item, exists = db.GetItemByAegisName("KNIFE")
	assert.False(t, exists, "KNIFE (uppercase) should NOT be found")
	assert.Nil(t, item)
}

// Test 9: GetItemByName() - case insensitive (7 variations)
func TestGetItemByName_CaseInsensitive(t *testing.T) {
	db := setupTestItemDatabase(t)

	testCases := []struct {
		name         string
		input        string
		shouldFind   bool
		expectedName string
	}{
		{"Original case", "Knife", true, "Knife"},
		{"lowercase", "knife", true, "Knife"},
		{"UPPERCASE", "KNIFE", true, "Knife"},
		{"MixedCase", "KnIfE", true, "Knife"},
		{"WeirdCase", "kNiFe", true, "Knife"},
		{"With spaces", "Poring Card", true, "Poring Card"},
		{"Spaces lowercase", "poring card", true, "Poring Card"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			item, exists := db.GetItemByName(tc.input)
			if tc.shouldFind {
				assert.True(t, exists, "Should find item with name: %s", tc.input)
				assert.NotNil(t, item)
				assert.Equal(t, tc.expectedName, item.Name, "Original name should be preserved")
			} else {
				assert.False(t, exists, "Should not find: %s", tc.input)
			}
		})
	}
}

// Test 10: GetItemByName() - not found
func TestGetItemByName_NotFound(t *testing.T) {
	db := setupTestItemDatabase(t)

	item, exists := db.GetItemByName("Nonexistent Item")
	assert.False(t, exists)
	assert.Nil(t, item)

	item, exists = db.GetItemByName("Dragon Armor")
	assert.False(t, exists)
	assert.Nil(t, item)
}

// Test 11: GetItemCount()
func TestGetItemCount(t *testing.T) {
	db := setupTestItemDatabase(t)

	count := db.GetItemCount()
	assert.Equal(t, 4, count, "Should have 4 items")

	// Empty database
	emptyDB := NewDatabase("re")
	count = emptyDB.GetItemCount()
	assert.Equal(t, 0, count, "Empty database should have 0 items")
}

// Test 12: GetAllItems() - returns copy
func TestGetAllItems_ReturnsCopy(t *testing.T) {
	db := setupTestItemDatabase(t)

	items := db.GetAllItems()
	assert.Len(t, items, 4, "Should return all 4 items")

	// Verify it's a copy - modifications don't affect database
	items[0].Name = "Modified Name"
	items[0].Attack = 99999

	// Original should be unchanged
	original, _ := db.GetItemByID(1201)
	assert.Equal(t, "Knife", original.Name, "Original name should be unchanged")
	assert.Equal(t, 17, original.Attack, "Original attack should be unchanged")
}

// Test 13: Concurrent reads (100 goroutines)
func TestDatabase_ConcurrentItemReads(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Launch 100 concurrent readers
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Perform various lookups concurrently
			db.GetItemByID(1201)
			db.GetItemByName("Knife")
			db.GetItemByAegisName("Knife")
			db.GetItemCount()
			db.GetAllItems()
		}()
	}

	wg.Wait()
	// If we got here without deadlock or panic, thread safety works
	assert.True(t, true, "Concurrent reads completed without issues")
}

// Test 14: Race detector test
func TestDatabase_ItemRaceDetector(t *testing.T) {
	// Run with: go test -race
	// This test verifies there are NO race conditions during normal concurrent read operations
	// after the database is fully initialized.

	db := NewDatabase("re")

	// Initialize the database FIRST (single-threaded)
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)

	// NOW test concurrent reads (this should have NO race conditions)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				db.GetItemCount()
				db.GetItemByID(1201)
				db.GetItemByName("Knife")
				db.GetItemByAegisName("Knife")
				db.GetAllItems()
			}
		}()
	}

	wg.Wait()
	// Race detector will catch any issues with concurrent reads
}

// Test 15: Clear and rebuild indices
func TestBuildItemIndices_ClearsOldIndices(t *testing.T) {
	db := NewDatabase("re")

	// Build first set of indices
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife"},
	}
	err := db.buildItemIndices()
	require.NoError(t, err)
	assert.Len(t, db.itemsByID, 1)

	// Replace items and rebuild
	db.items = []Item{
		{ID: 1101, AegisName: "Sword", Name: "Sword"},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy"},
	}
	err = db.buildItemIndices()
	require.NoError(t, err)

	// Old indices should be cleared
	assert.Len(t, db.itemsByID, 2, "Should have 2 items after rebuild")
	_, exists := db.GetItemByID(1201)
	assert.False(t, exists, "Old item (Knife) should not exist after rebuild")

	// New items should be present
	_, exists = db.GetItemByID(1101)
	assert.True(t, exists, "New item (Sword) should exist")
}
