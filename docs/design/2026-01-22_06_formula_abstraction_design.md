# Formula Abstraction Design - Multi-Region Support

**Document:** 2026-01-22_06_formula_abstraction_design.md  
**Status:** Design - Proposed  
**Related:** 2026-01-22_01_sdk_pure_data_design.md (Primary HLDS)

---

## Purpose

Enable goKoreCalcSDK to support multiple Ragnarok Online regional variants (iRO, kRO, jRO, etc.) without code duplication or excessive complexity. This allows switching formula implementations based on region configuration.

---

## Problem Statement

Different RO regional servers have variations in:
1. **Combat formulas** - ATK/MATK/DEF calculations may differ slightly
2. **Modifier tables** - Element, size, and race damage modifiers
3. **Status effect mechanics** - How buffs/debuffs affect stats
4. **Skill formulas** - Damage calculations for skills

Currently, the SDK hardcodes formulas. To support multiple regions, we need abstraction without creating spaghetti code.

---

## Design Goals

### Primary Goals
1. **Region-agnostic SDK API** - Users don't see formula differences in the public API
2. **Pluggable formula providers** - Easy to swap formula implementations
3. **Type-safe** - No `interface{}` abuse, strongly-typed formula contracts
4. **Minimal complexity** - Don't over-engineer if differences are minor
5. **Backward compatible** - Default to iRO formulas if no region specified

### Non-Goals
- Supporting custom/modified server formulas (user responsibility)
- Real-time formula hot-swapping (set at SDK initialization)
- Formula versioning (assume regional versions are stable)

---

## Architecture

### High-Level Concept

```
┌─────────────────────────────────────────────────────────┐
│                     SDK Config                           │
│                                                           │
│  NewSDK(Config{                                          │
│    RathenaDBPath: "~/rathena/db",                        │
│    Mode:          "re",                                  │
│    Region:        "iro",  ← NEW: Formula provider        │
│  })                                                      │
└───────────────────────┬──────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────┐
│            internal/calculator/Calculator                │
│                                                           │
│  ┌───────────────────────────────────────────────────┐  │
│  │         FormulaProvider (interface)               │  │
│  │                                                     │  │
│  │  - CalculateATK(CharacterState) int               │  │
│  │  - CalculateMATK(CharacterState) int              │  │
│  │  - CalculateDEF(CharacterState) int               │  │
│  │  - GetElementModifier(atk, def, level) float64    │  │
│  │  - GetSizeModifier(weaponType, size) float64      │  │
│  │  - GetRaceModifier(race) float64                  │  │
│  │  - CalculateDamage(char, monster) DamageStats     │  │
│  └───────────────────────────────────────────────────┘  │
│                        ▲                                 │
│                        │ Implements                      │
│          ┌─────────────┼─────────────┐                  │
│          │             │             │                   │
│  ┌───────▼──────┐ ┌───▼──────┐ ┌───▼──────┐            │
│  │ IROFormulas  │ │KROFormulas│ │JROFormulas│            │
│  │              │ │           │ │           │            │
│  │ (Default)    │ │           │ │           │            │
│  └──────────────┘ └───────────┘ └───────────┘            │
└─────────────────────────────────────────────────────────┘
```

---

## Interface Design

### Core Interface

