# User Story 6.4: Item Lookup Methods

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.4  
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
**I want to** look up individual items by ID, name, or Aegis name  
**So that** I can retrieve complete item information for equipment analysis

---

## Context & Background

Item lookup is fundamental for equipment analysis and progression planning. Users need to:

1. **Look up items by multiple identifiers:**
   - By numeric ID (e.g., 1201 for Knife)
   - By display name (e.g., "Knife")
   - By Aegis name (e.g., "Knife" for scripting)

2. **Retrieve complete item data:**
   - Identity (ID, name, Aegis name, type)
   - Stats (Attack, Defense, MATK, etc.)
   - Requirements (level, job restrictions)
   - Properties (slots, weight, refineable)
   - Equipment-specific data (locations, weapon level)
   - Bonus scripts (parsed where possible)

3. **Handle lookup failures gracefully:**
   - Return clear errors when item not found
   - Distinguish between invalid identifiers and missing data

**Key Design Considerations:**
- FormulaMode affects equipment stats (RE vs Pre-RE have different calculations)
- Return strongly-typed ItemInfo struct (no maps)
- Equipment types (Weapon, Armor, Ammo, Card) have different fields
- Bonus scripts should be included but not parsed (raw text)
- Type conversion from internal DB format to public API format

**Validation Report Findings Addressed:**
- Equipment handling must support all types (Weapon, Armor, Accessory, Card, etc.)
- Weapon subtypes (Dagger, Sword, Bow, etc.) must be properly categorized
- Job restrictions must be clear arrays (not bitmasks)
- Equip locations must be human-readable (not slot numbers)

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** GetItemByID returns item by numeric ID
  - Signature: `GetItemByID(id int) (*ItemInfo, error)`
  - Returns complete ItemInfo struct
  - Returns ErrItemNotFound if ID doesn't exist
  
- [ ] **AC2:** GetItemByName returns item by display name
  - Signature: `GetItemByName(name string) (*ItemInfo, error)`
  - Case-sensitive name matching
  - Returns ErrItemNotFound if name doesn't exist
  
- [ ] **AC3:** GetItemByAegisName returns item by Aegis name
  - Signature: `GetItemByAegisName(aegis string) (*ItemInfo, error)`
  - Case-insensitive Aegis name matching
  - Returns ErrItemNotFound if Aegis name doesn't exist
  
- [ ] **AC4:** ItemInfo struct includes all essential fields
  - Identity: ID, AegisName, Name, Type, SubType
  - Stats: Attack, Defense, MATK, Weight, Range
  - Requirements: RequiredLevel, AllowedJobs, AllowedGender
  - Properties: Slots, Refineable, Tradeable, EquipLocations
  - Equipment: WeaponLevel, ArmorLevel, AttackRange
  - Bonus: Script (raw bonus script text)
  
- [ ] **AC5:** FormulaMode respected in lookups
  - RE mode returns Renewal item stats
  - Pre-RE mode returns Pre-Renewal item stats
  - Stats differ appropriately between modes
  
- [ ] **AC6:** Type-specific fields populated correctly
  - Weapons have Attack, Range, WeaponLevel, SubType (Dagger, Sword, etc.)
  - Armor/Garment have Defense, ArmorLevel
  - Accessories have Defense
  - Cards have bonus scripts and equip locations
  - Consumables/Etc have Weight, buy/sell price

### Quality Requirements

- [ ] **AC7:** Type-safe, strongly-typed API
  - No `map[string]interface{}` in return types
  - All fields have appropriate Go types
  - JSON struct tags on all fields
  
- [ ] **AC8:** Clear error messages
  - Errors specify which identifier was not found
  - Errors distinguish between ID/name/Aegis lookups
  
- [ ] **AC9:** JSON serialization works correctly
  - ItemInfo can be marshaled to JSON
  - All fields serialize with correct names
  - omitempty applied to optional fields
  
