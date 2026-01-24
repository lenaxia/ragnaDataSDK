# User Story 6.5: Item Search Methods

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.5  
**Status:** Not Started  
**Priority:** High (P1)  
**Effort Estimate:** 1 day  
**Dependencies:** US-6.1 (SDK Initialization), US-6.4 (Item Lookup)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md), [US-6.4](US-6.4-item-lookup-methods.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** search items using complex filters  
**So that** I can find equipment upgrades and suitable items for my character

---

## Context & Background

Item search enables filtering the item database by multiple criteria simultaneously. This is essential for:

1. **Finding equipment upgrades** (higher attack/defense within budget)
2. **Type-based filtering** (Weapon, Armor, Accessory, Card, etc.)
3. **SubType filtering** (Dagger, Sword, Bow, Headgear, etc.)
4. **Stat-based filtering** (min/max attack, defense, weight)
5. **Requirement filtering** (max level, specific jobs)
6. **Property filtering** (slots, refineable, tradeable)
7. **Pagination** (limit/offset for large result sets)
8. **Sorting** (by attack, defense, weight, price, etc.)

**Key Design Considerations:**
- FormulaMode affects item stats (RE vs Pre-RE)
- AND logic for filters (all conditions must match)
- Efficient filtering without external search engine
- Strongly-typed query struct (no maps)
- Result ordering must be deterministic
- Job filtering should support partial matches

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** SearchItems accepts comprehensive query struct
  - `SearchItems(query ItemSearchQuery) ([]ItemInfo, error)`
  - Returns list of matching items
  - Empty result set if no matches (not an error)

- [ ] **AC2:** ItemSearchQuery supports all filter types
  - Name filtering: NameContains (substring match, case-insensitive)
  - Type filtering: Type, SubType (exact match)
  - Stat filtering: MinAttack, MaxAttack, MinDefense, MaxDefense, MaxWeight
  - Level filtering: MaxRequiredLevel
  - Job filtering: RequiredJob (must be in allowed jobs list)
  - Property filtering: MinSlots, MustBeRefineable, MustBeTradeable
  - Pagination: Limit, Offset
  - Sorting: SortBy, SortOrder

- [ ] **AC3:** Multiple filters use AND logic
  - Item must match ALL specified filters
  - Unspecified filters are ignored (not applied)

- [ ] **AC4:** Pagination works correctly
  - Limit: maximum results to return (default: no limit)
  - Offset: number of results to skip (default: 0)
  - Deterministic ordering required for pagination

- [ ] **AC5:** Sorting options available
  - SortBy: "attack", "defense", "weight", "required_level", "buy_price", "name"
  - SortOrder: "asc", "desc" (default: "asc")
  - Primary sort + secondary by ID for determinism

- [ ] **AC6:** Name search is flexible
  - NameContains performs substring match
  - Case-insensitive
  - Matches against display name, not Aegis name

### Quality Requirements

- [ ] **AC7:** Type-safe query struct
  - No map[string]interface{}
  - Strongly typed fields
  - JSON serializable

- [ ] **AC8:** Performance requirements
  - Search completes in < 100ms for typical queries
  - Search entire database (50,000+ items) in < 500ms
  - No external dependencies (in-memory filtering)

- [ ] **AC9:** Validation of query parameters
  - Invalid SortBy/SortOrder returns error
  - Negative Limit/Offset returns error
  - Invalid Type/SubType returns error

- [ ] **AC10:** FormulaMode support
  - Search uses stats from correct mode (RE vs Pre-RE)
  - MinAttack/MaxAttack account for mode differences

---

## Technical Implementation Guide

### Step 1: Define Search Query Type

**File:** `pkg/ragnarokSDK/queries.go`

```go
package ragnarokSDK

// ItemSearchQuery specifies item search criteria
type ItemSearchQuery struct {
    // Name filtering
    NameContains string `json:"name_contains,omitempty"`
    
    // Type filtering (exact match)
    Type    string `json:"type,omitempty"`    // "Weapon", "Armor", "Card", etc.
    SubType string `json:"sub_type,omitempty"` // "Dagger", "Sword", "Headgear", etc.
    
    // Stat filtering
    MinAttack   int `json:"min_attack,omitempty"`
    MaxAttack   int `json:"max_attack,omitempty"`
    MinDefense  int `json:"min_defense,omitempty"`
    MaxDefense  int `json:"max_defense,omitempty"`
    MaxWeight   int `json:"max_weight,omitempty"`
    
    // Level filtering
    MaxRequiredLevel int `json:"max_required_level,omitempty"` // Character can equip
    
    // Job filtering
    RequiredJob string `json:"required_job,omitempty"` // e.g., "Swordman", "Mage"
    
    // Property filtering
    MinSlots         int  `json:"min_slots,omitempty"`
    MustBeRefineable bool `json:"must_be_refineable,omitempty"`
    MustBeTradeable  bool `json:"must_be_tradeable,omitempty"`
    
    // Pagination
    Limit  int `json:"limit,omitempty"`  // Default: no limit
    Offset int `json:"offset,omitempty"` // Default: 0
    
    // Sorting
    SortBy    string `json:"sort_by,omitempty"`    // "attack", "defense", "weight", etc.
    SortOrder string `json:"sort_order,omitempty"` // "asc", "desc"
}
```

### Step 2: Implement Search Method

**File:** `pkg/ragnarokSDK/item_api.go`

```go
// SearchItems searches for items matching the given criteria
func (sdk *SDK) SearchItems(query ItemSearchQuery) ([]ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate query
    if err := validateItemSearchQuery(query); err != nil {
        return nil, fmt.Errorf("invalid query: %w", err)
    }
    
    // Apply defaults
    query = applyItemSearchDefaults(query)
    
    // Get all items from database
    allItems := sdk.db.GetAllItems()
    
    // Filter items
    filtered := make([]ItemInfo, 0, len(allItems))
    for _, item := range allItems {
        if matchesItemQuery(item, query) {
            filtered = append(filtered, *sdk.convertItemToPublic(item))
        }
    }
    
    // Sort results
    sortItems(filtered, query.SortBy, query.SortOrder)
    
    // Apply pagination
    start := query.Offset
    end := start + query.Limit
    
    if start > len(filtered) {
        return []ItemInfo{}, nil
    }
    if end > len(filtered) || query.Limit == 0 {
        end = len(filtered)
    }
    
    return filtered[start:end], nil
}

func validateItemSearchQuery(query ItemSearchQuery) error {
    // Validate stat ranges
    if query.MinAttack < 0 {
        return fmt.Errorf("MinAttack cannot be negative")
    }
    if query.MaxAttack < 0 {
        return fmt.Errorf("MaxAttack cannot be negative")
    }
    if query.MaxAttack > 0 && query.MinAttack > query.MaxAttack {
        return fmt.Errorf("MinAttack cannot be greater than MaxAttack")
    }
    
    if query.MinDefense < 0 {
        return fmt.Errorf("MinDefense cannot be negative")
    }
    if query.MaxDefense < 0 {
        return fmt.Errorf("MaxDefense cannot be negative")
    }
    if query.MaxDefense > 0 && query.MinDefense > query.MaxDefense {
        return fmt.Errorf("MinDefense cannot be greater than MaxDefense")
    }
    
    // Validate pagination
    if query.Limit < 0 {
        return fmt.Errorf("Limit cannot be negative")
    }
    if query.Offset < 0 {
        return fmt.Errorf("Offset cannot be negative")
    }
    
    // Validate sort options
    validSortBy := map[string]bool{
        "":               true, // default
        "attack":         true,
        "defense":        true,
        "weight":         true,
        "required_level": true,
        "buy_price":      true,
        "name":           true,
    }
    if !validSortBy[query.SortBy] {
        return fmt.Errorf("invalid SortBy: %s", query.SortBy)
    }
    
    validSortOrder := map[string]bool{
        "":     true, // default
        "asc":  true,
        "desc": true,
    }
    if !validSortOrder[query.SortOrder] {
        return fmt.Errorf("invalid SortOrder: %s", query.SortOrder)
    }
    
    return nil
}

func applyItemSearchDefaults(query ItemSearchQuery) ItemSearchQuery {
    if query.SortBy == "" {
        query.SortBy = "name"
    }
    if query.SortOrder == "" {
        query.SortOrder = "asc"
    }
    return query
}

func matchesItemQuery(item *database.Item, query ItemSearchQuery) bool {
    // Name filter
    if query.NameContains != "" {
        if !strings.Contains(
            strings.ToLower(item.Name),
            strings.ToLower(query.NameContains),
        ) {
            return false
        }
    }
    
    // Type filters
    if query.Type != "" && item.Type != query.Type {
        return false
    }
    if query.SubType != "" && item.SubType != query.SubType {
        return false
    }
    
    // Stat filters
    if query.MinAttack > 0 && item.Attack < query.MinAttack {
        return false
    }
    if query.MaxAttack > 0 && item.Attack > query.MaxAttack {
        return false
    }
    if query.MinDefense > 0 && item.Defense < query.MinDefense {
        return false
    }
    if query.MaxDefense > 0 && item.Defense > query.MaxDefense {
        return false
    }
    if query.MaxWeight > 0 && item.Weight > query.MaxWeight {
        return false
    }
    
    // Level filter
    if query.MaxRequiredLevel > 0 && item.RequiredLevel > query.MaxRequiredLevel {
        return false
    }
    
    // Job filter
    if query.RequiredJob != "" {
        if !itemAllowsJob(item, query.RequiredJob) {
            return false
        }
    }
    
    // Property filters
    if query.MinSlots > 0 && item.Slots < query.MinSlots {
        return false
    }
    if query.MustBeRefineable && !item.Refineable {
        return false
    }
    if query.MustBeTradeable && item.NoTrade {
        return false
    }
    
    return true
}

func itemAllowsJob(item *database.Item, jobName string) bool {
    // All jobs allowed if bitmask is all 1s
    if item.JobBitmask == 0xFFFFFFFF {
        return true
    }
    
    // Check if specific job is in bitmask
    jobBit := getJobBit(jobName)
    if jobBit == 0 {
        return false // Unknown job
    }
    
    return item.JobBitmask&jobBit != 0
}

func getJobBit(jobName string) int {
    jobMap := map[string]int{
        "Novice":     0x00001,
        "Swordman":   0x00002,
        "Mage":       0x00004,
        "Archer":     0x00008,
        "Acolyte":    0x00010,
        "Merchant":   0x00020,
        "Thief":      0x00040,
        "Knight":     0x00080,
        "Priest":     0x00100,
        "Wizard":     0x00200,
        "Blacksmith": 0x00400,
        "Hunter":     0x00800,
        "Assassin":   0x01000,
        "Crusader":   0x02000,
        "Monk":       0x04000,
        "Sage":       0x08000,
        "Rogue":      0x10000,
        "Alchemist":  0x20000,
        "Bard":       0x40000,
        "Dancer":     0x80000,
    }
    return jobMap[jobName]
}

func sortItems(items []ItemInfo, sortBy, sortOrder string) {
    less := func(i, j int) bool {
        var result bool
        switch sortBy {
        case "attack":
            result = items[i].Attack < items[j].Attack
        case "defense":
            result = items[i].Defense < items[j].Defense
        case "weight":
            result = items[i].Weight < items[j].Weight
        case "required_level":
            result = items[i].RequiredLevel < items[j].RequiredLevel
        case "buy_price":
            result = items[i].BuyPrice < items[j].BuyPrice
        case "name":
            result = items[i].Name < items[j].Name
        default:
            result = items[i].Name < items[j].Name
        }
        
        // Secondary sort by ID for determinism
        if sortBy != "name" {
            // If primary values are equal, sort by ID
            switch sortBy {
            case "attack":
                if items[i].Attack == items[j].Attack {
                    result = items[i].ID < items[j].ID
                }
            case "defense":
                if items[i].Defense == items[j].Defense {
                    result = items[i].ID < items[j].ID
                }
            case "weight":
                if items[i].Weight == items[j].Weight {
                    result = items[i].ID < items[j].ID
                }
            case "required_level":
                if items[i].RequiredLevel == items[j].RequiredLevel {
                    result = items[i].ID < items[j].ID
                }
            case "buy_price":
                if items[i].BuyPrice == items[j].BuyPrice {
                    result = items[i].ID < items[j].ID
                }
            }
        }
        
        if sortOrder == "desc" {
            result = !result
        }
        
        return result
    }
    
    sort.Slice(items, less)
}
```

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/item_search_test.go`

```go
func TestSearchItems_NoFilters(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{})
    
    require.NoError(t, err)
    assert.NotEmpty(t, results, "Should return all items")
}

