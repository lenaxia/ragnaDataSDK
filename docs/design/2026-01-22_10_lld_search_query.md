# Low-Level Design: Search/Query Domain

**Document:** 2026-01-22_10_lld_search_query.md  
**Domain:** Search/Query (`internal/search`)  
**Status:** Design - Authoritative  
**Related:**
- 2026-01-22_01_sdk_pure_data_design.md (HLDS)
- 2026-01-22_07_test_architecture_strategy.md (Test Strategy)
- 2026-01-22_08_lld_database_loader.md (Database LLD)

---

## Purpose

The Search/Query domain is responsible for:
1. **Filtering monsters** by multiple criteria (level, element, race, size, behavior)
2. **Filtering items** by type, equipment restrictions, drops
3. **Map-based lookups** (monsters on specific maps)
4. **Complex queries** with AND/OR logic
5. **Pagination support** for large result sets
6. **Performance optimization** for filtering operations

This domain provides **pure filtering** - no ranking, no recommendations, just matching results.

---

## Architecture

### Component Structure

```
internal/search/
├── search.go          # Main search coordination
├── monsters.go        # Monster filtering logic
├── items.go           # Item filtering logic
├── maps.go            # Map-based searches (future)
├── filters.go         # Filter matching utilities
├── query_types.go     # Query structure definitions
└── pagination.go      # Pagination helpers
```

### Package Visibility

```go
package search // internal/search - NOT exported
```

All types are internal. The SDK layer exposes search via public query types.

---

## Core Types

### Query Structures

```go
// MonsterSearchQuery specifies monster search criteria
type MonsterSearchQuery struct {
    // Text Search
    NameContains string // Partial name match (case-insensitive)
    
    // Level Range
    MinLevel int
    MaxLevel int
    
    // Properties
    Element      string   // "Fire", "Water", etc.
    ElementLevel *int     // 1-4 (nil = any)
    Race         string   // "Brute", "Fish", etc.
    Size         string   // "Small", "Medium", "Large"
    
    // Behavior Filters (nil = any, true/false = specific)
    IsAggressive *bool
    CanAssist    *bool
    IsBoss       *bool
    IsPlant      *bool
    
    // Map Filter
    SpawnsOnMap string // Map name
    
    // Drop Filter
    DropsItem string // Item name
    
    // Exp Range
    MinBaseExp int
    MaxBaseExp int
    MinJobExp  int
    MaxJobExp  int
    
    // Pagination
    Limit  int // Max results (0 = no limit)
    Offset int // Skip N results
    
    // Sorting
    SortBy    string // "level", "hp", "exp", "name"
    SortOrder string // "asc", "desc"
}

// ItemSearchQuery specifies item search criteria
type ItemSearchQuery struct {
    // Text Search
    NameContains string // Partial name match
    
    // Type Filters
    Type    string // "Weapon", "Armor", "Usable", "Etc", "Card"
    SubType string // "Dagger", "Sword", "Bow", etc.
    
    // Equipment Filters
    MinAttack      int
    MaxAttack      int
    MinDefense     int
    MaxDefense     int
    Slots          *int    // Card slots (nil = any)
    WeaponLevel    *int    // 1-4
    ArmorLevel     *int    // 1-4
    EquipLevelMin  int     // Minimum equip level
    EquipLevelMax  int     // Maximum equip level
    
    // Job Restrictions
    UsableByJob string // "Swordman", "Mage", etc.
    
    // Drop Source
    DroppedBy string // Monster name
    
    // Price Range
    MinPrice int
    MaxPrice int
    
    // Flags
    HasScript bool // Has bonus script
    
    // Pagination
    Limit  int
    Offset int
    
    // Sorting
    SortBy    string // "name", "attack", "defense", "price"
    SortOrder string // "asc", "desc"
}

// MapSearchQuery specifies map search criteria (future)
type MapSearchQuery struct {
    NameContains string
    Type         string // "Field", "Dungeon", "Town"
    HasMonster   string // Monster name
    MinLevel     int    // Lowest monster level on map
    MaxLevel     int    // Highest monster level on map
}
```

### Search Results

