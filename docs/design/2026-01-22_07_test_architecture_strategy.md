# Test Architecture & Strategy

**Document:** 2026-01-22_07_test_architecture_strategy.md  
**Status:** Design - Authoritative  
**Purpose:** Define comprehensive testing strategy, fixtures, and mocking before implementing LLDs  
**Related:** 2026-01-22_01_sdk_pure_data_design.md (HLDS), README-LLM.md (TDD Requirements)

---

## Purpose

Define the complete test architecture for goKoreCalcSDK BEFORE implementing low-level designs. This ensures all domains are designed with testability in mind and establishes consistent testing patterns across the codebase.

---

## Testing Philosophy

### Core Principles (from README-LLM.md)

1. **Test-Driven Development (TDD)** - MANDATORY
   - Write tests BEFORE implementation
   - No exceptions
   
2. **Coverage Requirements**
   - Minimum: 80% code coverage
   - Target: 90%+ code coverage
   - Critical paths: 100% coverage (formulas, calculations)

3. **Test Types Required**
   - Multiple happy path tests (3-5 scenarios)
   - Multiple unhappy path tests (error cases, edge cases)
   - Formula validation tests (compare with known RO calculations)
   - Integration tests with real rAthena database

4. **Type Safety in Tests**
   - No `map[string]interface{}` in test data
   - Strongly-typed test fixtures
   - Explicit error assertions

---

## Test Pyramid

```
                    ╱╲
                   ╱  ╲
                  ╱ E2E╲              5-10 tests
                 ╱ Tests╲              Expensive, Slow
                ╱────────╲
               ╱Integration╲          20-30 tests
              ╱    Tests    ╲          Moderate Cost
             ╱──────────────╲
            ╱   Unit Tests   ╲        100+ tests
           ╱──────────────────╲        Fast, Cheap
          ╱ Formula Validation╲       50+ tests
         ╱──────────────────────╲      Critical Accuracy
```

### Test Distribution by Layer

| Layer | Test Count | Coverage | Speed | Purpose |
|-------|-----------|----------|-------|---------|
| Formula Validation | 50+ | 100% | <1ms | Verify RO mechanics accuracy |
| Unit Tests | 100+ | 90%+ | <5ms | Test individual functions |
| Integration Tests | 20-30 | 80%+ | <50ms | Test component interactions |
| E2E Tests | 5-10 | N/A | <500ms | Test complete workflows |

---

## Test Fixtures Structure

### Directory Layout

```
test/
├── fixtures/                      # Static test data
│   ├── re/                        # Renewal mode data
│   │   ├── mob_db.yml            # Test monsters (10-20 entries)
│   │   ├── item_db.yml           # Test items (30-50 entries)
│   │   ├── item_db_equip.yml     # Test equipment (20-30 entries)
│   │   ├── skill_db.yml          # Test skills (10-15 entries)
│   │   ├── attr_fix.yml          # Element modifier table
│   │   └── size_fix.yml          # Size modifier table
│   │
│   ├── pre-re/                    # Pre-Renewal mode data
│   │   ├── mob_db.yml
│   │   └── item_db.yml
│   │
│   └── validation/                # Formula validation data
│       ├── iro_formulas.json     # Known iRO calculations
│       ├── kro_formulas.json     # Known kRO calculations
│       └── damage_scenarios.json  # Complete matchup scenarios
│
├── helpers/                       # Test helper functions
│   ├── fixtures.go               # Fixture loading helpers
│   ├── assertions.go             # Custom assertions
│   ├── builders.go               # Test data builders
│   └── mocks.go                  # Mock setup helpers
│
├── integration/                   # Integration tests
│   ├── database_test.go
│   ├── calculator_test.go
│   ├── search_test.go
│   └── sdk_test.go
│
└── e2e/                          # End-to-end tests
    ├── item_hunt_workflow_test.go
    ├── matchup_analysis_test.go
    └── batch_calculation_test.go
```

### Test Fixtures Content

#### 1. Monster Fixtures (`test/fixtures/re/mob_db.yml`)

