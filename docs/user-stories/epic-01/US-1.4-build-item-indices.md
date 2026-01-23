# User Story 1.4: Build Item Indices

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.4  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.3: Load Item Database](./US-1.3-load-item-database.md)
- **Next Story:** [US-1.5: Generate Drop Tables](./US-1.5-generate-drop-tables.md)
- **Reference Story:** [US-1.2: Build Monster Indices](./US-1.2-build-monster-indices.md)
- **Test Mocks:** [test/mocks/database_mock.go](../../../test/mocks/database_mock.go)

---

## User Story

**As a** SDK developer  
**I want to** fast lookups for items by ID, name, and AegisName  
**So that** item queries are performant (O(1) instead of O(n))

---

## Context & Background

After loading 8,000+ items from YAML files (US-1.3), we need **fast lookups**. This story mirrors US-1.2 (Monster Indices) but for items.

### Why We Need Item Indices

```go
// ❌ WITHOUT INDICES - O(n) linear search (SLOW)
func FindItemByID(items []Item, id int) *Item {
    for i := range items {
        if items[i].ID == id {
            return &items[i]  // Could check 8,000+ items
        }
    }
    return nil  // Takes ~2-10ms depending on position
}

// ✅ WITH INDICES - O(1) constant time (FAST)
func (db *Database) GetItemByID(id int) *Item {
    return db.itemsByID[id]  // Takes ~100ns
}
```

**Performance Difference:** 20,000x - 100,000x faster!

### What We're Building

Four index structures for O(1) lookups:
1. **By ID**: `map[int]*Item` - Most common lookup (for equipment calculations)
2. **By AegisName**: `map[string]*Item` - For rAthena compatibility
3. **By Name**: `map[string]*Item` - For user-friendly searches (case-insensitive)
4. **By Type/SubType**: `map[string]map[string][]*Item` - For filtering (e.g., "all daggers")

### Real-World Usage

```go
// Equipment-based damage calculation
weapon := db.GetItemByID(characterEquipment.WeaponID)
leftHand := db.GetItemByID(characterEquipment.LeftHandID)
headgear := db.GetItemByID(characterEquipment.HeadgearID)

result := calculator.CalculateDamage(character, monster, weapon, leftHand, headgear)

// Without indices: ~5ms × 3 items = 15ms
// With indices: ~100ns × 3 items = 300ns (50,000x faster!)
```

### Additional Feature: Type/SubType Filtering