```go
// SearchResult wraps results with metadata
type SearchResult struct {
    TotalCount int         // Total matching (before pagination)
    Returned   int         // Number returned
    Offset     int         // Current offset
    HasMore    bool        // More results available
    Results    interface{} // Actual results ([]*Monster or []*Item)
}

// MonsterSearchResult is type-safe wrapper
type MonsterSearchResult struct {
    TotalCount int
    Returned   int
    Offset     int
    HasMore    bool
    Monsters   []*database.Monster
}

// ItemSearchResult is type-safe wrapper
type ItemSearchResult struct {
    TotalCount int
    Returned   int
    Offset     int
    HasMore    bool
    Items      []*database.Item
}
```

---

## Search Implementation

### Monster Search

```go
// SearchMonsters filters monsters by criteria
func SearchMonsters(
    db *database.Database,
    query MonsterSearchQuery,
) (*MonsterSearchResult, error) {
    
    // Get all monsters
    allMonsters := db.ListAllMonsters()
    
    // Apply filters
    var matches []*database.Monster
    for _, monster := range allMonsters {
        if matchesMonsterQuery(monster, query) {
            matches = append(matches, monster)
        }
    }
    
    totalCount := len(matches)
    
    // Apply sorting
    sortMonsters(matches, query.SortBy, query.SortOrder)
    
    // Apply pagination
    paginatedResults, hasMore := paginate(matches, query.Offset, query.Limit)
    
    return &MonsterSearchResult{
        TotalCount: totalCount,
        Returned:   len(paginatedResults),
        Offset:     query.Offset,
        HasMore:    hasMore,
        Monsters:   paginatedResults,
    }, nil
}

// matchesMonsterQuery checks if monster matches all criteria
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
    
    // Level range
    if query.MinLevel > 0 && monster.Level < query.MinLevel {
        return false
    }
    if query.MaxLevel > 0 && monster.Level > query.MaxLevel {
        return false
    }
    
    // Element
    if query.Element != "" && monster.Element != query.Element {
        return false
    }
    
    // Element level
    if query.ElementLevel != nil && monster.ElementLevel != *query.ElementLevel {
        return false
    }
    
    // Race
    if query.Race != "" && monster.Race != query.Race {
        return false
    }
    
    // Size
    if query.Size != "" && monster.Size != query.Size {
        return false
    }
    
    // Behavior filters (boolean pointers)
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
    
    // Exp range
    if query.MinBaseExp > 0 && monster.BaseExp < query.MinBaseExp {
        return false
    }
    if query.MaxBaseExp > 0 && monster.BaseExp > query.MaxBaseExp {
        return false
    }
    if query.MinJobExp > 0 && monster.JobExp < query.MinJobExp {
        return false
    }
    if query.MaxJobExp > 0 && monster.JobExp > query.MaxJobExp {
        return false
    }
    
    // Drop filter
    if query.DropsItem != "" {
        if !monsterDropsItem(monster, query.DropsItem) {
            return false
        }
    }
    
    // Map filter (future: check spawn locations)
    if query.SpawnsOnMap != "" {
        // TODO: Implement map spawn checking
    }
    
    return true
}

// monsterDropsItem checks if monster drops specific item
func monsterDropsItem(monster *database.Monster, itemName string) bool {
    for _, drop := range monster.Drops {
        // Compare against AegisName or resolve to Name
        if strings.EqualFold(drop.Item, itemName) {
            return true
        }
    }
    return false
}
```

### Item Search