```yaml
# Minimal set of diverse monsters for testing
# Cover different: levels, elements, races, sizes, behaviors

Body:
  - Id: 1002
    AegisName: PORING
    Name: Poring
    Level: 1
    Hp: 50
    Sp: 0
    BaseExp: 2
    JobExp: 1
    Attack: 7
    Attack2: 10
    Defense: 0
    MagicDefense: 5
    Str: 1
    Agi: 1
    Vit: 1
    Int: 1
    Dex: 6
    Luk: 30
    AttackRange: 1
    SkillRange: 10
    ChaseRange: 12
    Size: Medium
    Race: Plant
    Element: Water
    ElementLevel: 1
    WalkSpeed: 400
    AttackDelay: 1872
    AttackMotion: 672
    DamageMotion: 480
    Ai: 01
    Class: Normal
    Modes:
      Assist: true
      CanMove: true
    Drops:
      - Item: Jellopy
        Rate: 7000
      - Item: Knife
        Rate: 100

  - Id: 1004
    AegisName: HORNET
    Name: Hornet
    Level: 8
    Hp: 169
    # ... (complete monster data)

  - Id: 1023
    AegisName: ORC_WARRIOR
    Name: Orc Warrior
    Level: 24
    Hp: 1200
    Attack: 72
    Defense: 24
    # ... (aggressive, higher level)

  # Add 15-20 diverse monsters covering:
  # - Levels: 1, 5, 10, 20, 30, 50, 75, 99
  # - Elements: All 10 elements
  # - Races: All races (Demi-Human, Brute, Plant, Fish, etc.)
  # - Sizes: Small, Medium, Large
  # - Behaviors: Passive, Aggressive, Assist
```

#### 2. Item Fixtures (`test/fixtures/re/item_db_equip.yml`)

```yaml
# Diverse weapons, armor, and accessories for testing
# Cover: different weapon types, card bonuses, equipment locations

Body:
  # Weapons - Different types and attack ranges
  - Id: 1201
    AegisName: Knife
    Name: Knife
    Type: Weapon
    SubType: Dagger
    Attack: 17
    Weight: 400
    WeaponLevel: 1
    EquipLevelMin: 1
    Locations:
      Both_Hand: true
    Jobs:
      All: true

  - Id: 1104
    AegisName: Falchion
    Name: Falchion
    Type: Weapon
    SubType: Sword
    Attack: 39
    Weight: 600
    WeaponLevel: 1
    EquipLevelMin: 4
    Slots: 3
    
  - Id: 1701
    AegisName: Bow
    Name: Bow
    Type: Weapon
    SubType: Bow
    Attack: 15
    Range: 5
    Weight: 500

  # Armor - Different defense values
  - Id: 2301
    AegisName: Cotton_Shirt
    Name: Cotton Shirt
    Type: Armor
    Defense: 10
    Weight: 100
    EquipLevelMin: 1
    Locations:
      Armor: true

  - Id: 2403
    AegisName: Shoes
    Name: Shoes
    Type: Armor
    Defense: 2
    Weight: 200
    Locations:
      Shoes: true

  # Accessories with bonuses
  - Id: 2607
    AegisName: Clip
    Name: Clip
    Type: Armor
    Weight: 100
    EquipLevelMin: 1
    Locations:
      Accessory: true
    Slots: 1
    Script: |
      bonus bStr,1;

  # Cards with element/race bonuses
  - Id: 4001
    AegisName: Poring_Card
    Name: Poring Card
    Type: Card
    Weight: 10
    Script: |
      bonus bLuk,2;
      bonus bPerfectHitAddRate,20;
```

#### 3. Formula Validation Data (`test/fixtures/validation/iro_formulas.json`)

