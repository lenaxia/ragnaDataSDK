# User Story 6.2: Monster Lookup Methods

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.2  
**Status:** Not Started  
**Priority:** Critical (P0)  
**Effort Estimate:** 0.5 days  
**Dependencies:** US-6.1 (SDK Initialization)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** look up individual monsters by ID, name, or Aegis name  
**So that** I can retrieve complete monster information for analysis

---

## Context & Background

Monster lookup is a fundamental operation for the SDK. Users need to:

1. **Look up monsters by multiple identifiers:**
   - By numeric ID (e.g., 1002 for Poring)
   - By display name (e.g., "Poring")
   - By Aegis name (e.g., "PORING" for scripting)

2. **Retrieve complete monster data:**
   - Stats (HP, ATK, DEF, etc.)
   - Properties (element, race, size, level)
   - Behavior (aggressive, assist, boss)
   - Drops (items and rates)
   - Movement (walk speed, attack range)
   - Rewards (base exp, job exp)

3. **Handle lookup failures gracefully:**
   - Return clear errors when monster not found
   - Distinguish between invalid identifiers and missing data

**Key Design Considerations:**
- All lookup methods must support FormulaMode (RE vs Pre-RE have different stats)
- Return strongly-typed MonsterInfo struct (no maps)
- Include drop information by default (commonly needed)
- Efficient lookups via internal database indices
- Type conversion from internal DB format to public API format

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** GetMonsterByID returns monster by numeric ID
  - Signature: `GetMonsterByID(id int) (*MonsterInfo, error)`
  - Returns complete MonsterInfo struct
  - Returns ErrMonsterNotFound if ID doesn't exist
  
- [ ] **AC2:** GetMonsterByName returns monster by display name
  - Signature: `GetMonsterByName(name string) (*MonsterInfo, error)`
  - Case-sensitive name matching
  - Returns ErrMonsterNotFound if name doesn't exist
  
- [ ] **AC3:** GetMonsterByAegisName returns monster by Aegis name
  - Signature: `GetMonsterByAegisName(aegis string) (*MonsterInfo, error)`
  - Case-insensitive Aegis name matching
  - Returns ErrMonsterNotFound if Aegis name doesn't exist
  
- [ ] **AC4:** MonsterInfo struct includes all essential fields
  - Identity: ID, AegisName, Name, Level
  - Stats: HP, SP, ATK, DEF, MDEF, base stats (STR, AGI, etc.)
  - Properties: Element, ElementLevel, Race, Size
  - Behavior: IsAggressive, CanAssist, IsBoss, IsPlant
  - Movement: WalkSpeed, AttackRange, ChaseRange
  - Rewards: BaseExp, JobExp
  - Drops: []ItemDrop with ItemID, ItemName, Rate, Amount
  
- [ ] **AC5:** FormulaMode respected in lookups
  - RE mode returns Renewal stats
  - Pre-RE mode returns Pre-Renewal stats
  - Stats differ appropriately between modes
  
- [ ] **AC6:** Drops included in monster data
  - Drop list sorted by rate (descending)
  - Drop rates normalized to 0.0-1.0 range
  - Item names resolved from item database

### Quality Requirements

- [ ] **AC7:** Type-safe, strongly-typed API
  - No `map[string]interface{}` in return types
  - All fields have appropriate Go types
  - JSON struct tags on all fields
  
- [ ] **AC8:** Clear error messages
  - Errors specify which identifier was not found
  - Errors distinguish between ID/name/Aegis lookups
  
- [ ] **AC9:** JSON serialization works correctly
  - MonsterInfo can be marshaled to JSON
  - All fields serialize with correct names
  - omitempty applied to optional fields
  
- [ ] **AC10:** Performance requirements
  - Lookup by ID: < 1ms (indexed)
  - Lookup by name: < 1ms (indexed)
  - Lookup by Aegis name: < 1ms (indexed)

---

## Technical Implementation Guide