```go
package calculator

// FormulaProvider defines region-specific combat formulas
type FormulaProvider interface {
    // Identity
    Region() string // "iro", "kro", "jro", etc.
    Mode() string   // "re" or "pre-re"
    
    // Base Stat Calculations
    CalculateATK(char *CharacterState, equipment *EquipmentSet) int
    CalculateMATK(char *CharacterState, equipment *EquipmentSet) int
    CalculateDEF(char *CharacterState, equipment *EquipmentSet) int
    CalculateMDEF(char *CharacterState, equipment *EquipmentSet) int
    CalculateFLEE(char *CharacterState, equipment *EquipmentSet) int
    CalculateHIT(char *CharacterState, equipment *EquipmentSet) int
    CalculateCRIT(char *CharacterState, equipment *EquipmentSet) int
    CalculateASPD(char *CharacterState, equipment *EquipmentSet) float64
    
    // Modifier Lookups
    GetElementModifier(attackElement string, defenseElement string, defenseLevel int) float64
    GetSizeModifier(weaponType string, targetSize string) float64
    GetRaceModifier(attackerRace string, defenderRace string) float64
    
    // Damage Calculations
    CalculatePhysicalDamage(
        attackerStats *CombatStats,
        defenderStats *CombatStats,
        monster *MonsterInfo,
    ) DamageRange
    
    CalculateMagicalDamage(
        attackerStats *CombatStats,
        defenderStats *CombatStats,
        monster *MonsterInfo,
    ) DamageRange
    
    // Advanced Calculations
    CalculateHitRate(attackerHIT int, defenderFLEE int) float64
    CalculateCritRate(attackerCRIT int, defenderLUK int) float64
    CalculateSuccessRate(result *MatchupResult) float64
}

// CombatStats represents calculated combat statistics
type CombatStats struct {
    ATK      int
    MATK     int
    DEF      int
    MDEF     int
    HIT      int
    FLEE     int
    CRIT     int
    ASPD     float64
    Element  string
    Race     string
    Size     string
}

// DamageRange represents damage output
type DamageRange struct {
    Min     int
    Max     int
    Average float64
}

// EquipmentSet represents all equipped items
type EquipmentSet struct {
    Weapon     *ItemInfo
    OffHand    *ItemInfo
    Armor      *ItemInfo
    Garment    *ItemInfo
    Shoes      *ItemInfo
    Accessory1 *ItemInfo
    Accessory2 *ItemInfo
    HeadTop    *ItemInfo
    HeadMid    *ItemInfo
    HeadLow    *ItemInfo
}
```

---

## Implementation Strategy

### 1. Base Implementation (iRO as Reference)

```go
package formulas

import "math"

// IROFormulas implements FormulaProvider for International RO (Renewal)
type IROFormulas struct {
    mode string
}

// NewIROFormulas creates iRO formula provider
func NewIROFormulas(mode string) *IROFormulas {
    return &IROFormulas{mode: mode}
}

func (f *IROFormulas) Region() string { return "iro" }
func (f *IROFormulas) Mode() string   { return f.mode }

// CalculateATK implements official iRO Renewal ATK formula
func (f *IROFormulas) CalculateATK(char *CharacterState, equip *EquipmentSet) int {
    if f.mode == "re" {
        // Renewal: ATK = (Base Level / 4) + STR + (STR / 10)^2
        baseATK := (char.BaseLevel / 4) + char.STR + 
                   int(math.Pow(float64(char.STR)/10, 2))
        
        // Add weapon ATK
        weaponATK := 0
        if equip.Weapon != nil {
            weaponATK = equip.Weapon.Attack
        }
        
        return baseATK + weaponATK
    }
    
    // Pre-Renewal formula
    return f.calculatePreRenewalATK(char, equip)
}

func (f *IROFormulas) calculatePreRenewalATK(char *CharacterState, equip *EquipmentSet) int {
    // Pre-Renewal: Different formula
    baseATK := (char.BaseLevel / 4) + char.STR
    weaponATK := 0
    if equip.Weapon != nil {
        weaponATK = equip.Weapon.Attack
    }
    return baseATK + weaponATK
}

// GetElementModifier returns iRO element damage table
func (f *IROFormulas) GetElementModifier(attackElement, defenseElement string, defenseLevel int) float64 {
    // iRO uses standard rAthena element table
    return getStandardElementModifier(attackElement, defenseElement, defenseLevel)
}

// ... other formula implementations
```

### 2. Regional Variants

```go
package formulas

// KROFormulas implements Korean RO formulas
type KROFormulas struct {
    *IROFormulas // Embed iRO as base
}

func NewKROFormulas(mode string) *KROFormulas {
    return &KROFormulas{
        IROFormulas: NewIROFormulas(mode),
    }
}

func (f *KROFormulas) Region() string { return "kro" }

// Override only formulas that differ
func (f *KROFormulas) CalculateASPD(char *CharacterState, equip *EquipmentSet) float64 {
    // kRO has slightly different ASPD calculation
    baseASPD := f.IROFormulas.CalculateASPD(char, equip)
    
    // kRO-specific modifier
    return baseASPD * 1.05 // Example: 5% faster ASPD
}

// All other formulas inherited from IROFormulas
```

### 3. Factory Pattern

```go
package calculator

import (
    "fmt"
    "github.com/lenaxia/goKoreCalcSDK/internal/calculator/formulas"
)

// NewFormulaProvider creates a formula provider based on region and mode
func NewFormulaProvider(region, mode string) (FormulaProvider, error) {
    switch region {
    case "iro", "":
        return formulas.NewIROFormulas(mode), nil
    case "kro":
        return formulas.NewKROFormulas(mode), nil
    case "jro":
        return formulas.NewJROFormulas(mode), nil
    default:
        return nil, fmt.Errorf("unsupported region: %s", region)
    }
}
```