```json
{
  "meta": {
    "region": "iro",
    "mode": "re",
    "source": "iROwiki.org, rAthena source",
    "date": "2026-01-22"
  },
  
  "stat_calculations": [
    {
      "test_name": "base_atk_calculation_low_stats",
      "character": {
        "base_level": 10,
        "str": 10,
        "agi": 10,
        "vit": 10,
        "int": 10,
        "dex": 10,
        "luk": 10
      },
      "equipment": {
        "weapon": "Knife"
      },
      "expected": {
        "base_atk": 12,
        "weapon_atk": 17,
        "total_atk": 29
      }
    },
    {
      "test_name": "base_atk_calculation_high_stats",
      "character": {
        "base_level": 50,
        "str": 60,
        "agi": 20,
        "vit": 30,
        "int": 1,
        "dex": 40,
        "luk": 1
      },
      "equipment": {
        "weapon": "Falchion"
      },
      "expected": {
        "base_atk": 108,
        "weapon_atk": 39,
        "total_atk": 147
      }
    }
  ],
  
  "damage_calculations": [
    {
      "test_name": "poring_vs_novice",
      "attacker": {
        "base_level": 1,
        "job_class": "Novice",
        "str": 1,
        "atk": 7
      },
      "defender": {
        "monster": "Poring",
        "def": 0,
        "vit": 1,
        "size": "Medium",
        "element": "Water",
        "element_level": 1
      },
      "expected": {
        "damage_min": 1,
        "damage_max": 7,
        "damage_avg": 4.0,
        "tolerance": 1
      }
    },
    {
      "test_name": "swordman_vs_orc_warrior",
      "attacker": {
        "base_level": 25,
        "job_class": "Swordman",
        "str": 35,
        "atk": 85,
        "weapon_type": "Sword",
        "weapon_element": "Neutral"
      },
      "defender": {
        "monster": "Orc Warrior",
        "def": 24,
        "vit": 20,
        "size": "Medium",
        "element": "Earth",
        "element_level": 1,
        "race": "Demi-Human"
      },
      "expected": {
        "damage_min": 45,
        "damage_max": 65,
        "damage_avg": 55.0,
        "tolerance": 3
      }
    }
  ],
  
  "element_modifiers": [
    {
      "attack_element": "Fire",
      "defense_element": "Earth",
      "defense_level": 1,
      "expected_modifier": 1.5
    },
    {
      "attack_element": "Water",
      "defense_element": "Fire",
      "defense_level": 1,
      "expected_modifier": 1.5
    },
    {
      "attack_element": "Neutral",
      "defense_element": "Ghost",
      "defense_level": 1,
      "expected_modifier": 0.0
    }
  ],
  
  "size_modifiers": [
    {
      "weapon_type": "Dagger",
      "target_size": "Small",
      "expected_modifier": 1.0
    },
    {
      "weapon_type": "Dagger",
      "target_size": "Medium",
      "expected_modifier": 0.75
    },
    {
      "weapon_type": "Sword",
      "target_size": "Medium",
      "expected_modifier": 1.0
    }
  ]
}
```

#### 4. Complete Matchup Scenarios (`test/fixtures/validation/damage_scenarios.json`)

```json
{
  "scenarios": [
    {
      "name": "easy_matchup_high_success",
      "character": {
        "base_level": 25,
        "job_class": "Swordman",
        "str": 35,
        "agi": 20,
        "vit": 30,
        "int": 1,
        "dex": 25,
        "luk": 1,
        "current_hp": 1200,
        "max_hp": 1500,
        "weapon": "Falchion",
        "armor": "Chain Mail"
      },
      "monster": "Poring",
      "expected_result": {
        "success_rate": 0.99,
        "time_to_kill": 2.5,
        "hits_to_kill": 2,
        "player_damage_min": 45,
        "player_damage_max": 65,
        "monster_damage_min": 1,
        "monster_damage_max": 5,
        "hit_rate": 0.98,
        "flee_rate": 0.85,
        "tolerance": 0.05
      }
    },
    {
      "name": "dangerous_matchup_low_success",
      "character": {
        "base_level": 10,
        "job_class": "Novice",
        "str": 10,
        "agi": 10,
        "vit": 10,
        "int": 10,
        "dex": 10,
        "luk": 10,
        "current_hp": 200,
        "max_hp": 250,
        "weapon": "Knife"
      },
      "monster": "Orc Warrior",
      "expected_result": {
        "success_rate": 0.04,
        "time_to_kill": 200.0,
        "player_damage_min": 5,
        "player_damage_max": 15,
        "monster_damage_min": 60,
        "monster_damage_max": 75,
        "hit_rate": 0.35,
        "flee_rate": 0.15,
        "tolerance": 0.1
      }
    }
  ]
}
```

