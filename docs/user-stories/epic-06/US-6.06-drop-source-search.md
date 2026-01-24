# User Story 6.6: Drop Source Search

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.6  
**Status:** Not Started  
**Priority:** High (P1)  
**Effort Estimate:** 0.5 days  
**Dependencies:** US-6.1 (SDK Initialization), US-6.2 (Monster Lookup), US-6.4 (Item Lookup)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md), [US-6.2](US-6.2-monster-lookup-methods.md), [US-6.4](US-6.4-item-lookup-methods.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** find which monsters drop a specific item  
**So that** I can determine where to farm for items I need

---

## Context & Background

Drop source search is a critical workflow for item hunting. Players need to know:

1. **Which monsters drop a specific item**
2. **Drop rates for each monster** (to prioritize farming)
3. **Monster details** (level, location, difficulty)
4. **Drop amount** (how many per drop)

This is the inverse lookup from monster drops - instead of "what does this monster drop?", it answers "where can I get this item?"

**Key Design Considerations:**
- Return results sorted by drop rate (highest first)
- Include complete monster information (not just names)
- Filter by minimum drop rate to exclude ultra-rare drops
- Support lookup by item ID or item name
- FormulaMode affects monster stats returned
- Efficient reverse-lookup without full table scan

**Use Cases:**
- "Where can I farm Jellopy?"
- "What monsters drop Poring Cards?"
- "Find best farming spot for Scallops (10%+ drop rate)"

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** GetMonstersDropping returns monsters by item ID
  - Signature: `GetMonstersDropping(itemID int, minRate float64) ([]MonsterDropInfo, error)`
  - Returns monsters that drop the specified item
  - Filters by minimum drop rate if minRate > 0
  
- [ ] **AC2:** GetMonstersDroppingByName returns monsters by item name
  - Signature: `GetMonstersDroppingByName(itemName string, minRate float64) ([]MonsterDropInfo, error)`
  - Looks up item by name, then finds dropping monsters
  - Returns ErrItemNotFound if item doesn't exist
  
- [ ] **AC3:** MonsterDropInfo includes complete information
  - Monster: Complete MonsterInfo struct
  - DropRate: Drop rate as 0.0-1.0 float
  - DropAmount: Number of items dropped
  - DropRank: Ranking within monster's drop table (1 = best drop)
  
- [ ] **AC4:** Results sorted by drop rate
  - Highest drop rate first (descending)
  - Secondary sort by monster level (ascending)
  - Tertiary sort by monster ID for determinism
  
- [ ] **AC5:** Minimum drop rate filter works
  - minRate of 0.0 returns all droppers
  - minRate of 0.10 returns only 10%+ droppers
  - Results never include 0% drop rates
  
- [ ] **AC6:** Handle items with no droppers
  - Return empty slice (not error) if no monsters drop item
  - Distinguish from "item not found" error

### Quality Requirements

- [ ] **AC7:** Type-safe, strongly-typed API
  - No `map[string]interface{}` in return types
  - MonsterDropInfo is JSON-serializable
  
- [ ] **AC8:** Clear error messages
  - Errors specify which item was not found
  - Distinguish between item not found vs no droppers
  
- [ ] **AC9:** Performance requirements
  - Lookup by item ID: < 10ms
  - Lookup by item name: < 15ms (includes name lookup)
  - Results cached if caching enabled
  
- [ ] **AC10:** FormulaMode support
  - Monster stats reflect current SDK mode (RE vs Pre-RE)
  - Drop rates are mode-independent (same across RE/Pre-RE)

---

## Technical Implementation Guide

### Step 1: Define MonsterDropInfo Type

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// MonsterDropInfo represents a monster that drops a specific item
type MonsterDropInfo struct {
    Monster     MonsterInfo `json:"monster"`
    DropRate    float64     `json:"drop_rate"`    // 0.0-1.0
    DropAmount  int         `json:"drop_amount"`  // Stack size
    DropRank    int         `json:"drop_rank"`    // 1 = best drop, 2 = second best, etc.
}
```

### Step 2: Implement Drop Source Lookup

**File:** `pkg/ragnarokSDK/drop_api.go`

```go
package ragnarokSDK

import (
    "fmt"
    "sort"
    
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// GetMonstersDropping finds all monsters that drop the specified item
func (sdk *SDK) GetMonstersDropping(itemID int, minRate float64) ([]MonsterDropInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if minRate < 0.0 || minRate > 1.0 {
        return nil, fmt.Errorf("minRate must be between 0.0 and 1.0, got %.2f", minRate)
    }
    
    // Verify item exists
    _, err := sdk.db.GetItemByID(itemID)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: item ID %d", ErrItemNotFound, itemID)
        }
        return nil, fmt.Errorf("failed to verify item: %w", err)
    }
    
    // Find all monsters with this item in drop table
    allMonsters := sdk.db.GetAllMonsters()
    droppers := []MonsterDropInfo{}
    
    for _, monster := range allMonsters {
        for dropIdx, drop := range monster.Drops {
            if drop.ItemID == itemID {
                rate := float64(drop.Rate) / 10000.0
                
                // Apply minimum rate filter
                if rate >= minRate {
                    droppers = append(droppers, MonsterDropInfo{
                        Monster:    *sdk.convertMonsterToPublic(monster),
                        DropRate:   rate,
                        DropAmount: drop.Amount,
                        DropRank:   dropIdx + 1, // 1-indexed rank
                    })
                }
                break // Only count first occurrence
            }
        }
    }
    
    // Sort by drop rate (descending), then level (ascending), then ID
    sortMonsterDrops(droppers)
    
    return droppers, nil
}

