# User Story 6.3: Monster Search Methods

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.3  
**Status:** Not Started  
**Priority:** High (P1)  
**Effort Estimate:** 1 day  
**Dependencies:** US-6.1 (SDK Initialization), US-6.2 (Monster Lookup)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md), [US-6.2](US-6.2-monster-lookup-methods.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** search monsters using complex filters  
**So that** I can find relevant monsters matching specific criteria (level range, element, race, etc.)

---

## Context & Background

Monster search enables filtering the monster database by multiple criteria simultaneously. This is essential for:

1. **Finding levelappropriate monsters** (min/max level)
2. **Element-based filtering** (Fire, Water, Earth, etc.)
3. **Race-based filtering** (Demon, Undead, Dragon, etc.)
4. **Size-based filtering** (Small, Medium, Large)
5. **Behavior-based filtering** (aggressive, non-aggressive, boss, etc.)
6. **Pagination** (limit/offset for large result sets)
7. **Sorting** (by level, HP, exp, etc.)

**Key Design Considerations:**
- FormulaMode affects monster stats (RE vs Pre-RE)
- AND logic for filters (all conditions must match)
- Efficient filtering without external search engine
- Strongly-typed query struct (no maps)
- Result ordering must be deterministic

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** SearchMonsters accepts comprehensive query struct
  - `SearchMonsters(query MonsterSearchQuery) ([]MonsterInfo, error)`
  - Returns list of matching monsters
  - Empty result set if no matches (not an error)

- [ ] **AC2:** MonsterSearchQuery supports all filter types
  - Name filtering: NameContains (substring match, case-insensitive)
  - Level filtering: MinLevel, MaxLevel (inclusive)
  - Property filtering: Element, Race, Size (exact match)
  - Behavior filtering: IsAggressive, CanAssist, IsBoss, IsPlant (bool pointers)
  - Pagination: Limit, Offset
  - Sorting: SortBy, SortOrder

- [ ] **AC3:** Multiple filters use AND logic
  - Monster must match ALL specified filters
  - Unspecified filters are ignored (not applied)

- [ ] **AC4:** Pagination works correctly
  - Limit: maximum results to return (default: no limit)
  - Offset: number of results to skip (default: 0)
  - Deterministic ordering required for pagination

- [ ] **AC5:** Sorting options available
  - SortBy: "level", "hp", "base_exp", "job_exp", "name"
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
  - Search entire database (10,000+ monsters) in < 500ms
  - No external dependencies (in-memory filtering)

- [ ] **AC9:** Validation of query parameters
  - Invalid SortBy/SortOrder returns error
  - Negative Limit/Offset returns error
  - Invalid Element/Race/Size returns error

- [ ] **AC10:** FormulaMode support
  - Search uses stats from correct mode (RE vs Pre-RE)
  - MinLevel/MaxLevel account for mode differences

---

## Technical Implementation Guide

### Step 1: Define Search Query Type

**File:** `pkg/ragnarokSDK/queries.go`

```go
package ragnarokSDK

// MonsterSearchQuery specifies monster search criteria
type MonsterSearchQuery struct {
    // Name filtering
    NameContains string `json:"name_contains,omitempty"`
    
    // Level filtering (inclusive)
    MinLevel int `json:"min_level,omitempty"`
    MaxLevel int `json:"max_level,omitempty"`
    
    // Property filtering (exact match)
    Element string `json:"element,omitempty"` // "Fire", "Water", etc.
    Race    string `json:"race,omitempty"`    // "Demon", "Undead", etc.
    Size    string `json:"size,omitempty"`    // "Small", "Medium", "Large"
    
    // Behavior filtering (nil = ignore, true/false = filter)
    IsAggressive *bool `json:"is_aggressive,omitempty"`
    CanAssist    *bool `json:"can_assist,omitempty"`
    IsBoss       *bool `json:"is_boss,omitempty"`
    IsPlant      *bool `json:"is_plant,omitempty"`
    
    // Pagination
    Limit  int `json:"limit,omitempty"`  // Default: no limit
    Offset int `json:"offset,omitempty"` // Default: 0
    
    // Sorting
    SortBy    string `json:"sort_by,omitempty"`    // "level", "hp", "base_exp", "job_exp", "name"
    SortOrder string `json:"sort_order,omitempty"` // "asc", "desc"
}
```

### Step 2: Implement Search Method

**File:** `pkg/ragnarokSDK/monster_api.go`

```go
// SearchMonsters searches for monsters matching the given criteria
func (sdk *SDK) SearchMonsters(query MonsterSearchQuery) ([]MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate query
    if err := validateMonsterSearchQuery(query); err != nil {
        return nil, fmt.Errorf("invalid query: %w", err)
    }
    
    // Apply defaults
    query = applyMonsterSearchDefaults(query)
    
    // Get all monsters from database
    allMonsters := sdk.db.GetAllMonsters()
    
    // Filter monsters
    filtered := make([]MonsterInfo, 0, len(allMonsters))
    for _, monster := range allMonsters {
        if matchesMonsterQuery(monster, query) {
            filtered = append(filtered, *sdk.convertMonsterToPublic(monster))
        }
    }
    
    // Sort results
    sortMonsters(filtered, query.SortBy, query.SortOrder)
    
    // Apply pagination
    start := query.Offset
    end := start + query.Limit
    
    if start > len(filtered) {
        return []MonsterInfo{}, nil
    }
    if end > len(filtered) || query.Limit == 0 {
        end = len(filtered)
    }
    
    return filtered[start:end], nil
}

func validateMonsterSearchQuery(query MonsterSearchQuery) error {
    // Validate level range
    if query.MinLevel < 0 {
        return fmt.Errorf("MinLevel cannot be negative")
    }
    if query.MaxLevel < 0 {
        return fmt.Errorf("MaxLevel cannot be negative")
    }
    if query.MaxLevel > 0 && query.MinLevel > query.MaxLevel {
        return fmt.Errorf("MinLevel cannot be greater than MaxLevel")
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
        "":         true, // default
        "level":    true,
        "hp":       true,
        "base_exp": true,
        "job_exp":  true,
        "name":     true,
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

func applyMonsterSearchDefaults(query MonsterSearchQuery) MonsterSearchQuery {
    if query.SortBy == "" {
        query.SortBy = "level"
    }
    if query.SortOrder == "" {
        query.SortOrder = "asc"
    }
    return query
}

func matchesMonsterQuery(monster *database.Monster, query MonsterSearchQuery) bool {
    // Name filter
    if query.NameContains != "" {
        if !strings.Contains(
            strings.ToLower(monster.Name),
            strings.ToLower(query.NameContains),
        ) {
            return false
        }
    }
    
    // Level filters
    if query.MinLevel > 0 && monster.Level < query.MinLevel {
        return false
    }
    if query.MaxLevel > 0 && monster.Level > query.MaxLevel {
        return false
    }
    
    // Property filters
    if query.Element != "" && monster.Element != query.Element {
        return false
    }
    if query.Race != "" && monster.Race != query.Race {
        return false
    }
    if query.Size != "" && monster.Size != query.Size {
        return false
    }
    
    // Behavior filters
    if query.IsAggressive != nil && monster.Modes.Aggressive != *query.IsAggressive {
        return false
    }
    if query.CanAssist != nil && monster.Modes.Assist != *query.CanAssist {
        return false
    }
    if query.IsBoss != nil && monster.Modes.Boss != *query.IsBoss {
        return false
    }
    if query.IsPlant != nil && monster.Modes.Plant != *query.IsPlant {
        return false
    }
    
    return true
}

func sortMonsters(monsters []MonsterInfo, sortBy, sortOrder string) {
    less := func(i, j int) bool {
        var result bool
        switch sortBy {
        case "level":
            result = monsters[i].Level < monsters[j].Level
        case "hp":
            result = monsters[i].HP < monsters[j].HP
        case "base_exp":
            result = monsters[i].BaseExp < monsters[j].BaseExp
        case "job_exp":
            result = monsters[i].JobExp < monsters[j].JobExp
        case "name":
            result = monsters[i].Name < monsters[j].Name
        default:
            result = monsters[i].Level < monsters[j].Level
        }
        
        // Secondary sort by ID for determinism
        if monsters[i].Level == monsters[j].Level {
            result = monsters[i].ID < monsters[j].ID
        }
        
        if sortOrder == "desc" {
            result = !result
        }
        
        return result
    }
    
    sort.Slice(monsters, less)
}
```

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/monster_search_test.go`

```go
func TestSearchMonsters_NoFilters(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchMonsters(MonsterSearchQuery{})
    
    require.NoError(t, err)
    assert.NotEmpty(t, results, "Should return all monsters")
}

func TestSearchMonsters_LevelRange(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchMonsters(MonsterSearchQuery{
        MinLevel: 10,
        MaxLevel: 20,
    })
    
    require.NoError(t, err)
    for _, monster := range results {
        assert.GreaterOrEqual(t, monster.Level, 10)
        assert.LessOrEqual(t, monster.Level, 20)
    }
}

func TestSearchMonsters_Element(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchMonsters(MonsterSearchQuery{
        Element: "Fire",
    })
    
    require.NoError(t, err)
    for _, monster := range results {
        assert.Equal(t, "Fire", monster.Element)
    }
}

func TestSearchMonsters_MultipleFilters(t *testing.T) {
    sdk := setupTestSDK(t)
    
    isAggressive := true
    results, err := sdk.SearchMonsters(MonsterSearchQuery{
        MinLevel:     20,
        MaxLevel:     30,
        Race:         "Demon",
        IsAggressive: &isAggressive,
    })
    
    require.NoError(t, err)
    for _, monster := range results {
        assert.GreaterOrEqual(t, monster.Level, 20)
        assert.LessOrEqual(t, monster.Level, 30)
        assert.Equal(t, "Demon", monster.Race)
        assert.True(t, monster.IsAggressive)
    }
}

func TestSearchMonsters_Pagination(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Get first 5
    page1, err := sdk.SearchMonsters(MonsterSearchQuery{
        Limit:  5,
        Offset: 0,
    })
    require.NoError(t, err)
    assert.Len(t, page1, 5)
    
    // Get next 5
    page2, err := sdk.SearchMonsters(MonsterSearchQuery{
        Limit:  5,
        Offset: 5,
    })
    require.NoError(t, err)
    assert.Len(t, page2, 5)
    
    // Should be different monsters
    assert.NotEqual(t, page1[0].ID, page2[0].ID)
}

func TestSearchMonsters_Sorting(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchMonsters(MonsterSearchQuery{
        SortBy:    "level",
        SortOrder: "asc",
        Limit:     10,
    })
    
    require.NoError(t, err)
    for i := 1; i < len(results); i++ {
        assert.LessOrEqual(t, results[i-1].Level, results[i].Level,
            "Results should be sorted by level ascending")
    }
}

func TestSearchMonsters_NoMatches(t *testing.T) {
    sdk := setupTestSDK(t)
    
    results, err := sdk.SearchMonsters(MonsterSearchQuery{
        MinLevel: 999,
        MaxLevel: 1000,
    })
    
    require.NoError(t, err)
    assert.Empty(t, results, "Should return empty slice, not error")
}

func TestSearchMonsters_InvalidQuery(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.SearchMonsters(MonsterSearchQuery{
        MinLevel: 50,
        MaxLevel: 20,
    })
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "MinLevel cannot be greater than MaxLevel")
}