---

## Mock Interfaces

### Principle: Mock External Dependencies Only

We mock:
- ✅ File system access (YAML loading)
- ✅ External data sources
- ✅ Time-dependent operations
- ✅ Random number generation (for predictable tests)

We DO NOT mock:
- ❌ Pure functions (formulas)
- ❌ Internal domain logic
- ❌ Simple data structures

### Mock Interface Definitions

#### 1. Database Loader Mock

```go
// internal/database/loader.go

// DatabaseLoader defines interface for loading game data
type DatabaseLoader interface {
    LoadMonsters(path string) (map[int]*Monster, error)
    LoadItems(path string) (map[int]*Item, error)
    LoadSkills(path string) (map[int]*Skill, error)
    LoadElementTable(path string) (*ElementTable, error)
    LoadSizeTable(path string) (*SizeTable, error)
}

// YAMLLoader implements DatabaseLoader using filesystem
type YAMLLoader struct {
    mode string // "re" or "pre-re"
}

func NewYAMLLoader(mode string) *YAMLLoader {
    return &YAMLLoader{mode: mode}
}

// LoadMonsters loads from actual YAML file
func (l *YAMLLoader) LoadMonsters(path string) (map[int]*Monster, error) {
    // Real implementation
}

// --- MOCK ---

// MockDatabaseLoader for testing (no filesystem access)
type MockDatabaseLoader struct {
    monsters map[int]*Monster
    items    map[int]*Item
    skills   map[int]*Skill
    elementTable *ElementTable
    sizeTable *SizeTable
    
    // Error injection for testing
    loadMonstersError error
    loadItemsError error
}

func NewMockDatabaseLoader() *MockDatabaseLoader {
    return &MockDatabaseLoader{
        monsters: make(map[int]*Monster),
        items: make(map[int]*Item),
        skills: make(map[int]*Skill),
    }
}

func (m *MockDatabaseLoader) LoadMonsters(path string) (map[int]*Monster, error) {
    if m.loadMonstersError != nil {
        return nil, m.loadMonstersError
    }
    return m.monsters, nil
}

// Test helper methods
func (m *MockDatabaseLoader) AddMonster(monster *Monster) {
    m.monsters[monster.ID] = monster
}

func (m *MockDatabaseLoader) SetLoadMonstersError(err error) {
    m.loadMonstersError = err
}
```

#### 2. FormulaProvider Mock

```go
// internal/calculator/formulas/provider.go

// FormulaProvider interface (already defined in formula abstraction doc)
type FormulaProvider interface {
    Region() string
    Mode() string
    CalculateATK(char *CharacterState, equip *EquipmentSet) int
    // ... other methods
}

// --- MOCK ---

// MockFormulaProvider for testing calculator without real formulas
type MockFormulaProvider struct {
    region string
    mode   string
    
    // Predetermined results
    atkResult      int
    matkResult     int
    damageResult   DamageRange
    elementMod     float64
    
    // Call tracking
    calculateATKCalls int
    lastCharacter     *CharacterState
}

func NewMockFormulaProvider(region, mode string) *MockFormulaProvider {
    return &MockFormulaProvider{
        region: region,
        mode:   mode,
        elementMod: 1.0, // Default neutral
    }
}

func (m *MockFormulaProvider) Region() string { return m.region }
func (m *MockFormulaProvider) Mode() string   { return m.mode }

func (m *MockFormulaProvider) CalculateATK(char *CharacterState, equip *EquipmentSet) int {
    m.calculateATKCalls++
    m.lastCharacter = char
    return m.atkResult
}

// Test helpers
func (m *MockFormulaProvider) SetATKResult(atk int) {
    m.atkResult = atk
}

func (m *MockFormulaProvider) GetCalculateATKCalls() int {
    return m.calculateATKCalls
}
```