func TestSearchItems_ByType(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type: "Weapon",
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.Equal(t, "Weapon", item.Type)
    }
}

func TestSearchItems_BySubType(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:    "Weapon",
        SubType: "Dagger",
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.Equal(t, "Weapon", item.Type)
        assert.Equal(t, "Dagger", item.SubType)
    }
}

func TestSearchItems_MinAttack(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:      "Weapon",
        MinAttack: 50,
        SortBy:    "attack",
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.GreaterOrEqual(t, item.Attack, 50)
    }
}

func TestSearchItems_AttackRange(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:      "Weapon",
        MinAttack: 30,
        MaxAttack: 60,
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.GreaterOrEqual(t, item.Attack, 30)
        assert.LessOrEqual(t, item.Attack, 60)
    }
}

func TestSearchItems_MaxRequiredLevel(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:             "Weapon",
        MaxRequiredLevel: 25,
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.LessOrEqual(t, item.RequiredLevel, 25)
    }
}

func TestSearchItems_JobFilter(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:        "Weapon",
        SubType:     "Sword",
        RequiredJob: "Swordman",
    })
    
    require.NoError(t, err)
    for _, item := range results {
        // Should be usable by Swordman
        if len(item.AllowedJobs) > 0 {
            assert.Contains(t, item.AllowedJobs, "Swordman",
                "Item %s should be usable by Swordman", item.Name)
        }
    }
}

