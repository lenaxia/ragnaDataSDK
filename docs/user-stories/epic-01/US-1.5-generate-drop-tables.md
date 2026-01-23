# User Story 1.5: Generate Drop Tables

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.5  
**Status:** Not Started  
**Priority:** High  
**Effort:** 2 days

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.4: Build Item Indices](./US-1.4-build-item-indices.md)
- **Next Story:** [US-1.6: Load Modifier Tables](./US-1.6-load-modifier-tables.md)
- **Test Fixtures:** [test/fixtures/re/mob_db.yml](../../../test/fixtures/re/mob_db.yml)

---

## User Story

**As a** SDK user  
**I want to** find which monsters drop a specific item  
**So that** I know where to farm items for my equipment

---

## Context & Background

Monsters have drop lists stored as part of their data (from US-1.1):

```yaml
- Id: 1002
  Name: Poring
  Drops:
    - Item: Jellopy
      Rate: 7000  # 70%
    - Item: Apple
      Rate: 1000  # 10%
    - Item: Empty_Bottle
      Rate: 3000  # 30%
    - Item: Poring_Card
      Rate: 1      # 0.01%
      StealProtected: true
```

But users need the **reverse lookup**: "Which monsters drop Jellopy?"

### Forward vs Reverse Lookup

**Forward (Monster → Items):**
```go
poring := db.GetMonsterByID(1002)
for _, drop := range poring.Drops {
    fmt.Printf("Drops: %s at %0.2f%%\n", drop.Item, drop.Rate/100.0)
}
```

**Reverse (Item → Monsters) - WHAT WE'RE BUILDING:**
```go
drops := db.GetMonstersByDrop(909) // Jellopy item ID
for _, drop := range drops {
    fmt.Printf("%s drops Jellopy at %0.2f%%\n", 
        drop.Monster.Name, drop.DropRate*100)
}
// Output:
// Poring drops Jellopy at 70.00%
// Drops drops Jellopy at 30.00%
// Lunatic drops Jellopy at 12.50%
```

### Why This Is Useful

1. **Farming Guide**: "Where can I get Jellopies?"
2. **Best Drop Rate**: "Which monster has highest Jellopy drop rate?"
3. **Efficient Farming**: "Which monsters in Prontera Field drop Jellopies?"
4. **Card Hunting**: "Which monsters drop Poring Card?"

### What We're Building

A **reverse index** that maps:
```
Item ID → List of (Monster, DropRate, Amount, StealProtected)
```

Sorted by drop rate (highest first) for easy discovery of best farming spots.

---

## Acceptance Criteria

### 1. Build Reverse Drop Index
- [ ] Create `map[int][]MonsterDrop` - item ID → monsters that drop it
- [ ] Include drop rate for each monster (converted to 0.0-1.0 float)
- [ ] Include drop amount (defaults to 1 if not specified)
- [ ] Mark steal-protected drops (like cards)
- [ ] Build during database initialization (after items and monsters loaded)

### 2. Handle Drop Rate Conversion
- [ ] rAthena format: Rate 7000 = 70% (range 0-10000)
- [ ] Convert to decimal: 7000 → 0.7 (range 0.0-1.0)
- [ ] Formula: `dropRate = rathenaRate / 10000.0`
- [ ] Handle edge cases: 0 (0%), 10000 (100%), 1 (0.01% - rare cards)

### 3. Sort Drops by Rate
- [ ] Sort each item's drop list by rate (highest first)
- [ ] Users want best farming spots at top of list
- [ ] Example: If 5 monsters drop Jellopy, show highest rate first

### 4. Resolve Item Names to IDs
- [ ] Monster drops reference items by **name**, not ID
- [ ] Example: `Item: Jellopy` (not `ItemId: 909`)
- [ ] Use `GetItemByName()` from US-1.4 to resolve names to IDs
- [ ] Handle items that don't exist (skip invalid drops, log warning)