### 4. Calculator Integration

```go
package calculator

// Calculator uses FormulaProvider for all calculations
type Calculator struct {
    db       *database.Database
    formulas FormulaProvider
    cache    *Cache
}

func NewCalculator(config Config) (*Calculator, error) {
    // Load database
    db, err := database.LoadDatabase(config.RathenaDBPath, config.Mode)
    if err != nil {
        return nil, err
    }
    
    // Create formula provider
    formulas, err := NewFormulaProvider(config.Region, config.Mode)
    if err != nil {
        return nil, err
    }
    
    return &Calculator{
        db:       db,
        formulas: formulas,
        cache:    NewCache(config.CacheSize),
    }, nil
}

func (c *Calculator) CalculateMatchup(req MatchupRequest) (*MatchupResult, error) {
    // Get monster
    monster, err := c.db.GetMonster(req.MonsterName)
    if err != nil {
        return nil, err
    }
    
    // Get equipment
    equipSet, err := c.loadEquipment(req.Character)
    if err != nil {
        return nil, err
    }
    
    // Calculate stats using formula provider
    playerStats := &CombatStats{
        ATK:  c.formulas.CalculateATK(&req.Character, equipSet),
        MATK: c.formulas.CalculateMATK(&req.Character, equipSet),
        DEF:  c.formulas.CalculateDEF(&req.Character, equipSet),
        FLEE: c.formulas.CalculateFLEE(&req.Character, equipSet),
        // ... etc
    }
    
    // Calculate damage using formula provider
    playerDamage := c.formulas.CalculatePhysicalDamage(playerStats, nil, monster)
    
    // ... rest of matchup calculation
}
```

---

## Configuration

### SDK Config Addition

```go
package ragnarokSDK

type Config struct {
    RathenaDBPath string // Path to rAthena database
    Mode          string // "re" or "pre-re"
    Region        string // NEW: "iro", "kro", "jro" (default: "iro")
    CacheEnabled  bool
    CacheSize     int
}
```

### Usage Example

```go
// Default: iRO formulas
sdk, _ := ragnarokSDK.NewSDK(ragnarokSDK.Config{
    RathenaDBPath: "~/rathena/db",
    Mode:          "re",
    Region:        "iro", // or omit for default
})

// Korean RO formulas
sdk, _ := ragnarokSDK.NewSDK(ragnarokSDK.Config{
    RathenaDBPath: "~/rathena/db",
    Mode:          "re",
    Region:        "kro",
})
```

---

## Formula Differences by Region

### Known Differences (Research Required)

| Formula | iRO | kRO | jRO | Notes |
|---------|-----|-----|-----|-------|
| ATK Calculation | Standard | Standard | Standard | Likely identical |
| ASPD Calculation | Standard | +5% faster? | Unknown | Needs verification |
| Element Modifiers | rAthena default | Same | Same | Likely identical |
| Size Modifiers | rAthena default | Same | Same | Likely identical |
| Critical Damage | 1.4x | 1.5x? | Unknown | Needs verification |
| Flee Penalty (Multi-mob) | -10% per mob | Unknown | Unknown | Needs verification |

**Note:** Most differences are likely **data-driven** (modifier tables) rather than formula logic.

---

## Data-Driven Configuration Approach

### Alternative: Configuration Files

Instead of separate formula implementations, use configuration files for regional differences:

```yaml
# config/formulas/iro_re.yaml
region: iro
mode: re

stat_formulas:
  atk: "baseLevel/4 + str + (str/10)^2"
  matk: "baseLevel/4 + int + (int/10)^2"
  
modifiers:
  critical_damage: 1.4
  multi_mob_flee_penalty: 0.10
  aspd_multiplier: 1.0

element_table: "standard" # Reference to attr_fix.yml
size_table: "standard"    # Reference to size_fix.yml
```

```yaml
# config/formulas/kro_re.yaml
region: kro
mode: re

stat_formulas:
  atk: "baseLevel/4 + str + (str/10)^2"  # Same as iRO
  matk: "baseLevel/4 + int + (int/10)^2"
  
modifiers:
  critical_damage: 1.5  # Different!
  multi_mob_flee_penalty: 0.10
  aspd_multiplier: 1.05  # 5% faster

element_table: "standard"
size_table: "standard"
```

**Pros:**
- No code changes for new regions
- Easy to tweak values
- Non-developers can add regions

**Cons:**
- Adds YAML parsing complexity
- Formula expressions need parser/interpreter
- Harder to test/debug