### Step 1: Define MonsterInfo Type

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// MonsterInfo contains complete monster data
type MonsterInfo struct {
    // Identity
    ID        int    `json:"id"`
    AegisName string `json:"aegis_name"`
    Name      string `json:"name"`
    Level     int    `json:"level"`
    
    // Stats
    HP   int `json:"hp"`
    SP   int `json:"sp"`
    ATK  int `json:"atk"`
    ATK2 int `json:"atk2"` // MATK in Renewal
    DEF  int `json:"def"`
    MDEF int `json:"mdef"`
    
    // Base Stats
    STR int `json:"str"`
    AGI int `json:"agi"`
    VIT int `json:"vit"`
    INT int `json:"int"`
    DEX int `json:"dex"`
    LUK int `json:"luk"`
    
    // Properties
    Element      string `json:"element"`
    ElementLevel int    `json:"element_level"`
    Race         string `json:"race"`
    Size         string `json:"size"`
    
    // Behavior
    IsAggressive bool `json:"is_aggressive"`
    CanAssist    bool `json:"can_assist"`
    IsBoss       bool `json:"is_boss"`
    IsPlant      bool `json:"is_plant"`
    
    // Movement
    WalkSpeed   int `json:"walk_speed"`
    AttackRange int `json:"attack_range"`
    ChaseRange  int `json:"chase_range"`
    
    // Rewards
    BaseExp int `json:"base_exp"`
    JobExp  int `json:"job_exp"`
    
    // Drops
    Drops []ItemDrop `json:"drops,omitempty"`
}

// ItemDrop represents a monster drop entry
type ItemDrop struct {
    ItemID   int     `json:"item_id"`
    ItemName string  `json:"item_name"`
    Rate     float64 `json:"rate"`   // 0.0-1.0
    Amount   int     `json:"amount"` // Stack size
}
```

### Step 2: Implement Lookup Methods

**File:** `pkg/ragnarokSDK/monster_api.go`

```go
package ragnarokSDK

import (
    "fmt"
    "sort"
    
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// GetMonsterByID retrieves a monster by its numeric ID
func (sdk *SDK) GetMonsterByID(id int) (*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    monster, err := sdk.db.GetMonsterByID(id)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: monster ID %d", ErrMonsterNotFound, id)
        }
        return nil, fmt.Errorf("failed to get monster by ID: %w", err)
    }
    
    return sdk.convertMonsterToPublic(monster), nil
}

// GetMonsterByName retrieves a monster by its display name (case-sensitive)
func (sdk *SDK) GetMonsterByName(name string) (*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if name == "" {
        return nil, fmt.Errorf("monster name cannot be empty")
    }
    
    monster, err := sdk.db.GetMonsterByName(name)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: monster name %q", ErrMonsterNotFound, name)
        }
        return nil, fmt.Errorf("failed to get monster by name: %w", err)
    }
    
    return sdk.convertMonsterToPublic(monster), nil
}

// GetMonsterByAegisName retrieves a monster by its Aegis name (case-insensitive)
func (sdk *SDK) GetMonsterByAegisName(aegis string) (*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if aegis == "" {
        return nil, fmt.Errorf("aegis name cannot be empty")
    }
    
    monster, err := sdk.db.GetMonsterByAegisName(aegis)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: aegis name %q", ErrMonsterNotFound, aegis)
        }
        return nil, fmt.Errorf("failed to get monster by aegis name: %w", err)
    }
    
    return sdk.convertMonsterToPublic(monster), nil
}

// convertMonsterToPublic converts internal DB monster to public API type
func (sdk *SDK) convertMonsterToPublic(m *database.Monster) *MonsterInfo {
    info := &MonsterInfo{
        ID:        m.ID,
        AegisName: m.AegisName,
        Name:      m.Name,
        Level:     m.Level,
        HP:        m.HP,
        SP:        m.SP,
        ATK:       m.Attack,
        ATK2:      m.Attack2,
        DEF:       m.Defense,
        MDEF:      m.MagicDefense,
        STR:       m.Str,
        AGI:       m.Agi,
        VIT:       m.Vit,
        INT:       m.Int,
        DEX:       m.Dex,
        LUK:       m.Luk,
        Element:      m.Element,
        ElementLevel: m.ElementLevel,
        Race:         m.Race,
        Size:         m.Size,
        IsAggressive: m.Modes.Aggressive,
        CanAssist:    m.Modes.Assist,
        IsBoss:       m.Modes.Boss,
        IsPlant:      m.Modes.Plant,
        WalkSpeed:    m.WalkSpeed,
        AttackRange:  m.AttackRange,
        ChaseRange:   m.ChaseRange,
        BaseExp:      m.BaseExp,
        JobExp:       m.JobExp,
    }
    
    // Convert drops
    if len(m.Drops) > 0 {
        info.Drops = make([]ItemDrop, len(m.Drops))
        for i, drop := range m.Drops {
            // Resolve item name from item database
            itemName := sdk.resolveItemName(drop.ItemID)
            
            info.Drops[i] = ItemDrop{
                ItemID:   drop.ItemID,
                ItemName: itemName,
                Rate:     drop.Rate / 10000.0, // Convert to 0.0-1.0
                Amount:   drop.Amount,
            }
        }
        
        // Sort drops by rate (descending)
        sort.Slice(info.Drops, func(i, j int) bool {
            return info.Drops[i].Rate > info.Drops[j].Rate
        })
    }
    
    return info
}

