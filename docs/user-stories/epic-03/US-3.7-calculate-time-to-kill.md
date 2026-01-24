# User Story 3.7: Calculate Time-to-Kill

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.7  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Previous Stories:** US-3.1 (Player Stats), US-3.2 (Monster Stats), US-3.3 (Player Damage), US-3.5 (Hit Rates), US-3.6 (Crit Rate)

---

## User Story

**As a** SDK user  
**I want to** know how long it takes to kill a monster  
**So that** I can estimate farming efficiency and compare hunting locations

---

## Context & Background

Time-to-kill (TTK) is a key metric for evaluating farming efficiency. It combines:
1. **Damage per hit**: How much damage each attack deals
2. **Hit rate**: Probability of landing attacks (misses increase TTK)
3. **Critical hits**: Occasional burst damage (reduces TTK)
4. **Attack speed**: How fast the player attacks (ASPD)
5. **Monster HP**: Total damage needed

### Time-to-Kill Formula

```
Step 1: Calculate effective damage per hit
  Base DPS = NormalDamage * (1 - CritRate) + CritDamage * CritRate
  
Step 2: Calculate hits needed
  TheoreticalHits = ceil(MonsterHP / EffectiveDamage)
  
Step 3: Account for misses
  ActualHits = TheoreticalHits / HitRate
  
Step 4: Calculate time
  TimePerHit = 1 / ASPD
  TimeToKill = ActualHits * TimePerHit
```

### Example Calculations

**Level 25 Swordman vs Poring**
- Effective Damage: 81 (mostly normal, 1% crit)
- Monster HP: 50
- Hits needed: ceil(50 / 81) = 1 hit
- Hit rate: 95%
- Actual hits: 1 / 0.95 = 1.05 attempts
- ASPD: 2.5 attacks/sec
- Time per hit: 0.4 sec
- **TTK: 1.05 * 0.4 = 0.42 seconds (~0.5s)**

**Level 25 Swordman vs Orc Warrior**
- Effective Damage: 61
- Monster HP: 1434
- Hits needed: ceil(1434 / 61) = 24 hits
- Hit rate: 75%
- Actual hits: 24 / 0.75 = 32 attempts
- ASPD: 2.5 attacks/sec
- Time per hit: 0.4 sec
- **TTK: 32 * 0.4 = 12.8 seconds (~13s)**

### Simplifying Assumptions

To keep calculations tractable:
- **No kiting**: Player stands and fights
- **No skills**: Only auto-attacks
- **No healing**: Pure DPS race
- **No mob assist**: 1v1 only
- **No delays**: Instant aggro and response
- **No movement**: Already in range

These assumptions make TTK an optimistic estimate.

---

## Acceptance Criteria

### 1. Implement TimeToKill Type

```go
type TimeToKillResult struct {
    TimeToKill      float64  // Total time in seconds
    HitsNeeded      int      // Theoretical hits (ignoring misses)
    ActualHits      float64  // Expected hits including misses
    EffectiveDamage float64  // Average damage per hit (with crits)
}
```

### 2. Implement CalculateTimeToKill Function

- [ ] Create `func (c *Calculator) CalculateTimeToKill(playerStats *CombatStats, monsterStats *MonsterStats, damage *DamageRange, critDamage *DamageRange, hitRate, critRate float64) (*TimeToKillResult, error)`
- [ ] Calculate effective damage (normal + crit weighted average)
- [ ] Calculate hits needed: ceil(MonsterHP / EffectiveDamage)
- [ ] Account for misses: ActualHits = HitsNeeded / HitRate
- [ ] Calculate time per hit: 1.0 / ASPD
- [ ] Calculate total time: ActualHits * TimePerHit
- [ ] Return TimeToKillResult

### 3. Effective Damage Calculation

- [ ] Weighted average of normal and critical damage
- [ ] Formula: EffectiveDmg = NormalDmg * (1 - CritRate) + CritDmg * CritRate
- [ ] Use average damage from DamageRange
- [ ] Handle zero crit rate (pure normal damage)

### 4. Handle Misses

- [ ] Divide theoretical hits by hit rate
- [ ] Low hit rate significantly increases TTK
- [ ] 100% hit rate = no extra attempts needed
- [ ] 50% hit rate = double the attempts

