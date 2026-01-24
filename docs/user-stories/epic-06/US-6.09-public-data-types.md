# User Story 6.9: Public Data Types

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.9  
**Status:** Not Started  
**Priority:** Critical (P0)  
**Effort Estimate:** 0.5 days  
**Dependencies:** All US-6.1 through US-6.8 (type definitions)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Go Style Guide:** [Effective Go](https://golang.org/doc/effective_go.html)

---

## User Story Statement

**As a** SDK architect  
**I want to** define clean, well-documented public data types  
**So that** the SDK API is type-safe, intuitive, and maintainable

---

## Context & Background

Public data types are the foundation of the SDK API. They must be:

1. **Type-safe:** No `map[string]interface{}` or `interface{}`
2. **JSON-serializable:** All types can marshal/unmarshal cleanly
3. **Well-documented:** Godoc comments on all fields
4. **Intuitive:** Clear field names, logical grouping
5. **Future-proof:** Extensible without breaking changes

**Key Principles:**
- **Clarity over brevity:** `SuccessRate` not `SR`
- **Consistency:** Similar concepts use similar patterns
- **Documentation:** Every field has a comment
- **Units:** Specify units in comments (seconds, percentage, etc.)
- **Omitempty:** Use for optional fields

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** All public types defined in `pkg/ragnarokSDK/types.go`
  - MonsterInfo, ItemInfo
  - CharacterInput, MatchupResult
  - MonsterDropInfo, SuitableMonster
  - DamageRange, all query types
  
- [ ] **AC2:** All types are JSON-serializable
  - Proper `json` struct tags
  - `omitempty` for optional fields
  - No unexported fields
  
- [ ] **AC3:** All types have godoc comments
  - Package-level doc.go
  - Type-level comments
  - Field-level comments with units
  
- [ ] **AC4:** Consistent naming conventions
  - PascalCase for exported types
  - camelCase for JSON fields (snake_case tags)
  - Clear, descriptive names
  
- [ ] **AC5:** No internal types exposed
  - All public types use only standard library or SDK types
  - No references to `internal/*` packages
  
- [ ] **AC6:** Example code for each major type
  - JSON marshaling examples
  - Usage examples

### Quality Requirements

- [ ] **AC7:** Type safety enforced
  - No `interface{}` without justification
  - No `map[string]interface{}`
  - Strongly-typed arrays/slices
  
- [ ] **AC8:** Documentation completeness
  - All types have description
  - All fields have description with units
  - All enums/constants documented
  
- [ ] **AC9:** Backward compatibility plan
  - Versioning strategy documented
  - Deprecation process defined
  
- [ ] **AC10:** Zero value semantics
  - Zero values are meaningful or invalid
  - Optional fields clearly marked

---

## Technical Implementation Guide

### Step 1: Package Documentation

**File:** `pkg/ragnarokSDK/doc.go`

```go
/*
Package ragnarokSDK provides a pure data API for Ragnarok Online combat analysis.

This SDK loads rAthena database files and performs combat calculations without
making recommendations or strategic decisions. It returns factual data for
LLM-based decision making.

# Quick Start

Initialize the SDK with configuration:

    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/path/to/rathena/db",
        Mode:          "re",      // Renewal mode
        Region:        "iro",     // iRO formulas
        Cache: ragnarokSDK.CacheConfig{
            Enabled: true,
            MaxSize: 1000,
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sdk.Close()

# Monster Lookup

Look up monsters by ID, name, or Aegis name:

    monster, err := sdk.GetMonsterByID(1002) // Poring
    monster, err := sdk.GetMonsterByName("Poring")
    monster, err := sdk.GetMonsterByAegisName("PORING")

# Item Lookup

Look up items by ID, name, or Aegis name:

    item, err := sdk.GetItemByID(1201) // Knife
    item, err := sdk.GetItemByName("Knife")

# Monster Search

Search monsters with filters:

    results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
        MinLevel: 10,
        MaxLevel: 20,
        Element:  "Fire",
        Race:     "Demon",
        SortBy:   "base_exp",
    })

# Item Search

Search items with filters:

    weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
        Type:      "Weapon",
        SubType:   "Dagger",
        MinAttack: 30,
        SortBy:    "attack",
    })

# Drop Source Search

Find monsters that drop a specific item:

    droppers, err := sdk.GetMonstersDropping(909, 0.10) // Jellopy, 10%+
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10)

# Matchup Analysis

Analyze combat between character and monster:

    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
        WeaponID:  1104, // Falchion
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002) // vs Poring
    
    fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
    fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)

# Find Suitable Monsters

Find monsters suitable for farming:

    suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
        MinSuccessRate: 0.80,
        MaxTimeToKill:  20.0,
        MaxResults:     10,
    })
    
    for _, s := range suitable {
        fmt.Printf("%s: %.1f exp/sec\n", s.Monster.Name, s.ExpPerSecond)
    }

# Formula Modes

The SDK supports both Renewal (RE) and Pre-Renewal (Pre-RE) formulas:

  - Renewal (RE): Post-Episode 13.1 mechanics
  - Pre-Renewal (Pre-RE): Classic RO mechanics

Configure via Config.Mode: "re" or "pre-re"

# Regional Variants

The SDK supports regional formula variations:

  - iRO: International Ragnarok Online
  - kRO: Korean Ragnarok Online
  - jRO: Japanese Ragnarok Online

Configure via Config.Region: "iro", "kro", or "jro"

# Error Handling

All methods return errors for invalid inputs:

    monster, err := sdk.GetMonsterByID(99999)
    if err != nil {
        if errors.Is(err, ragnarokSDK.ErrMonsterNotFound) {
            // Handle not found
        }
        // Handle other errors
    }

# JSON Serialization

All public types are JSON-serializable:

    jsonData, err := json.Marshal(monster)
    
    var decoded ragnarokSDK.MonsterInfo
    err = json.Unmarshal(jsonData, &decoded)

# Thread Safety

The SDK is thread-safe for concurrent reads after initialization.
Multiple goroutines can safely call SDK methods simultaneously.

# Performance

Typical performance characteristics:
  - Monster/Item lookup: < 1ms
  - Search operations: < 100ms
  - Matchup analysis: < 5ms
  - Cached operations: < 1ms

# Pure Data Design

The SDK returns ONLY factual data, never recommendations:

  ✓ "Success rate: 85%"
  ✓ "Time to kill: 12.3 seconds"
  ✓ "Drop rate: 0.45 (45%)"
  
  ✗ "This is a good monster to hunt"
  ✗ "You should farm here"
  ✗ "This equipment is better"

Strategic decisions are left to the LLM consumer.
*/
package ragnarokSDK
```

### Step 2: Core Data Types

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// MonsterInfo contains complete monster data.
//
// All stat fields reflect the current FormulaMode (RE or Pre-RE).
// Drop rates are normalized to 0.0-1.0 range.
type MonsterInfo struct {
    // Identity
    ID        int    `json:"id"`          // Monster ID from mob_db
    AegisName string `json:"aegis_name"` // Scripting name (uppercase)
    Name      string `json:"name"`        // Display name
    Level     int    `json:"level"`       // Monster level (1-99)
    
    // Stats
    HP   int `json:"hp"`   // Hit points
    SP   int `json:"sp"`   // Skill points
    ATK  int `json:"atk"`  // Physical attack
    ATK2 int `json:"atk2"` // MATK in Renewal
    DEF  int `json:"def"`  // Physical defense
    MDEF int `json:"mdef"` // Magic defense
    
    // Base Stats
    STR int `json:"str"` // Strength (1-99)
    AGI int `json:"agi"` // Agility (1-99)
    VIT int `json:"vit"` // Vitality (1-99)
    INT int `json:"int"` // Intelligence (1-99)
    DEX int `json:"dex"` // Dexterity (1-99)
    LUK int `json:"luk"` // Luck (1-99)
    
    // Properties
    Element      string `json:"element"`       // "Fire", "Water", "Earth", etc.
    ElementLevel int    `json:"element_level"` // Element level (1-4)
    Race         string `json:"race"`          // "Demon", "Undead", "Dragon", etc.
    Size         string `json:"size"`          // "Small", "Medium", "Large"
    
    // Behavior flags
    IsAggressive bool `json:"is_aggressive"` // Attacks on sight
    CanAssist    bool `json:"can_assist"`    // Helps other monsters
    IsBoss       bool `json:"is_boss"`       // Boss monster
    IsPlant      bool `json:"is_plant"`      // Plant type (immobile)
    
    // Movement
    WalkSpeed   int `json:"walk_speed"`   // Movement speed
    AttackRange int `json:"attack_range"` // Attack range in cells
    ChaseRange  int `json:"chase_range"`  // Chase range in cells
    
    // Rewards
    BaseExp int `json:"base_exp"` // Base experience points
    JobExp  int `json:"job_exp"`  // Job experience points
    
    // Drops (sorted by rate descending)
    Drops []ItemDrop `json:"drops,omitempty"`
}

// ItemDrop represents a monster drop entry.
//
// Rate is normalized to 0.0-1.0 (0.45 = 45% drop rate).
type ItemDrop struct {
    ItemID   int     `json:"item_id"`   // Item ID from item_db
    ItemName string  `json:"item_name"` // Display name
    Rate     float64 `json:"rate"`      // Drop rate 0.0-1.0
    Amount   int     `json:"amount"`    // Stack size dropped
}

// ItemInfo contains complete item data.
//
// Type-specific fields are populated based on item type:
//   - Weapons: Attack, Range, WeaponLevel, SubType
//   - Armor: Defense, ArmorLevel
//   - Cards: Script, EquipLocations
type ItemInfo struct {
    // Identity
    ID        int    `json:"id"`          // Item ID from item_db
    AegisName string `json:"aegis_name"` // Scripting name
    Name      string `json:"name"`        // Display name
    Type      string `json:"type"`        // "Weapon", "Armor", "Card", etc.
    SubType   string `json:"sub_type,omitempty"` // "Dagger", "Sword", "Headgear", etc.
    
    // Stats
    Attack       int `json:"attack,omitempty"`        // Physical attack
    Defense      int `json:"defense,omitempty"`       // Physical defense
    MagicAttack  int `json:"magic_attack,omitempty"`  // MATK (Renewal only)
    Weight       int `json:"weight"`                  // Weight (100 = 10.0)
    AttackRange  int `json:"attack_range,omitempty"`  // Weapon range
    
    // Requirements
    RequiredLevel int      `json:"required_level,omitempty"` // Minimum level
    AllowedJobs   []string `json:"allowed_jobs,omitempty"`   // Empty = all jobs
    AllowedGender string   `json:"allowed_gender,omitempty"` // "Male", "Female", or empty
    
    // Properties
    Slots         int      `json:"slots,omitempty"`    // Card slots
    Refineable    bool     `json:"refineable"`         // Can be refined
    Tradeable     bool     `json:"tradeable"`          // Can be traded
    EquipLocations []string `json:"equip_locations,omitempty"` // Where equipped
    
    // Equipment-specific
    WeaponLevel int `json:"weapon_level,omitempty"` // 1-4 for weapons
    ArmorLevel  int `json:"armor_level,omitempty"`  // 1-2 for armor
    
    // Pricing
    BuyPrice  int `json:"buy_price,omitempty"`  // Buy price in zeny
    SellPrice int `json:"sell_price,omitempty"` // Sell price in zeny
    
    // Bonus script (raw text, not parsed)
    Script string `json:"script,omitempty"`
}

// CharacterInput specifies character state for analysis.
//
// All stat fields are required. Equipment fields are optional but
// improve calculation accuracy.
type CharacterInput struct {
    // Base stats (required)
    BaseLevel int `json:"base_level"` // Base level (1-99)
    JobLevel  int `json:"job_level"`  // Job level (1-50)
    
    // Primary stats (required, 1-99)
    STR int `json:"str"` // Strength
    AGI int `json:"agi"` // Agility
    VIT int `json:"vit"` // Vitality
    INT int `json:"int"` // Intelligence
    DEX int `json:"dex"` // Dexterity
    LUK int `json:"luk"` // Luck
    
    // Job (required)
    JobClass string `json:"job_class"` // "Swordman", "Mage", etc.
    
    // Equipment (optional, by ID)
    WeaponID      int   `json:"weapon_id,omitempty"`
    ArmorID       int   `json:"armor_id,omitempty"`
    ShieldID      int   `json:"shield_id,omitempty"`
    GarmentID     int   `json:"garment_id,omitempty"`
    ShoesID       int   `json:"shoes_id,omitempty"`
    AccessoryIDs  []int `json:"accessory_ids,omitempty"`  // Up to 2
    HeadgearIDs   []int `json:"headgear_ids,omitempty"`   // Upper, Mid, Lower
}

// MatchupResult contains complete combat analysis.
//
// All rates are 0.0-1.0 (0.85 = 85%).
// Time values are in seconds.
type MatchupResult struct {
    // Damage output
    PlayerDamage  DamageRange `json:"player_damage"`  // Damage dealt to monster
    MonsterDamage DamageRange `json:"monster_damage"` // Damage taken from monster
    
    // Hit/flee rates (0.0-1.0)
    HitRate  float64 `json:"hit_rate"`  // Chance to hit monster
    FleeRate float64 `json:"flee_rate"` // Chance to dodge monster
    
    // Combat metrics
    HitsToKill     int     `json:"hits_to_kill"`      // Attacks to kill monster
    HitsUntilDeath int     `json:"hits_until_death"`  // Hits player can survive
    TimeToKill     float64 `json:"time_to_kill"`      // Seconds to kill (including ASPD)
    SuccessRate    float64 `json:"success_rate"`      // Win probability (0.0-1.0)
    
    // Scenario
    Scenario string `json:"scenario"` // "1v1", "1v2", "1v3"
}

// DamageRange represents damage distribution.
type DamageRange struct {
    Min     int     `json:"min"`     // Minimum damage
    Max     int     `json:"max"`     // Maximum damage
    Average float64 `json:"average"` // Average damage
}

// MonsterDropInfo represents a monster that drops an item.
//
// Includes complete monster data and drop details.
type MonsterDropInfo struct {
    Monster    MonsterInfo `json:"monster"`     // Complete monster data
    DropRate   float64     `json:"drop_rate"`   // Drop rate (0.0-1.0)
    DropAmount int         `json:"drop_amount"` // Stack size
    DropRank   int         `json:"drop_rank"`   // Rank in drop table (1 = best)
}

// SuitableMonster represents a farming target.
//
// Includes matchup analysis and efficiency metrics.
type SuitableMonster struct {
    Monster       MonsterInfo   `json:"monster"`        // Complete monster data
    Matchup       MatchupResult `json:"matchup"`        // Combat analysis
    Efficiency    float64       `json:"efficiency"`     // (exp/sec) × success_rate
    ExpPerSecond  float64       `json:"exp_per_second"` // BaseExp / TimeToKill
}
```

### Step 3: Query Types

**File:** `pkg/ragnarokSDK/queries.go`

```go
package ragnarokSDK

// MonsterSearchQuery specifies monster search criteria.
//
// All filters use AND logic (all must match).
// Unspecified filters are ignored.
type MonsterSearchQuery struct {
    // Name filtering (substring, case-insensitive)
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
    Limit  int `json:"limit,omitempty"`  // Max results (0 = no limit)
    Offset int `json:"offset,omitempty"` // Skip results (0-based)
    
    // Sorting
    SortBy    string `json:"sort_by,omitempty"`    // "level", "hp", "base_exp", "job_exp", "name"
    SortOrder string `json:"sort_order,omitempty"` // "asc", "desc"
}

// ItemSearchQuery specifies item search criteria.
//
// All filters use AND logic.
type ItemSearchQuery struct {
    // Name filtering (substring, case-insensitive)
    NameContains string `json:"name_contains,omitempty"`
    
    // Type filtering (exact match)
    Type    string `json:"type,omitempty"`     // "Weapon", "Armor", etc.
    SubType string `json:"sub_type,omitempty"` // "Dagger", "Sword", etc.
    
    // Stat filtering
    MinAttack  int `json:"min_attack,omitempty"`
    MaxAttack  int `json:"max_attack,omitempty"`
    MinDefense int `json:"min_defense,omitempty"`
    MaxDefense int `json:"max_defense,omitempty"`
    MaxWeight  int `json:"max_weight,omitempty"`
    
    // Level filtering
    MaxRequiredLevel int `json:"max_required_level,omitempty"` // Character can equip
    
    // Job filtering
    RequiredJob string `json:"required_job,omitempty"` // Must allow this job
    
    // Property filtering
    MinSlots         int  `json:"min_slots,omitempty"`
    MustBeRefineable bool `json:"must_be_refineable,omitempty"`
    MustBeTradeable  bool `json:"must_be_tradeable,omitempty"`
    
    // Pagination
    Limit  int `json:"limit,omitempty"`
    Offset int `json:"offset,omitempty"`
    
    // Sorting
    SortBy    string `json:"sort_by,omitempty"`    // "attack", "defense", "weight", etc.
    SortOrder string `json:"sort_order,omitempty"` // "asc", "desc"
}

// SuitabilityCriteria specifies filtering for suitable monsters.
//
// Default values are applied if fields are zero.
type SuitabilityCriteria struct {
    // Success filtering
    MinSuccessRate float64 `json:"min_success_rate,omitempty"` // Default: 0.70
    MaxTimeToKill  float64 `json:"max_time_to_kill,omitempty"` // Default: 60.0 seconds
    
    // Level filtering
    LevelMin int `json:"level_min,omitempty"` // Default: char level - 5
    LevelMax int `json:"level_max,omitempty"` // Default: char level + 5
    
    // Result limiting
    MaxResults int `json:"max_results,omitempty"` // Default: 10, Max: 50
    
    // Sorting
    SortBy string `json:"sort_by,omitempty"` // "efficiency", "exp", "success_rate", "time_to_kill"
}
```

---

## Test Coverage Requirements

### Unit Tests

**File:** `pkg/ragnarokSDK/types_test.go`

```go
func TestMonsterInfo_JSONSerialization(t *testing.T) {
    monster := MonsterInfo{
        ID:        1002,
        Name:      "Poring",
        Level:     1,
        HP:        50,
        Element:   "Water",
        IsAggressive: false,
        Drops: []ItemDrop{
            {ItemID: 909, ItemName: "Jellopy", Rate: 0.70, Amount: 1},
        },
    }
    
    // Marshal
    data, err := json.Marshal(monster)
    require.NoError(t, err)
    
    // Unmarshal
    var decoded MonsterInfo
    err = json.Unmarshal(data, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, monster.ID, decoded.ID)
    assert.Equal(t, monster.Name, decoded.Name)
    assert.Len(t, decoded.Drops, 1)
}

// Similar tests for all major types...
```

---

## Definition of Done

- [ ] All types defined in types.go
- [ ] Package documentation in doc.go
- [ ] Query types in queries.go
- [ ] All types JSON-serializable
- [ ] Godoc comments on all types and fields
- [ ] JSON serialization tests pass
- [ ] Example code provided
- [ ] No internal types exposed
- [ ] Backward compatibility plan documented

---

## Common Pitfalls

### Pitfall 1: Missing JSON Tags
**Problem:** Fields don't serialize with correct names  
**Solution:** Add `json:"field_name"` tags to all fields

### Pitfall 2: Exposing Internal Types
**Problem:** Referencing `internal/*` types in public API  
**Solution:** Convert all internal types to public types

### Pitfall 3: Unclear Units
**Problem:** `TimeToKill` - is it seconds? milliseconds?  
**Solution:** Document units in comments

### Pitfall 4: Non-Zero Defaults
**Problem:** Zero values have unclear meaning  
**Solution:** Use pointers for optional bools, document zero behavior

### Pitfall 5: Breaking Changes
**Problem:** Renaming fields breaks existing code  
**Solution:** Add new fields, deprecate old ones

---

## Notes

- This story consolidates all type definitions from previous stories
- Types are the contract between SDK and consumers
- Good documentation prevents support requests
- JSON serialization enables language interop
- Type safety prevents runtime errors
