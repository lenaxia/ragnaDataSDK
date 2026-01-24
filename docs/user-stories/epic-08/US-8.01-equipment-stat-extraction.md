# US-8.01: Equipment Stat Extraction

**Epic:** 8 - Advanced Combat Features  
**Priority:** High  
**Story Points:** 8  
**Status:** 📋 Planned

---

## User Story

**As a** SDK user  
**I want** equipment bonuses automatically extracted and applied  
**So that** combat calculations reflect equipped gear stats

---

## Background

Currently (v1.0.0), the SDK has a placeholder for equipment:
```go
Equipment: calculator.EquipmentSet{}, // Equipment conversion TODO (sdk.go:601)
```

This means combat calculations don't account for:
- Weapon ATK/MATK
- Armor DEF/MDEF
- Equipment stat bonuses (STR, AGI, etc.)
- Refinement bonuses (+1 to +10)
- Special properties (hit, flee, crit)

This user story closes that gap.

---

## Acceptance Criteria

### Core Functionality
- [ ] Extract ATK and MATK from weapon items
- [ ] Extract DEF and MDEF from armor items
- [ ] Extract stat bonuses (STR, AGI, VIT, INT, DEX, LUK)
- [ ] Extract special properties (hit, flee, critical rate, perfect dodge)
- [ ] Handle equipment refinement levels (+0 to +10)
- [ ] Apply extracted bonuses to character stats before combat calculations

### Equipment Slots
- [ ] Weapon (main hand)
- [ ] Armor (body)
- [ ] Shield (off hand)
- [ ] Garment (back)
- [ ] Footgear (shoes)
- [ ] Accessory 1
- [ ] Accessory 2
- [ ] Head Lower
- [ ] Head Mid
- [ ] Head Upper

### Data Extraction
- [ ] Parse item bonuses from item database
- [ ] Handle script-based bonuses (bonus, bonus2, bonus3)
- [ ] Extract refinement-scaled bonuses (e.g., +ATK per refine)
- [ ] Handle class restrictions (job can equip item)

### Integration
- [ ] Update `CharacterInput` struct to include equipment details
- [ ] Modify `AnalyzeMatchup` to apply equipment bonuses
- [ ] Update `FindSuitableMonsters` to use equipment stats
- [ ] Maintain backward compatibility (empty equipment = old behavior)

---

## Technical Design

### Data Structures

```go
// pkg/ragnarokSDK/types.go

type Equipment struct {
    ID          int    `json:"id"`           // Item ID
    Refinement  int    `json:"refinement"`   // +0 to +10
    Cards       []int  `json:"cards"`        // Card IDs (US-8.02)
}

type EquipmentSet struct {
    Weapon      *Equipment `json:"weapon,omitempty"`
    Armor       *Equipment `json:"armor,omitempty"`
    Shield      *Equipment `json:"shield,omitempty"`
    Garment     *Equipment `json:"garment,omitempty"`
    Footgear    *Equipment `json:"footgear,omitempty"`
    Accessory1  *Equipment `json:"accessory1,omitempty"`
    Accessory2  *Equipment `json:"accessory2,omitempty"`
    HeadLower   *Equipment `json:"head_lower,omitempty"`
    HeadMid     *Equipment `json:"head_mid,omitempty"`
    HeadUpper   *Equipment `json:"head_upper,omitempty"`
}

type EquipmentBonuses struct {
    // Base stats
    ATK         int     `json:"atk"`
    MATK        int     `json:"matk"`
    DEF         int     `json:"def"`
    MDEF        int     `json:"mdef"`
    
    // Stat bonuses
    STR         int     `json:"str"`
    AGI         int     `json:"agi"`
    VIT         int     `json:"vit"`
    INT         int     `json:"int"`
    DEX         int     `json:"dex"`
    LUK         int     `json:"luk"`
    
    // Special properties
    Hit         int     `json:"hit"`
    Flee        int     `json:"flee"`
    Critical    int     `json:"critical"`
    PerfectDodge int    `json:"perfect_dodge"`
    AttackSpeed int     `json:"aspd"`
    
    // Multipliers (from cards - US-8.02)
    RaceModifiers    map[string]float64 `json:"race_modifiers"`
    ElementModifiers map[string]float64 `json:"element_modifiers"`
    SizeModifiers    map[string]float64 `json:"size_modifiers"`
}
```