#### 3. Cache Mock

```go
// internal/cache/cache.go

// Cache defines caching interface
type Cache interface {
    Get(key string) (interface{}, bool)
    Set(key string, value interface{})
    Clear()
    Size() int
}

// LRUCache implements Cache with LRU eviction
type LRUCache struct {
    // Real implementation
}

// --- MOCK ---

// MockCache for testing without actual caching
type MockCache struct {
    data map[string]interface{}
    
    // Call tracking
    getCalls int
    setCalls int
    hits     int
    misses   int
}

func NewMockCache() *MockCache {
    return &MockCache{
        data: make(map[string]interface{}),
    }
}

func (m *MockCache) Get(key string) (interface{}, bool) {
    m.getCalls++
    val, exists := m.data[key]
    if exists {
        m.hits++
    } else {
        m.misses++
    }
    return val, exists
}

func (m *MockCache) Set(key string, value interface{}) {
    m.setCalls++
    m.data[key] = value
}

func (m *MockCache) GetHitRate() float64 {
    if m.getCalls == 0 {
        return 0.0
    }
    return float64(m.hits) / float64(m.getCalls)
}
```

---

## Test Helper Functions

### Test Fixture Loaders

```go
// test/helpers/fixtures.go

package helpers

import (
    "encoding/json"
    "os"
    "testing"
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
    "github.com/stretchr/testify/require"
)

// LoadTestDatabase loads test fixtures from test/fixtures/
func LoadTestDatabase(t *testing.T, mode string) *database.Database {
    t.Helper()
    
    fixturePath := "../../test/fixtures/" + mode
    db, err := database.LoadDatabase(fixturePath, mode)
    require.NoError(t, err, "Failed to load test database")
    
    return db
}

// LoadValidationData loads formula validation scenarios
func LoadValidationData(t *testing.T, filename string) *ValidationData {
    t.Helper()
    
    path := "../../test/fixtures/validation/" + filename
    data, err := os.ReadFile(path)
    require.NoError(t, err, "Failed to read validation file")
    
    var validation ValidationData
    err = json.Unmarshal(data, &validation)
    require.NoError(t, err, "Failed to parse validation JSON")
    
    return &validation
}

// ValidationData structure for formula validation
type ValidationData struct {
    Meta struct {
        Region string `json:"region"`
        Mode   string `json:"mode"`
        Source string `json:"source"`
        Date   string `json:"date"`
    } `json:"meta"`
    
    StatCalculations   []StatTest     `json:"stat_calculations"`
    DamageCalculations []DamageTest   `json:"damage_calculations"`
    ElementModifiers   []ElementTest  `json:"element_modifiers"`
    SizeModifiers      []SizeTest     `json:"size_modifiers"`
}

type StatTest struct {
    TestName  string                 `json:"test_name"`
    Character map[string]interface{} `json:"character"`
    Equipment map[string]interface{} `json:"equipment"`
    Expected  map[string]interface{} `json:"expected"`
}
// ... other test structs
```

### Test Data Builders