**Recommendation:** Start with **code-based** approach (simpler, type-safe). Move to data-driven if many regions are added.

---

## Testing Strategy

### 1. Formula Validation Tests

```go
func TestIROFormulas_CalculateATK_Renewal(t *testing.T) {
    formulas := NewIROFormulas("re")
    
    char := &CharacterState{
        BaseLevel: 50,
        STR: 60,
    }
    
    equip := &EquipmentSet{
        Weapon: &ItemInfo{Attack: 87},
    }
    
    atk := formulas.CalculateATK(char, equip)
    
    // Expected: (50/4) + 60 + (60/10)^2 + 87 = 12 + 60 + 36 + 87 = 195
    assert.Equal(t, 195, atk)
}

func TestKROFormulas_CalculateATK_SameAsIRO(t *testing.T) {
    iroFormulas := NewIROFormulas("re")
    kroFormulas := NewKROFormulas("re")
    
    char := &CharacterState{BaseLevel: 50, STR: 60}
    equip := &EquipmentSet{Weapon: &ItemInfo{Attack: 87}}
    
    iroATK := iroFormulas.CalculateATK(char, equip)
    kroATK := kroFormulas.CalculateATK(char, equip)
    
    // ATK should be identical between regions
    assert.Equal(t, iroATK, kroATK)
}
```

### 2. Integration Tests

```go
func TestCalculator_MatchupWithDifferentRegions(t *testing.T) {
    testCases := []struct {
        region string
        expectedTTK float64
    }{
        {"iro", 12.5},
        {"kro", 11.9}, // Faster due to ASPD modifier
    }
    
    for _, tc := range testCases {
        t.Run(tc.region, func(t *testing.T) {
            sdk := setupSDKWithRegion(t, tc.region)
            
            result, err := sdk.CalculateMatchup(MatchupRequest{
                MonsterName: "Poring",
                Character:   testCharacter,
            })
            
            require.NoError(t, err)
            assert.InDelta(t, tc.expectedTTK, result.TimeToKill, 0.5)
        })
    }
}
```

---

## Migration Plan

### Phase 1: Refactor Existing Code (Week 1)
- Extract current formulas into `IROFormulas` struct
- Implement `FormulaProvider` interface
- Update `Calculator` to use interface
- All tests pass with iRO formulas

### Phase 2: Add Region Support (Week 2)
- Add `Region` field to `Config`
- Implement factory pattern
- Add configuration validation
- Write tests for region selection

### Phase 3: Add kRO Support (Week 3)
- Research kRO formula differences
- Implement `KROFormulas` struct
- Override differing formulas only
- Write validation tests

### Phase 4: Documentation (Week 4)
- Document formula sources
- Add region comparison guide
- Update README with examples
- Create formula reference docs

---

## Complexity Assessment

### Complexity Added
- **Interface definition:** ~50 lines
- **Factory function:** ~20 lines
- **Per region implementation:** ~200-500 lines (mostly copy of iRO with overrides)
- **Tests:** ~100 lines per region

### Complexity Saved
- Avoids forking entire codebase for different regions
- Single API for all regions
- Easy to add new regions (implement interface)
- Type-safe, compiler-enforced contracts

### **Total: LOW-MEDIUM complexity for HIGH value**

---

## Decision

**RECOMMENDATION: Implement formula abstraction with code-based approach**

### Rationale
1. **Clean separation** - Formula logic isolated from SDK core
2. **Type safety** - Interface enforces contract, no runtime surprises
3. **Extensible** - Easy to add new regions
4. **Testable** - Each region independently testable
5. **Minimal overhead** - Just interface indirection (negligible performance impact)

### Implementation Order
1. Start with iRO (default)
2. Add kRO when requested
3. Add other regions as needed

---

## Open Questions

1. **What are the actual formula differences between regions?**
   - Need research on kRO/jRO mechanics
   - May find differences are minimal

2. **Should we support custom formulas?**
   - Private servers may have modified formulas
   - Could add `CustomFormulas` with config override

3. **How to handle formula updates?**
   - RO game mechanics change over time
   - May need formula versioning eventually

---

## Summary

Formula abstraction via `FormulaProvider` interface provides:
- **Clean architecture** - Separation of concerns
- **Type safety** - Compile-time guarantees
- **Flexibility** - Easy region support
- **Low complexity** - Simple interface, inheritance for variants
- **Future-proof** - Easy to extend

**Status:** Ready for implementation in Combat Calculator LLD.