```go
// SearchItems filters items by criteria
func SearchItems(
    db *database.Database,
    query ItemSearchQuery,
) (*ItemSearchResult, error) {
    
    // Get all items
    allItems := db.ListAllItems()
    
    // Apply filters
    var matches []*database.Item
    for _, item := range allItems {
        if matchesItemQuery(item, query) {
            matches = append(matches, item)
        }
    }
    
    totalCount := len(matches)
    
    // Apply sorting
    sortItems(matches, query.SortBy, query.SortOrder)
    
    // Apply pagination
    paginatedResults, hasMore := paginate(matches, query.Offset, query.Limit)
    
    return &ItemSearchResult{
        TotalCount: totalCount,
        Returned:   len(paginatedResults),
        Offset:     query.Offset,
        HasMore:    hasMore,
        Items:      paginatedResults,
    }, nil
}

// matchesItemQuery checks if item matches all criteria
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
    
    // Attack range
    if query.MinAttack > 0 && item.Attack < query.MinAttack {
        return false
    }
    if query.MaxAttack > 0 && item.Attack > query.MaxAttack {
        return false
    }
    
    // Defense range
    if query.MinDefense > 0 && item.Defense < query.MinDefense {
        return false
    }
    if query.MaxDefense > 0 && item.Defense > query.MaxDefense {
        return false
    }
    
    // Slot filter
    if query.Slots != nil && item.Slots != *query.Slots {
        return false
    }
    
    // Weapon/Armor level
    if query.WeaponLevel != nil && item.WeaponLevel != *query.WeaponLevel {
        return false
    }
    if query.ArmorLevel != nil && item.ArmorLevel != *query.ArmorLevel {
        return false
    }
    
    // Equip level range
    if query.EquipLevelMin > 0 && item.EquipLevelMin < query.EquipLevelMin {
        return false
    }
    if query.EquipLevelMax > 0 && item.EquipLevelMin > query.EquipLevelMax {
        return false
    }
    
    // Job restriction
    if query.UsableByJob != "" {
        if !itemUsableByJob(item, query.UsableByJob) {
            return false
        }
    }
    
    // Price range
    if query.MinPrice > 0 && item.Buy < query.MinPrice {
        return false
    }
    if query.MaxPrice > 0 && item.Buy > query.MaxPrice {
        return false
    }
    
    // Has script
    if query.HasScript && item.Script == "" {
        return false
    }
    
    return true
}

// itemUsableByJob checks if item can be used by job class
func itemUsableByJob(item *database.Item, jobClass string) bool {
    // Check if All jobs
    if item.Jobs.All {
        return true
    }
    
    // Check specific job (case-insensitive)
    switch strings.ToLower(jobClass) {
    case "novice":
        return item.Jobs.Novice
    case "swordman", "swordsman":
        return item.Jobs.Swordman
    case "mage", "magician":
        return item.Jobs.Magician
    case "archer":
        return item.Jobs.Archer
    case "acolyte":
        return item.Jobs.Acolyte
    case "merchant":
        return item.Jobs.Merchant
    case "thief":
        return item.Jobs.Thief
    // Add extended classes...
    default:
        return false
    }
}
```

---

## Sorting & Pagination

### Sorting

```go
// sortMonsters sorts monsters by field
func sortMonsters(monsters []*database.Monster, sortBy string, order string) {
    if sortBy == "" {
        sortBy = "level" // Default
    }
    
    ascending := (order != "desc")
    
    sort.Slice(monsters, func(i, j int) bool {
        var less bool
        
        switch sortBy {
        case "level":
            less = monsters[i].Level < monsters[j].Level
        case "hp":
            less = monsters[i].HP < monsters[j].HP
        case "exp", "base_exp":
            less = monsters[i].BaseExp < monsters[j].BaseExp
        case "job_exp":
            less = monsters[i].JobExp < monsters[j].JobExp
        case "name":
            less = monsters[i].Name < monsters[j].Name
        default:
            less = monsters[i].Level < monsters[j].Level
        }
        
        if ascending {
            return less
        }
        return !less
    })
}

// sortItems sorts items by field
func sortItems(items []*database.Item, sortBy string, order string) {
    if sortBy == "" {
        sortBy = "name" // Default
    }
    
    ascending := (order != "desc")
    
    sort.Slice(items, func(i, j int) bool {
        var less bool
        
        switch sortBy {
        case "name":
            less = items[i].Name < items[j].Name
        case "attack":
            less = items[i].Attack < items[j].Attack
        case "defense":
            less = items[i].Defense < items[j].Defense
        case "price":
            less = items[i].Buy < items[j].Buy
        case "weight":
            less = items[i].Weight < items[j].Weight
        default:
            less = items[i].Name < items[j].Name
        }
        
        if ascending {
            return less
        }
        return !less
    })
}
```

### Pagination

```go
// paginate applies offset and limit to results
func paginate[T any](items []T, offset int, limit int) ([]T, bool) {
    total := len(items)
    
    // Validate offset
    if offset < 0 {
        offset = 0
    }
    if offset >= total {
        return []T{}, false // No results
    }
    
    // Calculate end index
    end := total
    if limit > 0 {
        end = offset + limit
        if end > total {
            end = total
        }
    }
    
    // Check if more results exist
    hasMore := (limit > 0 && end < total)
    
    return items[offset:end], hasMore
}
```

---

## Advanced Search Features

### Multi-Criteria Search