- [ ] **AC10:** Performance requirements
  - Lookup by ID: < 1ms (indexed)
  - Lookup by name: < 1ms (indexed)
  - Lookup by Aegis name: < 1ms (indexed)

---

## Technical Implementation Guide

### Step 1: Define ItemInfo Type

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// ItemInfo contains complete item data
type ItemInfo struct {
    // Identity
    ID        int    `json:"id"`
    AegisName string `json:"aegis_name"`
    Name      string `json:"name"`
    Type      string `json:"type"`      // "Weapon", "Armor", "Card", "Consumable", etc.
    SubType   string `json:"sub_type,omitempty"` // "Dagger", "Sword", "Headgear", etc.
    
    // Stats
    Attack       int `json:"attack,omitempty"`        // Physical attack
    Defense      int `json:"defense,omitempty"`       // Physical defense
    MagicAttack  int `json:"magic_attack,omitempty"`  // MATK (Renewal)
    Weight       int `json:"weight"`                  // Weight in units (10 = 1.0)
    AttackRange  int `json:"attack_range,omitempty"`  // Attack range for weapons
    
    // Requirements
    RequiredLevel int      `json:"required_level,omitempty"`
    AllowedJobs   []string `json:"allowed_jobs,omitempty"`   // Empty = all jobs
    AllowedGender string   `json:"allowed_gender,omitempty"` // "Male", "Female", or empty
    
    // Properties
    Slots         int      `json:"slots,omitempty"`
    Refineable    bool     `json:"refineable"`
    Tradeable     bool     `json:"tradeable"`
    EquipLocations []string `json:"equip_locations,omitempty"` // Where it can be equipped
    
    // Equipment-specific
    WeaponLevel int `json:"weapon_level,omitempty"` // 1-4 for weapons
    ArmorLevel  int `json:"armor_level,omitempty"`  // 1-2 for armor
    
    // Pricing
    BuyPrice  int `json:"buy_price,omitempty"`
    SellPrice int `json:"sell_price,omitempty"`
    
    // Bonus script (raw text, not parsed)
    Script string `json:"script,omitempty"`
}
```

### Step 2: Implement Lookup Methods

**File:** `pkg/ragnarokSDK/item_api.go`

```go
package ragnarokSDK

import (
    "fmt"
    "strings"
    
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// GetItemByID retrieves an item by its numeric ID
func (sdk *SDK) GetItemByID(id int) (*ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    item, err := sdk.db.GetItemByID(id)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: item ID %d", ErrItemNotFound, id)
        }
        return nil, fmt.Errorf("failed to get item by ID: %w", err)
    }
    
    return sdk.convertItemToPublic(item), nil
}

// GetItemByName retrieves an item by its display name (case-sensitive)
func (sdk *SDK) GetItemByName(name string) (*ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if name == "" {
        return nil, fmt.Errorf("item name cannot be empty")
    }
    
    item, err := sdk.db.GetItemByName(name)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: item name %q", ErrItemNotFound, name)
        }
        return nil, fmt.Errorf("failed to get item by name: %w", err)
    }
    
    return sdk.convertItemToPublic(item), nil
}

// GetItemByAegisName retrieves an item by its Aegis name (case-insensitive)
func (sdk *SDK) GetItemByAegisName(aegis string) (*ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    if aegis == "" {
        return nil, fmt.Errorf("aegis name cannot be empty")
    }
    
    item, err := sdk.db.GetItemByAegisName(aegis)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: aegis name %q", ErrItemNotFound, aegis)
        }
        return nil, fmt.Errorf("failed to get item by aegis name: %w", err)
    }
    
    return sdk.convertItemToPublic(item), nil
}

