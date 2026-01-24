# User Story 6.8: Find Suitable Monsters

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.8  
**Status:** Not Started  
**Priority:** Medium (P2)  
**Effort Estimate:** 0.5 days  
**Dependencies:** US-6.1 (SDK Initialization), US-6.2 (Monster Lookup), US-6.3 (Monster Search), US-6.7 (Matchup Analysis)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Dependencies:** [US-6.1](US-6.1-sdk-initialization.md), [US-6.2](US-6.2-monster-lookup-methods.md), [US-6.3](US-6.3-monster-search-methods.md), [US-6.7](US-6.7-matchup-analysis-method.md)

---

## User Story Statement

**As a** SDK consumer  
**I want to** find monsters that my character can fight efficiently  
**So that** I can optimize leveling and farming strategies

---

## Context & Background

This is an advanced feature that combines monster search with matchup analysis to find optimal farming targets. It answers:

1. **What monsters can I defeat?** (success rate filter)
2. **What monsters give good exp?** (exp/sec calculation)
3. **What monsters are nearby my level?** (level range filter)
4. **What monsters should I prioritize?** (efficiency ranking)

**Key Design Considerations:**
- Batch matchup analysis (calculate 20+ matchups efficiently)
- Filter by success rate threshold (e.g., 70%+ win rate)
- Filter by time to kill limit (e.g., max 30 seconds)
- Sort by efficiency metric (exp per second × success rate)
- Limit results to avoid excessive calculations
- Cache results aggressively (this is expensive)

**Efficiency Calculation:**
```
Efficiency = (BaseExp / TimeToKill) × SuccessRate
```

This combines:
- **Exp rate**: How fast you gain experience
- **Success rate**: How reliably you can farm
- Higher efficiency = better farming target

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** FindSuitableMonsters accepts character and criteria
  - Signature: `FindSuitableMonsters(char CharacterInput, criteria SuitabilityCriteria) ([]SuitableMonster, error)`
  - Returns list of suitable monsters sorted by efficiency
  - Performs batch matchup analysis
  
- [ ] **AC2:** SuitabilityCriteria supports filtering options
  - MinSuccessRate: Minimum win probability (0.0-1.0)
  - MaxTimeToKill: Maximum seconds to kill
  - LevelRange: Min/max monster level relative to character
  - MaxResults: Limit number of results (default: 10)
  - SortBy: "efficiency", "exp", "success_rate", "time_to_kill"
  
- [ ] **AC3:** SuitableMonster includes complete information
  - Monster: Complete MonsterInfo
  - Matchup: Complete MatchupResult
  - Efficiency: Calculated efficiency score
  - ExpPerSecond: BaseExp / TimeToKill
  
- [ ] **AC4:** Results sorted by efficiency by default
  - Highest efficiency first (best farming targets)
  - Secondary sort by monster level (easier first)
  - Tertiary sort by monster ID (deterministic)
  
- [ ] **AC5:** Performance optimizations applied
  - Pre-filter monsters before matchup analysis
  - Batch matchup calculations
  - Cache results per character
  - Limit calculations to MaxResults + buffer
  
- [ ] **AC6:** Smart defaults applied
  - MinSuccessRate defaults to 0.70 (70%)
  - MaxTimeToKill defaults to 60.0 seconds
  - LevelRange defaults to character level ±5
  - MaxResults defaults to 10

### Quality Requirements

- [ ] **AC7:** Type-safe, strongly-typed API
  - No `map[string]interface{}` in return types
  - All types JSON-serializable
  
- [ ] **AC8:** Performance requirements
  - Total execution: < 500ms for 20 monsters
  - Cached execution: < 50ms
  - Pre-filtering: < 10ms
  
- [ ] **AC9:** Clear error messages
  - Invalid criteria values identified
  - Excessive MaxResults warnings
  
- [ ] **AC10:** Deterministic results
  - Same inputs always produce same outputs
  - Consistent ordering

---

## Technical Implementation Guide

### Step 1: Define Criteria and Result Types

**File:** `pkg/ragnarokSDK/types.go`