// GetMonstersDroppingByName finds monsters that drop an item by name
func (sdk *SDK) GetMonstersDroppingByName(itemName string, minRate float64) ([]MonsterDropInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if itemName == "" {
        return nil, fmt.Errorf("item name cannot be empty")
    }
    
    // Look up item by name
    item, err := sdk.GetItemByName(itemName)
    if err != nil {
        return nil, err // Error already includes context
    }
    
    // Use ID-based lookup
    return sdk.GetMonstersDropping(item.ID, minRate)
}

// sortMonsterDrops sorts drop info by rate (desc), level (asc), ID (asc)
func sortMonsterDrops(drops []MonsterDropInfo) {
    sort.Slice(drops, func(i, j int) bool {
        // Primary: Drop rate descending
        if drops[i].DropRate != drops[j].DropRate {
            return drops[i].DropRate > drops[j].DropRate
        }
        
        // Secondary: Monster level ascending (easier monsters first at same rate)
        if drops[i].Monster.Level != drops[j].Monster.Level {
            return drops[i].Monster.Level < drops[j].Monster.Level
        }
        
        // Tertiary: Monster ID ascending (deterministic)
        return drops[i].Monster.ID < drops[j].Monster.ID
    })
}
```

### Step 3: Add Caching Support (Optional)

**File:** `pkg/ragnarokSDK/drop_api.go` (continued)

```go
// getCachedDroppers checks cache for drop source results
func (sdk *SDK) getCachedDroppers(itemID int, minRate float64) ([]MonsterDropInfo, bool) {
    if sdk.cache == nil {
        return nil, false
    }
    
    cacheKey := fmt.Sprintf("drops:%d:%.2f", itemID, minRate)
    if cached, ok := sdk.cache.Get(cacheKey); ok {
        if droppers, ok := cached.([]MonsterDropInfo); ok {
            return droppers, true
        }
    }
    
    return nil, false
}

// setCachedDroppers stores drop source results in cache
func (sdk *SDK) setCachedDroppers(itemID int, minRate float64, droppers []MonsterDropInfo) {
    if sdk.cache == nil {
        return
    }
    
    cacheKey := fmt.Sprintf("drops:%d:%.2f", itemID, minRate)
    sdk.cache.Set(cacheKey, droppers)
}
```

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/drop_api_test.go`