// convertItemToPublic converts internal DB item to public API type
func (sdk *SDK) convertItemToPublic(item *database.Item) *ItemInfo {
    info := &ItemInfo{
        ID:            item.ID,
        AegisName:     item.AegisName,
        Name:          item.Name,
        Type:          item.Type,
        SubType:       item.SubType,
        Attack:        item.Attack,
        Defense:       item.Defense,
        MagicAttack:   item.MagicAttack,
        Weight:        item.Weight,
        AttackRange:   item.Range,
        RequiredLevel: item.RequiredLevel,
        AllowedJobs:   convertJobBitmaskToNames(item.JobBitmask),
        AllowedGender: convertGenderCode(item.Gender),
        Slots:         item.Slots,
        Refineable:    item.Refineable,
        Tradeable:     !item.NoTrade,
        EquipLocations: convertEquipLocationBitmask(item.EquipLocationBitmask),
        WeaponLevel:   item.WeaponLevel,
        ArmorLevel:    item.ArmorLevel,
        BuyPrice:      item.BuyPrice,
        SellPrice:     item.SellPrice,
        Script:        item.Script,
    }
    
    return info
}

// convertJobBitmaskToNames converts job bitmask to job name array
func convertJobBitmaskToNames(bitmask int) []string {
    if bitmask == 0xFFFFFFFF {
        return []string{} // All jobs allowed
    }
    
    jobs := []string{}
    jobMap := map[int]string{
        0x00001: "Novice",
        0x00002: "Swordman",
        0x00004: "Mage",
        0x00008: "Archer",
        0x00010: "Acolyte",
        0x00020: "Merchant",
        0x00040: "Thief",
        0x00080: "Knight",
        0x00100: "Priest",
        0x00200: "Wizard",
        0x00400: "Blacksmith",
        0x00800: "Hunter",
        0x01000: "Assassin",
        0x02000: "Crusader",
        0x04000: "Monk",
        0x08000: "Sage",
        0x10000: "Rogue",
        0x20000: "Alchemist",
        0x40000: "Bard",
        0x80000: "Dancer",
    }
    
    for bit, job := range jobMap {
        if bitmask&bit != 0 {
            jobs = append(jobs, job)
        }
    }
    
    return jobs
}

// convertGenderCode converts gender code to human-readable string
func convertGenderCode(code int) string {
    switch code {
    case 0:
        return "Female"
    case 1:
        return "Male"
    default:
        return "" // Both/any
    }
}

// convertEquipLocationBitmask converts equip location bitmask to location names
func convertEquipLocationBitmask(bitmask int) []string {
    if bitmask == 0 {
        return []string{}
    }
    
    locations := []string{}
    locationMap := map[int]string{
        0x001: "Head Lower",
        0x002: "Head Mid",
        0x004: "Head Upper",
        0x008: "Right Hand",
        0x010: "Left Hand",
        0x020: "Armor",
        0x040: "Shoes",
        0x080: "Garment",
        0x100: "Accessory Left",
        0x200: "Accessory Right",
        0x400: "Costume Head Upper",
        0x800: "Costume Head Mid",
        0x1000: "Costume Head Lower",
        0x2000: "Costume Garment",
    }
    
    for bit, location := range locationMap {
        if bitmask&bit != 0 {
            locations = append(locations, location)
        }
    }
    
    return locations
}
```

### Step 3: Integration Points

- **Database Package:** SDK calls `db.GetItemByID()`, `db.GetItemByName()`, `db.GetItemByAegisName()`
- **Type Conversion:** Internal `database.Item` → Public `ItemInfo`
- **Bitmask Resolution:** Convert job/location bitmasks to human-readable arrays

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/item_api_test.go`