```go
package ragnarokSDK

// SuitabilityCriteria specifies filtering for suitable monsters
type SuitabilityCriteria struct {
    // Success filtering
    MinSuccessRate float64 `json:"min_success_rate,omitempty"` // Default: 0.70
    MaxTimeToKill  float64 `json:"max_time_to_kill,omitempty"` // Default: 60.0 seconds
    
    // Level filtering
    LevelMin int `json:"level_min,omitempty"` // Default: char level - 5
    LevelMax int `json:"level_max,omitempty"` // Default: char level + 5
    
    // Result limiting
    MaxResults int `json:"max_results,omitempty"` // Default: 10
    
    // Sorting
    SortBy string `json:"sort_by,omitempty"` // "efficiency", "exp", "success_rate", "time_to_kill"
}

// SuitableMonster represents a monster suitable for farming
type SuitableMonster struct {
    Monster       MonsterInfo   `json:"monster"`
    Matchup       MatchupResult `json:"matchup"`
    Efficiency    float64       `json:"efficiency"`     // (exp/sec) × success_rate
    ExpPerSecond  float64       `json:"exp_per_second"` // BaseExp / TimeToKill
}
```

### Step 2: Implement Find Suitable Monsters

**File:** `pkg/ragnarokSDK/suitability_api.go`

