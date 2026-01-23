# Epic 4: Search & Query Engine

**Status:** Not Started  
**Priority:** Medium  
**Effort:** 1 week  
**Dependencies:** Epic 1 (Database), Epic 3 (Calculator)

## Related Documents

- **LLD:** [Search/Query Domain](../design/2026-01-22_10_lld_search_query.md)
- **Database LLD:** [Database/Loader Domain](../design/2026-01-22_08_lld_database_loader.md)
- **Calculator LLD:** [Combat Calculator Domain](../design/2026-01-22_09_lld_combat_calculator.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)

## Overview

Build the Search domain that enables flexible querying of monsters and items with filtering, sorting, and matchup-aware searches.

## Goals

- Search monsters by name, level, element, race, size
- Search items by name, type, stats, drop source
- Filter and sort results by multiple criteria
- Find monsters within level/difficulty range
- Find monsters that drop specific items
- Achieve 80%+ test coverage

## Success Criteria

- [ ] Monster search supports all common filters
- [ ] Item search supports all common filters
- [ ] Drop source queries work correctly
- [ ] Matchup-aware searches return relevant results
- [ ] Sorting by multiple criteria works
- [ ] Performance: <10ms for complex queries
- [ ] 80%+ test coverage
- [ ] Intuitive query API

## User Stories

### US-4.1: Monster Name Search
**As a** SDK user  
**I want to** search monsters by name  
**So that** I can find specific monsters quickly

**Acceptance Criteria:**
- Exact name match (case-insensitive)
- Partial name match (contains)
- AegisName match
- Fuzzy matching (optional)
- Returns list of matching monsters
- Sorted by relevance (exact match first)

**Examples:**
```go
// Exact match
sdk.SearchMonsters(MonsterQuery{Name: "Poring"}) 
// → [Poring, Poring (Christmas), ...]

// Partial match
sdk.SearchMonsters(MonsterQuery{NameContains: "orc"})
// → [Orc Warrior, Orc Skeleton, High Orc, ...]

// AegisName
sdk.SearchMonsters(MonsterQuery{AegisName: "PORING"})
// → [Poring]
```

---

### US-4.2: Monster Filter by Stats
**As a** SDK user  
**I want to** filter monsters by level, HP, and stats  
**So that** I can find monsters matching my character

**Acceptance Criteria:**
- Filter by level range (min, max)
- Filter by HP range (min, max)
- Filter by base experience range
- Filter by job experience range
- Filter by ATK range
- Filter by DEF range
- Combine multiple filters (AND logic)

**Examples:**
```go
sdk.SearchMonsters(MonsterQuery{
    LevelMin: 20,
    LevelMax: 30,
    HPMax: 2000,
    BaseExpMin: 100,
})
// → Monsters level 20-30 with <2000 HP and >100 base exp
```

---

### US-4.3: Monster Filter by Element/Race/Size
**As a** SDK user  
**I want to** filter monsters by element, race, and size  
**So that** I can find monsters I have advantage against

**Acceptance Criteria:**
- Filter by element (Fire, Water, Earth, etc.)
- Filter by element level (1-4)
- Filter by race (Plant, Brute, Undead, etc.)
- Filter by size (Small, Medium, Large)
- Filter by race groups (DemiHuman, Angel, Demon)
- Multiple selections (OR logic within category)

**Examples:**
```go
// Find Fire or Earth monsters
sdk.SearchMonsters(MonsterQuery{
    Elements: []string{"Fire", "Earth"},
})

// Find Undead or Demon monsters, level 1-2
sdk.SearchMonsters(MonsterQuery{
    Elements: []string{"Undead", "Holy"},
    ElementLevelMax: 2,
})

// Find Small Plant monsters
sdk.SearchMonsters(MonsterQuery{
    Race: "Plant",
    Size: "Small",
})
```

---

### US-4.4: Monster Search by Drop
**As a** SDK user  
**I want to** find monsters that drop a specific item  
**So that** I know where to farm it