```go
func TestGetItemByID_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Knife ID = 1201
    item, err := sdk.GetItemByID(1201)
    
    require.NoError(t, err)
    assert.Equal(t, 1201, item.ID)
    assert.Equal(t, "Knife", item.Name)
    assert.Equal(t, "Knife", item.AegisName)
    assert.Equal(t, "Weapon", item.Type)
    assert.Equal(t, "Dagger", item.SubType)
    assert.Greater(t, item.Attack, 0)
}

func TestGetItemByID_NotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetItemByID(99999)
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrItemNotFound)
    assert.Contains(t, err.Error(), "99999")
}

func TestGetItemByName_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    item, err := sdk.GetItemByName("Knife")
    
    require.NoError(t, err)
    assert.Equal(t, 1201, item.ID)
    assert.Equal(t, "Knife", item.Name)
}

func TestGetItemByName_CaseSensitive(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Should fail - case matters
    _, err := sdk.GetItemByName("knife")
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrItemNotFound)
}

func TestGetItemByName_EmptyString(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetItemByName("")
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "cannot be empty")
}

func TestGetItemByAegisName_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    item, err := sdk.GetItemByAegisName("Knife")
    
    require.NoError(t, err)
    assert.Equal(t, 1201, item.ID)
    assert.Equal(t, "Knife", item.AegisName)
}

func TestGetItemByAegisName_CaseInsensitive(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Should work - aegis lookup is case-insensitive
    item, err := sdk.GetItemByAegisName("knife")
    
    require.NoError(t, err)
    assert.Equal(t, 1201, item.ID)
}

func TestGetItemByAegisName_NotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetItemByAegisName("NONEXISTENT")
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrItemNotFound)
}

func TestItemInfo_WeaponFields(t *testing.T) {
    sdk := setupTestSDK(t)
    
    weapon, err := sdk.GetItemByID(1201) // Knife
    require.NoError(t, err)
    
    // Verify weapon-specific fields
    assert.Equal(t, "Weapon", weapon.Type)
    assert.Equal(t, "Dagger", weapon.SubType)
    assert.Greater(t, weapon.Attack, 0)
    assert.Greater(t, weapon.AttackRange, 0)
    assert.Greater(t, weapon.WeaponLevel, 0)
    assert.Contains(t, weapon.EquipLocations, "Right Hand")
}

func TestItemInfo_ArmorFields(t *testing.T) {
    sdk := setupTestSDK(t)
    
    armor, err := sdk.GetItemByID(2301) // Cotton Shirt
    require.NoError(t, err)
    
    // Verify armor-specific fields
    assert.Equal(t, "Armor", armor.Type)
    assert.Greater(t, armor.Defense, 0)
    assert.Contains(t, armor.EquipLocations, "Armor")
}

func TestItemInfo_JobRestrictions(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Item with job restrictions
    item, err := sdk.GetItemByID(1104) // Falchion (Swordman, Merchant, Knight classes)
    require.NoError(t, err)
    
    // Should have specific job list
    assert.NotEmpty(t, item.AllowedJobs)
    // Should include Swordman-type jobs
    hasValidJob := false
    for _, job := range item.AllowedJobs {
        if strings.Contains(job, "Swordman") || strings.Contains(job, "Knight") {
            hasValidJob = true
            break
        }
    }
    assert.True(t, hasValidJob, "Should have Swordman-related jobs")
}

func TestItemInfo_AllJobsAllowed(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Item usable by all jobs
    item, err := sdk.GetItemByID(512) // Apple (consumable)
    require.NoError(t, err)
    
    // Empty job list means all jobs
    assert.Empty(t, item.AllowedJobs)
}

func TestItemInfo_GenderRestriction(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Find a gender-restricted item (if exists in test data)
    // This is a placeholder - adjust based on actual test data
    item, err := sdk.GetItemByID(2340) // Novice Breastplate (example)
    require.NoError(t, err)
    
    // Gender should be empty (both) or specific
    assert.Contains(t, []string{"", "Male", "Female"}, item.AllowedGender)
}

func TestItemInfo_JSONSerialization(t *testing.T) {
    sdk := setupTestSDK(t)
    
    item, err := sdk.GetItemByID(1201)
    require.NoError(t, err)
    
    // Marshal to JSON
    jsonData, err := json.Marshal(item)
    require.NoError(t, err)
    
    // Unmarshal back
    var decoded ItemInfo
    err = json.Unmarshal(jsonData, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, item.ID, decoded.ID)
    assert.Equal(t, item.Name, decoded.Name)
    assert.Equal(t, item.Attack, decoded.Attack)
    assert.Equal(t, len(item.AllowedJobs), len(decoded.AllowedJobs))
}

func TestItemInfo_BonusScript(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Find item with bonus script
    item, err := sdk.GetItemByID(4001) // Poring Card
    require.NoError(t, err)
    
    // Should have script text
    assert.NotEmpty(t, item.Script)
    // Script should be raw text (not parsed)
    assert.Contains(t, item.Script, "bonus")
}
```