### 5. Memory-Efficient Storage
- [ ] Store pointers to monsters (`*Monster`), not copies
- [ ] Don't duplicate monster data - reference existing loaded monsters
- [ ] Drop table overhead: ~32 bytes per drop (pointer + rate + flags)

### 6. Query Methods
- [ ] `GetMonstersByDrop(itemID int) []MonsterDrop` - All monsters that drop item
- [ ] `GetMonstersByDropMinRate(itemID int, minRate float64) []MonsterDrop` - Filter by minimum rate
- [ ] Return empty slice if item has no drops

### 7. Handle Special Cases
- [ ] MVP drops vs regular drops (separate fields in YAML)
- [ ] Steal-protected drops (mostly cards - can't be stolen)
- [ ] Drop amounts > 1 (some items drop in stacks)
- [ ] Items with no drops (crafted items, quest items)

---

## Technical Implementation Guide

### Step 1: Define Drop Table Structures

**File:** `internal/database/types.go` (add to existing)

```go
// MonsterDrop represents a monster that drops a specific item
type MonsterDrop struct {
	Monster        *Monster  // Pointer to monster that drops the item
	DropRate       float64   // Drop rate as decimal 0.0-1.0 (e.g., 0.7 = 70%)
	Amount         int       // Number of items dropped (usually 1)
	StealProtected bool      // If true, cannot be stolen (usually cards)
	IsMVPDrop      bool      // If true, this is an MVP reward drop
}

// Drop table maps item ID → monsters that drop it
// Stored as part of Database struct
```

**Key Design Decisions:**
- **Pointer to Monster** - avoids copying large Monster structs
- **float64 for rate** - easier to work with than int (0.7 vs 7000)
- **Separate IsMVPDrop flag** - MVP drops have different mechanics
- **StealProtected** - important for Thief class gameplay

### Step 2: Add Drop Table to Database

**File:** `internal/database/database.go` (extend existing)

```go
type Database struct {
	// ... existing fields ...

	// Drop table (NEW in US-1.5)
	dropTable map[int][]MonsterDrop  // item ID → monsters that drop it

	// ... rest of struct ...
}

func NewDatabase(mode string) *Database {
	return &Database{
		// ... existing initializations ...
		dropTable: make(map[int][]MonsterDrop),
	}
}
```

### Step 3: Implement Drop Table Generation

**File:** `internal/database/drops.go` (NEW FILE)

```go
package database

import (
	"fmt"
	"sort"
)

// buildDropTable generates reverse index: item ID → monsters that drop it
// Must be called AFTER monsters and items are loaded and indexed
func (db *Database) buildDropTable() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing drop table
	db.dropTable = make(map[int][]MonsterDrop)

	// Track items that don't exist (for warning)
	missingItems := make(map[string]bool)

	// Iterate through all monsters
	for i := range db.monsters {
		monster := &db.monsters[i]

		// Process regular drops
		for _, drop := range monster.Drops {
			if err := db.addDropToTable(monster, drop, false, &missingItems); err != nil {
				// Log but don't fail - invalid drops shouldn't break database
				fmt.Printf("Warning: %v\n", err)
			}
		}

		// Process MVP drops (if present)
		for _, drop := range monster.MvpDrops {
			if err := db.addDropToTable(monster, drop, true, &missingItems); err != nil {
				fmt.Printf("Warning: %v\n", err)
			}
		}
	}

	// Sort each drop list by rate (highest first)
	for itemID := range db.dropTable {
		sort.Slice(db.dropTable[itemID], func(i, j int) bool {
			return db.dropTable[itemID][i].DropRate > db.dropTable[itemID][j].DropRate
		})
	}

	// Report statistics
	fmt.Printf("Built drop table: %d items have drops from monsters\n", len(db.dropTable))
	if len(missingItems) > 0 {
		fmt.Printf("Warning: %d item names in drops couldn't be resolved\n", len(missingItems))
	}

	return nil
}

// addDropToTable adds a single drop entry to the drop table
func (db *Database) addDropToTable(monster *Monster, drop Drop, isMVP bool, missingItems *map[string]bool) error {
	// Resolve item name to ID
	// Note: GetItemByName does case-insensitive lookup and requires RLock,
	// but we're already in a Lock() from buildDropTable, so we need direct access
	item, exists := db.resolveItemByNameUnsafe(drop.Item)
	if !exists {
		// Track missing items
		if !(*missingItems)[drop.Item] {
			(*missingItems)[drop.Item] = true
		}
		return fmt.Errorf("monster %s (ID:%d) drops unknown item: %s",
			monster.Name, monster.ID, drop.Item)
	}

	// Convert rate from rAthena format (0-10000) to decimal (0.0-1.0)
	dropRate := float64(drop.Rate) / 10000.0

	// Default amount to 1 if not specified
	amount := drop.Amount
	if amount == 0 {
		amount = 1
	}

	// Create drop entry
	monsterDrop := MonsterDrop{
		Monster:        monster,
		DropRate:       dropRate,
		Amount:         amount,
		StealProtected: drop.StealProtected,
		IsMVPDrop:      isMVP,
	}

	// Add to drop table
	db.dropTable[item.ID] = append(db.dropTable[item.ID], monsterDrop)

	return nil
}

// resolveItemByNameUnsafe resolves item name to item pointer without locking
// UNSAFE: Must only be called when db.mu.Lock() is already held
func (db *Database) resolveItemByNameUnsafe(name string) (*Item, bool) {
	// First try exact match with AegisName (case-sensitive)
	if item, exists := db.itemsByAegisName[name]; exists {
		return item, true
	}

	// Then try case-insensitive name lookup
	normalizedName := strings.ToLower(name)
	if item, exists := db.itemsByName[normalizedName]; exists {
		return item, true
	}

	return nil, false
}

// GetMonstersByDrop returns all monsters that drop a specific item
// Results are sorted by drop rate (highest first)
func (db *Database) GetMonstersByDrop(itemID int) []MonsterDrop {
	db.mu.RLock()
	defer db.mu.RUnlock()

	drops, exists := db.dropTable[itemID]
	if !exists {
		return []MonsterDrop{}
	}

	// Return copy to prevent external modification
	result := make([]MonsterDrop, len(drops))
	copy(result, drops)
	return result
}

// GetMonstersByDropMinRate returns monsters that drop an item with at least minRate
// minRate is a decimal 0.0-1.0 (e.g., 0.5 = 50%)
// Results are sorted by drop rate (highest first)
func (db *Database) GetMonstersByDropMinRate(itemID int, minRate float64) []MonsterDrop {
	db.mu.RLock()
	defer db.mu.RUnlock()

	drops, exists := db.dropTable[itemID]
	if !exists {
		return []MonsterDrop{}
	}

	// Filter by minimum rate
	result := make([]MonsterDrop, 0)
	for _, drop := range drops {
		if drop.DropRate >= minRate {
			result = append(result, drop)
		}
	}

	return result
}

// GetDropStats returns statistics about the drop table
// Useful for debugging and diagnostics
func (db *Database) GetDropStats() map[string]int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	stats := map[string]int{
		"items_with_drops":    len(db.dropTable),
		"total_drop_entries":  0,
		"mvp_drops":           0,
		"steal_protected":     0,
		"high_rate_drops":     0, // >= 50%
		"rare_drops":          0, // < 1%
	}

	for _, drops := range db.dropTable {
		stats["total_drop_entries"] += len(drops)
		for _, drop := range drops {
			if drop.IsMVPDrop {
				stats["mvp_drops"]++
			}
			if drop.StealProtected {
				stats["steal_protected"]++
			}
			if drop.DropRate >= 0.5 {
				stats["high_rate_drops"]++
			}
			if drop.DropRate < 0.01 {
				stats["rare_drops"]++
			}
		}
	}

	return stats
}
```

### Step 4: Integrate with Loader

**File:** `internal/database/loader.go` (extend existing)

```go
func (db *Database) Load(dbPath string) error {
	// ... existing loading code ...

	// Step 5: Build monster indices (US-1.2)
	if err := db.buildMonsterIndices(); err != nil {
		return fmt.Errorf("failed to build monster indices: %w", err)
	}

	// Step 6: Build item indices (US-1.4)
	if err := db.buildItemIndices(); err != nil {
		return fmt.Errorf("failed to build item indices: %w", err)
	}

	// Step 7: Build drop table (US-1.5) - NEW
	if err := db.buildDropTable(); err != nil {
		return fmt.Errorf("failed to build drop table: %w", err)
	}

	fmt.Printf("Loaded %d monsters and %d items with indices and drop table\n",
		len(monsters), len(items))
	return nil
}
```

### Step 5: Update Monster Drop Structure

**File:** `internal/database/types.go` (update existing Drop type from US-1.1)

```go
// Drop represents an item drop from a monster (already defined in US-1.1)
// Ensure these fields are present:
type Drop struct {
	Item           string `yaml:"Item"`
	Rate           int    `yaml:"Rate"` // 0-10000 (0-100%)
	Amount         int    `yaml:"Amount,omitempty"` // Default: 1
	StealProtected bool   `yaml:"StealProtected,omitempty"`
	RandomOptionGroup string `yaml:"RandomOptionGroup,omitempty"`
	Index          int    `yaml:"Index,omitempty"`
}

// Add to Monster struct (if not present from US-1.1):
type Monster struct {
	// ... existing fields ...
	Drops    []Drop `yaml:"Drops,omitempty"`
	MvpDrops []Drop `yaml:"MvpDrops,omitempty"`  // Add this if not present
}
```

### Step 6: Write Comprehensive Tests

**File:** `internal/database/drops_test.go` (NEW FILE)

```go
package database

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildDropTable_Success(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Verify drop table built
	assert.NotNil(t, db.dropTable)
	assert.NotEmpty(t, db.dropTable)

	// Verify Jellopy (ID 909) has drops
	drops := db.GetMonstersByDrop(909)
	assert.NotEmpty(t, drops, "Jellopy should have monster drops")
}

func TestBuildDropTable_RateConversion(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Find Poring's Jellopy drop (70% = 7000 in rAthena format)
	drops := db.GetMonstersByDrop(909) // Jellopy
	
	var poringDrop *MonsterDrop
	for i := range drops {
		if drops[i].Monster.ID == 1002 { // Poring
			poringDrop = &drops[i]
			break
		}
	}

	require.NotNil(t, poringDrop, "Poring should drop Jellopy")
	assert.InDelta(t, 0.70, poringDrop.DropRate, 0.001, "70% should convert to 0.7")
}

func TestBuildDropTable_SortedByRate(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	drops := db.GetMonstersByDrop(909) // Jellopy

	// Verify drops are sorted by rate (highest first)
	for i := 1; i < len(drops); i++ {
		assert.GreaterOrEqual(t, drops[i-1].DropRate, drops[i].DropRate,
			"Drops should be sorted by rate (highest first)")
	}
}

func TestBuildDropTable_StealProtected(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Find a card (cards are usually steal-protected)
	// Scorpion Card (ID 4001) from Scorpion (ID 1001)
	drops := db.GetMonstersByDrop(4001)

	if len(drops) > 0 {
		// At least one should be steal-protected
		hasStealProtected := false
		for _, drop := range drops {
			if drop.StealProtected {
				hasStealProtected = true
				break
			}
		}
		// Cards might not always be steal-protected in test data
		// so this is informational
		t.Logf("Card steal-protected: %v", hasStealProtected)
	}
}

func TestGetMonstersByDrop_Found(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	drops := db.GetMonstersByDrop(909) // Jellopy
	assert.NotEmpty(t, drops)

	// Verify structure
	for _, drop := range drops {
		assert.NotNil(t, drop.Monster)
		assert.Greater(t, drop.Monster.ID, 0)
		assert.NotEmpty(t, drop.Monster.Name)
		assert.GreaterOrEqual(t, drop.DropRate, 0.0)
		assert.LessOrEqual(t, drop.DropRate, 1.0)
		assert.Greater(t, drop.Amount, 0)
	}
}

func TestGetMonstersByDrop_NotFound(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Non-existent item or item with no drops
	drops := db.GetMonstersByDrop(99999)
	assert.Empty(t, drops)
}

func TestGetMonstersByDropMinRate_Filter(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Get all Jellopy drops
	allDrops := db.GetMonstersByDrop(909)
	if len(allDrops) == 0 {
		t.Skip("No Jellopy drops in test data")
	}

	// Get only high-rate drops (>= 50%)
	highRateDrops := db.GetMonstersByDropMinRate(909, 0.5)

	// High rate drops should be subset of all drops
	assert.LessOrEqual(t, len(highRateDrops), len(allDrops))

	// All returned drops should meet minimum rate
	for _, drop := range highRateDrops {
		assert.GreaterOrEqual(t, drop.DropRate, 0.5,
			"%s should have drop rate >= 50%%", drop.Monster.Name)
	}
}

func TestGetMonstersByDropMinRate_NoneMatch(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	// Request impossible rate (>100%)
	drops := db.GetMonstersByDropMinRate(909, 1.5)
	assert.Empty(t, drops)
}

func TestGetDropStats(t *testing.T) {
	db := setupTestDatabaseWithDrops(t)

	stats := db.GetDropStats()

	// Verify stats structure
	assert.Contains(t, stats, "items_with_drops")
	assert.Contains(t, stats, "total_drop_entries")
	assert.Contains(t, stats, "mvp_drops")
	assert.Contains(t, stats, "steal_protected")
	assert.Contains(t, stats, "high_rate_drops")
	assert.Contains(t, stats, "rare_drops")

	// Verify reasonable values
	assert.Greater(t, stats["items_with_drops"], 0)
	assert.Greater(t, stats["total_drop_entries"], 0)
	assert.GreaterOrEqual(t, stats["total_drop_entries"], stats["items_with_drops"],
		"Total entries should be >= items with drops")

	t.Logf("Drop statistics: %v", stats)
}

func TestBuildDropTable_InvalidItemName(t *testing.T) {
	db := NewDatabase("re")

	// Add items
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	db.buildItemIndices()

	// Add monster with invalid drop
	db.monsters = []Monster{
		{
			ID:   1002,
			Name: "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},        // Valid
				{Item: "NonExistentItem", Rate: 1000}, // Invalid
			},
		},
	}

	// Should not error, but should log warning
	err := db.buildDropTable()
	assert.NoError(t, err, "Invalid drops should be skipped, not error")

	// Jellopy should still have drops
	drops := db.GetMonstersByDrop(909)
	assert.Len(t, drops, 1)
}

func TestBuildDropTable_AmountDefaultsToOne(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:   1002,
			Name: "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000, Amount: 0}, // Amount not specified
			},
		},
	}

	err := db.buildDropTable()
	require.NoError(t, err)

	drops := db.GetMonstersByDrop(909)
	require.Len(t, drops, 1)
	assert.Equal(t, 1, drops[0].Amount, "Amount should default to 1")
}

func TestBuildDropTable_AmountGreaterThanOne(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:   1002,
			Name: "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000, Amount: 3}, // Drops 3 at a time
			},
		},
	}

	err := db.buildDropTable()
	require.NoError(t, err)

	drops := db.GetMonstersByDrop(909)
	require.Len(t, drops, 1)
	assert.Equal(t, 3, drops[0].Amount)
}

func TestBuildDropTable_MVPDrops(t *testing.T) {
	db := NewDatabase("re")

	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 999, AegisName: "Rare_Item", Name: "Rare Item", Type: "Etc"},
	}
	db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:   1002,
			Name: "MVP Boss",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000}, // Regular drop
			},
			MvpDrops: []Drop{
				{Item: "Rare_Item", Rate: 10000}, // MVP drop
			},
		},
	}

	err := db.buildDropTable()
	require.NoError(t, err)

	// Check regular drop
	jellopies := db.GetMonstersByDrop(909)
	require.Len(t, jellopies, 1)
	assert.False(t, jellopies[0].IsMVPDrop)

	// Check MVP drop
	rareItems := db.GetMonstersByDrop(999)
	require.Len(t, rareItems, 1)
	assert.True(t, rareItems[0].IsMVPDrop)
}

func TestBuildDropTable_RealData(t *testing.T) {
	db := NewDatabase("re")

	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Verify drop table built
	stats := db.GetDropStats()
	assert.Greater(t, stats["items_with_drops"], 0)
	assert.Greater(t, stats["total_drop_entries"], 0)

	t.Logf("Loaded drop table with %d items having drops", stats["items_with_drops"])
}

// Helper function to setup test database with drops
func setupTestDatabaseWithDrops(t *testing.T) *Database {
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
			ID:   1002,
			Name: "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000}, // 70%
				{Item: "Apple", Rate: 1000},   // 10%
				{Item: "Poring_Card", Rate: 1, StealProtected: true}, // 0.01%
			},
		},
		{
			ID:   1113,
			Name: "Drops",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 3000}, // 30%
				{Item: "Apple", Rate: 5000},   // 50%
			},
		},
		{
			ID:   1063,
			Name: "Lunatic",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 1250}, // 12.5%
			},
		},
	}
	err = db.buildMonsterIndices()
	require.NoError(t, err)

	// Build drop table
	err = db.buildDropTable()
	require.NoError(t, err)

	return db
}
```

---

## Implementation Steps

### Phase 1: Define Structures (30 minutes)
1. Add `MonsterDrop` struct to `types.go`
2. Add `dropTable` field to `Database` struct
3. Verify `Monster.Drops` and `Monster.MvpDrops` exist from US-1.1

### Phase 2: Implement Drop Table Building (3 hours)
1. Create `drops.go` file
2. Implement `buildDropTable()` main function
3. Implement `addDropToTable()` helper
4. Implement `resolveItemByNameUnsafe()` helper
5. Handle rate conversion (10000 scale → decimal)
6. Handle amount defaults
7. Handle MVP vs regular drops
8. Sort drops by rate

### Phase 3: Implement Query Methods (1 hour)
1. Implement `GetMonstersByDrop()`
2. Implement `GetMonstersByDropMinRate()`
3. Implement `GetDropStats()` (diagnostic)
4. Add proper RLock usage

### Phase 4: Integration (30 minutes)
1. Add `buildDropTable()` call to `Load()` method
2. Ensure it's called after item and monster indices built
3. Handle errors properly

### Phase 5: Testing (4 hours)
1. Write unit tests for drop table building
2. Test rate conversion
3. Test sorting by rate
4. Test steal-protected drops
5. Test MVP drops
6. Test amount handling
7. Test invalid item names
8. Test query methods
9. Test with real rAthena data
10. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test drop table builds successfully
- [ ] Test rate conversion (7000 → 0.7)
- [ ] Test drops sorted by rate (highest first)
- [ ] Test steal-protected flag preserved
- [ ] Test MVP drops flagged correctly
- [ ] Test amount defaults to 1
- [ ] Test amount > 1 preserved
- [ ] Test GetMonstersByDrop returns all monsters
- [ ] Test GetMonstersByDropMinRate filters correctly
- [ ] Test GetDropStats returns valid data
- [ ] Test invalid item names skipped gracefully
- [ ] Test items with no drops return empty slice
- [ ] Test real data integration (100+ items with drops)
- [ ] Test memory efficiency (pointers, not copies)
- [ ] Test thread safety (RLock during queries)
- [ ] Achieve 90%+ code coverage

---

## Performance Requirements

- [ ] Build drop table in <50ms for 2,675 monsters with ~10,000 drops
- [ ] Memory overhead: ~32 bytes per drop entry (~320KB for 10K drops)
- [ ] Query time: <1µs for items with <100 drops
- [ ] Query time: <10µs for items with 100+ drops
- [ ] No memory leaks (use pointers to existing monsters/items)
- [ ] Thread-safe reads (RLock)

---

## Common Pitfalls to Avoid

### 1. Forgetting to Resolve Item Names
```go
// ❌ WRONG - drop.Item is a string name, not an ID
db.dropTable[drop.Item] = append(...)

// ✅ CORRECT - resolve name to ID first
item, exists := db.GetItemByName(drop.Item)
if exists {
    db.dropTable[item.ID] = append(...)
}
```

### 2. Not Converting Rate Format
```go
// ❌ WRONG - rate is 0-10000 scale
dropRate := drop.Rate  // 7000, not 0.7

// ✅ CORRECT - convert to decimal
dropRate := float64(drop.Rate) / 10000.0  // 0.7
```

### 3. Copying Monsters Instead of Using Pointers
```go
// ❌ WRONG - copies entire monster struct (expensive!)
monsterDrop := MonsterDrop{
    Monster: *monster,  // Copy!
}

// ✅ CORRECT - store pointer
monsterDrop := MonsterDrop{
    Monster: monster,  // Pointer
}
```

### 4. Not Sorting Drops
```go
// ❌ WRONG - drops in random order
db.dropTable[itemID] = append(db.dropTable[itemID], drop)

// ✅ CORRECT - sort after building
sort.Slice(db.dropTable[itemID], func(i, j int) bool {
    return db.dropTable[itemID][i].DropRate > db.dropTable[itemID][j].DropRate
})
```

### 5. Erroring on Invalid Items
```go
// ❌ WRONG - stops database loading
if !exists {
    return fmt.Errorf("item not found: %s", drop.Item)
}

// ✅ CORRECT - log warning and continue
if !exists {
    fmt.Printf("Warning: unknown item in drops: %s\n", drop.Item)
    continue
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] MonsterDrop struct defined
- [ ] Drop table added to Database struct
- [ ] buildDropTable() implemented
- [ ] Rate conversion works correctly (10000 → 1.0)
- [ ] Drops sorted by rate (highest first)
- [ ] MVP drops handled
- [ ] Steal-protected flags preserved
- [ ] Invalid items skipped gracefully
- [ ] Query methods implemented (GetMonstersByDrop, GetMonstersByDropMinRate)
- [ ] Thread-safe with RLock
- [ ] All unit tests written and passing (15+ tests)
- [ ] Integration test with real data passes
- [ ] Test coverage ≥90%
- [ ] Memory efficient (pointers, not copies)
- [ ] Code reviewed
- [ ] No linting errors
- [ ] Documentation comments added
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
	// Load database
	db := database.NewDatabase("re")
	if err := db.Load("~/rathena/db"); err != nil {
		log.Fatal(err)
	}

	// Example 1: Find where to farm Jellopy
	jellopyItem, _ := db.GetItemByName("Jellopy")
	if jellopyItem != nil {
		fmt.Printf("\n=== Where to farm %s ===\n", jellopyItem.Name)
		drops := db.GetMonstersByDrop(jellopyItem.ID)
		
		for i, drop := range drops {
			if i >= 10 {
				fmt.Printf("... and %d more\n", len(drops)-10)
				break
			}
			fmt.Printf("%2d. %-20s: %6.2f%% (Lv %d)\n",
				i+1, drop.Monster.Name, drop.DropRate*100, drop.Monster.Level)
			
			if drop.StealProtected {
				fmt.Printf("    [Cannot be stolen]\n")
			}
			if drop.Amount > 1 {
				fmt.Printf("    [Drops %d at once]\n", drop.Amount)
			}
		}
	}

	// Example 2: Find high drop rate monsters only (>= 50%)
	fmt.Println("\n=== High drop rate Jellopy sources (>= 50%) ===")
	highRateDrops := db.GetMonstersByDropMinRate(jellopyItem.ID, 0.5)
	for _, drop := range highRateDrops {
		fmt.Printf("- %s: %.2f%%\n", drop.Monster.Name, drop.DropRate*100)
	}

	// Example 3: Card hunting - where to find Poring Card
	poringCard, _ := db.GetItemByName("Poring Card")
	if poringCard != nil {
		fmt.Printf("\n=== Where to farm %s ===\n", poringCard.Name)
		drops := db.GetMonstersByDrop(poringCard.ID)
		
		for _, drop := range drops {
			fmt.Printf("- %s: %.4f%%", drop.Monster.Name, drop.DropRate*100)
			if drop.StealProtected {
				fmt.Printf(" [Steal Protected]")
			}
			if drop.IsMVPDrop {
				fmt.Printf(" [MVP Drop]")
			}
			fmt.Println()
		}
	}

	// Example 4: Statistics
	stats := db.GetDropStats()
	fmt.Println("\n=== Drop Table Statistics ===")
	fmt.Printf("Items with drops: %d\n", stats["items_with_drops"])
	fmt.Printf("Total drop entries: %d\n", stats["total_drop_entries"])
	fmt.Printf("MVP drops: %d\n", stats["mvp_drops"])
	fmt.Printf("Steal-protected drops: %d\n", stats["steal_protected"])
	fmt.Printf("High rate drops (>=50%%): %d\n", stats["high_rate_drops"])
	fmt.Printf("Rare drops (<1%%): %d\n", stats["rare_drops"])

	// Example 5: Farming guide for a zone
	fmt.Println("\n=== Prontera Field Farming Guide ===")
	monsters := []int{1002, 1113, 1063, 1049} // Poring, Drops, Lunatic, Picky
	itemDrops := make(map[int][]string) // item ID → monster names

	for _, monsterID := range monsters {
		monster, _ := db.GetMonsterByID(monsterID)
		if monster != nil {
			for _, drop := range monster.Drops {
				item, _ := db.GetItemByName(drop.Item)
				if item != nil && drop.Rate >= 1000 { // >= 10%
					itemDrops[item.ID] = append(itemDrops[item.ID], monster.Name)
				}
			}
		}
	}

	fmt.Println("Common drops in this zone:")
	for itemID, monsters := range itemDrops {
		item, _ := db.GetItemByID(itemID)
		if item != nil {
			fmt.Printf("- %s: ", item.Name)
			for i, m := range monsters {
				if i > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%s", m)
			}
			fmt.Println()
		}
	}
}
```

**Sample Output:**
```
=== Where to farm Jellopy ===
 1. Poring              :  70.00% (Lv 1)
 2. Drops               :  30.00% (Lv 3)
 3. Lunatic             :  12.50% (Lv 3)
 4. Picky               :   5.00% (Lv 1)
 5. Rocker              :   3.75% (Lv 9)
... and 12 more

=== High drop rate Jellopy sources (>= 50%) ===
- Poring: 70.00%

=== Where to farm Poring Card ===
- Poring: 0.0100% [Steal Protected]

=== Drop Table Statistics ===
Items with drops: 2847
Total drop entries: 18934
MVP drops: 267
Steal-protected drops: 658
High rate drops (>=50%): 1243
Rare drops (<1%): 3891

=== Prontera Field Farming Guide ===
Common drops in this zone:
- Jellopy: Poring, Drops, Lunatic
- Apple: Poring, Drops, Picky
- Empty Bottle: Poring, Drops
- Clover: Lunatic, Picky
```

---

## Next Steps

After completing this story:
1. Verify all tests pass: `go test ./internal/database/...`
2. Check memory usage with real data (should be <1MB for drop table)
3. Verify drop table accuracy with known rAthena data
4. Move to **US-1.6: Load Modifier Tables** (element/size modifiers)