```go
package ragnarokSDK

import (
    "fmt"
    "sort"
)

// FindSuitableMonsters finds monsters that match suitability criteria
func (sdk *SDK) FindSuitableMonsters(char CharacterInput, criteria SuitabilityCriteria) ([]SuitableMonster, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate character
    if err := validateCharacterInput(char); err != nil {
        return nil, fmt.Errorf("invalid character input: %w", err)
    }
    
    // Validate and apply defaults to criteria
    criteria = applySuitabilityCriteriaDefaults(criteria, char.BaseLevel)
    if err := validateSuitabilityCriteria(criteria); err != nil {
        return nil, fmt.Errorf("invalid criteria: %w", err)
    }
    
    // Check cache
    cacheKey := generateSuitabilityCacheKey(char, criteria)
    if sdk.cache != nil {
        if cached, ok := sdk.cache.Get(cacheKey); ok {
            if results, ok := cached.([]SuitableMonster); ok {
                return results, nil
            }
        }
    }
    
    // Pre-filter monsters by level
    candidates := sdk.preFilterMonsters(criteria)
    
    // Limit candidates to avoid excessive calculations
    maxCandidates := criteria.MaxResults * 3 // Calculate 3x to ensure enough pass filters
    if len(candidates) > maxCandidates {
        candidates = candidates[:maxCandidates]
    }
    
    // Batch analyze matchups
    suitable := []SuitableMonster{}
    for _, monster := range candidates {
        // Analyze matchup
        matchup, err := sdk.AnalyzeMatchup(char, monster.ID)
        if err != nil {
            // Skip monsters that fail analysis
            continue
        }
        
        // Apply filters
        if matchup.SuccessRate < criteria.MinSuccessRate {
            continue
        }
        if matchup.TimeToKill > criteria.MaxTimeToKill {
            continue
        }
        
        // Calculate efficiency
        expPerSecond := float64(monster.BaseExp) / matchup.TimeToKill
        efficiency := expPerSecond * matchup.SuccessRate
        
        suitable = append(suitable, SuitableMonster{
            Monster:      *sdk.convertMonsterToPublic(&monster),
            Matchup:      *matchup,
            Efficiency:   efficiency,
            ExpPerSecond: expPerSecond,
        })
    }
    
    // Sort by criteria
    sortSuitableMonsters(suitable, criteria.SortBy)
    
    // Limit results
    if len(suitable) > criteria.MaxResults {
        suitable = suitable[:criteria.MaxResults]
    }
    
    // Cache results
    if sdk.cache != nil {
        sdk.cache.Set(cacheKey, suitable)
    }
    
    return suitable, nil
}

func applySuitabilityCriteriaDefaults(criteria SuitabilityCriteria, charLevel int) SuitabilityCriteria {
    if criteria.MinSuccessRate == 0 {
        criteria.MinSuccessRate = 0.70
    }
    if criteria.MaxTimeToKill == 0 {
        criteria.MaxTimeToKill = 60.0
    }
    if criteria.LevelMin == 0 {
        criteria.LevelMin = charLevel - 5
        if criteria.LevelMin < 1 {
            criteria.LevelMin = 1
        }
    }
    if criteria.LevelMax == 0 {
        criteria.LevelMax = charLevel + 5
    }
    if criteria.MaxResults == 0 {
        criteria.MaxResults = 10
    }
    if criteria.SortBy == "" {
        criteria.SortBy = "efficiency"
    }
    return criteria
}

func validateSuitabilityCriteria(criteria SuitabilityCriteria) error {
    if criteria.MinSuccessRate < 0.0 || criteria.MinSuccessRate > 1.0 {
        return fmt.Errorf("MinSuccessRate must be 0.0-1.0, got %.2f", criteria.MinSuccessRate)
    }
    if criteria.MaxTimeToKill <= 0 {
        return fmt.Errorf("MaxTimeToKill must be positive, got %.2f", criteria.MaxTimeToKill)
    }
    if criteria.MaxResults <= 0 {
        return fmt.Errorf("MaxResults must be positive, got %d", criteria.MaxResults)
    }
    if criteria.MaxResults > 50 {
        return fmt.Errorf("MaxResults too large (max 50), got %d", criteria.MaxResults)
    }
    
    validSortBy := map[string]bool{
        "efficiency":    true,
        "exp":           true,
        "success_rate":  true,
        "time_to_kill":  true,
    }
    if !validSortBy[criteria.SortBy] {
        return fmt.Errorf("invalid SortBy: %s", criteria.SortBy)
    }
    
    return nil
}

func (sdk *SDK) preFilterMonsters(criteria SuitabilityCriteria) []database.Monster {
    allMonsters := sdk.db.GetAllMonsters()
    filtered := []database.Monster{}
    
    for _, monster := range allMonsters {
        // Filter by level
        if monster.Level < criteria.LevelMin || monster.Level > criteria.LevelMax {
            continue
        }
        
        // Filter out boss monsters (usually not good for farming)
        if monster.Modes.Boss {
            continue
        }
        
        filtered = append(filtered, *monster)
    }
    
    return filtered
}

func sortSuitableMonsters(monsters []SuitableMonster, sortBy string) {
    sort.Slice(monsters, func(i, j int) bool {
        var result bool
        
        switch sortBy {
        case "efficiency":
            result = monsters[i].Efficiency > monsters[j].Efficiency // Descending
        case "exp":
            result = monsters[i].Monster.BaseExp > monsters[j].Monster.BaseExp // Descending
        case "success_rate":
            result = monsters[i].Matchup.SuccessRate > monsters[j].Matchup.SuccessRate // Descending
        case "time_to_kill":
            result = monsters[i].Matchup.TimeToKill < monsters[j].Matchup.TimeToKill // Ascending
        default:
            result = monsters[i].Efficiency > monsters[j].Efficiency
        }
        
        // Secondary sort: monster level ascending (easier monsters first)
        if monsters[i].Efficiency == monsters[j].Efficiency {
            result = monsters[i].Monster.Level < monsters[j].Monster.Level
        }
        
        // Tertiary sort: ID for determinism
        if monsters[i].Monster.Level == monsters[j].Monster.Level {
            result = monsters[i].Monster.ID < monsters[j].Monster.ID
        }
        
        return result
    })
}

func generateSuitabilityCacheKey(char CharacterInput, criteria SuitabilityCriteria) string {
    return fmt.Sprintf("suitable:%d:%d:%d:%d:%d:%d:%d:%d:%s:%.2f:%.2f:%d-%d",
        char.BaseLevel, char.JobLevel,
        char.STR, char.AGI, char.VIT, char.INT, char.DEX, char.LUK,
        char.JobClass,
        criteria.MinSuccessRate, criteria.MaxTimeToKill,
        criteria.LevelMin, criteria.LevelMax)
}
```

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/suitability_api_test.go`

```go
func TestFindSuitableMonsters_Success(t *testing.T) {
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
        WeaponID:  1104, // Falchion
    }
    
    criteria := SuitabilityCriteria{
        MinSuccessRate: 0.70,
        MaxTimeToKill:  30.0,
        MaxResults:     10,
    }
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    assert.NotEmpty(t, results)
    assert.LessOrEqual(t, len(results), 10)
    
    // Verify all results meet criteria
    for _, result := range results {
        assert.GreaterOrEqual(t, result.Matchup.SuccessRate, 0.70)
        assert.LessOrEqual(t, result.Matchup.TimeToKill, 30.0)
        assert.Greater(t, result.Efficiency, 0.0)
    }
}