**Acceptance Criteria:**
- Search by item ID
- Search by item name
- Filter by minimum drop rate
- Sort by drop rate (highest first)
- Include drop details in results
- Use drop table from database

**Examples:**
```go
sdk.SearchMonstersByDrop(ItemQuery{
    Name: "Jellopy",
    MinDropRate: 0.10, // 10%+
})
// → [Poring (70%), Drops (55%), ...]

sdk.SearchMonstersByDrop(ItemQuery{
    ID: 909, // Jellopy
})
```

**Result:**
```go
type MonsterWithDrop struct {
    Monster Monster
    DropRate float64
    DropAmount int
}
```

---

### US-4.5: Matchup-Aware Monster Search
**As a** SDK user  
**I want to** find monsters I can fight successfully  
**So that** I can level efficiently

**Acceptance Criteria:**
- Provide character stats as input
- Calculate success rate for each monster
- Filter by minimum success rate
- Sort by experience per second (efficiency)
- Sort by success rate (safety)
- Use Calculator for matchup analysis

**Examples:**
```go
sdk.FindSuitableMonsters(FindMonstersRequest{
    Character: myCharacter,
    Equipment: myEquipment,
    MinSuccessRate: 0.70, // 70%+ win rate
    MaxTimeToKill: 30.0,  // <30 seconds
    SortBy: "ExpPerSecond",
})
// → Monsters sorted by farming efficiency
```

**Efficiency Formula:**
```
ExpPerSecond = (BaseExp + JobExp) / TimeToKill
Efficiency = ExpPerSecond * SuccessRate
```

---

### US-4.6: Item Name Search
**As a** SDK user  
**I want to** search items by name  
**So that** I can find specific items quickly

**Acceptance Criteria:**
- Exact name match (case-insensitive)
- Partial name match (contains)
- AegisName match
- Returns list of matching items
- Sorted by relevance

**Examples:**
```go
sdk.SearchItems(ItemQuery{Name: "Sword"})
// → [Sword, Falchion, Blade, ...]

sdk.SearchItems(ItemQuery{AegisName: "FALCHION"})
// → [Falchion]
```

---

### US-4.7: Item Filter by Type and Stats
**As a** SDK user  
**I want to** filter items by type and stats  
**So that** I can find upgrades for my character

**Acceptance Criteria:**
- Filter by type (Weapon, Armor, Consumable, etc.)
- Filter by subtype (Sword, Dagger, Bow, etc.)
- Filter by ATK range (weapons)
- Filter by DEF range (armor)
- Filter by weight
- Filter by required level
- Filter by slots
- Combine multiple filters

**Examples:**
```go
sdk.SearchItems(ItemQuery{
    Type: "Weapon",
    SubType: "Sword",
    AttackMin: 50,
    SlotsMin: 1,
    RequiredLevelMax: 30,
})
// → Swords with 50+ ATK, 1+ slots, equippable at lv30
```

---

### US-4.8: Item Filter by Job/Class
**As a** SDK user  
**I want to** filter items by job restrictions  
**So that** I only see items I can equip

**Acceptance Criteria:**
- Filter by job (Swordman, Mage, etc.)
- Filter by class (1st class, 2nd class, etc.)
- Filter by gender
- Show only equippable items
- Include "All Jobs" items

**Examples:**
```go
sdk.SearchItems(ItemQuery{
    Type: "Weapon",
    Job: "Swordman",
})
// → Weapons usable by Swordman
```

---

### US-4.9: Item Sort and Pagination
**As a** SDK user  
**I want to** sort results and paginate  
**So that** I can browse large result sets

**Acceptance Criteria:**
- Sort by: Name, Level, ATK, DEF, Price, Weight
- Sort order: Ascending, Descending
- Pagination: Offset + Limit
- Return total count
- Return current page info

**Examples:**
```go
sdk.SearchItems(ItemQuery{
    Type: "Weapon",
    SortBy: "Attack",
    SortOrder: "DESC",
    Limit: 20,
    Offset: 0,
})
// → Top 20 weapons by ATK
```