### 5. ASPD Integration

- [ ] Use player's ASPD from CombatStats
- [ ] ASPD is attacks per second
- [ ] Time per hit = 1.0 / ASPD
- [ ] Typical ASPD: 1.5-3.0 attacks/sec

### 6. Edge Cases

- [ ] One-shot kills (1 hit needed)
- [ ] Very low damage (hundreds of hits)
- [ ] 100% miss rate → infinite TTK (return error or max value)
- [ ] Zero ASPD → infinite TTK (return error)
- [ ] Zero damage → infinite TTK (return error or max value)

---

## Technical Implementation Guide

### Step 1: Define TimeToKillResult Type

**File:** `internal/calculator/types.go` (add to existing file)

```go
// TimeToKillResult represents time-to-kill calculation results
type TimeToKillResult struct {
	TimeToKill      float64  // Total time in seconds
	HitsNeeded      int      // Theoretical hits (perfect accuracy)
	ActualHits      float64  // Expected hits including misses
	EffectiveDamage float64  // Average damage per hit (with crits)
}
```

### Step 2: Implement CalculateTimeToKill

**File:** `internal/calculator/matchup.go` (new file)

```go
package calculator

import (
	"fmt"
	"math"
)

// CalculateTimeToKill calculates how long it takes to kill a monster
func (c *Calculator) CalculateTimeToKill(
	playerStats *CombatStats,
	monsterStats *MonsterStats,
	normalDamage *DamageRange,
	critDamage *DamageRange,
	hitRate float64,
	critRate float64,
) (*TimeToKillResult, error) {
	// Validate inputs
	if err := c.validateTimeToKillInputs(playerStats, monsterStats, normalDamage, critDamage, hitRate); err != nil {
		return nil, err
	}
	
	// Calculate effective damage (weighted average of normal and crit)
	effectiveDamage := c.calculateEffectiveDamage(normalDamage, critDamage, critRate)
	
	// Calculate theoretical hits needed (perfect accuracy)
	hitsNeeded := int(math.Ceil(float64(monsterStats.HP) / effectiveDamage))
	
	// Account for misses
	actualHits := float64(hitsNeeded) / hitRate
	
	// Calculate time per hit
	timePerHit := 1.0 / playerStats.ASPD
	
	// Calculate total time to kill
	timeToKill := actualHits * timePerHit
	
	return &TimeToKillResult{
		TimeToKill:      timeToKill,
		HitsNeeded:      hitsNeeded,
		ActualHits:      actualHits,
		EffectiveDamage: effectiveDamage,
	}, nil
}

// calculateEffectiveDamage calculates weighted average damage including crits
func (c *Calculator) calculateEffectiveDamage(normalDamage, critDamage *DamageRange, critRate float64) float64 {
	// Weighted average: normal * (1-critRate) + crit * critRate
	normalWeight := 1.0 - critRate
	critWeight := critRate
	
	effectiveDamage := (normalDamage.Average * normalWeight) + (critDamage.Average * critWeight)
	
	return effectiveDamage
}

// validateTimeToKillInputs validates inputs for TTK calculation
func (c *Calculator) validateTimeToKillInputs(
	playerStats *CombatStats,
	monsterStats *MonsterStats,
	normalDamage *DamageRange,
	critDamage *DamageRange,
	hitRate float64,
) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if normalDamage == nil {
		return fmt.Errorf("normalDamage cannot be nil")
	}
	if critDamage == nil {
		return fmt.Errorf("critDamage cannot be nil")
	}
	
	if playerStats.ASPD <= 0 {
		return fmt.Errorf("ASPD must be positive, got %.2f", playerStats.ASPD)
	}
	if monsterStats.HP <= 0 {
		return fmt.Errorf("monster HP must be positive, got %d", monsterStats.HP)
	}
	if normalDamage.Average <= 0 {
		return fmt.Errorf("damage must be positive, got %.2f", normalDamage.Average)
	}
	if hitRate <= 0 || hitRate > 1.0 {
		return fmt.Errorf("hit rate must be between 0 and 1, got %.2f", hitRate)
	}
	
	return nil
}
```

### Step 3: Write Tests

**File:** `internal/calculator/matchup_test.go` (new file)