func TestFindSuitableMonsters_SortedByEfficiency(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    criteria := SuitabilityCriteria{
        MaxResults: 10,
        SortBy:     "efficiency",
    }
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    
    // Verify sorted by efficiency descending
    for i := 1; i < len(results); i++ {
        assert.GreaterOrEqual(t, results[i-1].Efficiency, results[i].Efficiency,
            "Results should be sorted by efficiency descending")
    }
}

func TestFindSuitableMonsters_DefaultCriteria(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    criteria := SuitabilityCriteria{} // Empty, use defaults
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    
    // Verify defaults applied
    for _, result := range results {
        assert.GreaterOrEqual(t, result.Matchup.SuccessRate, 0.70) // Default min success
        assert.LessOrEqual(t, result.Matchup.TimeToKill, 60.0)     // Default max time
    }
    
    assert.LessOrEqual(t, len(results), 10) // Default max results
}

func TestFindSuitableMonsters_InvalidCriteria(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    
    tests := []struct {
        name     string
        criteria SuitabilityCriteria
        errMsg   string
    }{
        {
            name:     "negative success rate",
            criteria: SuitabilityCriteria{MinSuccessRate: -0.1},
            errMsg:   "MinSuccessRate must be 0.0-1.0",
        },
        {
            name:     "success rate over 1.0",
            criteria: SuitabilityCriteria{MinSuccessRate: 1.5},
            errMsg:   "MinSuccessRate must be 0.0-1.0",
        },
        {
            name:     "zero max time",
            criteria: SuitabilityCriteria{MaxTimeToKill: 0},
            errMsg:   "MaxTimeToKill must be positive",
        },
        {
            name:     "too many results",
            criteria: SuitabilityCriteria{MaxResults: 100},
            errMsg:   "MaxResults too large",
        },
        {
            name:     "invalid sort by",
            criteria: SuitabilityCriteria{SortBy: "invalid"},
            errMsg:   "invalid SortBy",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := sdk.FindSuitableMonsters(char, tt.criteria)
            
            require.Error(t, err)
            assert.Contains(t, err.Error(), tt.errMsg)
        })
    }
}

func TestFindSuitableMonsters_LevelFiltering(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    char.BaseLevel = 25
    
    criteria := SuitabilityCriteria{
        LevelMin:   20,
        LevelMax:   30,
        MaxResults: 20,
    }
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    
    // Verify all monsters within level range
    for _, result := range results {
        assert.GreaterOrEqual(t, result.Monster.Level, 20)
        assert.LessOrEqual(t, result.Monster.Level, 30)
    }
}

func TestFindSuitableMonsters_EfficiencyCalculation(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    criteria := SuitabilityCriteria{MaxResults: 5}
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    require.NotEmpty(t, results)
    
    // Verify efficiency calculation
    for _, result := range results {
        expectedExpPerSec := float64(result.Monster.BaseExp) / result.Matchup.TimeToKill
        expectedEfficiency := expectedExpPerSec * result.Matchup.SuccessRate
        
        assert.InDelta(t, expectedExpPerSec, result.ExpPerSecond, 0.01)
        assert.InDelta(t, expectedEfficiency, result.Efficiency, 0.01)
    }
}

func TestFindSuitableMonsters_SortByExp(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := setupTestCharacter()
    criteria := SuitabilityCriteria{
        SortBy:     "exp",
        MaxResults: 10,
    }
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    
    require.NoError(t, err)
    
    // Verify sorted by exp descending
    for i := 1; i < len(results); i++ {
        assert.GreaterOrEqual(t, results[i-1].Monster.BaseExp, results[i].Monster.BaseExp)
    }
}

func BenchmarkFindSuitableMonsters(b *testing.B) {
    sdk := setupTestSDK(b)
    
    char := setupTestCharacter()
    criteria := SuitabilityCriteria{
        MaxResults: 10,
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := sdk.FindSuitableMonsters(char, criteria)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

---

## API Examples

### Example 1: Find Best Farming Targets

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
    
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
        WeaponID:  1104, // Falchion
        ArmorID:   2314, // Chain Mail
    }
    
    criteria := ragnarokSDK.SuitabilityCriteria{
        MinSuccessRate: 0.80,  // 80% win rate
        MaxTimeToKill:  20.0,  // Max 20 seconds per kill
        MaxResults:     5,     // Top 5 targets
    }
    
    results, err := sdk.FindSuitableMonsters(char, criteria)
    if err != nil {
        log.Fatalf("Failed: %v", err)
    }
    
    fmt.Println("Best farming targets:")
    for i, result := range results {
        fmt.Printf("%d. %s (Lv %d)\n", i+1, result.Monster.Name, result.Monster.Level)
        fmt.Printf("   Success: %.1f%%, Time: %.1fs\n",
            result.Matchup.SuccessRate*100,
            result.Matchup.TimeToKill)
        fmt.Printf("   Exp/sec: %.1f, Efficiency: %.1f\n",
            result.ExpPerSecond,
            result.Efficiency)
        fmt.Printf("   Base Exp: %d\n\n", result.Monster.BaseExp)
    }
}
```

**Output:**
```
Best farming targets:
1. Drops (Lv 3)
   Success: 98.5%, Time: 3.2s
   Exp/sec: 12.5, Efficiency: 12.3
   Base Exp: 40