### Implementation Files

**New Files:**
```
internal/calculator/
├── equipment.go           # Main equipment bonus extractor
├── equipment_test.go      # Unit tests
└── equipment_bench_test.go # Performance tests

pkg/ragnarokSDK/
└── equipment_types.go     # Equipment-related types
```

**Modified Files:**
```
pkg/ragnarokSDK/types.go   # Add Equipment fields to CharacterInput
pkg/ragnarokSDK/sdk.go     # Implement equipment conversion (line 601)
internal/calculator/stats.go # Apply equipment bonuses to character stats
```

### Algorithm

```go
// internal/calculator/equipment.go

// ExtractEquipmentBonuses extracts all bonuses from equipped items
func ExtractEquipmentBonuses(equipmentSet *EquipmentSet, itemDB ItemDatabase) (*EquipmentBonuses, error) {
    bonuses := &EquipmentBonuses{
        RaceModifiers:    make(map[string]float64),
        ElementModifiers: make(map[string]float64),
        SizeModifiers:    make(map[string]float64),
    }
    
    // Process each equipment slot
    if equipmentSet.Weapon != nil {
        processEquipment(equipmentSet.Weapon, "Weapon", itemDB, bonuses)
    }
    if equipmentSet.Armor != nil {
        processEquipment(equipmentSet.Armor, "Armor", itemDB, bonuses)
    }
    // ... process all slots
    
    return bonuses, nil
}

func processEquipment(equip *Equipment, slot string, itemDB ItemDatabase, bonuses *EquipmentBonuses) error {
    // Look up item in database
    item, err := itemDB.GetItemByID(equip.ID)
    if err != nil {
        return fmt.Errorf("item %d not found: %w", equip.ID, err)
    }
    
    // Extract base stats
    bonuses.ATK += item.ATK
    bonuses.MATK += item.MATK
    bonuses.DEF += item.DEF
    bonuses.MDEF += item.MDEF
    
    // Apply refinement bonuses
    applyRefinementBonuses(item, equip.Refinement, bonuses)
    
    // Parse bonus scripts
    parseBonusScripts(item.Script, bonuses)
    
    return nil
}

func applyRefinementBonuses(item *Item, refine int, bonuses *EquipmentBonuses) {
    if refine == 0 {
        return
    }
    
    switch item.Type {
    case "Weapon":
        // Weapons get +ATK per refine (varies by level)
        bonuses.ATK += calculateWeaponRefineBonus(item.WeaponLevel, refine)
    case "Armor":
        // Armor gets +DEF per refine
        bonuses.DEF += refine
    }
}

func parseBonusScripts(script string, bonuses *EquipmentBonuses) {
    // Parse rAthena bonus commands:
    // bonus bStr,5;         -> +5 STR
    // bonus bBaseAtk,20;    -> +20 ATK
    // bonus bHit,10;        -> +10 HIT
    // etc.
    
    // Implementation uses regex or parser
}
```

### Integration with Combat Calculator

```go
// internal/calculator/stats.go (modified)

func CalculatePlayerStats(char *CharacterInput, equipment *EquipmentBonuses) PlayerStats {
    stats := PlayerStats{
        STR: char.STR + equipment.STR,
        AGI: char.AGI + equipment.AGI,
        VIT: char.VIT + equipment.VIT,
        INT: char.INT + equipment.INT,
        DEX: char.DEX + equipment.DEX,
        LUK: char.LUK + equipment.LUK,
    }
    
    // Calculate derived stats with equipment bonuses
    stats.ATK = calculateATK(stats.STR, stats.DEX, char.BaseLevel) + equipment.ATK
    stats.MATK = calculateMATK(stats.INT, stats.DEX, char.BaseLevel) + equipment.MATK
    stats.DEF = calculateDEF(stats.VIT, char.BaseLevel) + equipment.DEF
    stats.MDEF = calculateMDEF(stats.INT, stats.VIT, char.BaseLevel) + equipment.MDEF
    
    stats.Hit = calculateHit(stats.DEX, stats.LUK, char.BaseLevel) + equipment.Hit
    stats.Flee = calculateFlee(stats.AGI, stats.LUK, char.BaseLevel) + equipment.Flee
    stats.Critical = calculateCritical(stats.LUK) + equipment.Critical
    
    return stats
}
```