```go
func TestGetMonstersDropping_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Jellopy (ID 909) is commonly dropped by Poring
    droppers, err := sdk.GetMonstersDropping(909, 0.0)
    
    require.NoError(t, err)
    assert.NotEmpty(t, droppers, "Jellopy should have droppers")
    
    // Verify structure
    for _, dropper := range droppers {
        assert.NotZero(t, dropper.Monster.ID)
        assert.NotEmpty(t, dropper.Monster.Name)
        assert.Greater(t, dropper.DropRate, 0.0)
        assert.LessOrEqual(t, dropper.DropRate, 1.0)
        assert.Greater(t, dropper.DropAmount, 0)
        assert.Greater(t, dropper.DropRank, 0)
    }
}

func TestGetMonstersDropping_MinRateFilter(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Get all droppers
    allDroppers, err := sdk.GetMonstersDropping(909, 0.0)
    require.NoError(t, err)
    
    // Get only high-rate droppers (50%+)
    highRateDroppers, err := sdk.GetMonstersDropping(909, 0.50)
    require.NoError(t, err)
    
    // High rate list should be smaller or equal
    assert.LessOrEqual(t, len(highRateDroppers), len(allDroppers))
    
    // All results should meet minimum rate
    for _, dropper := range highRateDroppers {
        assert.GreaterOrEqual(t, dropper.DropRate, 0.50)
    }
}

func TestGetMonstersDropping_SortedByRate(t *testing.T) {
    sdk := setupTestSDK(t)
    
    droppers, err := sdk.GetMonstersDropping(909, 0.0)
    require.NoError(t, err)
    require.NotEmpty(t, droppers)
    
    // Verify sorted by drop rate (descending)
    for i := 1; i < len(droppers); i++ {
        assert.GreaterOrEqual(t, droppers[i-1].DropRate, droppers[i].DropRate,
            "Results should be sorted by drop rate descending")
    }
}

func TestGetMonstersDropping_ItemNotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonstersDropping(99999, 0.0)
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrItemNotFound)
    assert.Contains(t, err.Error(), "99999")
}

func TestGetMonstersDropping_NoDroppers(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Find an item that exists but has no droppers (if any)
    // This is a placeholder - adjust based on test data
    itemID := 501 // Red Potion (might not be dropped)
    
    droppers, err := sdk.GetMonstersDropping(itemID, 0.0)
    
    require.NoError(t, err, "No droppers should not be an error")
    // May be empty or have droppers depending on test data
    assert.NotNil(t, droppers, "Should return empty slice, not nil")
}

func TestGetMonstersDropping_InvalidMinRate(t *testing.T) {
    sdk := setupTestSDK(t)
    
    tests := []struct {
        name    string
        minRate float64
    }{
        {"negative", -0.1},
        {"over 1.0", 1.5},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := sdk.GetMonstersDropping(909, tt.minRate)
            
            require.Error(t, err)
            assert.Contains(t, err.Error(), "minRate must be between")
        })
    }
}

func TestGetMonstersDroppingByName_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.0)
    
    require.NoError(t, err)
    assert.NotEmpty(t, droppers)
}

func TestGetMonstersDroppingByName_ItemNotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonstersDroppingByName("NonexistentItem", 0.0)
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrItemNotFound)
}

func TestGetMonstersDroppingByName_EmptyName(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonstersDroppingByName("", 0.0)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "cannot be empty")
}

func TestMonsterDropInfo_DropRank(t *testing.T) {
    sdk := setupTestSDK(t)
    
    droppers, err := sdk.GetMonstersDropping(909, 0.0)
    require.NoError(t, err)
    
    // Verify DropRank is set
    for _, dropper := range droppers {
        assert.Greater(t, dropper.DropRank, 0, "DropRank should be 1-indexed")
    }
}

func TestMonsterDropInfo_JSONSerialization(t *testing.T) {
    sdk := setupTestSDK(t)
    
    droppers, err := sdk.GetMonstersDropping(909, 0.0)
    require.NoError(t, err)
    require.NotEmpty(t, droppers)
    
    // Marshal to JSON
    jsonData, err := json.Marshal(droppers[0])
    require.NoError(t, err)
    
    // Unmarshal back
    var decoded MonsterDropInfo
    err = json.Unmarshal(jsonData, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, droppers[0].Monster.ID, decoded.Monster.ID)
    assert.Equal(t, droppers[0].DropRate, decoded.DropRate)
    assert.Equal(t, droppers[0].DropAmount, decoded.DropAmount)
}

func BenchmarkGetMonstersDropping(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.GetMonstersDropping(909, 0.0)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

### Integration Tests

```go
func TestDropSourceWorkflow_ItemHunt(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Workflow: User wants to farm Jellopy
    // 1. Find monsters that drop Jellopy
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10)
    require.NoError(t, err)
    require.NotEmpty(t, droppers, "Jellopy should have droppers with 10%+ rate")
    
    // 2. Verify results are useful
    bestDropper := droppers[0] // Highest rate
    assert.Greater(t, bestDropper.DropRate, 0.10)
    assert.NotEmpty(t, bestDropper.Monster.Name)
    
    // 3. Can look up monster details
    monster, err := sdk.GetMonsterByID(bestDropper.Monster.ID)
    require.NoError(t, err)
    assert.Equal(t, bestDropper.Monster.Name, monster.Name)
}
```

---

## API Examples

### Example 1: Find Best Farming Spot

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    // Find where to farm Jellopy (10%+ drop rate)
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10)
    if err != nil {
        log.Fatalf("Failed: %v", err)
    }
    
    fmt.Printf("Best places to farm Jellopy:\n")
    for i, dropper := range droppers {
        if i >= 5 {
            break // Top 5 only
        }
        
        fmt.Printf("%d. %s (Lv %d): %.1f%% drop rate\n",
            i+1,
            dropper.Monster.Name,
            dropper.Monster.Level,
            dropper.DropRate*100)
    }
}
```

**Output:**
```
Best places to farm Jellopy:
1. Poring (Lv 1): 70.0% drop rate
2. Drops (Lv 3): 55.0% drop rate
3. Poporing (Lv 14): 45.0% drop rate
```