```go
// test/helpers/builders.go

package helpers

import "github.com/lenaxia/goKoreCalcSDK/pkg/iroanalyzer"

// CharacterBuilder provides fluent API for building test characters
type CharacterBuilder struct {
    char iroanalyzer.CharacterState
}

func NewCharacter() *CharacterBuilder {
    return &CharacterBuilder{
        char: iroanalyzer.CharacterState{
            BaseLevel: 1,
            JobLevel:  1,
            JobClass:  "Novice",
            STR: 1, AGI: 1, VIT: 1,
            INT: 1, DEX: 1, LUK: 1,
            CurrentHP: 100,
            MaxHP:     100,
        },
    }
}

func (b *CharacterBuilder) Level(base, job int) *CharacterBuilder {
    b.char.BaseLevel = base
    b.char.JobLevel = job
    return b
}

func (b *CharacterBuilder) Job(class string) *CharacterBuilder {
    b.char.JobClass = class
    return b
}

func (b *CharacterBuilder) Stats(str, agi, vit, int_, dex, luk int) *CharacterBuilder {
    b.char.STR = str
    b.char.AGI = agi
    b.char.VIT = vit
    b.char.INT = int_
    b.char.DEX = dex
    b.char.LUK = luk
    return b
}

func (b *CharacterBuilder) HP(current, max int) *CharacterBuilder {
    b.char.CurrentHP = current
    b.char.MaxHP = max
    return b
}

func (b *CharacterBuilder) Weapon(name string) *CharacterBuilder {
    b.char.Weapon = name
    return b
}

func (b *CharacterBuilder) Build() iroanalyzer.CharacterState {
    return b.char
}

// Usage:
// char := NewCharacter().
//     Level(25, 15).
//     Job("Swordman").
//     Stats(35, 20, 30, 1, 25, 1).
//     HP(1200, 1500).
//     Weapon("Falchion").
//     Build()

// MonsterBuilder for building test monsters
type MonsterBuilder struct {
    monster database.Monster
}

func NewMonster() *MonsterBuilder {
    return &MonsterBuilder{
        monster: database.Monster{
            ID:    1,
            Name:  "Test Monster",
            Level: 1,
            HP:    100,
        },
    }
}

func (b *MonsterBuilder) ID(id int) *MonsterBuilder {
    b.monster.ID = id
    return b
}

func (b *MonsterBuilder) Name(name string) *MonsterBuilder {
    b.monster.Name = name
    return b
}

func (b *MonsterBuilder) Level(level int) *MonsterBuilder {
    b.monster.Level = level
    return b
}

func (b *MonsterBuilder) HP(hp int) *MonsterBuilder {
    b.monster.HP = hp
    return b
}

func (b *MonsterBuilder) Element(element string, level int) *MonsterBuilder {
    b.monster.Element = element
    b.monster.ElementLevel = level
    return b
}

func (b *MonsterBuilder) Build() *database.Monster {
    return &b.monster
}
```

### Custom Assertions

```go
// test/helpers/assertions.go

package helpers

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

// AssertDamageInRange checks if damage is within expected range with tolerance
func AssertDamageInRange(t *testing.T, actual, expected, tolerance int, msgAndArgs ...interface{}) {
    t.Helper()
    
    min := expected - tolerance
    max := expected + tolerance
    
    assert.GreaterOrEqual(t, actual, min, msgAndArgs...)
    assert.LessOrEqual(t, actual, max, msgAndArgs...)
}

// AssertSuccessRateClose checks if success rate is within tolerance
func AssertSuccessRateClose(t *testing.T, actual, expected, tolerance float64, msgAndArgs ...interface{}) {
    t.Helper()
    
    assert.InDelta(t, expected, actual, tolerance, msgAndArgs...)
}

// AssertMatchupResult validates a complete matchup result
func AssertMatchupResult(t *testing.T, result *iroanalyzer.MatchupResult, expected *ExpectedMatchup) {
    t.Helper()
    
    // Damage ranges
    AssertDamageInRange(t, result.PlayerDamage.Min, expected.PlayerDamageMin, expected.Tolerance,
        "Player min damage out of range")
    AssertDamageInRange(t, result.PlayerDamage.Max, expected.PlayerDamageMax, expected.Tolerance,
        "Player max damage out of range")
    
    // Success rate
    AssertSuccessRateClose(t, result.SuccessRate, expected.SuccessRate, 0.05,
        "Success rate outside tolerance")
    
    // Time to kill (±10% tolerance)
    assert.InDelta(t, expected.TimeToKill, result.TimeToKill, expected.TimeToKill*0.1,
        "Time to kill outside 10%% tolerance")
}

type ExpectedMatchup struct {
    PlayerDamageMin int
    PlayerDamageMax int
    MonsterDamageMin int
    MonsterDamageMax int
    SuccessRate float64
    TimeToKill float64
    Tolerance int
}
```