---

## Test Plan

### Unit Tests (equipment_test.go)

```go
func TestExtractWeaponBonuses(t *testing.T) {
    // Test weapon ATK extraction
    equipment := &Equipment{ID: 1104, Refinement: 0} // Stiletto
    bonuses, err := ExtractEquipmentBonuses(&EquipmentSet{Weapon: equipment}, itemDB)
    
    assert.NoError(t, err)
    assert.Equal(t, 87, bonuses.ATK) // Stiletto base ATK
}

func TestWeaponRefinement(t *testing.T) {
    // Test +10 weapon refinement
    equipment := &Equipment{ID: 1104, Refinement: 10}
    bonuses, err := ExtractEquipmentBonuses(&EquipmentSet{Weapon: equipment}, itemDB)
    
    assert.NoError(t, err)
    assert.Greater(t, bonuses.ATK, 87) // Should have refine bonus
}

func TestArmorBonuses(t *testing.T) {
    // Test armor DEF and stat bonuses
    equipment := &Equipment{ID: 2301, Refinement: 7} // Cotton Shirt +7
    bonuses, err := ExtractEquipmentBonuses(&EquipmentSet{Armor: equipment}, itemDB)
    
    assert.NoError(t, err)
    assert.Equal(t, 14, bonuses.DEF) // 7 base + 7 refine
}

func TestMultipleEquipmentSlots(t *testing.T) {
    // Test full equipment set
    set := &EquipmentSet{
        Weapon: &Equipment{ID: 1104, Refinement: 10},
        Armor:  &Equipment{ID: 2301, Refinement: 7},
        Shield: &Equipment{ID: 2101, Refinement: 0},
    }
    
    bonuses, err := ExtractEquipmentBonuses(set, itemDB)
    
    assert.NoError(t, err)
    assert.Greater(t, bonuses.ATK, 0)
    assert.Greater(t, bonuses.DEF, 0)
}

func TestBonusScriptParsing(t *testing.T) {
    // Test parsing of bonus bStr,5; bonus bBaseAtk,10;
    script := "bonus bStr,5; bonus bBaseAtk,10; bonus bHit,15;"
    bonuses := &EquipmentBonuses{}
    
    parseBonusScripts(script, bonuses)
    
    assert.Equal(t, 5, bonuses.STR)
    assert.Equal(t, 10, bonuses.ATK)
    assert.Equal(t, 15, bonuses.Hit)
}

func TestEmptyEquipment(t *testing.T) {
    // Test with no equipment (backward compatibility)
    bonuses, err := ExtractEquipmentBonuses(&EquipmentSet{}, itemDB)
    
    assert.NoError(t, err)
    assert.Equal(t, 0, bonuses.ATK)
    assert.Equal(t, 0, bonuses.DEF)
}
```

### Integration Tests

```go
func TestMatchupWithEquipment(t *testing.T) {
    // Test full matchup calculation with equipment
    char := &CharacterInput{
        BaseLevel: 50,
        STR: 40,
        DEX: 30,
        Equipment: &EquipmentSet{
            Weapon: &Equipment{ID: 1104, Refinement: 10},
            Armor:  &Equipment{ID: 2301, Refinement: 7},
        },
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002, "re") // vs Poring
    
    assert.NoError(t, err)
    assert.Greater(t, result.PlayerDamage.Average, 50.0) // Should have good damage
}

func TestBackwardCompatibility(t *testing.T) {
    // Test that v1.0.0 code still works
    char := &CharacterInput{
        BaseLevel: 50,
        STR: 40,
        DEX: 30,
        // No equipment specified
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002, "re")
    
    assert.NoError(t, err)
    assert.Greater(t, result.PlayerDamage.Average, 0.0)
}
```

### Performance Tests (equipment_bench_test.go)

```go
func BenchmarkExtractEquipmentBonuses(b *testing.B) {
    set := &EquipmentSet{
        Weapon: &Equipment{ID: 1104, Refinement: 10},
        Armor:  &Equipment{ID: 2301, Refinement: 7},
        Shield: &Equipment{ID: 2101, Refinement: 0},
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        ExtractEquipmentBonuses(set, itemDB)
    }
}

// Target: < 1µs per extraction
```