func BenchmarkSearchMonsters_FullScan(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.SearchMonsters(MonsterSearchQuery{
            MinLevel: 10,
            MaxLevel: 50,
        })
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## API Examples

### Example 1: Find Low-Level Monsters

```go
results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    MinLevel: 1,
    MaxLevel: 10,
    SortBy:   "base_exp",
    SortOrder: "desc",
    Limit:    10,
})

for _, monster := range results {
    fmt.Printf("%s (Lv%d): %d exp\n", 
        monster.Name, monster.Level, monster.BaseExp)
}
```

### Example 2: Find Fire Demons

```go
results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    Element: "Fire",
    Race:    "Demon",
    MinLevel: 30,
    SortBy:   "level",
})
```

### Example 3: Find Boss Monsters

```go
isBoss := true
results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    IsBoss:   &isBoss,
    SortBy:   "hp",
    SortOrder: "desc",
    Limit:    20,
})
```

---

## Definition of Done

- [ ] SearchMonsters method implemented
- [ ] MonsterSearchQuery struct complete
- [ ] All filter types supported (name, level, element, race, size, behavior)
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
**Problem:** Returning monsters matching ANY filter  
**Solution:** Monster must match ALL specified filters

### Pitfall 4: Performance with Large Result Sets
**Problem:** Returning 10,000+ monsters without pagination  
**Solution:** Encourage use of Limit, document pagination best practices

### Pitfall 5: Boolean Filter Confusion
**Problem:** `IsAggressive: false` different from not specifying it  
**Solution:** Use pointer to bool, nil means "don't filter"

---

## Notes

- Search is in-memory (no external search engine required)
- FormulaMode affects monster stats returned
- Empty result set is success (not error)
- Pagination requires deterministic ordering
