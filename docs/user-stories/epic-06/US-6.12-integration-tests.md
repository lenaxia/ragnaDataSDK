# User Story 6.12: Integration Tests

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.12  
**Status:** ✅ Complete  
**Priority:** High (P1)  
**Effort Estimate:** 0.5 days  
**Actual Effort:** 0.5 days  
**Dependencies:** All US-6.1 through US-6.11 (complete SDK)  
**Implementation:** [Summary Document](../../implementation-summaries/US-6.12-integration-tests-summary.md)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)
- **Go Testing:** [Testing Package](https://pkg.go.dev/testing)

---

## User Story Statement

**As a** SDK developer  
**I want to** comprehensive integration tests  
**So that** I can verify all components work together correctly

---

## Context & Background

Integration tests verify the SDK as a whole, not individual units. They test:

1. **End-to-end workflows:** Complete use cases from start to finish
2. **Component interaction:** Database + Calculator + Search + Cache working together
3. **Real data:** Using actual rAthena database files
4. **Error scenarios:** Invalid inputs, missing data, edge cases
5. **Performance:** Response times meet requirements

**Difference from Unit Tests:**
- **Unit tests:** Test individual functions in isolation
- **Integration tests:** Test complete workflows with real data

**Test Categories:**
- Initialization and configuration
- Lookup workflows (monster, item)
- Search workflows (monsters, items, drops)
- Matchup analysis workflows
- Suitable monster finding
- Caching behavior
- Error handling end-to-end

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** Full workflow tests for each major feature
  - SDK initialization → lookup → search → analysis
  - Item hunt workflow (item → droppers → matchup)
  - Leveling workflow (find suitable → analyze → verify)
  
- [ ] **AC2:** Tests use real rAthena database
  - Test fixtures from actual mob_db.yml, item_db.yml
  - Representative data covering common use cases
  
- [ ] **AC3:** Error scenario tests
  - Invalid configuration
  - Missing monsters/items
  - Invalid character inputs
  - Database loading failures
  
- [ ] **AC4:** Performance validation tests
  - Verify response times meet requirements
  - Benchmark critical paths
  - Verify caching improves performance
  
- [ ] **AC5:** Caching behavior tests
  - Verify cache hits
  - Verify cache misses
  - Verify cache invalidation
  
- [ ] **AC6:** FormulaMode tests
  - Verify RE and Pre-RE return different results
  - Verify mode switching works correctly

### Quality Requirements

- [ ] **AC7:** Tests are deterministic
  - Same inputs always produce same outputs
  - No flaky tests
  - No race conditions
  
- [ ] **AC8:** Tests are maintainable
  - Clear test names
  - Reusable test helpers
  - Well-documented test scenarios
  
- [ ] **AC9:** Fast execution
  - Integration test suite completes in < 5 seconds
  - Can be run frequently during development
  
- [ ] **AC10:** CI/CD friendly
  - Tests run without external dependencies
  - Test fixtures included in repository
  - Can run in isolated environment

---

## Technical Implementation Guide

### Test File Organization

```
test/
├── integration/
│   ├── sdk_init_test.go          # Initialization tests
│   ├── lookup_workflow_test.go   # Lookup workflows
│   ├── search_workflow_test.go   # Search workflows
│   ├── matchup_workflow_test.go  # Analysis workflows
│   ├── item_hunt_workflow_test.go # Complete item hunting
│   ├── caching_test.go           # Cache behavior
│   └── error_scenarios_test.go   # Error handling
├── fixtures/
│   ├── re/                       # Renewal test data
│   │   ├── mob_db.yml
│   │   └── item_db.yml
│   └── pre-re/                   # Pre-Renewal test data
│       ├── mob_db.yml
│       └── item_db.yml
└── helpers.go                    # Shared test utilities
```

### Integration Test Examples

**File:** `test/integration/item_hunt_workflow_test.go`

```go
package integration_test

import (
    "testing"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestItemHuntWorkflow_Jellopy(t *testing.T) {
    // This tests the complete item hunting workflow:
    // 1. User wants to farm Jellopy
    // 2. Find monsters that drop Jellopy
    // 3. Analyze matchup for each monster
    // 4. Find best farming target
    
    sdk := setupIntegrationSDK(t)
    defer sdk.Close()
    
    // Step 1: Find monsters dropping Jellopy
    droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10)
    require.NoError(t, err, "Should find Jellopy droppers")
    require.NotEmpty(t, droppers, "Jellopy should have droppers with 10%+ rate")
    
    // Verify drop data
    for _, dropper := range droppers {
        assert.GreaterOrEqual(t, dropper.DropRate, 0.10, "All droppers should meet min rate")
        assert.NotEmpty(t, dropper.Monster.Name)
        assert.Greater(t, dropper.Monster.Level, 0)
    }
    
    // Step 2: Analyze matchup for best dropper
    bestDropper := droppers[0] // Highest rate
    
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 10,
        JobLevel:  5,
        STR: 20, AGI: 15, VIT: 15,
        INT: 1,  DEX: 15, LUK: 1,
        JobClass: "Novice",
    }
    
    matchup, err := sdk.AnalyzeMatchup(char, bestDropper.Monster.ID)
    require.NoError(t, err, "Should successfully analyze matchup")
    
    // Verify matchup results
    assert.Greater(t, matchup.SuccessRate, 0.0, "Should have positive success rate")
    assert.Greater(t, matchup.TimeToKill, 0.0, "Should have positive time to kill")
    assert.Greater(t, matchup.PlayerDamage.Average, 0.0, "Should deal damage")
    
    // Step 3: Calculate farming efficiency
    expPerSecond := float64(bestDropper.Monster.BaseExp) / matchup.TimeToKill
    efficiency := expPerSecond * matchup.SuccessRate
    
    assert.Greater(t, efficiency, 0.0, "Should have positive efficiency")
    
    t.Logf("Best Jellopy dropper: %s", bestDropper.Monster.Name)
    t.Logf("  Drop rate: %.1f%%", bestDropper.DropRate*100)
    t.Logf("  Success rate: %.1f%%", matchup.SuccessRate*100)
    t.Logf("  Time to kill: %.1fs", matchup.TimeToKill)
    t.Logf("  Efficiency: %.1f exp/sec", efficiency)
}

func TestLevelingWorkflow_FindSuitableMonsters(t *testing.T) {
    // This tests the leveling workflow:
    // 1. Character at level 25 wants to level
    // 2. Find suitable monsters
    // 3. Verify all results are viable
    
    sdk := setupIntegrationSDK(t)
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
    
    // Find suitable monsters
    suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
        MinSuccessRate: 0.75,
        MaxTimeToKill:  30.0,
        MaxResults:     10,
    })
    
    require.NoError(t, err, "Should find suitable monsters")
    require.NotEmpty(t, suitable, "Should have at least one suitable monster")
    
    // Verify all results meet criteria
    for _, s := range suitable {
        assert.GreaterOrEqual(t, s.Matchup.SuccessRate, 0.75,
            "Monster %s success rate %.2f below threshold", s.Monster.Name, s.Matchup.SuccessRate)
        assert.LessOrEqual(t, s.Matchup.TimeToKill, 30.0,
            "Monster %s time to kill %.2f above threshold", s.Monster.Name, s.Matchup.TimeToKill)
        assert.Greater(t, s.Efficiency, 0.0, "Should have positive efficiency")
    }
    
    // Verify sorted by efficiency
    for i := 1; i < len(suitable); i++ {
        assert.GreaterOrEqual(t, suitable[i-1].Efficiency, suitable[i].Efficiency,
            "Results should be sorted by efficiency descending")
    }
    
    // Log top 3 for manual verification
    for i := 0; i < min(3, len(suitable)); i++ {
        s := suitable[i]
        t.Logf("Rank %d: %s (Lv %d)", i+1, s.Monster.Name, s.Monster.Level)
        t.Logf("  Efficiency: %.1f", s.Efficiency)
        t.Logf("  Success: %.1f%%, TTK: %.1fs", s.Matchup.SuccessRate*100, s.Matchup.TimeToKill)
    }
}

func TestEquipmentUpgradeWorkflow(t *testing.T) {
    // This tests equipment upgrade workflow:
    // 1. Search for weapon upgrades
    // 2. Verify character can equip them
    // 3. Compare matchup with current vs new weapon
    
    sdk := setupIntegrationSDK(t)
    defer sdk.Close()
    
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
        WeaponID:  1201, // Knife (current weapon)
    }
    
    // Search for weapon upgrades
    weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
        Type:             "Weapon",
        SubType:          "Sword",
        MinAttack:        char.GetCurrentWeaponAttack() + 10, // At least 10 ATK more
        MaxRequiredLevel: char.BaseLevel,
        RequiredJob:      "Swordman",
        SortBy:           "attack",
        SortOrder:        "desc",
        Limit:            5,
    })
    
    require.NoError(t, err, "Should find weapon upgrades")
    
    if len(weapons) == 0 {
        t.Skip("No weapon upgrades available in test data")
    }
    
    // Analyze matchup with current weapon
    targetMonster := 1002 // Poring
    currentMatchup, err := sdk.AnalyzeMatchup(char, targetMonster)
    require.NoError(t, err)
    
    // Analyze matchup with upgrade
    charWithUpgrade := char
    charWithUpgrade.WeaponID = weapons[0].ID
    
    upgradeMatchup, err := sdk.AnalyzeMatchup(charWithUpgrade, targetMonster)
    require.NoError(t, err)
    
    // Verify upgrade improves performance
    assert.Greater(t, upgradeMatchup.PlayerDamage.Average, currentMatchup.PlayerDamage.Average,
        "Upgraded weapon should deal more damage")
    assert.LessOrEqual(t, upgradeMatchup.TimeToKill, currentMatchup.TimeToKill,
        "Upgraded weapon should reduce time to kill")
    
    t.Logf("Current weapon: %s (ATK %d)", getCurrentWeaponName(char.WeaponID), getCurrentWeaponAttack())
    t.Logf("  Damage: %.0f, TTK: %.1fs", currentMatchup.PlayerDamage.Average, currentMatchup.TimeToKill)
    t.Logf("Upgrade: %s (ATK %d)", weapons[0].Name, weapons[0].Attack)
    t.Logf("  Damage: %.0f, TTK: %.1fs", upgradeMatchup.PlayerDamage.Average, upgradeMatchup.TimeToKill)
}

func TestCachingBehavior(t *testing.T) {
    // Verify caching improves performance
    
    sdk := setupIntegrationSDKWithCache(t)
    defer sdk.Close()
    
    char := setupTestCharacter()
    monsterID := 1002
    
    // First call (cache miss)
    start1 := time.Now()
    result1, err := sdk.AnalyzeMatchup(char, monsterID)
    duration1 := time.Since(start1)
    require.NoError(t, err)
    
    // Second call (cache hit)
    start2 := time.Now()
    result2, err := sdk.AnalyzeMatchup(char, monsterID)
    duration2 := time.Since(start2)
    require.NoError(t, err)
    
    // Results should be identical
    assert.Equal(t, result1.SuccessRate, result2.SuccessRate)
    assert.Equal(t, result1.TimeToKill, result2.TimeToKill)
    
    // Second call should be faster
    assert.Less(t, duration2, duration1,
        "Cached call (%v) should be faster than uncached (%v)", duration2, duration1)
    
    t.Logf("Uncached: %v, Cached: %v (%.1fx speedup)",
        duration1, duration2, float64(duration1)/float64(duration2))
}

func TestFormulaModeComparison(t *testing.T) {
    // Verify RE and Pre-RE produce different results
    
    sdkRE := setupIntegrationSDKWithMode(t, "re")
    defer sdkRE.Close()
    
    sdkPreRE := setupIntegrationSDKWithMode(t, "pre-re")
    defer sdkPreRE.Close()
    
    char := setupTestCharacter()
    monsterID := 1002
    
    resultRE, err := sdkRE.AnalyzeMatchup(char, monsterID)
    require.NoError(t, err)
    
    resultPreRE, err := sdkPreRE.AnalyzeMatchup(char, monsterID)
    require.NoError(t, err)
    
    // Results should differ (exact differences depend on formulas)
    // We just verify they're not identical
    differentDamage := resultRE.PlayerDamage.Average != resultPreRE.PlayerDamage.Average
    differentTTK := resultRE.TimeToKill != resultPreRE.TimeToKill
    
    assert.True(t, differentDamage || differentTTK,
        "RE and Pre-RE should produce different results")
    
    t.Logf("Renewal: Damage=%.0f, TTK=%.1fs",
        resultRE.PlayerDamage.Average, resultRE.TimeToKill)
    t.Logf("Pre-Renewal: Damage=%.0f, TTK=%.1fs",
        resultPreRE.PlayerDamage.Average, resultPreRE.TimeToKill)
}

func TestErrorScenarios(t *testing.T) {
    tests := []struct {
        name string
        test func(t *testing.T)
    }{
        {"InvalidConfig", testInvalidConfig},
        {"MonsterNotFound", testMonsterNotFound},
        {"InvalidCharacter", testInvalidCharacter},
        {"EmptyDatabase", testEmptyDatabase},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, tt.test)
    }
}

func testInvalidConfig(t *testing.T) {
    _, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "",
        Mode:          "invalid",
    })
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "invalid")
}

// Additional helper functions...
```

---

## Test Coverage Requirements

### Integration Test Metrics

- [ ] All major workflows tested
- [ ] At least 1 full end-to-end test per API method
- [ ] Error scenarios covered
- [ ] Performance validated
- [ ] Caching behavior verified
- [ ] FormulaMode switching tested

---

## Definition of Done

- [ ] Integration test suite complete
- [ ] All workflows tested end-to-end
- [ ] Tests use real rAthena fixtures
- [ ] Error scenarios tested
- [ ] Performance tests pass
- [ ] Caching tests pass
- [ ] FormulaMode tests pass
- [ ] Tests run in < 5 seconds
- [ ] Tests are deterministic
- [ ] CI/CD integration working

---

## Common Pitfalls

### Pitfall 1: Tests Depend on External Data
**Problem:** Tests fail without specific rAthena installation  
**Solution:** Include test fixtures in repository

### Pitfall 2: Flaky Tests
**Problem:** Tests pass/fail randomly  
**Solution:** Use deterministic test data, avoid time-based assertions

### Pitfall 3: Slow Tests
**Problem:** Integration tests take minutes to run  
**Solution:** Use small fixture datasets, optimize test setup

### Pitfall 4: Not Testing Real Workflows
**Problem:** Testing individual APIs, not complete use cases  
**Solution:** Write tests from user perspective

### Pitfall 5: Missing Error Scenarios
**Problem:** Only testing happy paths  
**Solution:** Explicitly test error conditions

---

## Notes

- Integration tests complement unit tests
- Focus on real user workflows
- Use test fixtures for repeatability
- Keep tests fast for frequent execution
- These tests are the final quality gate before release