2. Poring (Lv 1)
   Success: 99.8%, Time: 2.8s
   Exp/sec: 10.7, Efficiency: 10.7
   Base Exp: 30

3. Fabre (Lv 2)
   Success: 97.2%, Time: 3.5s
   Exp/sec: 10.0, Efficiency: 9.7
   Base Exp: 35
```

### Example 2: Find Safe Farming (High Success Rate)

```go
criteria := ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.95,  // 95%+ win rate (very safe)
    MaxTimeToKill:  30.0,
    MaxResults:     10,
}

results, err := sdk.FindSuitableMonsters(char, criteria)
```

### Example 3: Find Fast Kills

```go
criteria := ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.70,
    MaxTimeToKill:  10.0,  // Max 10 seconds (fast kills)
    SortBy:         "time_to_kill",
    MaxResults:     10,
}

results, err := sdk.FindSuitableMonsters(char, criteria)
```

### Example 4: Find High Exp Monsters

```go
criteria := ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.60,  // Lower threshold
    MaxTimeToKill:  60.0,
    SortBy:         "exp",  // Sort by base exp
    MaxResults:     10,
}

results, err := sdk.FindSuitableMonsters(char, criteria)
```

### Example 5: Filter by Level Range

```go
criteria := ragnarokSDK.SuitabilityCriteria{
    LevelMin:   char.BaseLevel - 3,  // Within 3 levels
    LevelMax:   char.BaseLevel + 3,
    MaxResults: 10,
}

results, err := sdk.FindSuitableMonsters(char, criteria)
```

---

## Definition of Done

- [ ] FindSuitableMonsters method implemented
- [ ] SuitabilityCriteria and SuitableMonster structs complete
- [ ] Batch matchup analysis working
- [ ] Pre-filtering by level working
- [ ] Efficiency calculation correct
- [ ] Sorting by all options working
- [ ] Default values applied correctly
- [ ] Unit tests written and passing (95%+ coverage)
- [ ] Performance tests showing < 500ms for 20 monsters
- [ ] Caching working correctly
- [ ] Edge cases tested (no suitable monsters, invalid criteria)
- [ ] Documentation complete with examples

---

## Common Pitfalls

### Pitfall 1: Not Pre-Filtering Monsters
**Problem:** Calculating matchups for 5000+ monsters is too slow  
**Solution:** Pre-filter by level and boss status before matchup analysis

### Pitfall 2: Incorrect Efficiency Calculation
**Problem:** Using wrong formula for efficiency  
**Solution:** `(BaseExp / TimeToKill) × SuccessRate`

### Pitfall 3: No Result Limit
**Problem:** Calculating too many matchups wastes time  
**Solution:** Limit to MaxResults × 3 candidates, then filter

### Pitfall 4: Not Filtering Boss Monsters
**Problem:** Including boss monsters in farming recommendations  
**Solution:** Exclude monsters with Boss flag by default

### Pitfall 5: Ignoring Cache
**Problem:** Recalculating same character repeatedly  
**Solution:** Cache results per character state

### Pitfall 6: Non-Deterministic Sorting
**Problem:** Results change order on repeated calls  
**Solution:** Use tertiary sort by monster ID

### Pitfall 7: Invalid Default Level Range
**Problem:** Level 1 character gets LevelMin = -4  
**Solution:** Clamp LevelMin to minimum 1

---

## Notes

- This is a convenience method built on top of US-6.3 and US-6.7
- Performance is critical - batch operations and caching essential
- Efficiency metric balances exp gain with safety
- Results are pure data - no "recommendations", just sorted facts
- LLM consumer can apply additional logic on top of results
