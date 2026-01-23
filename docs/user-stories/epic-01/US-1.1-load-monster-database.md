# User Story 1.1: Load Monster Database

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.1  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 3 days

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Test Fixtures:** [test/fixtures/re/mob_db.yml](../../../test/fixtures/re/mob_db.yml)
- **Test Mocks:** [test/mocks/database_mock.go](../../../test/mocks/database_mock.go)
- **Test Builders:** [test/helpers/builders/monster_builder.go](../../../test/helpers/builders/monster_builder.go)

---

## User Story

**As a** SDK developer  
**I want to** load monster data from rAthena YAML files  
**So that** the SDK has access to all monster information

---

## Context & Background

This is the **first and most critical user story** in the entire project. Everything else depends on being able to load rAthena database files correctly.

### What is rAthena?
rAthena is the most popular Ragnarok Online server emulator. It stores all game data (monsters, items, skills) in YAML files. Our SDK reads these files to provide accurate game information.

### What is mob_db.yml?
The monster database file contains 4,000+ monster definitions with stats, attributes, drops, and behaviors. Example format:

```yaml
Body:
  - Id: 1002
    AegisName: PORING
    Name: Poring
    Level: 1
    Hp: 50
    BaseExp: 10
    JobExp: 5
    Attack: [7, 10]
    Defense: 0
    MagicDefense: 0
    Stats:
      Str: 1
      Agi: 1
      Vit: 1
      Int: 0
      Dex: 6
      Luk: 1
    Element: Water
    ElementLevel: 1
    Size: Medium
    Race: Plant
    Drops:
      - Item: Jellopy
        Rate: 7000  # 70%
```

---

## Acceptance Criteria

### 1. Parse rAthena mob_db.yml Format
- [ ] Parse YAML using `gopkg.in/yaml.v3`
- [ ] Read `Body` array containing monster definitions
- [ ] Support both `re` (Renewal) and `pre-re` (Pre-Renewal) modes
- [ ] Handle optional fields gracefully (missing fields = default values)

### 2. Convert to Strongly-Typed Monster Struct
- [ ] Create `Monster` struct in `internal/database/types.go`
- [ ] Map all YAML fields to Go struct fields
- [ ] Use correct Go types (int, string, []int, etc.)
- [ ] Add struct tags for YAML parsing: `` `yaml:"FieldName"` ``

### 3. Handle All Monster Attributes
- [ ] **Basic Info**: ID, AegisName, Name
- [ ] **Stats**: Level, HP, BaseExp, JobExp
- [ ] **Combat**: Attack (min/max), Defense, MagicDefense
- [ ] **Base Stats**: STR, AGI, VIT, INT, DEX, LUK
- [ ] **Properties**: Element, ElementLevel, Size, Race
- [ ] **AI/Behavior**: Modes (CanMove, CanAttack, Aggressive, etc.)
- [ ] **Drops**: Item drops with rates and amounts

### 4. Validate Data Integrity
- [ ] Validate required fields are present (ID, Name must exist)
- [ ] Validate numeric fields are in reasonable ranges
- [ ] Validate enums (Element, Size, Race) are valid values
- [ ] Validate Attack array has exactly 2 values [min, max]

### 5. Report Clear Errors
- [ ] Include file path in errors
- [ ] Include line number for parse errors (if available)
- [ ] Include monster ID/name in validation errors
- [ ] Use descriptive error messages (not just "parse error")

---

## Technical Implementation Guide

### Step 1: Define Monster Struct

**File:** `internal/database/types.go`

```go
package database

// Monster represents a game monster/mob
type Monster struct {
    // Basic Info
    ID        int    `yaml:"Id"`
    AegisName string `yaml:"AegisName"`
    Name      string `yaml:"Name"`
    
    // Stats
    Level   int `yaml:"Level"`
    HP      int `yaml:"Hp"`
    BaseExp int `yaml:"BaseExp"`
    JobExp  int `yaml:"JobExp"`
    
    // Combat Stats
    Attack        []int `yaml:"Attack"`        // [min, max]
    Defense       int   `yaml:"Defense"`
    MagicDefense  int   `yaml:"MagicDefense"`
    
    // Base Stats
    Stats struct {
        Str int `yaml:"Str"`
        Agi int `yaml:"Agi"`
        Vit int `yaml:"Vit"`
        Int int `yaml:"Int"`
        Dex int `yaml:"Dex"`
        Luk int `yaml:"Luk"`
    } `yaml:"Stats"`
    
    // Properties
    Element      string `yaml:"Element"`
    ElementLevel int    `yaml:"ElementLevel"`
    Size         string `yaml:"Size"`
    Race         string `yaml:"Race"`
    
    // Drops
    Drops []Drop `yaml:"Drops"`
    
    // AI/Behavior
    Modes struct {
        CanMove     bool `yaml:"CanMove"`
        CanAttack   bool `yaml:"CanAttack"`
        Aggressive  bool `yaml:"Aggressive"`
        // Add more as needed
    } `yaml:"Modes"`
}

// Drop represents an item drop from a monster
type Drop struct {
    Item   string `yaml:"Item"`
    Rate   int    `yaml:"Rate"` // 0-10000 (0-100%)
    Amount int    `yaml:"Amount,omitempty"` // Default: 1
}
```