---

## Test Patterns by Domain

### Database/Loader Domain Tests

```go
// internal/database/loader_test.go

func TestYAMLLoader_LoadMonsters_Success(t *testing.T) {
    loader := NewYAMLLoader("re")
    
    monsters, err := loader.LoadMonsters("../../test/fixtures/re/mob_db.yml")
    
    assert.NoError(t, err)
    assert.NotEmpty(t, monsters)
    
    // Verify Poring loaded correctly
    poring, exists := monsters[1002]
    require.True(t, exists, "Poring should exist")
    assert.Equal(t, "Poring", poring.Name)
    assert.Equal(t, 1, poring.Level)
    assert.Equal(t, 50, poring.HP)
}

func TestYAMLLoader_LoadMonsters_FileNotFound(t *testing.T) {
    loader := NewYAMLLoader("re")
    
    _, err := loader.LoadMonsters("/nonexistent/path.yml")
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "not found")
}

func TestDatabase_GetMonster_ByID(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    monster, err := db.GetMonster("1002")
    
    assert.NoError(t, err)
    assert.Equal(t, "Poring", monster.Name)
}

func TestDatabase_GetMonster_ByName(t *testing.T) {
    db := helpers.LoadTestDatabase(t, "re")
    
    monster, err := db.GetMonster("Poring")
    
    assert.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
}
```

### Calculator Domain Tests

```go
// internal/calculator/formulas/iro_formulas_test.go

func TestIROFormulas_CalculateATK_ValidationData(t *testing.T) {
    validation := helpers.LoadValidationData(t, "iro_formulas.json")
    formulas := NewIROFormulas("re")
    
    for _, test := range validation.StatCalculations {
        t.Run(test.TestName, func(t *testing.T) {
            char := helpers.BuildCharacterFromMap(test.Character)
            equip := helpers.BuildEquipmentFromMap(test.Equipment)
            
            atk := formulas.CalculateATK(&char, equip)
            
            expectedATK := test.Expected["total_atk"].(int)
            assert.Equal(t, expectedATK, atk, 
                "ATK calculation mismatch for %s", test.TestName)
        })
    }
}

func TestCalculator_CalculateMatchup_WithMockFormulas(t *testing.T) {
    // Setup
    mockLoader := database.NewMockDatabaseLoader()
    mockLoader.AddMonster(helpers.NewMonster().
        ID(1002).Name("Poring").HP(50).Build())
    
    mockFormulas := NewMockFormulaProvider("iro", "re")
    mockFormulas.SetATKResult(100)
    mockFormulas.SetDamageResult(DamageRange{Min: 45, Max: 65, Average: 55})
    
    calc := NewCalculator(mockLoader, mockFormulas, nil)
    
    // Execute
    char := helpers.NewCharacter().Level(25, 15).Build()
    result, err := calc.CalculateMatchup(MatchupRequest{
        MonsterName: "Poring",
        Character:   char,
    })
    
    // Assert
    require.NoError(t, err)
    assert.Equal(t, 45, result.PlayerDamage.Min)
    assert.Equal(t, 65, result.PlayerDamage.Max)
    assert.Equal(t, 1, mockFormulas.GetCalculateATKCalls())
}
```

### Integration Tests