**Result:**
```go
type SearchResult struct {
    Items []Item
    TotalCount int
    Offset int
    Limit int
}
```

---

### US-4.10: Combined Search Queries
**As a** SDK user  
**I want to** combine multiple filters  
**So that** I can find exactly what I need

**Acceptance Criteria:**
- AND logic between different filter types
- OR logic within same filter type
- Complex queries supported
- Efficient query execution
- No full table scans

**Examples:**
```go
// Find Small Plant monsters, level 1-10, with >50 HP
sdk.SearchMonsters(MonsterQuery{
    Race: "Plant",
    Size: "Small",
    LevelMin: 1,
    LevelMax: 10,
    HPMin: 50,
})

// Find Swords with 50+ ATK, 1-2 slots, for Swordman, <30 weight
sdk.SearchItems(ItemQuery{
    Type: "Weapon",
    SubType: "Sword",
    AttackMin: 50,
    SlotsMin: 1,
    SlotsMax: 2,
    Job: "Swordman",
    WeightMax: 30,
})
```

---

### US-4.11: Search Performance Optimization
**As a** performance engineer  
**I want to** ensure searches are fast  
**So that** users get instant results

**Acceptance Criteria:**
- Benchmark all search types
- Target: <10ms for simple searches
- Target: <50ms for complex searches
- Use database indices effectively
- Avoid full table scans
- Cache common queries (optional)

**Technical Notes:**
- Profile with pprof
- Optimize filter order (most selective first)
- Use goroutines for matchup-aware searches

---

### US-4.12: Search Query Builder API
**As a** SDK developer  
**I want to** provide intuitive query API  
**So that** users can easily build complex queries

**Acceptance Criteria:**
- Fluent builder pattern (optional)
- Struct-based queries (primary)
- Type-safe query construction
- Clear documentation with examples
- Validation of query parameters

**Examples:**
```go
// Struct-based (primary)
query := MonsterQuery{
    LevelMin: 20,
    LevelMax: 30,
    Elements: []string{"Fire", "Earth"},
}
results := sdk.SearchMonsters(query)

// Builder pattern (optional)
results := sdk.NewMonsterSearch().
    Level(20, 30).
    Elements("Fire", "Earth").
    SortBy("BaseExp", DESC).
    Execute()
```

---

## Technical Specifications

### Key Files
- `internal/search/search.go` - Main Search struct
- `internal/search/monsters.go` - Monster search
- `internal/search/items.go` - Item search
- `internal/search/filters.go` - Filter logic
- `internal/search/sorting.go` - Sort logic
- `internal/search/types.go` - Query types

### External Dependencies
- `internal/database` - Data access
- `internal/calculator` - Matchup analysis (for US-4.5)

### Test Coverage Requirements
- Unit tests for all filters (80%+)
- Integration tests with real data
- Performance benchmarks
- Edge case tests (empty results, etc.)

### Performance Targets
- Simple search: <10ms
- Complex search: <50ms
- Matchup-aware search: <500ms (includes calculations)
- Memory: Minimal allocations

## Dependencies

- ✅ Test infrastructure (completed)
- ⏳ Epic 1: Database Loader (required)
- ⏳ Epic 3: Calculator (required for US-4.5)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Slow complex queries | Medium | Optimize filter order, use indices |
| Matchup search too slow | Medium | Parallelize calculations, cache |
| Memory usage on large results | Low | Implement pagination, streaming |
| Query API not intuitive | Low | Extensive documentation, examples |

## Future Extensions

After this epic, we can add:
- **Advanced filters**: By AI modes, by skills
- **Fuzzy search**: Typo tolerance, phonetic matching
- **Query optimization**: Query planner, cost estimation
- **Search suggestions**: Autocomplete, "did you mean"
- **Saved searches**: Favorite queries, templates

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 80%+ test coverage achieved
- [ ] Performance benchmarks meet targets
- [ ] Code reviewed and approved
- [ ] Search API documentation complete
- [ ] Examples for all query types
- [ ] No critical/high priority bugs