### Step 2: Create YAML Loader

**File:** `internal/database/yaml_loader.go`

```go
package database

import (
    "fmt"
    "os"
    "gopkg.in/yaml.v3"
)

// YAMLMonsterDB represents the structure of mob_db.yml
type YAMLMonsterDB struct {
    Body []Monster `yaml:"Body"`
}

// LoadMonsters loads monsters from rAthena YAML file
func LoadMonsters(filepath string) ([]Monster, error) {
    // Read file
    data, err := os.ReadFile(filepath)
    if err != nil {
        return nil, fmt.Errorf("failed to read monster database: %w", err)
    }
    
    // Parse YAML
    var db YAMLMonsterDB
    if err := yaml.Unmarshal(data, &db); err != nil {
        return nil, fmt.Errorf("failed to parse monster database: %w", err)
    }
    
    // Validate monsters
    for i, monster := range db.Body {
        if err := validateMonster(&monster); err != nil {
            return nil, fmt.Errorf("invalid monster at index %d (ID: %d): %w", 
                i, monster.ID, err)
        }
    }
    
    return db.Body, nil
}

// validateMonster checks if a monster has valid data
func validateMonster(m *Monster) error {
    if m.ID == 0 {
        return fmt.Errorf("missing ID")
    }
    if m.Name == "" {
        return fmt.Errorf("missing Name")
    }
    if len(m.Attack) != 2 {
        return fmt.Errorf("Attack must have exactly 2 values [min, max], got %d", 
            len(m.Attack))
    }
    
    // Validate enums
    validElements := map[string]bool{
        "Neutral": true, "Water": true, "Earth": true, "Fire": true,
        "Wind": true, "Poison": true, "Holy": true, "Dark": true,
        "Ghost": true, "Undead": true,
    }
    if !validElements[m.Element] {
        return fmt.Errorf("invalid Element: %s", m.Element)
    }
    
    validSizes := map[string]bool{"Small": true, "Medium": true, "Large": true}
    if !validSizes[m.Size] {
        return fmt.Errorf("invalid Size: %s", m.Size)
    }
    
    // Validate ranges
    if m.Level < 1 || m.Level > 200 {
        return fmt.Errorf("Level %d out of range [1, 200]", m.Level)
    }
    
    return nil
}
```

### Step 3: Write Tests (TDD Approach)

**File:** `internal/database/yaml_loader_test.go`

```go
package database

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestLoadMonsters_ValidFile(t *testing.T) {
    // Test with real fixture
    monsters, err := LoadMonsters("../../test/fixtures/re/mob_db.yml")
    
    require.NoError(t, err, "Should load without errors")
    assert.NotEmpty(t, monsters, "Should have monsters")
    
    // Verify first monster (Poring)
    poring := findMonsterByID(monsters, 1002)
    require.NotNil(t, poring, "Should find Poring (ID 1002)")
    
    assert.Equal(t, "PORING", poring.AegisName)
    assert.Equal(t, "Poring", poring.Name)
    assert.Equal(t, 1, poring.Level)
    assert.Equal(t, 50, poring.HP)
    assert.Equal(t, []int{7, 10}, poring.Attack)
    assert.Equal(t, "Water", poring.Element)
    assert.Equal(t, 1, poring.ElementLevel)
    assert.Equal(t, "Medium", poring.Size)
    assert.Equal(t, "Plant", poring.Race)
}

func TestLoadMonsters_InvalidFile(t *testing.T) {
    _, err := LoadMonsters("nonexistent.yml")
    assert.Error(t, err, "Should error on missing file")
}

func TestValidateMonster_MissingID(t *testing.T) {
    monster := &Monster{Name: "Test"}
    err := validateMonster(monster)
    assert.ErrorContains(t, err, "missing ID")
}

func TestValidateMonster_InvalidElement(t *testing.T) {
    monster := &Monster{
        ID:      1,
        Name:    "Test",
        Attack:  []int{10, 20},
        Element: "InvalidElement",
    }
    err := validateMonster(monster)
    assert.ErrorContains(t, err, "invalid Element")
}

// Helper function
func findMonsterByID(monsters []Monster, id int) *Monster {
    for i := range monsters {
        if monsters[i].ID == id {
            return &monsters[i]
        }
    }
    return nil
}
```