### Edge Case Tests

```go
func TestGetItemByID_Card(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Look up a card
    card, err := sdk.GetItemByID(4001) // Poring Card
    require.NoError(t, err)
    
    assert.Equal(t, "Card", card.Type)
    assert.NotEmpty(t, card.Script)
    assert.NotEmpty(t, card.EquipLocations)
}

func TestGetItemByID_Consumable(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Look up a consumable
    item, err := sdk.GetItemByID(512) // Apple
    require.NoError(t, err)
    
    assert.Equal(t, "Consumable", item.Type)
    assert.Greater(t, item.Weight, 0)
    assert.Greater(t, item.BuyPrice, 0)
}

func TestGetItemByID_RenewalVsPreRenewal(t *testing.T) {
    // Create SDK in Renewal mode
    sdkRE := setupTestSDKWithMode(t, "re")
    itemRE, err := sdkRE.GetItemByID(1201)
    require.NoError(t, err)
    
    // Create SDK in Pre-Renewal mode
    sdkPreRE := setupTestSDKWithMode(t, "pre-re")
    itemPreRE, err := sdkPreRE.GetItemByID(1201)
    require.NoError(t, err)
    
    // MATK field only in Renewal
    if sdkRE.config.Mode == "re" {
        // RE may have MATK field
        assert.GreaterOrEqual(t, itemRE.MagicAttack, 0)
    }
    
    // Verify both return same item
    assert.Equal(t, itemRE.ID, itemPreRE.ID)
}

func TestGetItemByID_Slots(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Find slotted item
    item, err := sdk.GetItemByID(1204) // Cutter [3]
    require.NoError(t, err)
    
    assert.Greater(t, item.Slots, 0)
    assert.True(t, item.Refineable, "Slotted weapons are usually refineable")
}
```

### Performance Tests

```go
func BenchmarkGetItemByID(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.GetItemByID(1201)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkGetItemByName(b *testing.B) {
    sdk := setupTestSDK(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.GetItemByName("Knife")
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## API Examples

### Example 1: Lookup Weapon by ID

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
    
    // Look up Knife by ID
    weapon, err := sdk.GetItemByID(1201)
    if err != nil {
        log.Fatalf("Failed to get item: %v", err)
    }
    
    fmt.Printf("Weapon: %s\n", weapon.Name)
    fmt.Printf("Type: %s - %s\n", weapon.Type, weapon.SubType)
    fmt.Printf("Attack: %d\n", weapon.Attack)
    fmt.Printf("Weight: %.1f\n", float64(weapon.Weight)/10)
    fmt.Printf("Weapon Level: %d\n", weapon.WeaponLevel)
    fmt.Printf("Slots: %d\n", weapon.Slots)
    
    if weapon.RequiredLevel > 0 {
        fmt.Printf("Required Level: %d\n", weapon.RequiredLevel)
    }
    
    if len(weapon.AllowedJobs) > 0 {
        fmt.Printf("Jobs: %v\n", weapon.AllowedJobs)
    } else {
        fmt.Println("Jobs: All")
    }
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
    item, err := sdk.GetItemByName("Knife")
    if err != nil {
        log.Fatalf("Item not found: %v", err)
    }
    
    fmt.Printf("Found: %s (ID: %d)\n", item.Name, item.ID)
    fmt.Printf("Price: %d zeny\n", item.BuyPrice)
}
```