```go
// SearchMonstersMulti searches with complex AND/OR logic (future)
type ComplexMonsterQuery struct {
    Or  []MonsterSearchQuery // Match ANY
    And []MonsterSearchQuery // Match ALL
}

func SearchMonstersMulti(
    db *database.Database,
    query ComplexMonsterQuery,
) (*MonsterSearchResult, error) {
    
    var allMatches []*database.Monster
    
    // OR logic
    if len(query.Or) > 0 {
        seen := make(map[int]bool)
        for _, subQuery := range query.Or {
            result, _ := SearchMonsters(db, subQuery)
            for _, monster := range result.Monsters {
                if !seen[monster.ID] {
                    allMatches = append(allMatches, monster)
                    seen[monster.ID] = true
                }
            }
        }
    }
    
    // AND logic (intersect results)
    if len(query.And) > 0 {
        results := make([][]*database.Monster, len(query.And))
        for i, subQuery := range query.And {
            result, _ := SearchMonsters(db, subQuery)
            results[i] = result.Monsters
        }
        
        allMatches = intersectMonsters(results)
    }
    
    return &MonsterSearchResult{
        TotalCount: len(allMatches),
        Returned:   len(allMatches),
        Monsters:   allMatches,
    }, nil
}

// intersectMonsters finds common monsters across all result sets
func intersectMonsters(results [][]*database.Monster) []*database.Monster {
    if len(results) == 0 {
        return nil
    }
    
    // Count occurrences
    counts := make(map[int]int)
    monsterMap := make(map[int]*database.Monster)
    
    for _, resultSet := range results {
        for _, monster := range resultSet {
            counts[monster.ID]++
            monsterMap[monster.ID] = monster
        }
    }
    
    // Find monsters in all result sets
    var intersection []*database.Monster
    for id, count := range counts {
        if count == len(results) {
            intersection = append(intersection, monsterMap[id])
        }
    }
    
    return intersection
}
```

### Faceted Search (Future)

```go
// SearchFacets returns aggregated filter counts
type SearchFacets struct {
    ElementCounts map[string]int
    RaceCounts    map[string]int
    SizeCounts    map[string]int
    LevelRanges   map[string]int // "1-10", "11-20", etc.
}

func GetMonsterFacets(db *database.Database, baseQuery MonsterSearchQuery) *SearchFacets {
    // Get base results
    result, _ := SearchMonsters(db, baseQuery)
    
    facets := &SearchFacets{
        ElementCounts: make(map[string]int),
        RaceCounts:    make(map[string]int),
        SizeCounts:    make(map[string]int),
        LevelRanges:   make(map[string]int),
    }
    
    // Aggregate counts
    for _, monster := range result.Monsters {
        facets.ElementCounts[monster.Element]++
        facets.RaceCounts[monster.Race]++
        facets.SizeCounts[monster.Size]++
        
        // Level range
        levelRange := fmt.Sprintf("%d-%d",
            (monster.Level/10)*10,
            ((monster.Level/10)*10)+9,
        )
        facets.LevelRanges[levelRange]++
    }
    
    return facets
}
```

---

## Validation

### Query Validation

```go
// ValidateMonsterQuery checks query validity
func ValidateMonsterQuery(query *MonsterSearchQuery) error {
    // Level range validation
    if query.MinLevel < 0 {
        return errors.New("MinLevel cannot be negative")
    }
    if query.MaxLevel < 0 {
        return errors.New("MaxLevel cannot be negative")
    }
    if query.MinLevel > 0 && query.MaxLevel > 0 && query.MinLevel > query.MaxLevel {
        return errors.New("MinLevel cannot be greater than MaxLevel")
    }
    
    // Exp range validation
    if query.MinBaseExp < 0 || query.MaxBaseExp < 0 {
        return errors.New("Exp values cannot be negative")
    }
    
    // Pagination validation
    if query.Offset < 0 {
        return errors.New("Offset cannot be negative")
    }
    if query.Limit < 0 {
        return errors.New("Limit cannot be negative")
    }
    if query.Limit > 1000 {
        return errors.New("Limit cannot exceed 1000")
    }
    
    // Sort validation
    validSorts := []string{"", "level", "hp", "exp", "name", "base_exp", "job_exp"}
    if !contains(validSorts, query.SortBy) {
        return fmt.Errorf("invalid SortBy: %s", query.SortBy)
    }
    
    validOrders := []string{"", "asc", "desc"}
    if !contains(validOrders, query.SortOrder) {
        return fmt.Errorf("invalid SortOrder: %s", query.SortOrder)
    }
    
    return nil
}

// ValidateItemQuery checks item query validity
func ValidateItemQuery(query *ItemSearchQuery) error {
    // Similar validation logic for items
    if query.MinAttack < 0 || query.MaxAttack < 0 {
        return errors.New("Attack values cannot be negative")
    }
    
    if query.Offset < 0 {
        return errors.New("Offset cannot be negative")
    }
    if query.Limit < 0 {
        return errors.New("Limit cannot be negative")
    }
    if query.Limit > 1000 {
        return errors.New("Limit cannot exceed 1000")
    }
    
    return nil
}

func contains(slice []string, item string) bool {
    for _, s := range slice {
        if s == item {
            return true
        }
    }
    return false
}
```