func TestSearchItems_Slots(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:     "Weapon",
        MinSlots: 2,
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.GreaterOrEqual(t, item.Slots, 2)
    }
}

func TestSearchItems_MustBeRefineable(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:             "Weapon",
        MustBeRefineable: true,
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.True(t, item.Refineable)
    }
}

func TestSearchItems_MultipleFilters(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:             "Weapon",
        SubType:          "Dagger",
        MinAttack:        20,
        MaxRequiredLevel: 30,
        MinSlots:         1,
        RequiredJob:      "Thief",
        SortBy:           "attack",
        SortOrder:        "desc",
    })
    
    require.NoError(t, err)
    for _, item := range results {
        assert.Equal(t, "Weapon", item.Type)
        assert.Equal(t, "Dagger", item.SubType)
        assert.GreaterOrEqual(t, item.Attack, 20)
        assert.LessOrEqual(t, item.RequiredLevel, 30)
        assert.GreaterOrEqual(t, item.Slots, 1)
    }
}

func TestSearchItems_Pagination(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Get first 5
    page1, err := sdk.SearchItems(ItemSearchQuery{
        Type:   "Weapon",
        Limit:  5,
        Offset: 0,
    })
    require.NoError(t, err)
    assert.Len(t, page1, 5)
    
    // Get next 5
    page2, err := sdk.SearchItems(ItemSearchQuery{
        Type:   "Weapon",
        Limit:  5,
        Offset: 5,
    })
    require.NoError(t, err)
    assert.Len(t, page2, 5)
    
    // Should be different items
    assert.NotEqual(t, page1[0].ID, page2[0].ID)
}