### Example 3: View Equipment Details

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
    
    item, err := sdk.GetItemByID(2301) // Cotton Shirt
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Armor: %s\n", item.Name)
    fmt.Printf("Defense: %d\n", item.Defense)
    fmt.Printf("Equip Locations: %v\n", item.EquipLocations)
    
    if item.Refineable {
        fmt.Println("Can be refined: Yes")
    }
    
    if !item.Tradeable {
        fmt.Println("⚠️  Cannot be traded")
    }
}
```

### Example 4: View Card Bonus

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
    
    card, err := sdk.GetItemByID(4001) // Poring Card
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Card: %s\n", card.Name)
    fmt.Printf("Can be equipped in: %v\n", card.EquipLocations)
    fmt.Printf("Bonus Script:\n%s\n", card.Script)
}
```

### Example 5: JSON Export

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
    
    item, err := sdk.GetItemByName("Knife")
    if err != nil {
        log.Fatal(err)
    }
    
    // Export to JSON
    jsonData, err := json.MarshalIndent(item, "", "  ")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(string(jsonData))
}
```

**Output:**
```json
{
  "id": 1201,
  "aegis_name": "Knife",
  "name": "Knife",
  "type": "Weapon",
  "sub_type": "Dagger",
  "attack": 17,
  "weight": 400,
  "attack_range": 1,
  "allowed_jobs": [],
  "slots": 3,
  "refineable": true,
  "tradeable": true,
  "equip_locations": ["Right Hand"],
  "weapon_level": 1,
  "buy_price": 50,
  "sell_price": 25
}
```

---

## Definition of Done

- [ ] All three lookup methods implemented (ID, Name, AegisName)
- [ ] ItemInfo struct complete with all fields
- [ ] Type conversion from database.Item to ItemInfo working
- [ ] Job bitmask converted to human-readable array
- [ ] Gender code converted to string
- [ ] Equip location bitmask converted to location names
- [ ] Unit tests written and passing (95%+ coverage)
- [ ] Edge case tests for weapons, armor, cards, consumables
- [ ] Performance tests showing < 1ms lookup times
- [ ] JSON serialization tested and working
- [ ] Error handling tested (not found, empty strings)
- [ ] FormulaMode (RE vs Pre-RE) tested
- [ ] Code reviewed and approved
- [ ] Godoc comments on all exported types and functions
- [ ] Examples documented and tested

---

## Common Pitfalls

### Pitfall 1: Exposing Internal Bitmasks
**Problem:** Returning job/location as bitmasks instead of human-readable arrays  
**Solution:** Convert all bitmasks to string arrays in `convertItemToPublic()`

### Pitfall 2: Missing Type-Specific Fields
**Problem:** Not populating WeaponLevel for weapons, ArmorLevel for armor  
**Solution:** Ensure all type-specific fields are set based on item type

### Pitfall 3: Script Parsing Complexity
**Problem:** Attempting to parse bonus scripts into structured data  
**Solution:** Return raw script text, let consumers parse if needed

### Pitfall 4: Case Sensitivity Confusion
**Problem:** Users expect all lookups to be case-insensitive  
**Solution:** Document clearly: Name is case-sensitive, AegisName is not

### Pitfall 5: Empty Job List Ambiguity
**Problem:** Empty job list vs "all jobs allowed" unclear  
**Solution:** Document: empty array means all jobs allowed

### Pitfall 6: Missing FormulaMode Support
**Problem:** Always returning RE stats even in Pre-RE mode  
**Solution:** Database must load correct stats based on SDK Mode

### Pitfall 7: Weight Units Confusion
**Problem:** rAthena uses 10 = 1.0 weight, unclear to users  
**Solution:** Document weight units clearly (100 = 10.0)

---

## Notes

- This story provides the foundation for item-based workflows
- Item information is critical for equipment comparison and upgrade planning
- FormulaMode support ensures correct stats for RE vs Pre-RE servers
- Type safety prevents common JSON-based bugs
- Performance is critical as lookups are called frequently
- Bonus script parsing is intentionally left to consumers for flexibility
