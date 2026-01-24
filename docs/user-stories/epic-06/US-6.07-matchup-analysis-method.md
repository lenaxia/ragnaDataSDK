# User Story 6.7: Matchup Analysis Method

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.7  
**Status:** Not Started  
**Priority:** Critical (P0)  
**Effort Estimate:** 1 day  
**Dependencies:** US-6.1 (SDK Initialization), US-6.2 (Monster Lookup), US-6.4 (Item Lookup), Epic 3 (Calculator)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Calculator LLD:** [Combat Calculator](../../design/2026-01-22_09_lld_calculator.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md), [US-6.2](US-6.2-monster-lookup-methods.md), [US-6.4](US-6.4-item-lookup-methods.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** analyze combat matchup between a character and a monster  
**So that** I can determine if the character can defeat the monster safely

---

## Context & Background

Matchup analysis is the core combat calculation feature. It answers critical questions:

1. **Can my character defeat this monster?** (success rate)
2. **How long will it take?** (time to kill)
3. **How much damage will I deal?** (min/max/average)
4. **How much damage will I take?** (survival analysis)
5. **What are my hit/flee rates?** (accuracy metrics)

**Key Design Considerations:**
- FormulaMode determines calculation formulas (RE vs Pre-RE)
- Character input must include stats, level, and equipment
- Equipment bonuses must be applied to character stats
- Results must be pure data (no recommendations)
- Caching significantly improves performance
- Support 1v1, 1v2, and 1v3 scenarios

**Formula Dependencies:**
- ATK calculation (from formulas package)
- HIT/FLEE calculation (from formulas package)
- Damage calculation (from calculator package)
- Element/size/race modifiers (from calculator package)

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** AnalyzeMatchup accepts character and monster inputs
  - Signature: `AnalyzeMatchup(char CharacterInput, monsterID int) (*MatchupResult, error)`
  - Returns complete MatchupResult struct
  - Returns error if monster not found or invalid input
  
- [ ] **AC2:** CharacterInput includes all required fields
  - Base stats: BaseLevel, JobLevel, STR, AGI, VIT, INT, DEX, LUK
  - Job: JobClass (for job-specific bonuses)
  - Equipment: WeaponID, ArmorID, AccessoryIDs, etc.
  - Consumables: Food buffs, blessing buffs (optional)
  
- [ ] **AC3:** MatchupResult includes comprehensive data
  - PlayerDamage: DamageRange (min, max, average)
  - MonsterDamage: DamageRange
  - HitRate: Player's chance to hit (0.0-1.0)
  - FleeRate: Player's chance to dodge (0.0-1.0)
  - TimeToKill: Seconds to kill monster
  - SuccessRate: Probability of winning without dying (0.0-1.0)
  - HitsToKill: Number of attacks needed
  - HitsToTake: Number of hits player can survive
  
- [ ] **AC4:** FormulaMode respected in calculations
  - RE mode uses Renewal formulas
  - Pre-RE mode uses Pre-Renewal formulas
  - Results differ appropriately between modes
  
- [ ] **AC5:** Equipment bonuses applied correctly
  - Weapon ATK added to character ATK
  - Armor DEF added to character DEF
  - Bonus scripts parsed for stat bonuses (where possible)
  - Element/race/size bonuses from cards/equipment
  
- [ ] **AC6:** Multi-monster scenarios supported
  - 1v1: Single monster matchup
  - 1v2: Two monsters (monster + assist)
  - 1v3: Three monsters (monster + 2 assists)

### Quality Requirements

- [ ] **AC7:** Type-safe, strongly-typed API
  - No `map[string]interface{}` in return types
  - CharacterInput and MatchupResult are JSON-serializable
  
- [ ] **AC8:** Clear error messages
  - Errors specify which validation failed
  - Invalid equipment IDs identified
  
- [ ] **AC9:** Performance requirements
  - Single matchup: < 5ms
  - Cached matchup: < 1ms
  - Batch matchups: < 100ms for 20 monsters
  
- [ ] **AC10:** Formula accuracy
  - Calculations match official RO formulas (±5% tolerance)
  - Validated against iROwiki examples

---

## Technical Implementation Guide

### Step 1: Define Input/Output Types

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// CharacterInput specifies character state for matchup analysis
type CharacterInput struct {
    // Base stats
    BaseLevel int `json:"base_level"`
    JobLevel  int `json:"job_level"`
    
    // Primary stats
    STR int `json:"str"`
    AGI int `json:"agi"`
    VIT int `json:"vit"`
    INT int `json:"int"`
    DEX int `json:"dex"`
    LUK int `json:"luk"`
    
    // Job
    JobClass string `json:"job_class"` // "Swordman", "Mage", etc.
    
    // Equipment (by ID)
    WeaponID      int   `json:"weapon_id,omitempty"`
    ArmorID       int   `json:"armor_id,omitempty"`
    ShieldID      int   `json:"shield_id,omitempty"`
    GarmentID     int   `json:"garment_id,omitempty"`
    ShoesID       int   `json:"shoes_id,omitempty"`
    AccessoryIDs  []int `json:"accessory_ids,omitempty"` // Up to 2
    HeadgearIDs   []int `json:"headgear_ids,omitempty"`  // Upper, Mid, Lower
}

// MatchupResult contains complete combat analysis
type MatchupResult struct {
    // Damage output
    PlayerDamage  DamageRange `json:"player_damage"`
    MonsterDamage DamageRange `json:"monster_damage"`
    
    // Hit/flee rates
    HitRate  float64 `json:"hit_rate"`  // 0.0-1.0
    FleeRate float64 `json:"flee_rate"` // 0.0-1.0
    
    // Combat metrics
    HitsToKill     int     `json:"hits_to_kill"`
    HitsUntilDeath int     `json:"hits_until_death"`
    TimeToKill     float64 `json:"time_to_kill"`     // seconds
    SuccessRate    float64 `json:"success_rate"`     // 0.0-1.0
    
    // Multi-monster scenarios
    Scenario string  `json:"scenario"` // "1v1", "1v2", "1v3"
}

// DamageRange represents damage distribution
type DamageRange struct {
    Min     int     `json:"min"`
    Max     int     `json:"max"`
    Average float64 `json:"average"`
}
```

### Step 2: Implement Matchup Analysis

**File:** `pkg/ragnarokSDK/matchup_api.go`

```go
package ragnarokSDK

import (
    "fmt"
    
    "github.com/lenaxia/goKoreCalcSDK/internal/calculator"
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// AnalyzeMatchup performs combat analysis between character and monster
func (sdk *SDK) AnalyzeMatchup(char CharacterInput, monsterID int) (*MatchupResult, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate character input
    if err := validateCharacterInput(char); err != nil {
        return nil, fmt.Errorf("invalid character input: %w", err)
    }
    
    // Get monster data
    monster, err := sdk.db.GetMonsterByID(monsterID)
    if err != nil {
        if errors.Is(err, database.ErrNotFound) {
            return nil, fmt.Errorf("%w: monster ID %d", ErrMonsterNotFound, monsterID)
        }
        return nil, fmt.Errorf("failed to get monster: %w", err)
    }
    
    // Check cache
    if sdk.cache != nil {
        cacheKey := generateMatchupCacheKey(char, monsterID)
        if cached, ok := sdk.cache.Get(cacheKey); ok {
            if result, ok := cached.(*MatchupResult); ok {
                return result, nil
            }
        }
    }
    
    // Load equipment
    equipment, err := sdk.loadEquipment(char)
    if err != nil {
        return nil, fmt.Errorf("failed to load equipment: %w", err)
    }
    
    // Convert to calculator inputs
    calcInput := calculator.CharacterInput{
        BaseLevel: char.BaseLevel,
        JobLevel:  char.JobLevel,
        STR:       char.STR,
        AGI:       char.AGI,
        VIT:       char.VIT,
        INT:       char.INT,
        DEX:       char.DEX,
        LUK:       char.LUK,
        JobClass:  char.JobClass,
        Equipment: equipment,
    }
    
    // Perform calculation
    result, err := sdk.calculator.AnalyzeMatchup(calcInput, monster, sdk.config.Mode)
    if err != nil {
        return nil, fmt.Errorf("calculation failed: %w", err)
    }
    
    // Convert to public result
    publicResult := convertToPublicMatchupResult(result)
    
    // Cache result
    if sdk.cache != nil {
        cacheKey := generateMatchupCacheKey(char, monsterID)
        sdk.cache.Set(cacheKey, publicResult)
    }
    
    return publicResult, nil
}

func validateCharacterInput(char CharacterInput) error {
    if char.BaseLevel < 1 || char.BaseLevel > 99 {
        return fmt.Errorf("BaseLevel must be 1-99, got %d", char.BaseLevel)
    }
    if char.JobLevel < 1 || char.JobLevel > 50 {
        return fmt.Errorf("JobLevel must be 1-50, got %d", char.JobLevel)
    }
    if char.STR < 1 || char.STR > 99 {
        return fmt.Errorf("STR must be 1-99, got %d", char.STR)
    }
    // Similar validations for other stats...
    
    if char.JobClass == "" {
        return fmt.Errorf("JobClass cannot be empty")
    }
    
    return nil
}

func (sdk *SDK) loadEquipment(char CharacterInput) (*calculator.Equipment, error) {
    equipment := &calculator.Equipment{}
    
    // Load weapon
    if char.WeaponID > 0 {
        weapon, err := sdk.db.GetItemByID(char.WeaponID)
        if err != nil {
            return nil, fmt.Errorf("invalid weapon ID %d: %w", char.WeaponID, err)
        }
        equipment.Weapon = weapon
    }
    
    // Load armor
    if char.ArmorID > 0 {
        armor, err := sdk.db.GetItemByID(char.ArmorID)
        if err != nil {
            return nil, fmt.Errorf("invalid armor ID %d: %w", char.ArmorID, err)
        }
        equipment.Armor = armor
    }
    
    // Load other equipment pieces...
    
    return equipment, nil
}

func convertToPublicMatchupResult(internal *calculator.MatchupResult) *MatchupResult {
    return &MatchupResult{
        PlayerDamage: DamageRange{
            Min:     internal.PlayerDamage.Min,
            Max:     internal.PlayerDamage.Max,
            Average: internal.PlayerDamage.Average,
        },
        MonsterDamage: DamageRange{
            Min:     internal.MonsterDamage.Min,
            Max:     internal.MonsterDamage.Max,
            Average: internal.MonsterDamage.Average,
        },
        HitRate:        internal.HitRate,
        FleeRate:       internal.FleeRate,
        HitsToKill:     internal.HitsToKill,
        HitsUntilDeath: internal.HitsUntilDeath,
        TimeToKill:     internal.TimeToKill,
        SuccessRate:    internal.SuccessRate,
        Scenario:       "1v1",
    }
}

func generateMatchupCacheKey(char CharacterInput, monsterID int) string {
    return fmt.Sprintf("matchup:%d:%d:%d:%d:%d:%d:%d:%d:%s:%d",
        char.BaseLevel, char.JobLevel,
        char.STR, char.AGI, char.VIT, char.INT, char.DEX, char.LUK,
        char.JobClass, monsterID)
}
```

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/matchup_api_test.go`

```go
func TestAnalyzeMatchup_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR:       35,
        AGI:       20,
        VIT:       25,
        INT:       1,
        DEX:       25,
        LUK:       1,
        JobClass:  "Swordman",
        WeaponID:  1201, // Knife
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002) // Poring
    
    require.NoError(t, err)
    assert.Greater(t, result.PlayerDamage.Average, 0.0)
    assert.Greater(t, result.HitRate, 0.0)
    assert.Less(t, result.TimeToKill, 60.0)
    assert.Greater(t, result.SuccessRate, 0.0)
}

func TestAnalyzeMatchup_InvalidCharacter(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := CharacterInput{
        BaseLevel: 0, // Invalid
        STR:       1,
    }
    
    _, err := sdk.AnalyzeMatchup(char, 1002)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "BaseLevel")
}

func TestAnalyzeMatchup_MonsterNotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    
    _, err := sdk.AnalyzeMatchup(char, 99999)
    
    require.Error(t, err)
    assert.ErrorIs(t, err, ErrMonsterNotFound)
}

// More tests: equipment loading, damage calculation, hit rates, etc.
```

---

## API Examples

### Example 1: Basic Matchup

```go
char := ragnarokSDK.CharacterInput{
    BaseLevel: 25,
    JobLevel:  15,
    STR: 35, AGI: 20, VIT: 25,
    INT: 1,  DEX: 25, LUK: 1,
    JobClass:  "Swordman",
    WeaponID:  1104, // Falchion
    ArmorID:   2314, // Chain Mail
}

result, err := sdk.AnalyzeMatchup(char, 1002) // Poring

fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
fmt.Printf("Damage: %d-%d (avg: %.0f)\n",
    result.PlayerDamage.Min,
    result.PlayerDamage.Max,
    result.PlayerDamage.Average)
```

---

## Definition of Done

- [ ] AnalyzeMatchup method implemented
- [ ] CharacterInput and MatchupResult structs complete
- [ ] Equipment loading working
- [ ] Calculator integration complete
- [ ] Unit tests passing (95%+ coverage)
- [ ] Performance tests showing < 5ms calculation
- [ ] Formula accuracy validated (±5%)
- [ ] Caching working
- [ ] Documentation complete with examples

---

## Common Pitfalls

### Pitfall 1: Not Applying Equipment Bonuses
**Problem:** Character stats don't include weapon/armor bonuses  
**Solution:** Load and apply all equipment bonuses before calculation

### Pitfall 2: Formula Mode Mismatch
**Problem:** Using RE formulas in Pre-RE mode  
**Solution:** Pass FormulaMode to calculator explicitly

### Pitfall 3: Invalid Equipment IDs
**Problem:** Crashes when equipment doesn't exist  
**Solution:** Validate all equipment IDs before calculation

### Pitfall 4: Cache Key Collisions
**Problem:** Different characters get same cached result  
**Solution:** Include all character stats in cache key

### Pitfall 5: Stat Validation Missing
**Problem:** Invalid character stats cause calculation errors  
**Solution:** Validate all stats before calculation

---

## Notes

- This is the most complex API method in Epic 6
- Depends heavily on Epic 3 (Calculator) implementation
- Performance critical - caching is essential
- Formula accuracy must be validated against official RO