```go
package calculator_test

import (
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateTimeToKill_OneShot(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ASPD: 2.5,
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 50,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 90, Max: 100, Average: 95.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 126, Max: 140, Average: 133.0,
	}
	
	hitRate := 0.95
	critRate := 0.01
	
	result, err := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	assert.Equal(t, 1, result.HitsNeeded, "Should need 1 hit")
	assert.InDelta(t, 1.05, result.ActualHits, 0.1, "Should need ~1.05 attempts (accounting for 95% hit rate)")
	assert.Less(t, result.TimeToKill, 1.0, "Should take less than 1 second")
}

func TestCalculateTimeToKill_MultipleHits(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ASPD: 2.5, // 2.5 attacks per second = 0.4s per attack
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 1434, // Orc Warrior
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 55, Max: 68, Average: 61.5,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 77, Max: 95, Average: 86.1,
	}
	
	hitRate := 0.75  // 75% hit rate
	critRate := 0.05 // 5% crit rate
	
	result, err := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// Effective damage: 61.5 * 0.95 + 86.1 * 0.05 = 58.4 + 4.3 = 62.7
	assert.InDelta(t, 62.7, result.EffectiveDamage, 2.0)
	
	// Hits needed: ceil(1434 / 62.7) = 23
	assert.InDelta(t, 23, result.HitsNeeded, 2, "Should need ~23 hits")
	
	// Actual hits: 23 / 0.75 = 30.7
	assert.InDelta(t, 30.7, result.ActualHits, 3.0, "Should need ~31 attempts with 75% hit rate")
	
	// Time: 30.7 * 0.4s = 12.3s
	assert.InDelta(t, 12.3, result.TimeToKill, 2.0, "Should take ~12 seconds")
}

func TestCalculateTimeToKill_PoringVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman
	playerStats := &calculator.CombatStats{
		ASPD: 2.5,
	}
	
	// Poring
	poringStats := &calculator.MonsterStats{
		HP: 50,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 77, Max: 85, Average: 81.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 108, Max: 119, Average: 113.4,
	}
	
	hitRate := 0.95
	critRate := 0.01
	
	result, err := calc.CalculateTimeToKill(
		playerStats, poringStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	
	// Should one-shot
	assert.Equal(t, 1, result.HitsNeeded)
	
	// With 95% hit rate, expect 1.05 attempts
	assert.InDelta(t, 1.05, result.ActualHits, 0.1)
	
	// With 2.5 ASPD (0.4s per hit), should take ~0.4s
	assert.InDelta(t, 0.42, result.TimeToKill, 0.1)
	assert.Less(t, result.TimeToKill, 1.0, "Should kill Poring in under 1 second")
}

func TestCalculateTimeToKill_OrcWarriorVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman
	playerStats := &calculator.CombatStats{
		ASPD: 2.5,
	}
	
	// Orc Warrior
	orcStats := &calculator.MonsterStats{
		HP: 1434,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 55, Max: 68, Average: 61.5,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 77, Max: 95, Average: 86.1,
	}
	
	hitRate := 0.75
	critRate := 0.05
	
	result, err := calc.CalculateTimeToKill(
		playerStats, orcStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	
	// Should need many hits
	assert.Greater(t, result.HitsNeeded, 20)
	assert.Less(t, result.HitsNeeded, 30)
	
	// Should take 10-15 seconds
	assert.Greater(t, result.TimeToKill, 10.0)
	assert.Less(t, result.TimeToKill, 20.0)
	
	t.Logf("Orc Warrior TTK: %.1fs (%d hits, %.1f attempts)",
		result.TimeToKill, result.HitsNeeded, result.ActualHits)
}

func TestCalculateTimeToKill_HighCritRate(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Critical build with high ASPD
	playerStats := &calculator.CombatStats{
		ASPD: 3.0,
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 1000,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 50, Max: 60, Average: 55.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 70, Max: 84, Average: 77.0,
	}
	
	hitRate := 0.90
	critRate := 0.30 // 30% crit rate
	
	result, err := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	
	// Effective damage: 55 * 0.7 + 77 * 0.3 = 38.5 + 23.1 = 61.6
	assert.InDelta(t, 61.6, result.EffectiveDamage, 2.0, "High crit rate should increase effective damage")
	
	// Should kill faster due to high crit rate
	lowCritResult, _ := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, hitRate, 0.05,
	)
	
	assert.Less(t, result.TimeToKill, lowCritResult.TimeToKill,
		"High crit rate should reduce TTK")
}

func TestCalculateTimeToKill_LowHitRate(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ASPD: 2.0,
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 500,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 50, Max: 60, Average: 55.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 70, Max: 84, Average: 77.0,
	}
	
	critRate := 0.05
	
	// Test with different hit rates
	highHitRate := 0.95
	lowHitRate := 0.50
	
	highHitResult, _ := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, highHitRate, critRate,
	)
	
	lowHitResult, _ := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, lowHitRate, critRate,
	)
	
	// Low hit rate should nearly double TTK
	assert.Greater(t, lowHitResult.TimeToKill, highHitResult.TimeToKill*1.5,
		"Low hit rate should significantly increase TTK")
	
	assert.Greater(t, lowHitResult.ActualHits, highHitResult.ActualHits*1.5,
		"Low hit rate should require many more attempts")
}

func TestCalculateTimeToKill_FastASPD(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monsterStats := &calculator.MonsterStats{
		HP: 1000,
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 50, Max: 60, Average: 55.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 70, Max: 84, Average: 77.0,
	}
	
	hitRate := 0.90
	critRate := 0.05
	
	// Test with different ASPD values
	slowASPD := &calculator.CombatStats{ASPD: 1.5}
	fastASPD := &calculator.CombatStats{ASPD: 3.0}
	
	slowResult, _ := calc.CalculateTimeToKill(
		slowASPD, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	fastResult, _ := calc.CalculateTimeToKill(
		fastASPD, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	// Fast ASPD should be roughly 2x faster
	assert.InDelta(t, slowResult.TimeToKill/2.0, fastResult.TimeToKill, 1.0,
		"Fast ASPD should roughly halve TTK")
	
	// Hits needed should be the same (ASPD doesn't affect hits needed)
	assert.Equal(t, slowResult.HitsNeeded, fastResult.HitsNeeded)
}

func TestCalculateTimeToKill_VeryWeakDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ASPD: 2.0,
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 10000, // High HP monster
	}
	
	normalDamage := &calculator.DamageRange{
		Min: 1, Max: 2, Average: 1.5, // Very low damage
	}
	
	critDamage := &calculator.DamageRange{
		Min: 2, Max: 3, Average: 2.5,
	}
	
	hitRate := 0.80
	critRate := 0.01
	
	result, err := calc.CalculateTimeToKill(
		playerStats, monsterStats, normalDamage, critDamage, hitRate, critRate,
	)
	
	require.NoError(t, err)
	
	// Should need thousands of hits
	assert.Greater(t, result.HitsNeeded, 5000)
	
	// Should take a very long time
	assert.Greater(t, result.TimeToKill, 3000.0, "Should take over 50 minutes")
	
	t.Logf("Very weak damage TTK: %.0fs (%d hits)", result.TimeToKill, result.HitsNeeded)
}

func TestCalculateTimeToKill_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validPlayer := &calculator.CombatStats{ASPD: 2.5}
	validMonster := &calculator.MonsterStats{HP: 100}
	validDamage := &calculator.DamageRange{Min: 10, Max: 20, Average: 15.0}
	
	tests := []struct {
		name       string
		player     *calculator.CombatStats
		monster    *calculator.MonsterStats
		normal     *calculator.DamageRange
		crit       *calculator.DamageRange
		hitRate    float64
		critRate   float64
	}{
		{"Nil player", nil, validMonster, validDamage, validDamage, 0.9, 0.05},
		{"Nil monster", validPlayer, nil, validDamage, validDamage, 0.9, 0.05},
		{"Nil normal damage", validPlayer, validMonster, nil, validDamage, 0.9, 0.05},
		{"Nil crit damage", validPlayer, validMonster, validDamage, nil, 0.9, 0.05},
		{"Zero ASPD", &calculator.CombatStats{ASPD: 0}, validMonster, validDamage, validDamage, 0.9, 0.05},
		{"Negative ASPD", &calculator.CombatStats{ASPD: -1}, validMonster, validDamage, validDamage, 0.9, 0.05},
		{"Zero HP", validPlayer, &calculator.MonsterStats{HP: 0}, validDamage, validDamage, 0.9, 0.05},
		{"Zero damage", validPlayer, validMonster, &calculator.DamageRange{Average: 0}, validDamage, 0.9, 0.05},
		{"Zero hit rate", validPlayer, validMonster, validDamage, validDamage, 0.0, 0.05},
		{"Hit rate > 1", validPlayer, validMonster, validDamage, validDamage, 1.5, 0.05},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateTimeToKill(
				tt.player, tt.monster, tt.normal, tt.crit, tt.hitRate, tt.critRate,
			)
			assert.Error(t, err)
		})
	}
}

func TestCalculateTimeToKill_EffectiveDamageCalculation(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{ASPD: 2.0}
	monsterStats := &calculator.MonsterStats{HP: 1000}
	
	normalDamage := &calculator.DamageRange{
		Min: 50, Max: 60, Average: 55.0,
	}
	
	critDamage := &calculator.DamageRange{
		Min: 70, Max: 84, Average: 77.0,
	}
	
	tests := []struct {
		name            string
		critRate        float64
		expectedEffDmg  float64
	}{
		{"0% crit", 0.00, 55.0},  // 55 * 1.0 + 77 * 0.0
		{"5% crit", 0.05, 56.1},  // 55 * 0.95 + 77 * 0.05 = 52.25 + 3.85
		{"25% crit", 0.25, 60.5}, // 55 * 0.75 + 77 * 0.25 = 41.25 + 19.25
		{"50% crit", 0.50, 66.0}, // 55 * 0.50 + 77 * 0.50 = 27.5 + 38.5
		{"100% crit", 1.00, 77.0}, // 55 * 0.0 + 77 * 1.0
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.CalculateTimeToKill(
				playerStats, monsterStats, normalDamage, critDamage, 0.90, tt.critRate,
			)
			
			require.NoError(t, err)
			assert.InDelta(t, tt.expectedEffDmg, result.EffectiveDamage, 0.5,
				"Effective damage should be weighted average")
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] One-shot kill - verify 1 hit, <1 second
- [ ] Multiple hits - verify realistic scenario
- [ ] Poring vs Swordman - verify validation data
- [ ] Orc Warrior vs Swordman - verify validation data
- [ ] High crit rate - verify reduced TTK
- [ ] Low hit rate - verify increased TTK
- [ ] Fast ASPD - verify faster kill time
- [ ] Very weak damage - verify handles high hit counts
- [ ] Invalid inputs - verify errors
- [ ] Effective damage calculation - verify weighted average
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <2µs per call
- No allocations
- Simple arithmetic operations

---

## Definition of Done

- [ ] CalculateTimeToKill implemented in `matchup.go`
- [ ] TimeToKillResult type defined in `types.go`
- [ ] Effective damage correctly calculated
- [ ] Misses accounted for via hit rate
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Realistic TTK values for test scenarios
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Effective Damage
- ❌ Not accounting for critical hits
- ❌ Adding crit damage instead of weighted average
- ✅ Use weighted average: normal * (1-critRate) + crit * critRate
- ✅ This gives expected damage per hit

### Hit Rate
- ❌ Forgetting to account for misses
- ❌ Using hits needed instead of actual attempts
- ✅ Divide by hit rate: actualHits = hitsNeeded / hitRate
- ✅ Low hit rate significantly increases TTK

### ASPD
- ❌ Using ASPD as time per hit directly
- ❌ Wrong unit conversions
- ✅ Time per hit = 1.0 / ASPD
- ✅ ASPD is attacks per second

---

## References

- [iROwiki: ASPD](https://irowiki.org/wiki/ASPD)
- [iROwiki: Damage](https://irowiki.org/wiki/Damage)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)
- [Validation Data](../../../test/fixtures/validation/iro_formulas.json)

---

## Next Steps

After completing this story:
1. **US-3.8**: Calculate Player Survival Rate (mirror of TTK)
2. **US-3.9**: Calculate Overall Success Rate (uses TTK for risk assessment)
3. **US-3.10**: Analyze Complete Matchup (includes TTK in results)