// resolveItemName gets item name from item database
func (sdk *SDK) resolveItemName(itemID int) string {
    item, err := sdk.db.GetItemByID(itemID)
    if err != nil {
        return fmt.Sprintf("Unknown Item (%d)", itemID)
    }
    return item.Name
}
```

### Step 3: Add Error Types

**File:** `pkg/ragnarokSDK/errors.go`

```go
package ragnarokSDK

import "errors"

var (
    // Initialization errors
    ErrNotInitialized = errors.New("SDK not initialized")
    ErrInvalidConfig  = errors.New("invalid configuration")
    
    // Lookup errors
    ErrMonsterNotFound = errors.New("monster not found")
    ErrItemNotFound    = errors.New("item not found")
    
    // Validation errors
    ErrInvalidQuery   = errors.New("invalid query")
    ErrInvalidRequest = errors.New("invalid request")
)
```

### Step 4: Integration Points

- **Database Package:** SDK calls `db.GetMonsterByID()`, `db.GetMonsterByName()`, `db.GetMonsterByAegisName()`
- **Type Conversion:** Internal `database.Monster` → Public `MonsterInfo`
- **Drop Resolution:** SDK resolves item IDs to names via `db.GetItemByID()`

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/monster_api_test.go`

```go
func TestGetMonsterByID_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Poring ID = 1002
    monster, err := sdk.GetMonsterByID(1002)
    
    require.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
    assert.Equal(t, "Poring", monster.Name)
    assert.Equal(t, "PORING", monster.AegisName)
    assert.Equal(t, 1, monster.Level)
    assert.Greater(t, monster.HP, 0)
    assert.Equal(t, "Water", monster.Element)
    assert.Equal(t, "Small", monster.Size)
}

func TestGetMonsterByID_NotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonsterByID(99999)
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrMonsterNotFound)
    assert.Contains(t, err.Error(), "99999")
}

func TestGetMonsterByName_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonsterByName("Poring")
    
    require.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
    assert.Equal(t, "Poring", monster.Name)
}

func TestGetMonsterByName_CaseSensitive(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Should fail - case matters
    _, err := sdk.GetMonsterByName("poring")
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrMonsterNotFound)
}

func TestGetMonsterByName_EmptyString(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonsterByName("")
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "cannot be empty")
}

func TestGetMonsterByAegisName_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonsterByAegisName("PORING")
    
    require.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
    assert.Equal(t, "PORING", monster.AegisName)
}

func TestGetMonsterByAegisName_CaseInsensitive(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Should work - aegis lookup is case-insensitive
    monster, err := sdk.GetMonsterByAegisName("poring")
    
    require.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
}

func TestGetMonsterByAegisName_NotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonsterByAegisName("NONEXISTENT")
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrMonsterNotFound)
}

func TestMonsterInfo_AllFieldsPopulated(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonsterByID(1002)
    require.NoError(t, err)
    
    // Verify all essential fields are populated
    assert.NotZero(t, monster.ID)
    assert.NotEmpty(t, monster.Name)
    assert.NotEmpty(t, monster.AegisName)
    assert.NotZero(t, monster.Level)
    assert.Greater(t, monster.HP, 0)
    assert.NotEmpty(t, monster.Element)
    assert.NotEmpty(t, monster.Race)
    assert.NotEmpty(t, monster.Size)
    assert.NotZero(t, monster.BaseExp)
}

func TestMonsterInfo_DropsIncluded(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Find a monster with known drops (e.g., Poring drops Jellopy)
    monster, err := sdk.GetMonsterByID(1002)
    require.NoError(t, err)
    
    assert.NotEmpty(t, monster.Drops, "Poring should have drops")
    
    // Verify drop structure
    for _, drop := range monster.Drops {
        assert.NotZero(t, drop.ItemID)
        assert.NotEmpty(t, drop.ItemName)
        assert.GreaterOrEqual(t, drop.Rate, 0.0)
        assert.LessOrEqual(t, drop.Rate, 1.0)
        assert.Greater(t, drop.Amount, 0)
    }
}

func TestMonsterInfo_DropsSorted(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonsterByID(1002)
    require.NoError(t, err)
    
    // Verify drops are sorted by rate (descending)
    for i := 1; i < len(monster.Drops); i++ {
        assert.GreaterOrEqual(t, monster.Drops[i-1].Rate, monster.Drops[i].Rate,
            "Drops should be sorted by rate (descending)")
    }
}

func TestMonsterInfo_JSONSerialization(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonsterByID(1002)
    require.NoError(t, err)
    
    // Marshal to JSON
    jsonData, err := json.Marshal(monster)
    require.NoError(t, err)
    
    // Unmarshal back
    var decoded MonsterInfo
    err = json.Unmarshal(jsonData, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, monster.ID, decoded.ID)
    assert.Equal(t, monster.Name, decoded.Name)
    assert.Equal(t, monster.HP, decoded.HP)
    assert.Equal(t, len(monster.Drops), len(decoded.Drops))
}
```