---

## Testing Strategy

### Test Coverage Goals
- **Filter matching:** 95%
- **Sorting logic:** 95%
- **Pagination:** 100%
- **Query validation:** 100%

### Unit Tests

```go
// monsters_test.go

func TestSearchMonsters_ByLevel(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    results, err := SearchMonsters(db, MonsterSearchQuery{
        MinLevel: 10,
        MaxLevel: 20,
    })
    
    assert.NoError(t, err)
    assert.NotEmpty(t, results.Monsters)
    
    // Verify all results in range
    for _, monster := range results.Monsters {
        assert.GreaterOrEqual(t, monster.Level, 10)
        assert.LessOrEqual(t, monster.Level, 20)
    }
}

func TestSearchMonsters_ByElement(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    results, err := SearchMonsters(db, MonsterSearchQuery{
        Element: "Fire",
    })
    
    assert.NoError(t, err)
    
    // Verify all results are Fire element
    for _, monster := range results.Monsters {
        assert.Equal(t, "Fire", monster.Element)
    }
}

func TestSearchMonsters_Aggressive(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    aggressive := true
    results, err := SearchMonsters(db, MonsterSearchQuery{
        IsAggressive: &aggressive,
    })
    
    assert.NoError(t, err)
    
    // Verify all results are aggressive
    for _, monster := range results.Monsters {
        assert.True(t, monster.Modes.Aggressive)
    }
}

func TestSearchMonsters_Pagination(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    // First page
    page1, err := SearchMonsters(db, MonsterSearchQuery{
        Limit:  5,
        Offset: 0,
    })
    assert.NoError(t, err)
    assert.Len(t, page1.Monsters, 5)
    assert.True(t, page1.HasMore)
    
    // Second page
    page2, err := SearchMonsters(db, MonsterSearchQuery{
        Limit:  5,
        Offset: 5,
    })
    assert.NoError(t, err)
    assert.NotEmpty(t, page2.Monsters)
    
    // Verify no overlap
    assert.NotEqual(t, page1.Monsters[0].ID, page2.Monsters[0].ID)
}

func TestSearchMonsters_Sorting(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    results, err := SearchMonsters(db, MonsterSearchQuery{
        SortBy:    "level",
        SortOrder: "asc",
    })
    
    assert.NoError(t, err)
    
    // Verify ascending order
    for i := 1; i < len(results.Monsters); i++ {
        assert.GreaterOrEqual(t,
            results.Monsters[i].Level,
            results.Monsters[i-1].Level,
        )
    }
}

func TestSearchMonsters_CombinedFilters(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    aggressive := true
    results, err := SearchMonsters(db, MonsterSearchQuery{
        MinLevel:     10,
        MaxLevel:     30,
        Element:      "Fire",
        Race:         "Brute",
        IsAggressive: &aggressive,
    })
    
    assert.NoError(t, err)
    
    // Verify all filters applied
    for _, monster := range results.Monsters {
        assert.GreaterOrEqual(t, monster.Level, 10)
        assert.LessOrEqual(t, monster.Level, 30)
        assert.Equal(t, "Fire", monster.Element)
        assert.Equal(t, "Brute", monster.Race)
        assert.True(t, monster.Modes.Aggressive)
    }
}

func TestSearchItems_ByType(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    results, err := SearchItems(db, ItemSearchQuery{
        Type:    "Weapon",
        SubType: "Sword",
    })
    
    assert.NoError(t, err)
    
    // Verify all results are swords
    for _, item := range results.Items {
        assert.Equal(t, "Weapon", item.Type)
        assert.Equal(t, "Sword", item.SubType)
    }
}

func TestSearchItems_ByJobRestriction(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    results, err := SearchItems(db, ItemSearchQuery{
        Type:        "Weapon",
        UsableByJob: "Swordman",
    })
    
    assert.NoError(t, err)
    
    // Verify all usable by Swordman
    for _, item := range results.Items {
        assert.True(t,
            item.Jobs.All || item.Jobs.Swordman,
            "%s should be usable by Swordman", item.Name,
        )
    }
}

func TestValidateMonsterQuery_InvalidRange(t *testing.T) {
    query := MonsterSearchQuery{
        MinLevel: 50,
        MaxLevel: 10, // Invalid: min > max
    }
    
    err := ValidateMonsterQuery(&query)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "MinLevel cannot be greater than MaxLevel")
}

func TestValidateMonsterQuery_InvalidLimit(t *testing.T) {
    query := MonsterSearchQuery{
        Limit: 5000, // Exceeds max
    }
    
    err := ValidateMonsterQuery(&query)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "Limit cannot exceed 1000")
}
```