### Example 2: Card Farming

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    // Find where to get Poring Card
    droppers, err := sdk.GetMonstersDroppingByName("Poring Card", 0.0)
    if err != nil {
        log.Fatal(err)
    }
    
    if len(droppers) == 0 {
        fmt.Println("No monsters drop this card")
        return
    }
    
    dropper := droppers[0]
    fmt.Printf("Card: Poring Card\n")
    fmt.Printf("Dropped by: %s\n", dropper.Monster.Name)
    fmt.Printf("Drop rate: %.4f%%\n", dropper.DropRate*100)
    fmt.Printf("Drop rank: #%d in drop table\n", dropper.DropRank)
}
```

### Example 3: Compare Drop Rates

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    itemName := "Scallop"
    
    // All droppers
    all, _ := sdk.GetMonstersDroppingByName(itemName, 0.0)
    
    // Common drops (10%+)
    common, _ := sdk.GetMonstersDroppingByName(itemName, 0.10)
    
    // Very common (50%+)
    veryCommon, _ := sdk.GetMonstersDroppingByName(itemName, 0.50)
    
    fmt.Printf("%s drop sources:\n", itemName)
    fmt.Printf("  Total monsters: %d\n", len(all))
    fmt.Printf("  Common (10%%+): %d\n", len(common))
    fmt.Printf("  Very common (50%%+): %d\n", len(veryCommon))
}
```

### Example 4: JSON Export

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    droppers, err := sdk.GetMonstersDropping(909, 0.10)
    if err != nil {
        log.Fatal(err)
    }
    
    // Export to JSON
    jsonData, err := json.MarshalIndent(droppers, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(string(jsonData))
}
```

### Example 5: Filter by Monster Level

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.0)
    if err != nil {
        log.Fatal(err)
    }
    
    // Filter to monsters level 1-10
    lowLevelDroppers := []ragnarokSDK.MonsterDropInfo{}
    for _, dropper := range droppers {
        if dropper.Monster.Level >= 1 && dropper.Monster.Level <= 10 {
            lowLevelDroppers = append(lowLevelDroppers, dropper)
        }
    }
    
    fmt.Printf("Low-level (1-10) Jellopy droppers:\n")
    for _, dropper := range lowLevelDroppers {
        fmt.Printf("  %s (Lv %d): %.1f%%\n",
            dropper.Monster.Name,
            dropper.Monster.Level,
            dropper.DropRate*100)
    }
}
```

---

## Definition of Done

- [ ] GetMonstersDropping implemented (by ID)
- [ ] GetMonstersDroppingByName implemented (by name)
- [ ] MonsterDropInfo struct complete
- [ ] Results sorted by drop rate (descending)
- [ ] Minimum rate filter working
- [ ] Drop rank calculated correctly
- [ ] Unit tests written and passing (95%+ coverage)
- [ ] Edge cases tested (no droppers, item not found, invalid rate)
- [ ] Performance tests showing < 10ms lookup
- [ ] JSON serialization tested and working
- [ ] Error handling tested
- [ ] Code reviewed and approved
- [ ] Godoc comments on all exported types and functions
- [ ] Examples documented and tested

---

## Common Pitfalls

### Pitfall 1: Not Filtering Zero Drop Rates
**Problem:** Including drops with 0% rate (quest rewards, special drops)  
**Solution:** Always filter out zero-rate drops

### Pitfall 2: Unsorted Results
**Problem:** Random order makes it hard to find best farming spots  
**Solution:** Sort by rate (desc), then level (asc), then ID

### Pitfall 3: Missing Drop Rank
**Problem:** Users can't tell if item is main drop or rare drop  
**Solution:** Include DropRank (1-indexed position in monster's drop table)

### Pitfall 4: Returning Nil Instead of Empty Slice
**Problem:** nil vs empty slice inconsistency causes confusion  
**Solution:** Always return empty slice for "no results"

### Pitfall 5: Not Including Monster Details
**Problem:** Only returning monster names, forcing additional lookups  
**Solution:** Include complete MonsterInfo in result

### Pitfall 6: Performance with Popular Items
**Problem:** Jellopy dropped by 100+ monsters, slow lookup  
**Solution:** Use caching for popular items, optimize search

### Pitfall 7: Drop Rate Format Confusion
**Problem:** Mixing 10000-based (rAthena) and 0.0-1.0 (API) formats  
**Solution:** Always convert to 0.0-1.0 in public API

---

## Notes

- This completes the "item hunting workflow" (find item → find droppers → analyze matchup)
- Drop rates are independent of FormulaMode (same in RE and Pre-RE)
- Monster stats in results DO respect FormulaMode
- Caching significantly improves performance for popular items
- Results sorted to prioritize best farming targets