### Edge Case Tests

```go
func TestGetMonsterByID_BossMonster(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Look up a boss monster (e.g., Baphomet)
    monster, err := sdk.GetMonsterByID(1039)
    require.NoError(t, err)
    
    assert.True(t, monster.IsBoss, "Boss flag should be set")
    assert.Greater(t, monster.HP, 10000, "Boss should have high HP")
}

func TestGetMonsterByID_PlantMonster(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Look up a plant monster (e.g., Mandragora)
    monster, err := sdk.GetMonsterByID(1020)
    require.NoError(t, err)
    
    assert.True(t, monster.IsPlant, "Plant flag should be set")
}

func TestGetMonsterByID_AggressiveMonster(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Look up an aggressive monster
    monster, err := sdk.GetMonsterByID(1019) // Fabre
    require.NoError(t, err)
    
    assert.False(t, monster.IsAggressive, "Fabre is passive")
}

func TestGetMonsterByID_RenewalVsPreRenewal(t *testing.T) {
    // Create SDK in Renewal mode
    sdkRE := setupTestSDKWithMode(t, "re")
    monsterRE, err := sdkRE.GetMonsterByID(1002)
    require.NoError(t, err)
    
    // Create SDK in Pre-Renewal mode
    sdkPreRE := setupTestSDKWithMode(t, "pre-re")
    monsterPreRE, err := sdkPreRE.GetMonsterByID(1002)
    require.NoError(t, err)
    
    // Stats should differ between modes
    // (exact differences depend on rAthena data)
    assert.NotEqual(t, monsterRE.DEF, monsterPreRE.DEF,
        "DEF should differ between RE and Pre-RE")
}
```

### Performance Tests

```go
func BenchmarkGetMonsterByID(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.GetMonsterByID(1002)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkGetMonsterByName(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.GetMonsterByName("Poring")
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## API Examples

### Example 1: Lookup by ID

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
    
    // Look up Poring by ID
    monster, err := sdk.GetMonsterByID(1002)
    if err != nil {
        log.Fatalf("Failed to get monster: %v", err)
    }
    
    fmt.Printf("Monster: %s (Level %d)\n", monster.Name, monster.Level)
    fmt.Printf("HP: %d, ATK: %d, DEF: %d\n", monster.HP, monster.ATK, monster.DEF)
    fmt.Printf("Element: %s Lv%d\n", monster.Element, monster.ElementLevel)
    fmt.Printf("Base Exp: %d, Job Exp: %d\n", monster.BaseExp, monster.JobExp)
}
```

