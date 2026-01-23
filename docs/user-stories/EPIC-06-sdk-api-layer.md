# Epic 6: SDK API Layer

**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 week  
**Dependencies:** Epic 1-5 (All domains must be complete)

## Related Documents

- **LLD:** [SDK API Layer](../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLDS:** [SDK Pure Data Design](../design/2026-01-22_01_sdk_pure_data_design.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)
- **All Domain LLDs:** See Epic 1-5 for domain-specific designs

## Overview

Build the public-facing SDK API layer that exposes clean, stable interfaces for external consumers. This is the only exported package from goKoreCalcSDK.

## Goals

- Define public API in `pkg/iroanalyzer`
- Expose monster lookup and search methods
- Expose item lookup and search methods
- Expose matchup analysis methods
- Coordinate internal domains (Database, Calculator, Search, Cache)
- Provide JSON-serializable data structures
- Achieve 90%+ test coverage

## Success Criteria

- [ ] All internal domains integrated successfully
- [ ] Public API is clean and intuitive
- [ ] All types are JSON-serializable
- [ ] Backward compatibility plan in place
- [ ] Error handling is comprehensive
- [ ] Documentation is complete with examples
- [ ] 90%+ test coverage
- [ ] Integration tests pass with real data

## User Stories

### US-6.1: SDK Initialization
**As a** SDK user  
**I want to** initialize the SDK with configuration  
**So that** I can start using it

**Acceptance Criteria:**
- Create SDK instance with config
- Load rAthena database from path
- Configure regional formulas (iRO, kRO, jRO)
- Configure game mode (RE, Pre-RE)
- Configure cache settings
- Return initialization errors clearly
- Thread-safe singleton pattern (optional)

**API:**
```go
package main

import "github.com/lenaxia/goKoreCalcSDK/pkg/iroanalyzer"

func main() {
    sdk, err := iroanalyzer.New(iroanalyzer.Config{
        RathenaDBPath: "~/rathena/db",
        Mode:          "re",      // Renewal
        Region:        "iro",     // iRO formulas
        Cache: iroanalyzer.CacheConfig{
            Enabled:    true,
            MaxSize:    1000,
            DefaultTTL: 5 * time.Minute,
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sdk.Close()
    
    // SDK is ready to use
}
```

---

### US-6.2: Monster Lookup Methods
**As a** SDK user  
**I want to** look up monsters by ID or name  
**So that** I can get monster information

**Acceptance Criteria:**
- GetMonsterByID(id int) (*Monster, error)
- GetMonsterByName(name string) (*Monster, error)
- GetMonsterByAegisName(aegis string) (*Monster, error)
- Return nil + ErrNotFound if not exists
- Return public Monster struct (JSON-serializable)

**API:**
```go
// By ID
monster, err := sdk.GetMonsterByID(1002)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Found: %s (Lv%d)\n", monster.Name, monster.Level)

// By name
poring, err := sdk.GetMonsterByName("Poring")
```

---

### US-6.3: Monster Search Methods
**As a** SDK user  
**I want to** search monsters with filters  
**So that** I can find relevant monsters

**Acceptance Criteria:**
- SearchMonsters(query MonsterQuery) ([]Monster, error)
- Support all filters from Epic 4
- Return sorted results
- Pagination support
- JSON-serializable query and results

**API:**
```go
results, err := sdk.SearchMonsters(iroanalyzer.MonsterQuery{
    LevelMin: 20,
    LevelMax: 30,
    Elements: []string{"Fire", "Earth"},
    SortBy:   "BaseExp",
    SortOrder: "DESC",
    Limit:    20,
})
```

---

### US-6.4: Item Lookup Methods
**As a** SDK user  
**I want to** look up items by ID or name  
**So that** I can get item information

**Acceptance Criteria:**
- GetItemByID(id int) (*Item, error)
- GetItemByName(name string) (*Item, error)
- GetItemByAegisName(aegis string) (*Item, error)
- Return nil + ErrNotFound if not exists
- Return public Item struct (JSON-serializable)

**API:**
```go
item, err := sdk.GetItemByID(1201) // Knife
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Found: %s (ATK: %d)\n", item.Name, item.Attack)
```

---

### US-6.5: Item Search Methods
**As a** SDK user  
**I want to** search items with filters  
**So that** I can find equipment upgrades

**Acceptance Criteria:**
- SearchItems(query ItemQuery) ([]Item, error)
- Support all filters from Epic 4
- Return sorted results
- Pagination support
- JSON-serializable query and results

**API:**
```go
weapons, err := sdk.SearchItems(iroanalyzer.ItemQuery{
    Type:      "Weapon",
    SubType:   "Sword",
    AttackMin: 50,
    Job:       "Swordman",
    SortBy:    "Attack",
})
```

---

### US-6.6: Drop Source Search
**As a** SDK user  
**I want to** find which monsters drop an item  
**So that** I know where to farm

**Acceptance Criteria:**
- FindMonstersByDrop(itemID int, minRate float64) ([]MonsterDrop, error)
- Return monsters sorted by drop rate
- Include drop details (rate, amount)
- JSON-serializable results

**API:**
```go
droppers, err := sdk.FindMonstersByDrop(909, 0.10) // Jellopy, 10%+
for _, drop := range droppers {
    fmt.Printf("%s: %.1f%%\n", drop.Monster.Name, drop.Rate*100)
}
```

**Result:**
```go
type MonsterDrop struct {
    Monster    Monster `json:"monster"`
    DropRate   float64 `json:"drop_rate"`
    DropAmount int     `json:"drop_amount"`
}
```

---

### US-6.7: Matchup Analysis Method
**As a** SDK user  
**I want to** analyze combat matchup  
**So that** I can decide if I can beat a monster

**Acceptance Criteria:**
- AnalyzeMatchup(char CharacterInput, monster int) (*MatchupResult, error)
- Use Calculator from Epic 3
- Return comprehensive MatchupResult
- JSON-serializable result
- Cache results (if cache enabled)

**API:**
```go
result, err := sdk.AnalyzeMatchup(
    iroanalyzer.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 30,
        INT: 1,  DEX: 25, LUK: 1,
        Equipment: iroanalyzer.EquipmentInput{
            WeaponID: 1104, // Falchion
            ArmorID:  2314, // Chain Mail
        },
    },
    1002, // Poring
)

fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
fmt.Printf("Damage: %d-%d (avg: %.0f)\n", 
    result.PlayerDamage.Min, 
    result.PlayerDamage.Max, 
    result.PlayerDamage.Average)
```

---

### US-6.8: Find Suitable Monsters
**As a** SDK user  
**I want to** find monsters I can fight efficiently  
**So that** I can level optimally

**Acceptance Criteria:**
- FindSuitableMonsters(char CharacterInput, criteria SuitabilityCriteria) ([]SuitableMonster, error)
- Calculate matchup for filtered monsters
- Sort by efficiency (exp/sec * success rate)
- Limit results to avoid excessive calculations
- Cache results

**API:**
```go
suitable, err := sdk.FindSuitableMonsters(
    myCharacter,
    iroanalyzer.SuitabilityCriteria{
        MinSuccessRate: 0.70,
        MaxTimeToKill:  30.0,
        SortBy:         "Efficiency",
        Limit:          10,
    },
)

for _, s := range suitable {
    fmt.Printf("%s: %.1f exp/sec (%.0f%% success)\n",
        s.Monster.Name,
        s.Efficiency,
        s.SuccessRate*100)
}
```

---

### US-6.9: Public Data Types
**As a** SDK architect  
**I want to** define clean public types  
**So that** the API is type-safe and serializable

**Acceptance Criteria:**
- All types in pkg/iroanalyzer
- JSON struct tags on all fields
- Omit empty fields where appropriate
- No internal types exposed
- Comprehensive field documentation

**Key Types:**
```go
// Monster represents a game monster
type Monster struct {
    ID           int      `json:"id"`
    AegisName    string   `json:"aegis_name"`
    Name         string   `json:"name"`
    Level        int      `json:"level"`
    HP           int      `json:"hp"`
    BaseExp      int      `json:"base_exp"`
    JobExp       int      `json:"job_exp"`
    Attack       [2]int   `json:"attack"` // [min, max]
    Defense      int      `json:"defense"`
    Element      string   `json:"element"`
    ElementLevel int      `json:"element_level"`
    Size         string   `json:"size"`
    Race         string   `json:"race"`
    Drops        []Drop   `json:"drops"`
}

// Item represents a game item
type Item struct {
    ID          int               `json:"id"`
    AegisName   string            `json:"aegis_name"`
    Name        string            `json:"name"`
    Type        string            `json:"type"`
    SubType     string            `json:"sub_type,omitempty"`
    Attack      int               `json:"attack,omitempty"`
    Defense     int               `json:"defense,omitempty"`
    Weight      int               `json:"weight"`
    Slots       int               `json:"slots,omitempty"`
    Jobs        []string          `json:"jobs,omitempty"`
    Locations   []string          `json:"locations,omitempty"`
    // ... more fields
}

// MatchupResult represents combat analysis
type MatchupResult struct {
    PlayerDamage    DamageRange `json:"player_damage"`
    MonsterDamage   DamageRange `json:"monster_damage"`
    PlayerHitRate   float64     `json:"player_hit_rate"`
    PlayerFleeRate  float64     `json:"player_flee_rate"`
    HitsToKill      int         `json:"hits_to_kill"`
    TimeToKill      float64     `json:"time_to_kill"`
    SuccessRate     float64     `json:"success_rate"`
    // ... more fields
}
```

---

### US-6.10: Error Handling
**As a** SDK user  
**I want to** clear error messages  
**So that** I can diagnose issues

**Acceptance Criteria:**
- Define error types in pkg/iroanalyzer/errors.go
- Wrap internal errors with context
- Standard error interface
- Error codes for programmatic handling
- Clear error messages

**Error Types:**
```go
var (
    ErrNotFound      = errors.New("not found")
    ErrInvalidConfig = errors.New("invalid configuration")
    ErrNotInitialized = errors.New("SDK not initialized")
    ErrDatabaseLoad  = errors.New("failed to load database")
)

// Structured error
type Error struct {
    Code    string
    Message string
    Err     error
}

func (e *Error) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("%s: %v", e.Message, e.Err)
    }
    return e.Message
}
```

---

### US-6.11: SDK Documentation
**As a** SDK user  
**I want to** comprehensive documentation  
**So that** I can use the SDK effectively

**Acceptance Criteria:**
- Package documentation (doc.go)
- Godoc comments on all exported types
- Godoc comments on all exported functions
- Usage examples for common scenarios
- README with quick start
- Full API reference

**Documentation Sections:**
- Quick Start
- Installation
- Configuration
- Monster Lookups
- Item Lookups
- Matchup Analysis
- Search & Filtering
- Caching
- Error Handling
- Examples

---

### US-6.12: Integration Tests
**As a** QA engineer  
**I want to** end-to-end integration tests  
**So that** all components work together

**Acceptance Criteria:**
- Test SDK initialization with real data
- Test monster lookup and search
- Test item lookup and search
- Test matchup analysis
- Test suitable monster finder
- Test caching behavior
- Test error scenarios
- Use real rAthena fixtures

**Test Scenarios:**
```go
func TestSDK_Integration_FullWorkflow(t *testing.T) {
    // Initialize SDK
    sdk := initTestSDK(t)
    
    // Look up monster
    poring := sdk.GetMonsterByID(1002)
    assert.NotNil(t, poring)
    
    // Analyze matchup
    result := sdk.AnalyzeMatchup(testCharacter, 1002)
    assert.Greater(t, result.SuccessRate, 0.9)
    
    // Find suitable monsters
    suitable := sdk.FindSuitableMonsters(testCharacter, criteria)
    assert.NotEmpty(t, suitable)
}
```

---

## Technical Specifications

### Key Files
- `pkg/iroanalyzer/sdk.go` - Main SDK struct
- `pkg/iroanalyzer/types.go` - Public data types
- `pkg/iroanalyzer/monster_api.go` - Monster methods
- `pkg/iroanalyzer/item_api.go` - Item methods
- `pkg/iroanalyzer/matchup_api.go` - Matchup methods
- `pkg/iroanalyzer/errors.go` - Error types
- `pkg/iroanalyzer/doc.go` - Package docs

### Internal Dependencies
- `internal/database` - Database access
- `internal/formulas` - Formula calculations
- `internal/calculator` - Matchup analysis
- `internal/search` - Search and filtering
- `internal/cache` - Caching (optional)

### Test Coverage Requirements
- Unit tests for all public methods (90%+)
- Integration tests with real data
- Example tests (testable examples)
- Benchmark tests

### API Design Principles
- **Type-safe**: No `interface{}` or `map[string]interface{}`
- **JSON-serializable**: All types marshal/unmarshal cleanly
- **Backward compatible**: Version carefully, deprecate gracefully
- **Error-explicit**: Clear errors, no panics
- **Pure data**: No recommendations, only facts

## Dependencies

- ✅ Test infrastructure (completed)
- ⏳ Epic 1: Database Loader (required)
- ⏳ Epic 2: Formula Abstraction (required)
- ⏳ Epic 3: Combat Calculator (required)
- ⏳ Epic 4: Search & Query (required)
- ⏳ Epic 5: Caching Layer (optional, nice to have)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| API design mistakes | High | Review thoroughly, follow Go conventions |
| Breaking changes needed | High | Version carefully, deprecation policy |
| Performance issues | Medium | Benchmark, optimize before release |
| Documentation incomplete | Medium | Write docs alongside code |

## Future Extensions

After this epic, we can add:
- **Regional SDK variants**: IROAnalyzer, KROAnalyzer, JROAnalyzer
- **Advanced features**: Skill damage, party calculations
- **CLI tool**: Command-line interface for SDK
- **Web API**: REST/GraphQL wrapper
- **Language bindings**: Python, JavaScript via FFI

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 90%+ test coverage achieved
- [ ] All integration tests pass
- [ ] API documentation complete
- [ ] README with examples complete
- [ ] Code reviewed and approved
- [ ] Backward compatibility plan documented
- [ ] No critical/high priority bugs
- [ ] Ready for v1.0.0 release