```go
// test/integration/sdk_test.go

func TestSDK_ItemHuntWorkflow_EndToEnd(t *testing.T) {
    // Use real test fixtures
    sdk, err := iroanalyzer.NewSDK(iroanalyzer.Config{
        RathenaDBPath: "../fixtures/re",
        Mode:          "re",
        Region:        "iro",
        CacheEnabled:  false, // Disable for predictable tests
    })
    require.NoError(t, err)
    
    // 1. Find monsters that drop item
    dropSources, err := sdk.GetMonstersDropping("Jellopy")
    require.NoError(t, err)
    assert.NotEmpty(t, dropSources)
    
    // 2. Verify Poring drops Jellopy
    found := false
    for _, source := range dropSources {
        if source.MonsterName == "Poring" {
            found = true
            assert.Equal(t, 0.70, source.DropRate) // 70%
        }
    }
    assert.True(t, found, "Poring should drop Jellopy")
    
    // 3. Calculate matchup
    char := helpers.NewCharacter().
        Level(25, 15).
        Job("Swordman").
        Stats(35, 20, 30, 1, 25, 1).
        Weapon("Falchion").
        Build()
    
    result, err := sdk.CalculateMatchup(iroanalyzer.MatchupRequest{
        MonsterName: "Poring",
        Character:   char,
    })
    require.NoError(t, err)
    
    // 4. Verify calculations
    assert.Greater(t, result.SuccessRate, 0.95, "Should easily win vs Poring")
    assert.Less(t, result.TimeToKill, 5.0, "Should kill quickly")
    assert.Greater(t, result.PlayerDamage.Average, 40.0, "Should deal good damage")
}
```

---

## Test Execution Strategy

### Running Tests

```bash
# Run all tests
go test ./...

# Run with timeout protection
go test -timeout 30s ./...

# Run specific domain
go test ./internal/database -v

# Run with coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run only unit tests (exclude integration)
go test ./... -short

# Run only integration tests
go test ./test/integration -v

# Run specific test
go test ./internal/calculator -run TestCalculateATK -v

# Race detection (for concurrent code)
go test -race ./...
```

### CI/CD Requirements

```yaml
# .github/workflows/test.yml (conceptual)

test:
  steps:
    - name: Unit Tests
      run: go test -short ./... -cover
      
    - name: Integration Tests
      run: go test ./test/integration -v
      
    - name: Formula Validation
      run: go test ./internal/calculator/formulas -v
      
    - name: Coverage Check
      run: |
        go test ./... -coverprofile=coverage.out
        go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//' | \
        awk '{if ($1 < 80) exit 1}'
      
    - name: Race Detection
      run: go test -race ./...
```

---

## Test Documentation Requirements

### Test File Headers

```go
// internal/calculator/calculator_test.go

// Package calculator_test provides comprehensive tests for the combat calculator.
//
// Test Coverage:
// - Formula accuracy validation (vs iROwiki examples)
// - Damage calculation with various character/monster combinations
// - Element/Size/Race modifier application
// - Success rate estimation
// - Error handling for invalid inputs
//
// Test Data:
// - Uses fixtures from test/fixtures/re/
// - Validation data from test/fixtures/validation/iro_formulas.json
//
// Mocking Strategy:
// - Uses MockDatabaseLoader for database isolation
// - Uses real formulas (no mocking) to ensure accuracy
// - Uses MockCache to verify caching behavior
package calculator_test
```

### Test Function Documentation

```go
// TestCalculateATK_RenewalFormula validates the Renewal mode ATK calculation
// against known iROwiki examples. This is a critical accuracy test.
//
// Formula: ATK = (BaseLevel / 4) + STR + (STR / 10)^2 + WeaponATK
//
// Test cases:
// 1. Low level, low stats (BaseLevel 10, STR 10)
// 2. Mid level, balanced stats (BaseLevel 50, STR 60)
// 3. High level, high stats (BaseLevel 99, STR 120)
//
// Expected accuracy: Exact match (no tolerance)
func TestCalculateATK_RenewalFormula(t *testing.T) {
    // ...
}
```

---

## Summary

### Test Infrastructure Checklist

- ✅ Test fixture structure defined
- ✅ Mock interfaces specified
- ✅ Test helper functions designed
- ✅ Test patterns established
- ✅ Validation data format defined
- ✅ Coverage requirements clear (80% minimum, 90% target)
- ✅ Test execution strategy documented

### LLD Requirements

Each domain LLD must include:

1. **Testability Section**
   - What interfaces are mockable
   - What test fixtures are needed
   - Expected test coverage %

2. **Test Strategy**
   - Unit test approach
   - Integration test scenarios
   - Validation data sources

3. **Error Injection**
   - How to test error paths
   - Mock error scenarios

---

**Next Steps:** Create domain-specific LLDs with test architecture integrated from the start.