### Example 2: Lookup by Name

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
    
    // Look up by display name
    monster, err := sdk.GetMonsterByName("Poring")
    if err != nil {
        log.Fatalf("Monster not found: %v", err)
    }
    
    fmt.Printf("Found: %s (ID: %d)\n", monster.Name, monster.ID)
    
    // Check behavior flags
    if monster.IsAggressive {
        fmt.Println("⚠️  This monster is aggressive!")
    }
    if monster.CanAssist {
        fmt.Println("⚠️  This monster can call for help!")
    }
}
```

### Example 3: View Drop Table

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
    
    monster, err := sdk.GetMonsterByID(1002)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Drop table for %s:\n", monster.Name)
    for _, drop := range monster.Drops {
        fmt.Printf("  %s (ID: %d): %.2f%% (x%d)\n",
            drop.ItemName,
            drop.ItemID,
            drop.Rate*100,
            drop.Amount)
    }
}
```

**Output:**
```
Drop table for Poring:
  Jellopy (ID: 909): 70.00% (x1)
  Sticky Mucus (ID: 938): 40.00% (x1)
  Apple (ID: 512): 10.00% (x1)
  Empty Bottle (ID: 713): 5.00% (x1)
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
    
    monster, err := sdk.GetMonsterByName("Poring")
    if err != nil {
        log.Fatal(err)
    }
    
    // Export to JSON
    jsonData, err := json.MarshalIndent(monster, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(string(jsonData))
}
```

### Example 5: Error Handling

```go
package main

import (
    "errors"
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func lookupMonster(sdk *ragnarokSDK.SDK, name string) {
    monster, err := sdk.GetMonsterByName(name)
    if err != nil {
        if errors.Is(err, ragnarokSDK.ErrMonsterNotFound) {
            fmt.Printf("Monster %q does not exist\n", name)
            return
        }
        log.Fatalf("Unexpected error: %v", err)
    }
    
    fmt.Printf("Found: %s (Level %d)\n", monster.Name, monster.Level)
}

func main() {
    sdk := initSDK()
    defer sdk.Close()
    
    lookupMonster(sdk, "Poring")        // Success
    lookupMonster(sdk, "NonExistent")   // Not found
}
```

---

## Definition of Done

- [ ] All three lookup methods implemented (ID, Name, AegisName)
- [ ] MonsterInfo struct complete with all fields
- [ ] Type conversion from database.Monster to MonsterInfo working
- [ ] Drop information included and sorted by rate
- [ ] Item names resolved from item database
- [ ] Unit tests written and passing (95%+ coverage)
- [ ] Edge case tests for boss, plant, aggressive monsters
- [ ] Performance tests showing < 1ms lookup times
- [ ] JSON serialization tested and working
- [ ] Error handling tested (not found, empty strings)
- [ ] FormulaMode (RE vs Pre-RE) tested
- [ ] Code reviewed and approved
- [ ] Godoc comments on all exported types and functions
- [ ] Examples documented and tested

---

## Common Pitfalls

### Pitfall 1: Mutating Returned Data
**Problem:** Caller modifies returned MonsterInfo, affecting cached data  
**Solution:** Return copies or document immutability requirement

### Pitfall 2: Missing Item Name Resolution
**Problem:** Drops only have ItemID, no ItemName  
**Solution:** Always resolve item names via `sdk.db.GetItemByID()`

### Pitfall 3: Drop Rate Format Inconsistency
**Problem:** rAthena uses 10000-based rates, API should use 0.0-1.0  
**Solution:** Convert rates during type conversion (divide by 10000)

### Pitfall 4: Case Sensitivity Confusion
**Problem:** Users expect all lookups to be case-insensitive  
**Solution:** Document clearly: Name is case-sensitive, AegisName is not

### Pitfall 5: Not Sorting Drops
**Problem:** Drops in random order, hard to find best drops  
**Solution:** Always sort drops by rate (descending) before returning

### Pitfall 6: Missing FormulaMode Support
**Problem:** Always returning RE stats even in Pre-RE mode  
**Solution:** Database must load correct stats based on SDK Mode

### Pitfall 7: Empty Drop Lists
**Problem:** Assuming all monsters have drops  
**Solution:** Use `omitempty` tag, check `len(drops) > 0` before accessing

---

## Notes

- This story provides the foundation for monster-based workflows
- Drop information is critical for item hunting features (US-6.6)
- FormulaMode support ensures correct stats for RE vs Pre-RE servers
- Type safety prevents common JSON-based bugs
- Performance is critical as lookups are called frequently