---

## Implementation Checklist

### Phase 1: Data Structures
- [ ] Define `Equipment` struct
- [ ] Define `EquipmentSet` struct
- [ ] Define `EquipmentBonuses` struct
- [ ] Update `CharacterInput` with equipment field
- [ ] Add equipment-related error types

### Phase 2: Core Extraction
- [ ] Implement `ExtractEquipmentBonuses()`
- [ ] Implement `processEquipment()` for each slot
- [ ] Implement `applyRefinementBonuses()`
- [ ] Implement basic `parseBonusScripts()`
- [ ] Handle item database lookups

### Phase 3: Integration
- [ ] Modify `sdk.go:601` equipment conversion
- [ ] Update `CalculatePlayerStats()` to use equipment bonuses
- [ ] Update `AnalyzeMatchup()` flow
- [ ] Update `FindSuitableMonsters()` flow
- [ ] Ensure backward compatibility

### Phase 4: Testing
- [ ] Write unit tests (15+ tests)
- [ ] Write integration tests (5+ tests)
- [ ] Write benchmark tests
- [ ] Validate against real equipment data
- [ ] Test backward compatibility

### Phase 5: Documentation
- [ ] Document Equipment struct
- [ ] Document EquipmentSet struct
- [ ] Document EquipmentBonuses struct
- [ ] Add equipment setup examples
- [ ] Update API documentation

---

## Dependencies

### Prerequisites
- ✅ Epic 1: Database loader (item database access)
- ✅ Epic 6: SDK API (CharacterInput structure)

### Enables
- US-8.02: Card Bonus System (depends on equipment structure)
- US-8.04: Equipment Set Bonuses (depends on equipment extraction)

---

## Example Usage

### Before (v1.0.0)
```go
character := &ragnarokSDK.CharacterInput{
    BaseLevel: 50,
    JobLevel:  40,
    JobClass:  "Swordman",
    STR: 40,
    AGI: 20,
    VIT: 30,
    INT: 1,
    DEX: 30,
    LUK: 10,
    MaxHP: 2500,
}

result, _ := sdk.AnalyzeMatchup(character, 1002, "re")
// Uses base stats only
```

### After (v1.1.0)
```go
character := &ragnarokSDK.CharacterInput{
    BaseLevel: 50,
    JobLevel:  40,
    JobClass:  "Swordman",
    STR: 40,
    AGI: 20,
    VIT: 30,
    INT: 1,
    DEX: 30,
    LUK: 10,
    MaxHP: 2500,
    Equipment: &ragnarokSDK.EquipmentSet{
        Weapon: &ragnarokSDK.Equipment{
            ID:         1104,  // Stiletto
            Refinement: 10,    // +10
        },
        Armor: &ragnarokSDK.Equipment{
            ID:         2301,  // Cotton Shirt
            Refinement: 7,     // +7
        },
        Accessory1: &ragnarokSDK.Equipment{
            ID:         2601,  // Clip
            Refinement: 0,
        },
    },
}

result, _ := sdk.AnalyzeMatchup(character, 1002, "re")
// Includes equipment bonuses in calculation
fmt.Printf("Damage: %.0f (with +10 Stiletto)\n", result.PlayerDamage.Average)
```

---

## Success Metrics

- [ ] Equipment bonuses correctly extracted for all equipment types
- [ ] Refinement bonuses applied accurately
- [ ] Combat calculations reflect equipment stats
- [ ] Performance target met (< 1µs extraction time)
- [ ] 20+ tests passing with 100% coverage on new code
- [ ] Backward compatibility maintained
- [ ] Documentation complete with examples

---

## References

- **rAthena Item Database:** https://github.com/rathena/rathena/tree/master/db
- **iRO Wiki Equipment:** https://irowiki.org/wiki/Equipment
- **Divine Pride Items:** https://www.divine-pride.net/database/items
- **Bonus Script Reference:** https://github.com/rathena/rathena/blob/master/doc/script_commands.txt

---

**Status:** 📋 PLANNED  
**Created:** 2026-01-25  
**Target Version:** v1.1.0