Unlike monsters (which don't have subtypes), items need **filtering by category**:

```go
// Find all daggers
daggers := db.GetItemsBySubType("Weapon", "Dagger")

// Find all headgear
headgear := db.GetItemsByType("Armor", "Head_Top")

// Find all cards
cards := db.GetItemsByType("Card", "")
```

This enables UI features like "show all weapons" or "show all cards for this slot".

---

## Acceptance Criteria

### 1. Index Items by ID
- [ ] Create `map[int]*Item` index
- [ ] Map item ID → item pointer
- [ ] Handle duplicate IDs (should error - data corruption)
- [ ] O(1) lookup performance (<100ns)
- [ ] Store pointers to avoid copying large structs

### 2. Index Items by AegisName
- [ ] Create `map[string]*Item` index
- [ ] Map AegisName → item pointer
- [ ] **Case-sensitive** (AegisNames follow convention: Knife, Red_Potion, etc.)
- [ ] Handle duplicate AegisNames (should error)
- [ ] O(1) lookup performance

### 3. Index Items by Name
- [ ] Create `map[string]*Item` index
- [ ] Map normalized name → item pointer
- [ ] **Case-insensitive** lookups (normalize to lowercase)
- [ ] Handle duplicate names (keep first occurrence, don't error)
- [ ] Example: "Knife", "knife", "KNIFE" all find same item
- [ ] O(1) lookup performance

### 4. Index Items by Type and SubType
- [ ] Create `map[string]map[string][]*Item` nested index
- [ ] First key: Type (Weapon, Armor, etc.)
- [ ] Second key: SubType (Dagger, Sword, etc.) - empty string for items without SubType
- [ ] Store slice of item pointers for each Type+SubType combo
- [ ] Enable queries like "all daggers" or "all cards"
- [ ] O(1) lookup to get slice, then O(n) iteration over subset

### 5. Build Indices During Initialization
- [ ] Build all four indices in single pass over item array
- [ ] Build indices AFTER loading and validation (US-1.3)
- [ ] Indices built atomically (all or none - rollback on error)
- [ ] Return errors for invalid data (duplicate IDs/AegisNames)
- [ ] Clear old indices before rebuilding (for reload scenarios)

### 6. Thread-Safe for Concurrent Reads
- [ ] Use `sync.RWMutex` for read/write locking
- [ ] **Lock** during index building (write operation)
- [ ] **RLock** during lookups (read operations)
- [ ] Multiple goroutines can read simultaneously (no blocking)
- [ ] No race conditions (verify with `-race` flag)
- [ ] Single writer, multiple readers pattern

### 7. Provide Query Methods
- [ ] `GetItemByID(id int) (*Item, bool)` - Lookup by ID
- [ ] `GetItemByAegisName(name string) (*Item, bool)` - Lookup by AegisName
- [ ] `GetItemByName(name string) (*Item, bool)` - Case-insensitive lookup by name
- [ ] `GetItemsByType(itemType string) []*Item` - All items of a type
- [ ] `GetItemsBySubType(itemType, subType string) []*Item` - All items of type+subtype
- [ ] `GetItemCount() int` - Total item count

---

## Technical Implementation Guide

### Step 1: Extend Database Structure

**File:** `internal/database/database.go` (extend existing)

```go
package database

import (
	"fmt"
	"strings"
	"sync"
)

// Database holds all game data with fast indices
type Database struct {
	// Raw data
	monsters []Monster
	items    []Item  // NEW: from US-1.3

	// Monster indices (from US-1.2)
	monstersByID        map[int]*Monster
	monstersByAegisName map[string]*Monster
	monstersByName      map[string]*Monster

	// Item indices (NEW in US-1.4)
	itemsByID        map[int]*Item
	itemsByAegisName map[string]*Item
	itemsByName      map[string]*Item
	itemsByType      map[string]map[string][]*Item  // [Type][SubType]

	// Thread safety
	mu sync.RWMutex

	// Configuration
	mode string // "re" or "pre-re"
}

// NewDatabase creates a new database instance
func NewDatabase(mode string) *Database {
	return &Database{
		mode:                mode,
		monsters:            make([]Monster, 0),
		items:               make([]Item, 0),
		monstersByID:        make(map[int]*Monster),
		monstersByAegisName: make(map[string]*Monster),
		monstersByName:      make(map[string]*Monster),
		itemsByID:           make(map[int]*Item),
		itemsByAegisName:    make(map[string]*Item),
		itemsByName:         make(map[string]*Item),
		itemsByType:         make(map[string]map[string][]*Item),
	}
}
```

### Step 2: Build Item Indices

**File:** `internal/database/indices.go` (extend existing)

```go
// buildItemIndices creates lookup maps for fast item queries
// This function should be called after LoadItems() (US-1.3)
func (db *Database) buildItemIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices (in case of reload)
	db.itemsByID = make(map[int]*Item)
	db.itemsByAegisName = make(map[string]*Item)
	db.itemsByName = make(map[string]*Item)
	db.itemsByType = make(map[string]map[string][]*Item)

	// Build all indices in single pass O(n)
	for i := range db.items {
		item := &db.items[i]

		// Index by ID (primary key)
		if existing, exists := db.itemsByID[item.ID]; exists {
			return fmt.Errorf("duplicate item ID %d: '%s' and '%s'",
				item.ID, existing.Name, item.Name)
		}
		db.itemsByID[item.ID] = item

		// Index by AegisName (case-sensitive)
		if existing, exists := db.itemsByAegisName[item.AegisName]; exists {
			return fmt.Errorf("duplicate AegisName '%s': '%s' (ID:%d) and '%s' (ID:%d)",
				item.AegisName, existing.Name, existing.ID, item.Name, item.ID)
		}
		db.itemsByAegisName[item.AegisName] = item

		// Index by Name (case-insensitive)
		normalizedName := strings.ToLower(item.Name)
		if _, exists := db.itemsByName[normalizedName]; exists {
			// WARNING: Some item names ARE duplicated in rAthena
			// Example: "Apple" (normal) vs "Apple" (quest version with different IDs)
			// We keep the first one encountered and skip duplicates
			// This is acceptable because IDs are unique
			// Users should use GetItemByID() for precision
		} else {
			db.itemsByName[normalizedName] = item
		}

		// Index by Type and SubType
		itemType := item.Type
		subType := item.SubType
		if subType == "" {
			subType = "_default" // Use special key for items without SubType
		}

		// Ensure Type map exists
		if db.itemsByType[itemType] == nil {
			db.itemsByType[itemType] = make(map[string][]*Item)
		}

		// Append to SubType slice
		db.itemsByType[itemType][subType] = append(db.itemsByType[itemType][subType], item)
	}

	return nil
}

// GetItemByID returns an item by ID (O(1) lookup)
// Returns (item, true) if found, (nil, false) if not found
func (db *Database) GetItemByID(id int) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	item, exists := db.itemsByID[id]
	return item, exists
}

// GetItemByAegisName returns an item by AegisName (O(1) lookup)
// AegisName is case-sensitive: "Knife" works, "knife" doesn't
func (db *Database) GetItemByAegisName(aegisName string) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	item, exists := db.itemsByAegisName[aegisName]
	return item, exists
}

// GetItemByName returns an item by name (O(1) case-insensitive lookup)
// "Knife", "knife", "KNIFE" all find the same item
func (db *Database) GetItemByName(name string) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	normalizedName := strings.ToLower(name)
	item, exists := db.itemsByName[normalizedName]
	return item, exists
}

// GetItemsByType returns all items of a specific type (e.g., "Weapon", "Card")
// Returns empty slice if type not found
func (db *Database) GetItemsByType(itemType string) []*Item {
	db.mu.RLock()
	defer db.mu.RUnlock()

	result := make([]*Item, 0)

	// Get all subtypes for this type
	subTypes, exists := db.itemsByType[itemType]
	if !exists {
		return result
	}

	// Collect all items across all subtypes
	for _, items := range subTypes {
		result = append(result, items...)
	}

	return result
}

// GetItemsBySubType returns all items of a specific type and subtype
// Example: GetItemsBySubType("Weapon", "Dagger") returns all daggers
// Returns empty slice if not found
func (db *Database) GetItemsBySubType(itemType, subType string) []*Item {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Handle items without SubType
	if subType == "" {
		subType = "_default"
	}

	// Get subtype map
	subTypes, exists := db.itemsByType[itemType]
	if !exists {
		return []*Item{}
	}

	// Get items for this subtype
	items, exists := subTypes[subType]
	if !exists {
		return []*Item{}
	}

	// Return copy of slice to prevent external modification
	result := make([]*Item, len(items))
	copy(result, items)
	return result
}

// GetItemCount returns the number of loaded items
func (db *Database) GetItemCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.items)
}

// GetAllItems returns all items (for iteration)
// Returns a copy of the slice to prevent external modification
func (db *Database) GetAllItems() []Item {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Return copy to maintain encapsulation
	result := make([]Item, len(db.items))
	copy(result, db.items)
	return result
}

// GetItemTypeStats returns statistics about item types
// Useful for debugging and diagnostics
func (db *Database) GetItemTypeStats() map[string]map[string]int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	stats := make(map[string]map[string]int)

	for itemType, subTypes := range db.itemsByType {
		stats[itemType] = make(map[string]int)
		for subType, items := range subTypes {
			stats[itemType][subType] = len(items)
		}
	}

	return stats
}
```

### Step 3: Integrate with Loader

**File:** `internal/database/loader.go` (extend existing)

```go
// Load loads the database from rAthena files
func (db *Database) Load(dbPath string) error {
	// Step 1: Load monsters from YAML (US-1.1)
	monsterFile := filepath.Join(dbPath, db.mode, "mob_db.yml")
	monsters, err := LoadMonsters(monsterFile)
	if err != nil {
		return fmt.Errorf("failed to load monsters: %w", err)
	}

	// Step 2: Load items from YAML (US-1.3)
	items, err := LoadItems(dbPath, db.mode)
	if err != nil {
		return fmt.Errorf("failed to load items: %w", err)
	}

	// Step 3: Store in database
	db.mu.Lock()
	db.monsters = monsters
	db.items = items
	db.mu.Unlock()

	// Step 4: Build monster indices (US-1.2)
	if err := db.buildMonsterIndices(); err != nil {
		return fmt.Errorf("failed to build monster indices: %w", err)
	}

	// Step 5: Build item indices (US-1.4)
	if err := db.buildItemIndices(); err != nil {
		return fmt.Errorf("failed to build item indices: %w", err)
	}

	fmt.Printf("Loaded %d monsters and %d items with indices\n",
		len(monsters), len(items))
	return nil
}
```

### Step 4: Write Comprehensive Tests

**File:** `internal/database/item_indices_test.go` (NEW FILE)

```go
package database

import (
	"sync"
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
	assert.Len(t, db.itemsByID, 4)
	assert.Len(t, db.itemsByAegisName, 4)
	assert.Len(t, db.itemsByName, 4)

	// Verify type index built
	assert.Len(t, db.itemsByType, 3, "Should have 3 types: Weapon, Etc, Card")
	assert.Len(t, db.itemsByType["Weapon"], 2, "Should have 2 weapon subtypes")
	assert.Len(t, db.itemsByType["Weapon"]["Dagger"], 1, "Should have 1 dagger")
	assert.Len(t, db.itemsByType["Weapon"]["Sword"], 1, "Should have 1 sword")
}

func TestBuildItemIndices_DuplicateID(t *testing.T) {
	db := NewDatabase("re")

	// Add items with duplicate ID (data corruption)
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon"},
		{ID: 1201, AegisName: "Knife2", Name: "Knife 2", Type: "Weapon"},
	}

	err := db.buildItemIndices()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate item ID 1201")
}

func TestBuildItemIndices_DuplicateAegisName(t *testing.T) {
	db := NewDatabase("re")

	// Add items with duplicate AegisName
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon"},
		{ID: 1202, AegisName: "Knife", Name: "Knife Clone", Type: "Weapon"},
	}

	err := db.buildItemIndices()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate AegisName")
}

func TestBuildItemIndices_DuplicateNameAllowed(t *testing.T) {
	db := NewDatabase("re")

	// Duplicate names are allowed (real scenario: quest versions)
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 9001, AegisName: "Jellopy_Quest", Name: "Jellopy", Type: "Etc"},
	}

	err := db.buildItemIndices()
	require.NoError(t, err, "Duplicate names should be allowed")

	// First one wins
	item, exists := db.GetItemByName("Jellopy")
	assert.True(t, exists)
	assert.Equal(t, 909, item.ID, "Should get first Jellopy")
}

func TestGetItemByID(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Found
	item, exists := db.GetItemByID(1201)
	assert.True(t, exists)
	assert.NotNil(t, item)
	assert.Equal(t, "Knife", item.Name)

	// Not found
	item, exists = db.GetItemByID(99999)
	assert.False(t, exists)
	assert.Nil(t, item)
}

func TestGetItemByAegisName(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Found (correct case)
	item, exists := db.GetItemByAegisName("Knife")
	assert.True(t, exists)
	assert.Equal(t, 1201, item.ID)

	// Not found (case sensitive - lowercase doesn't work)
	item, exists = db.GetItemByAegisName("knife")
	assert.False(t, exists, "AegisName is case-sensitive")

	// Not found (doesn't exist)
	item, exists = db.GetItemByAegisName("NonexistentItem")
	assert.False(t, exists)
}

func TestGetItemByName_CaseInsensitive(t *testing.T) {
	db := setupTestItemDatabase(t)

	testCases := []string{
		"Knife",      // Original case
		"knife",      // lowercase
		"KNIFE",      // uppercase
		"KnIfE",      // mixed case
		"kNiFe",      // weird case
	}

	for _, name := range testCases {
		t.Run(name, func(t *testing.T) {
			item, exists := db.GetItemByName(name)
			assert.True(t, exists, "Should find item with name: %s", name)
			assert.NotNil(t, item)
			assert.Equal(t, 1201, item.ID)
			assert.Equal(t, "Knife", item.Name, "Original name preserved")
		})
	}
}

func TestGetItemByName_NotFound(t *testing.T) {
	db := setupTestItemDatabase(t)

	item, exists := db.GetItemByName("Nonexistent Item")
	assert.False(t, exists)
	assert.Nil(t, item)
}

func TestGetItemsByType(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Get all weapons
	weapons := db.GetItemsByType("Weapon")
	assert.Len(t, weapons, 2, "Should have 2 weapons")

	// Verify both weapons present
	weaponIDs := make(map[int]bool)
	for _, weapon := range weapons {
		weaponIDs[weapon.ID] = true
	}
	assert.True(t, weaponIDs[1201], "Should have Knife")
	assert.True(t, weaponIDs[1101], "Should have Sword")

	// Get all cards
	cards := db.GetItemsByType("Card")
	assert.Len(t, cards, 1)
	assert.Equal(t, 4001, cards[0].ID)

	// Get nonexistent type
	invalid := db.GetItemsByType("InvalidType")
	assert.Empty(t, invalid)
}

func TestGetItemsBySubType(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Get all daggers
	daggers := db.GetItemsBySubType("Weapon", "Dagger")
	assert.Len(t, daggers, 1)
	assert.Equal(t, 1201, daggers[0].ID)
	assert.Equal(t, "Knife", daggers[0].Name)

	// Get all swords
	swords := db.GetItemsBySubType("Weapon", "Sword")
	assert.Len(t, swords, 1)
	assert.Equal(t, 1101, swords[0].ID)

	// Get items without subtype (using empty string or "_default")
	etc := db.GetItemsBySubType("Etc", "")
	assert.Len(t, etc, 1)
	assert.Equal(t, 909, etc[0].ID)

	// Get nonexistent subtype
	invalid := db.GetItemsBySubType("Weapon", "Axe")
	assert.Empty(t, invalid)
}

func TestGetItemCount(t *testing.T) {
	db := setupTestItemDatabase(t)

	count := db.GetItemCount()
	assert.Equal(t, 4, count)
}

func TestGetAllItems(t *testing.T) {
	db := setupTestItemDatabase(t)

	items := db.GetAllItems()
	assert.Len(t, items, 4)

	// Verify it's a copy (modifications don't affect database)
	items[0].Name = "Modified"

	original, _ := db.GetItemByID(1201)
	assert.Equal(t, "Knife", original.Name, "Original should be unchanged")
}

func TestGetItemTypeStats(t *testing.T) {
	db := setupTestItemDatabase(t)

	stats := db.GetItemTypeStats()

	// Verify stats structure
	assert.Len(t, stats, 3, "Should have 3 types")
	assert.Contains(t, stats, "Weapon")
	assert.Contains(t, stats, "Etc")
	assert.Contains(t, stats, "Card")

	// Verify weapon subtypes
	assert.Len(t, stats["Weapon"], 2, "Weapons should have 2 subtypes")
	assert.Equal(t, 1, stats["Weapon"]["Dagger"])
	assert.Equal(t, 1, stats["Weapon"]["Sword"])

	// Verify etc items (no subtype)
	assert.Equal(t, 1, stats["Etc"]["_default"])

	// Verify cards (no subtype)
	assert.Equal(t, 1, stats["Card"]["_default"])
}

func TestDatabase_ConcurrentItemReads(t *testing.T) {
	db := setupTestItemDatabase(t)

	// Launch 100 concurrent readers
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Perform various lookups
			db.GetItemByID(1201)
			db.GetItemByName("Knife")
			db.GetItemByAegisName("Knife")
			db.GetItemsByType("Weapon")
			db.GetItemsBySubType("Weapon", "Dagger")
			db.GetItemCount()
		}()
	}

	wg.Wait()
	// If we got here without deadlock or panic, thread safety works
}

func TestDatabase_ItemRaceDetector(t *testing.T) {
	// Run with: go test -race
	db := NewDatabase("re")

	// Simulate concurrent access during/after loading
	var wg sync.WaitGroup

	// Writer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		db.items = []Item{
			{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		}
		db.buildItemIndices()
	}()

	// Reader goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				db.GetItemCount()
				db.GetItemByID(1201)
				db.GetItemsByType("Weapon")
			}
		}()
	}

	wg.Wait()
}

func TestBuildItemIndices_TypeIndexNoSubType(t *testing.T) {
	db := NewDatabase("re")

	// Items without SubType (like materials, cards)
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc", SubType: ""},
		{ID: 910, AegisName: "Garlet", Name: "Garlet", Type: "Etc", SubType: ""},
		{ID: 4001, AegisName: "Poring_Card", Name: "Poring Card", Type: "Card", SubType: ""},
	}

	err := db.buildItemIndices()
	require.NoError(t, err)

	// Verify items without SubType use "_default" key
	assert.Len(t, db.itemsByType["Etc"]["_default"], 2)
	assert.Len(t, db.itemsByType["Card"]["_default"], 1)

	// Verify GetItemsBySubType works with empty string
	etc := db.GetItemsBySubType("Etc", "")
	assert.Len(t, etc, 2)
}

func TestBuildItemIndices_MixedSubTypes(t *testing.T) {
	db := NewDatabase("re")

	// Mix of items with and without SubType
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		{ID: 1101, AegisName: "Sword", Name: "Sword", Type: "Weapon", SubType: "Sword"},
		{ID: 1701, AegisName: "Bow", Name: "Bow", Type: "Weapon", SubType: "Bow"},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc", SubType: ""},
	}

	err := db.buildItemIndices()
	require.NoError(t, err)

	// Verify weapons have 3 subtypes
	assert.Len(t, db.itemsByType["Weapon"], 3)

	// Verify etc has 1 subtype (_default)
	assert.Len(t, db.itemsByType["Etc"], 1)

	// Get all weapons (across all subtypes)
	weapons := db.GetItemsByType("Weapon")
	assert.Len(t, weapons, 3)
}

// Helper: setup test database with indexed items
func setupTestItemDatabase(t *testing.T) *Database {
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
```

### Step 5: Integration Test with Real Data

**File:** `internal/database/loader_test.go` (extend existing)

```go
func TestLoad_RealDataWithItems(t *testing.T) {
	db := NewDatabase("re")

	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Test monster count (from US-1.2)
	monsterCount := db.GetMonsterCount()
	assert.Greater(t, monsterCount, 10, "Should load monsters")

	// Test item count (NEW in US-1.4)
	itemCount := db.GetItemCount()
	assert.Greater(t, itemCount, 100, "Should load 100+ items")

	// Test item ID lookup
	knife, exists := db.GetItemByID(1201)
	if exists {
		assert.Equal(t, "Knife", knife.Name)
	}

	// Test item AegisName lookup
	if exists {
		knife2, exists2 := db.GetItemByAegisName("Knife")
		assert.True(t, exists2)
		assert.Equal(t, 1201, knife2.ID)
	}

	// Test case-insensitive name lookup
	testCases := []string{"knife", "Knife", "KNIFE"}
	for _, name := range testCases {
		item, exists := db.GetItemByName(name)
		if exists {
			assert.Equal(t, 1201, item.ID, "Should find with name: %s", name)
		}
	}

	// Test type filtering
	weapons := db.GetItemsByType("Weapon")
	assert.NotEmpty(t, weapons, "Should have weapons")

	cards := db.GetItemsByType("Card")
	t.Logf("Found %d cards", len(cards))

	// Test subtype filtering
	daggers := db.GetItemsBySubType("Weapon", "Dagger")
	t.Logf("Found %d daggers", len(daggers))

	// Print statistics
	stats := db.GetItemTypeStats()
	t.Logf("Item type statistics: %v", stats)
}
```

---

## Implementation Steps

### Phase 1: Extend Database Structure (30 minutes)
1. Add item index maps to `Database` struct in `database.go`
2. Initialize maps in `NewDatabase()` constructor
3. Add `items []Item` field

### Phase 2: Implement Index Building (2 hours)
1. Implement `buildItemIndices()` in `indices.go`
2. Build ID index with duplicate detection
3. Build AegisName index with duplicate detection
4. Build name index with normalization (lowercase)
5. Build type/subtype nested index
6. Handle items without SubType (use "_default" key)

### Phase 3: Implement Lookup Methods (2 hours)
1. Implement `GetItemByID()` with RLock
2. Implement `GetItemByAegisName()` with RLock
3. Implement `GetItemByName()` with normalization
4. Implement `GetItemsByType()` - collect across all subtypes
5. Implement `GetItemsBySubType()` - specific type+subtype
6. Implement `GetItemCount()`
7. Implement `GetAllItems()`
8. Implement `GetItemTypeStats()` (diagnostic)

### Phase 4: Integrate with Loader (30 minutes)
1. Update `Load()` method in `loader.go`
2. Call `LoadItems()` after `LoadMonsters()`
3. Call `buildItemIndices()` after loading
4. Handle errors appropriately

### Phase 5: Testing (3 hours)
1. Write unit tests for index building
2. Write tests for all lookup methods
3. Write case-insensitive tests
4. Write type/subtype filtering tests
5. Write thread safety tests
6. Write integration test with real data
7. Run with `-race` flag to detect race conditions
8. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test building indices with valid items
- [ ] Test detecting duplicate IDs
- [ ] Test detecting duplicate AegisNames
- [ ] Test allowing duplicate names
- [ ] Test GetItemByID found and not found
- [ ] Test GetItemByAegisName case-sensitive
- [ ] Test GetItemByName case-insensitive (5 variations)
- [ ] Test GetItemsByType returns all items of type
- [ ] Test GetItemsBySubType returns filtered items
- [ ] Test items without SubType use "_default" key
- [ ] Test mixed items (with and without SubType)
- [ ] Test GetItemCount
- [ ] Test GetAllItems returns copy
- [ ] Test GetItemTypeStats
- [ ] Test thread safety with 100 concurrent readers
- [ ] Test with real rAthena data (8,000+ items)
- [ ] Run with `-race` flag (no race conditions)
- [ ] Achieve 90%+ code coverage
- [ ] All tests pass

---

## Performance Requirements

- [ ] Build indices in <20ms for 8,000 items
- [ ] Lookup by ID: <100ns (measured with benchmarks)
- [ ] Lookup by name: <100ns
- [ ] Lookup by AegisName: <100ns
- [ ] GetItemsByType: <1µs for 100 items of same type
- [ ] GetItemsBySubType: <500ns for 10 items of same subtype
- [ ] Memory overhead: <1KB per item for indices (4 pointers × 8 bytes × 8000 = ~256KB)
- [ ] No race conditions under concurrent load
- [ ] Support 1000+ concurrent read operations

---

## Benchmark Tests

**File:** `internal/database/item_indices_bench_test.go` (NEW FILE)

```go
package database

import (
	"fmt"
	"testing"
)

func BenchmarkGetItemByID(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByID(1201)
	}
}

func BenchmarkGetItemByName(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByName("Knife")
	}
}

func BenchmarkGetItemByAegisName(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByAegisName("Knife")
	}
}

func BenchmarkGetItemsByType(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemsByType("Weapon")
	}
}

func BenchmarkGetItemsBySubType(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemsBySubType("Weapon", "Dagger")
	}
}

func BenchmarkBuildItemIndices(b *testing.B) {
	// Create database with 8000 items
	items := make([]Item, 8000)
	for i := 0; i < 8000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Item_%d", i),
			Name:      fmt.Sprintf("Item %d", i),
			Type:      "Etc",
			SubType:   "",
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db := NewDatabase("re")
		db.items = items
		db.buildItemIndices()
	}
}

func setupLargeItemBenchmarkDB(b *testing.B) *Database {
	db := NewDatabase("re")

	// Create 8000 test items with realistic distribution
	items := make([]Item, 8000)

	// 1000 weapons across different subtypes
	weaponTypes := []string{"Dagger", "Sword", "2hSword", "Bow", "Staff", "Knuckle"}
	for i := 0; i < 1000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Weapon_%d", i),
			Name:      fmt.Sprintf("Weapon %d", i),
			Type:      "Weapon",
			SubType:   weaponTypes[i%len(weaponTypes)],
		}
	}

	// 5000 etc items
	for i := 1000; i < 6000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Material_%d", i),
			Name:      fmt.Sprintf("Material %d", i),
			Type:      "Etc",
			SubType:   "",
		}
	}

	// 1000 cards
	for i := 6000; i < 7000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Card_%d", i),
			Name:      fmt.Sprintf("Card %d", i),
			Type:      "Card",
			SubType:   "",
		}
	}

	// 1000 consumables
	for i := 7000; i < 8000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Potion_%d", i),
			Name:      fmt.Sprintf("Potion %d", i),
			Type:      "Healing",
			SubType:   "",
		}
	}

	db.items = items
	db.buildItemIndices()

	return db
}
```

**Expected Benchmark Results:**
```
BenchmarkGetItemByID-8                20000000     50-100 ns/op
BenchmarkGetItemByName-8              20000000     50-100 ns/op
BenchmarkGetItemByAegisName-8         20000000     50-100 ns/op
BenchmarkGetItemsByType-8              1000000     500-2000 ns/op
BenchmarkGetItemsBySubType-8          10000000     100-500 ns/op
BenchmarkBuildItemIndices-8                100     10-20 ms/op
```

---

## Common Pitfalls to Avoid

### 1. Not Handling Items Without SubType
```go
// ❌ WRONG - crashes for items without SubType
db.itemsByType[item.Type][item.SubType] = append(...)

// ✅ CORRECT - use special key for empty SubType
subType := item.SubType
if subType == "" {
    subType = "_default"
}
db.itemsByType[item.Type][subType] = append(...)
```

### 2. Not Initializing Nested Map
```go
// ❌ WRONG - panics if Type map doesn't exist
db.itemsByType[itemType][subType] = append(...)

// ✅ CORRECT - ensure Type map exists first
if db.itemsByType[itemType] == nil {
    db.itemsByType[itemType] = make(map[string][]*Item)
}
db.itemsByType[itemType][subType] = append(...)
```

### 3. Returning Direct Slice Reference
```go
// ❌ WRONG - caller can modify internal data
func (db *Database) GetItemsByType(t string) []*Item {
    return db.itemsByType[t]["_default"]  // Direct reference!
}

// ✅ CORRECT - return copy
func (db *Database) GetItemsBySubType(t, st string) []*Item {
    items := db.itemsByType[t][st]
    result := make([]*Item, len(items))
    copy(result, items)
    return result
}
```

### 4. Forgetting Case Normalization
```go
// ❌ WRONG - case sensitive name search
db.itemsByName[item.Name] = item

// ✅ CORRECT - normalize to lowercase
normalizedName := strings.ToLower(item.Name)
db.itemsByName[normalizedName] = item
```

### 5. Using Lock Instead of RLock for Reads
```go
// ❌ WRONG - blocks all other readers (slow!)
func (db *Database) GetItemByID(id int) (*Item, bool) {
    db.mu.Lock()  // Exclusive lock
    defer db.mu.Unlock()
    // ...
}

// ✅ CORRECT - allows concurrent reads (fast!)
func (db *Database) GetItemByID(id int) (*Item, bool) {
    db.mu.RLock()  // Shared lock
    defer db.mu.RUnlock()
    // ...
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] Database struct extended with 4 item index structures
- [ ] buildItemIndices() implemented with duplicate detection
- [ ] All lookup methods implemented (ID, AegisName, Name, Type, SubType)
- [ ] Type/SubType filtering works correctly
- [ ] Items without SubType handled correctly ("_default" key)
- [ ] Thread-safe with RWMutex (Lock for writes, RLock for reads)
- [ ] Case-insensitive name lookups work correctly
- [ ] All unit tests written and passing (20+ tests)
- [ ] Thread safety tests pass (100 concurrent readers)
- [ ] Integration test with real data passes (8,000+ items)
- [ ] Benchmark tests run and meet targets (<100ns lookups)
- [ ] No race conditions (verified with `-race` flag)
- [ ] Test coverage ≥90%
- [ ] Code reviewed
- [ ] No linting errors (`go vet`, `golangci-lint`)
- [ ] Documentation comments added (godoc)
- [ ] Performance requirements met

---

## Example Usage

```go
package main

import (
	"fmt"
	"log"
	"myproject/internal/database"
)

func main() {
	// Create and load database
	db := database.NewDatabase("re")
	if err := db.Load("~/rathena/db"); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Loaded %d items with indices\n", db.GetItemCount())

	// Example 1: Lookup by ID (most common - for equipment calculations)
	if item, exists := db.GetItemByID(1201); exists {
		fmt.Printf("\nFound by ID: %s (Type: %s, SubType: %s)\n",
			item.Name, item.Type, item.SubType)
		fmt.Printf("  Attack: %d, Weight: %d\n", item.Attack, item.Weight)
	}

	// Example 2: Lookup by AegisName (for rAthena script compatibility)
	if item, exists := db.GetItemByAegisName("Knife"); exists {
		fmt.Printf("\nFound by AegisName: %s (ID: %d)\n", item.Name, item.ID)
	}

	// Example 3: Lookup by Name (case-insensitive - for user searches)
	names := []string{"knife", "Knife", "KNIFE"}
	for _, name := range names {
		if item, exists := db.GetItemByName(name); exists {
			fmt.Printf("'%s' -> %s (ID: %d)\n", name, item.Name, item.ID)
		}
	}

	// Example 4: Get all weapons
	weapons := db.GetItemsByType("Weapon")
	fmt.Printf("\nFound %d weapons\n", len(weapons))

	// Example 5: Get all daggers (specific subtype)
	daggers := db.GetItemsBySubType("Weapon", "Dagger")
	fmt.Printf("Found %d daggers:\n", len(daggers))
	for _, dagger := range daggers {
		fmt.Printf("  - %s (ID: %d, ATK: %d)\n",
			dagger.Name, dagger.ID, dagger.Attack)
	}

	// Example 6: Get all cards
	cards := db.GetItemsByType("Card")
	fmt.Printf("\nFound %d cards\n", len(cards))

	// Example 7: Get item statistics
	stats := db.GetItemTypeStats()
	fmt.Println("\n=== Item Statistics ===")
	for itemType, subTypes := range stats {
		fmt.Printf("%s:\n", itemType)
		for subType, count := range subTypes {
			if subType == "_default" {
				fmt.Printf("  (no subtype): %d\n", count)
			} else {
				fmt.Printf("  %s: %d\n", subType, count)
			}
		}
	}

	// Example 8: Build equipment loadout
	fmt.Println("\n=== Sample Equipment Loadout ===")
	equipmentIDs := []int{1201, 2301, 2401, 2501, 2601} // Knife, Cotton Shirt, Sandals, etc.
	for _, id := range equipmentIDs {
		if item, exists := db.GetItemByID(id); exists {
			fmt.Printf("- %s: %s %s\n", item.Type, item.Name, item.SubType)
		}
	}
}
```

**Sample Output:**
```
Loaded 8867 items with indices

Found by ID: Knife (Type: Weapon, SubType: Dagger)
  Attack: 17, Weight: 400

Found by AegisName: Knife (ID: 1201)

'knife' -> Knife (ID: 1201)
'Knife' -> Knife (ID: 1201)
'KNIFE' -> Knife (ID: 1201)

Found 847 weapons

Found 34 daggers:
  - Knife (ID: 1201, ATK: 17)
  - Cutter (ID: 1202, ATK: 30)
  - Main Gauche (ID: 1203, ATK: 43)
  ...

Found 658 cards

=== Item Statistics ===
Weapon:
  Dagger: 34
  Sword: 56
  2hSword: 28
  Bow: 42
  Staff: 31
  ...
Etc:
  (no subtype): 5621
Card:
  (no subtype): 658
Healing:
  (no subtype): 234
...

=== Sample Equipment Loadout ===
- Weapon: Knife Dagger
- Armor: Cotton Shirt 
- Armor: Sandals 
- Armor: Hood 
- Accessory: Ring 
```

---

## Next Steps

After completing this story:
1. Verify all tests pass: `go test ./internal/database/...`
2. Check coverage: `go test -cover ./internal/database/item_indices_test.go`
3. Run benchmarks: `go test -bench=. ./internal/database/item_indices_bench_test.go`
4. Run race detector: `go test -race ./internal/database/...`
5. Move to **US-1.5: Generate Drop Tables** (reverse index: item → monsters)

---

## Questions & Clarifications

**Q: Why do we need Type/SubType filtering if we have ID lookups?**  
A: UI features need to show "all daggers" or "all cards" for user selection. Direct ID lookup requires knowing the ID first.

**Q: What's the difference between GetItemsByType and GetItemsBySubType?**  
A: `GetItemsByType("Weapon")` returns ALL weapons (daggers, swords, bows, etc.). `GetItemsBySubType("Weapon", "Dagger")` returns only daggers.

**Q: Why use "_default" for items without SubType instead of empty string?**  
A: Makes debugging easier and prevents confusion with actual empty strings. It's an internal implementation detail.

**Q: Can we filter by multiple criteria (e.g., "Daggers between level 50-100")?**  
A: Not in this story. Advanced filtering (by level, stats, etc.) can be added in Epic 3 or later if needed. Current indices provide building blocks.

**Q: Should we build a reverse index for Jobs/Locations?**  
A: Not in this story. If we need "all items usable by Swordsman", we can iterate GetAllItems() and filter. Premature optimization.

**Q: How do we handle items that change between RE and Pre-RE modes?**  
A: Items are loaded based on the mode parameter. Different databases for "re" and "pre-re" directories.