func TestSearchItems_SortByAttack(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:      "Weapon",
        SortBy:    "attack",
        SortOrder: "asc",
        Limit:     10,
    })
    
    require.NoError(t, err)
    for i := 1; i < len(results); i++ {
        assert.LessOrEqual(t, results[i-1].Attack, results[i].Attack,
            "Results should be sorted by attack ascending")
    }
}

func TestSearchItems_SortByDefense(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:      "Armor",
        SortBy:    "defense",
        SortOrder: "desc",
        Limit:     10,
    })
    
    require.NoError(t, err)
    for i := 1; i < len(results); i++ {
        assert.GreaterOrEqual(t, results[i-1].Defense, results[i].Defense,
            "Results should be sorted by defense descending")
    }
}

func TestSearchItems_NoMatches(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchItems(ItemSearchQuery{
        Type:      "Weapon",
        MinAttack: 9999,
    })
    
    require.NoError(t, err)
    assert.Empty(t, results, "Should return empty slice, not error")
}

func TestSearchItems_InvalidQuery_NegativeMinAttack(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.SearchItems(ItemSearchQuery{
        MinAttack: -1,
    })
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "MinAttack cannot be negative")
}

func TestSearchItems_InvalidQuery_AttackRange(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.SearchItems(ItemSearchQuery{
        MinAttack: 100,
        MaxAttack: 50,
    })
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "MinAttack cannot be greater than MaxAttack")
}