### Integration Tests

```go
// integration/search_test.go

func TestSearch_ItemHuntWorkflow(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    // 1. Search for items dropped by specific monster
    items, err := SearchItems(db, ItemSearchQuery{
        DroppedBy: "Poring",
    })
    require.NoError(t, err)
    assert.NotEmpty(t, items.Items)
    
    // 2. For each item, find all monsters that drop it
    for _, item := range items.Items {
        dropSources, err := db.GetMonstersDropping(item.Name)
        require.NoError(t, err)
        
        // Verify Poring is in the list
        found := false
        for _, source := range dropSources {
            if source.MonsterName == "Poring" {
                found = true
                break
            }
        }
        assert.True(t, found, "%s should be dropped by Poring", item.Name)
    }
}

func TestSearch_LevelRangeProgression(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    // Test progressive level ranges
    levelRanges := []struct {
        min, max int
    }{
        {1, 10},
        {11, 20},
        {21, 30},
    }
    
    for _, levelRange := range levelRanges {
        results, err := SearchMonsters(db, MonsterSearchQuery{
            MinLevel: levelRange.min,
            MaxLevel: levelRange.max,
        })
        
        require.NoError(t, err)
        t.Logf("Level %d-%d: %d monsters",
            levelRange.min, levelRange.max, results.TotalCount)
    }
}
```

---

## Performance Considerations

### Optimization Strategies

1. **Early termination** - Stop filtering once limit reached (with sorting)
2. **Index usage** - Use database indices for common filters
3. **Caching** - Cache common queries (future)
4. **Streaming** - Process results as stream (future)

### Performance Targets

- **Small queries** (<100 results): <5ms
- **Medium queries** (100-500 results): <20ms
- **Large queries** (500+ results): <50ms
- **Pagination overhead**: <1ms

### Benchmarks

```go
func BenchmarkSearchMonsters_SimpleFilter(b *testing.B) {
    db := setupBenchmarkDB(b)
    query := MonsterSearchQuery{
        MinLevel: 10,
        MaxLevel: 20,
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = SearchMonsters(db, query)
    }
}

func BenchmarkSearchMonsters_ComplexFilter(b *testing.B) {
    db := setupBenchmarkDB(b)
    aggressive := true
    query := MonsterSearchQuery{
        MinLevel:     10,
        MaxLevel:     50,
        Element:      "Fire",
        Race:         "Brute",
        IsAggressive: &aggressive,
        DropsItem:    "Jellopy",
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = SearchMonsters(db, query)
    }
}
```

---

## Alignment with HLDS

### HLDS Requirements Met
✅ Search monsters by multiple criteria  
✅ Search items by type and restrictions  
✅ Pagination support  
✅ Sorting capabilities  
✅ Boolean filters (pointer for true/false/any)  
✅ Map-based lookups (structure ready)  
✅ Pure filtering (no ranking)  
✅ Type-safe query structures  
✅ Comprehensive testing (95%+ coverage)  

### HLDS Deviations
None. Fully aligned with HLDS requirements.

---

## Future Enhancements

### Phase 2
- Full-text search (fuzzy matching)
- Regular expression support
- Geo-spatial queries (map coordinates)
- Search result caching

### Phase 3
- Search query builder API
- Saved searches
- Search history
- Performance profiling

---

## Summary

The Search/Query domain provides:
- **Flexible filtering** with multiple criteria
- **Boolean logic** for behavior filters (true/false/any)
- **Pagination** for large result sets
- **Sorting** by any field
- **Type-safe queries** (no map[string]interface{})
- **Fast performance** (<50ms for large queries)
- **95%+ test coverage** with comprehensive scenarios

**Status:** Ready for implementation.