---

## Implementation Steps

### Phase 1: Setup (30 minutes)
1. Create `internal/database/` directory
2. Create `types.go` with Monster struct
3. Add `gopkg.in/yaml.v3` dependency to go.mod
4. Create test file structure

### Phase 2: Basic Parsing (2 hours)
1. Implement `LoadMonsters()` function
2. Parse YAML into Monster structs
3. Test with simple fixture (1-2 monsters)
4. Fix any struct tag issues

### Phase 3: Validation (2 hours)
1. Implement `validateMonster()` function
2. Add checks for required fields
3. Add checks for valid enums
4. Add checks for reasonable ranges
5. Write validation tests

### Phase 4: Full Testing (4 hours)
1. Test with real rAthena fixture (4,000+ monsters)
2. Fix any parsing issues discovered
3. Add edge case tests
4. Verify all 4,000+ monsters load successfully

### Phase 5: Error Handling (1 hour)
1. Improve error messages
2. Add context to errors
3. Test error scenarios
4. Document error types

---

## Testing Checklist

- [ ] Unit tests for `LoadMonsters()` with valid file
- [ ] Unit tests for `LoadMonsters()` with invalid file
- [ ] Unit tests for `validateMonster()` with various invalid data
- [ ] Integration test loading real rAthena mob_db.yml (4,056 monsters)
- [ ] Test loading minimal fixture (10 monsters)
- [ ] Test error messages are clear and helpful
- [ ] Test all monster fields parse correctly
- [ ] Test optional fields handle missing values
- [ ] Achieve 90%+ code coverage

---

## Performance Requirements

- [ ] Load 4,056 monsters in <50ms (parsing only)
- [ ] Memory usage <50MB for monster array
- [ ] No unnecessary allocations during parsing

---

## Common Pitfalls to Avoid

### 1. Wrong YAML Tags
```go
// ❌ WRONG - won't match rAthena format
type Monster struct {
    ID int `yaml:"id"` // lowercase 'i'
}

// ✅ CORRECT - matches rAthena exactly
type Monster struct {
    ID int `yaml:"Id"` // uppercase 'I'
}
```

### 2. Forgetting Optional Fields
```go
// ❌ WRONG - will fail if field is missing
type Monster struct {
    SpawnDelay int `yaml:"SpawnDelay"`
}

// ✅ CORRECT - omitempty allows missing field
type Monster struct {
    SpawnDelay int `yaml:"SpawnDelay,omitempty"`
}
```

### 3. Not Handling Empty Arrays
```go
// Handle empty drops array
if len(monster.Drops) == 0 {
    // This is valid - some monsters don't drop items
}
```

### 4. Validation Too Strict
```go
// ❌ WRONG - some monsters have 0 HP (special NPCs)
if m.HP == 0 {
    return fmt.Errorf("HP cannot be 0")
}

// ✅ CORRECT - allow 0 for special cases
if m.HP < 0 {
    return fmt.Errorf("HP cannot be negative")
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] Monster struct defined with all fields
- [ ] LoadMonsters() function implemented
- [ ] validateMonster() function implemented
- [ ] All unit tests written and passing
- [ ] Integration test with real mob_db.yml passing
- [ ] Test coverage ≥90%
- [ ] Code reviewed
- [ ] No linting errors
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
    // Load monsters
    monsters, err := database.LoadMonsters("db/re/mob_db.yml")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Loaded %d monsters\n", len(monsters))
    
    // Find Poring
    for _, m := range monsters {
        if m.ID == 1002 {
            fmt.Printf("Found: %s (Lv%d, HP:%d)\n", 
                m.Name, m.Level, m.HP)
            fmt.Printf("Attack: %d-%d\n", m.Attack[0], m.Attack[1])
            fmt.Printf("Element: %s %d\n", m.Element, m.ElementLevel)
            break
        }
    }
}
```

---

## Next Steps

After completing this story:
1. Move to **US-1.2: Build Monster Indices** (faster lookups)
2. Use loaded monsters to build ID/name/AegisName indices
3. Enable O(1) monster lookups by any key

---

## Questions & Clarifications

**Q: What if the YAML format changes?**  
A: We'll version the loader. For now, support current rAthena format (2024+).

**Q: Should we cache the loaded data?**  
A: Not in this story. We'll add caching in Epic 5.

**Q: What about Pre-Renewal differences?**  
A: The YAML format is the same. Formula differences come in Epic 2.

**Q: How do we handle massive mob_db files?**  
A: Current size (4K monsters) is fine. If it grows, we can add streaming parsing later.