func TestSearchItems_InvalidQuery_InvalidSortBy(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.SearchItems(ItemSearchQuery{
        SortBy: "invalid_field",
    })
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "invalid SortBy")
}

func BenchmarkSearchItems_FullScan(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.SearchItems(ItemSearchQuery{
            Type:      "Weapon",
            MinAttack: 30,
        })
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## API Examples

### Example 1: Find Weapon Upgrades

```go
results, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:             "Weapon",
    SubType:          "Dagger",
    MinAttack:        30,
    MaxRequiredLevel: 25,
    RequiredJob:      "Thief",
    SortBy:           "attack",
    SortOrder:        "desc",
    Limit:            10,
})

for _, weapon := range results {
    fmt.Printf("%s: ATK %d (Lv %d)\n", 
        weapon.Name, weapon.Attack, weapon.RequiredLevel)
}
```

### Example 2: Find Affordable Armor

```go
results, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:        "Armor",
    MinDefense:  10,
    MaxBuyPrice: 50000,
    SortBy:      "defense",
    SortOrder:   "desc",
})
```

### Example 3: Find Slotted Equipment

```go
results, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:             "Weapon",
    MinSlots:         2,
    MustBeRefineable: true,
    MaxRequiredLevel: 30,
    SortBy:           "attack",
})
```

### Example 4: Find Cards for Specific Slot

```go
results, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type: "Card",
    // Additional filtering based on equip location
})
```

---

## Definition of Done

- [ ] SearchItems method implemented
- [ ] ItemSearchQuery struct complete
- [ ] All filter types supported (name, type, subtype, stats, level, job, properties)
- [ ] Pagination working correctly
- [ ] Sorting implemented with all options
- [ ] Query validation implemented
- [ ] Unit tests passing (95%+ coverage)
- [ ] Performance tests showing < 100ms for typical queries
- [ ] Edge cases tested (no matches, invalid queries)
- [ ] Documentation complete with examples

---

## Common Pitfalls

### Pitfall 1: Non-Deterministic Pagination
**Problem:** Results ordered differently each time, pagination returns duplicates  
**Solution:** Always include secondary sort by ID

### Pitfall 2: Case-Sensitive Name Search
**Problem:** Users expect case-insensitive search  
**Solution:** Convert both sides to lowercase for comparison

### Pitfall 3: OR Logic Instead of AND
**Problem:** Returning items matching ANY filter  
**Solution:** Item must match ALL specified filters

### Pitfall 4: Job Filter Complexity
**Problem:** Job bitmask filtering is confusing  
**Solution:** Abstract with itemAllowsJob() helper function

### Pitfall 5: Missing Default Sorting
**Problem:** Inconsistent result order without explicit sorting  
**Solution:** Default to sorting by name

### Pitfall 6: Performance with Large Result Sets
**Problem:** Returning 50,000+ items without pagination  
**Solution:** Encourage use of Limit, document pagination best practices

---

## Notes

- Search is in-memory (no external search engine required)
- FormulaMode affects item stats returned
- Empty result set is success (not error)
- Pagination requires deterministic ordering
- Job filtering requires understanding of job bitmasks
