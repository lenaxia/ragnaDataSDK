# User Story 3.5: Calculate Hit and Miss Rates

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.5  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Epic 02:** US-2.4 (HIT/FLEE calculation), US-2.10 (Hit rate calculation)
- **Previous Stories:** US-3.1 (Player Stats), US-3.2 (Monster Stats)

---

## User Story

**As a** SDK user  
**I want to** know my chance to hit and dodge attacks  
**So that** I can factor accuracy into matchup evaluations and time-to-kill calculations

---

## Context & Background

Hit and flee (evasion) mechanics determine how often attacks actually land. This affects:
- **Time-to-kill**: Missing attacks increases combat duration
- **Damage consistency**: Low hit rate = unreliable damage
- **Survival**: High flee rate reduces incoming damage

### RO Hit Rate Formula (Renewal)

```
Hit Rate = 80% + (Attacker_HIT - Defender_FLEE) * 0.2%

Capped at:
- Minimum: 5% (always have a chance to hit)
- Maximum: 95% (always have a chance to miss)

Examples:
- HIT 100 vs FLEE 100 → 80% hit rate
- HIT 150 vs FLEE 100 → 90% hit rate
- HIT 100 vs FLEE 150 → 70% hit rate
- HIT 200 vs FLEE 50  → 95% (capped)
- HIT 50  vs FLEE 200 → 5% (capped)
```

### Flee Rate (Evasion)

Flee rate is simply the inverse of the opponent's hit rate:
```
Player Flee Rate = 1.0 - Monster Hit Rate
Monster Flee Rate = 1.0 - Player Hit Rate
```

### Why This Matters

**Low Hit Rate Scenario:**
- Player HIT: 60, Monster FLEE: 100
- Hit Rate: 80% + (60-100) * 0.2% = 80% - 8% = 72%
- Expected hits to kill: actual_hits / 0.72
- If monster needs 10 hits, expect ~14 attack attempts

**High Flee Rate Scenario:**
- Player FLEE: 120, Monster HIT: 80
- Monster Hit Rate: 80% + (80-120) * 0.2% = 80% - 8% = 72%
- Player Flee Rate: 28%
- Player dodges ~28% of attacks, takes ~72% damage

---

## Acceptance Criteria

### 1. Implement CalculateHitRates Function

- [ ] Create `func (c *Calculator) CalculateHitRates(playerStats *CombatStats, monsterStats *MonsterStats) (*HitRates, error)`
- [ ] Calculate player hit rate vs monster
- [ ] Calculate monster hit rate vs player
- [ ] Use FormulaProvider.CalculateHitRate(attackerHIT, defenderFLEE)
- [ ] Calculate flee rates as inverse of hit rates
- [ ] Return HitRates struct with all values

### 2. Define HitRates Type

```go
type HitRates struct {
    PlayerHitRate   float64  // 0.0-1.0 (probability player hits monster)
    PlayerFleeRate  float64  // 0.0-1.0 (probability player dodges monster)
    MonsterHitRate  float64  // 0.0-1.0 (probability monster hits player)
    MonsterFleeRate float64  // 0.0-1.0 (probability monster dodges player)
}
```

### 3. Validate Hit Rate Bounds

- [ ] All rates are between 0.05 and 0.95
- [ ] PlayerFleeRate = 1.0 - MonsterHitRate
- [ ] MonsterFleeRate = 1.0 - PlayerHitRate
- [ ] Handle edge cases (very high/low stats)

### 4. Integration with FormulaProvider

- [ ] Use FormulaProvider.CalculateHitRate() for calculations
- [ ] Do not reimplement hit rate formula
- [ ] Pass correct parameters (attacker HIT, defender FLEE)
- [ ] Verify formula provider applies 5-95% caps

### 5. Handle Special Cases

- [ ] Equal HIT and FLEE → 80% hit rate
- [ ] Very high HIT vs low FLEE → 95% (capped)
- [ ] Very low HIT vs high FLEE → 5% (capped)
- [ ] Perfect accuracy skills (future): can bypass flee

---

## Technical Implementation Guide

### Step 1: Define HitRates Type

**File:** `internal/calculator/types.go` (add to existing file)

```go
// HitRates represents hit and flee rates for both player and monster
type HitRates struct {
	PlayerHitRate   float64  // Probability player hits monster (0.0-1.0)
	PlayerFleeRate  float64  // Probability player dodges monster (0.0-1.0)
	MonsterHitRate  float64  // Probability monster hits player (0.0-1.0)
	MonsterFleeRate float64  // Probability monster dodges player (0.0-1.0)
}
```

### Step 2: Implement CalculateHitRates

**File:** `internal/calculator/rates.go` (new file)

```go
package calculator

import (
	"fmt"
)

// CalculateHitRates calculates hit and flee rates for player and monster
func (c *Calculator) CalculateHitRates(playerStats *CombatStats, monsterStats *MonsterStats) (*HitRates, error) {
	if err := c.validateHitRateInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}
	
	// Calculate player hit rate (player attacking monster)
	playerHitRate := c.formulas.CalculateHitRate(playerStats.HIT, monsterStats.FLEE)
	
	// Calculate monster hit rate (monster attacking player)
	monsterHitRate := c.formulas.CalculateHitRate(monsterStats.HIT, playerStats.FLEE)
	
	// Flee rates are inverse of hit rates
	playerFleeRate := 1.0 - monsterHitRate
	monsterFleeRate := 1.0 - playerHitRate
	
	return &HitRates{
		PlayerHitRate:   playerHitRate,
		PlayerFleeRate:  playerFleeRate,
		MonsterHitRate:  monsterHitRate,
		MonsterFleeRate: monsterFleeRate,
	}, nil
}

// validateHitRateInputs validates inputs for hit rate calculation
func (c *Calculator) validateHitRateInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.HIT < 0 {
		return fmt.Errorf("player HIT cannot be negative, got %d", playerStats.HIT)
	}
	if playerStats.FLEE < 0 {
		return fmt.Errorf("player FLEE cannot be negative, got %d", playerStats.FLEE)
	}
	if monsterStats.HIT < 0 {
		return fmt.Errorf("monster HIT cannot be negative, got %d", monsterStats.HIT)
	}
	if monsterStats.FLEE < 0 {
		return fmt.Errorf("monster FLEE cannot be negative, got %d", monsterStats.FLEE)
	}
	
	return nil
}
```

### Step 3: Write Tests

**File:** `internal/calculator/rates_test.go` (new file)

```go
package calculator_test

import (
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateHitRates_BasicScenario(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		HIT:  100,
		FLEE: 80,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  90,
		FLEE: 70,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	require.NotNil(t, rates)
	
	// All rates should be between 0 and 1
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.0)
	assert.LessOrEqual(t, rates.PlayerHitRate, 1.0)
	assert.GreaterOrEqual(t, rates.MonsterHitRate, 0.0)
	assert.LessOrEqual(t, rates.MonsterHitRate, 1.0)
	
	// Flee rates should be inverse of hit rates
	assert.InDelta(t, 1.0-rates.MonsterHitRate, rates.PlayerFleeRate, 0.001)
	assert.InDelta(t, 1.0-rates.PlayerHitRate, rates.MonsterFleeRate, 0.001)
}

func TestCalculateHitRates_EqualStats(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		HIT:  100,
		FLEE: 100,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  100,
		FLEE: 100,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// With equal HIT and FLEE, hit rate should be 80% (base rate)
	assert.InDelta(t, 0.80, rates.PlayerHitRate, 0.01, "Equal stats should give 80% hit rate")
	assert.InDelta(t, 0.80, rates.MonsterHitRate, 0.01, "Equal stats should give 80% hit rate")
	
	// Flee rates should be 20%
	assert.InDelta(t, 0.20, rates.PlayerFleeRate, 0.01)
	assert.InDelta(t, 0.20, rates.MonsterFleeRate, 0.01)
}

func TestCalculateHitRates_HighHitVsLowFlee(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Player has very high HIT
	playerStats := &calculator.CombatStats{
		HIT:  200,
		FLEE: 50,
	}
	
	// Monster has very low FLEE
	monsterStats := &calculator.MonsterStats{
		HIT:  50,
		FLEE: 50,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Player should have high hit rate (approaching 95% cap)
	assert.Greater(t, rates.PlayerHitRate, 0.90, "High HIT vs low FLEE should give high hit rate")
	assert.LessOrEqual(t, rates.PlayerHitRate, 0.95, "Hit rate should be capped at 95%")
	
	// Player should have high flee rate (monster has low HIT)
	assert.Greater(t, rates.PlayerFleeRate, 0.20, "Low HIT vs moderate FLEE should give low hit rate")
}

func TestCalculateHitRates_LowHitVsHighFlee(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Player has low HIT
	playerStats := &calculator.CombatStats{
		HIT:  50,
		FLEE: 200,
	}
	
	// Monster has high FLEE
	monsterStats := &calculator.MonsterStats{
		HIT:  50,
		FLEE: 200,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Player should have low hit rate (approaching 5% minimum)
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.05, "Hit rate should be at least 5%")
	assert.Less(t, rates.PlayerHitRate, 0.50, "Low HIT vs high FLEE should give low hit rate")
	
	// Player should have very high flee rate (very high FLEE vs low HIT)
	assert.Greater(t, rates.PlayerFleeRate, 0.70, "High FLEE vs low HIT should give high flee rate")
	assert.LessOrEqual(t, rates.PlayerFleeRate, 0.95, "Flee rate should be capped at 95%")
}

func TestCalculateHitRates_MinimumCap(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Extreme scenario: very low HIT vs very high FLEE
	playerStats := &calculator.CombatStats{
		HIT:  1,
		FLEE: 1,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  1,
		FLEE: 999,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Hit rate should never go below 5%
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.05, "Hit rate should have 5% minimum")
}

func TestCalculateHitRates_MaximumCap(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Extreme scenario: very high HIT vs very low FLEE
	playerStats := &calculator.CombatStats{
		HIT:  999,
		FLEE: 999,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  999,
		FLEE: 1,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Hit rate should never exceed 95%
	assert.LessOrEqual(t, rates.PlayerHitRate, 0.95, "Hit rate should have 95% maximum")
}

func TestCalculateHitRates_RealScenarioLowLevel(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman with moderate DEX/AGI
	playerStats := &calculator.CombatStats{
		HIT:  65,  // Level 25 + DEX 15 + LUK 10 + some bonus
		FLEE: 55,  // Level 25 + AGI 20 + LUK 10
	}
	
	// Poring (Level 1, low stats)
	poringStats := &calculator.MonsterStats{
		HIT:  7,   // Level 1 + DEX 6
		FLEE: 2,   // Level 1 + AGI 1
	}
	
	rates, err := calc.CalculateHitRates(playerStats, poringStats)
	
	require.NoError(t, err)
	
	// Player should almost always hit Poring
	assert.Greater(t, rates.PlayerHitRate, 0.90, "Should have very high hit rate vs Poring")
	
	// Player should easily dodge Poring attacks
	assert.Greater(t, rates.PlayerFleeRate, 0.80, "Should easily dodge Poring attacks")
}

func TestCalculateHitRates_RealScenarioEvenMatch(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman
	playerStats := &calculator.CombatStats{
		HIT:  65,
		FLEE: 55,
	}
	
	// Orc Warrior (Level 44, decent stats)
	orcStats := &calculator.MonsterStats{
		HIT:  80,  // Level 44 + DEX 36
		FLEE: 68,  // Level 44 + AGI 24
	}
	
	rates, err := calc.CalculateHitRates(playerStats, orcStats)
	
	require.NoError(t, err)
	
	// Player has lower HIT vs higher FLEE
	assert.Less(t, rates.PlayerHitRate, 0.80, "Should have reduced hit rate vs high FLEE")
	assert.Greater(t, rates.PlayerHitRate, 0.60, "Should still hit reasonably often")
	
	// Monster has higher HIT vs lower FLEE
	assert.Greater(t, rates.MonsterHitRate, 0.80, "Monster should hit often")
	assert.Less(t, rates.MonsterHitRate, 0.95, "Should not be perfect hit rate")
	
	// Player flee should be lower
	assert.Less(t, rates.PlayerFleeRate, 0.40, "Should dodge less often")
}

func TestCalculateHitRates_FleeRateConsistency(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		HIT:  75,
		FLEE: 85,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  70,
		FLEE: 65,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Verify flee rates are exactly inverse of hit rates
	assert.Equal(t, 1.0-rates.MonsterHitRate, rates.PlayerFleeRate,
		"PlayerFleeRate should equal 1.0 - MonsterHitRate")
	assert.Equal(t, 1.0-rates.PlayerHitRate, rates.MonsterFleeRate,
		"MonsterFleeRate should equal 1.0 - PlayerHitRate")
	
	// Sum of hit and flee should be 1.0 for each side
	assert.InDelta(t, 1.0, rates.PlayerHitRate+rates.MonsterFleeRate, 0.001)
	assert.InDelta(t, 1.0, rates.MonsterHitRate+rates.PlayerFleeRate, 0.001)
}

func TestCalculateHitRates_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validPlayer := &calculator.CombatStats{HIT: 100, FLEE: 80}
	validMonster := &calculator.MonsterStats{HIT: 90, FLEE: 70, HP: 100}
	
	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{"Nil player", nil, validMonster},
		{"Nil monster", validPlayer, nil},
		{
			"Negative player HIT",
			&calculator.CombatStats{HIT: -10, FLEE: 80},
			validMonster,
		},
		{
			"Negative player FLEE",
			&calculator.CombatStats{HIT: 100, FLEE: -10},
			validMonster,
		},
		{
			"Negative monster HIT",
			validPlayer,
			&calculator.MonsterStats{HIT: -10, FLEE: 70, HP: 100},
		},
		{
			"Negative monster FLEE",
			validPlayer,
			&calculator.MonsterStats{HIT: 90, FLEE: -10, HP: 100},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateHitRates(tt.player, tt.monster)
			assert.Error(t, err)
		})
	}
}

func TestCalculateHitRates_ZeroStats(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Both have zero HIT/FLEE (edge case)
	playerStats := &calculator.CombatStats{
		HIT:  0,
		FLEE: 0,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT:  0,
		FLEE: 0,
		HP:   100,
	}
	
	rates, err := calc.CalculateHitRates(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Should still calculate (formula provider should handle this)
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.0)
	assert.LessOrEqual(t, rates.PlayerHitRate, 1.0)
}
```

---

## Test Coverage Requirements

- [ ] Basic scenario - verify all rates calculated
- [ ] Equal stats - verify 80% base hit rate
- [ ] High HIT vs low FLEE - verify high hit rate
- [ ] Low HIT vs high FLEE - verify low hit rate
- [ ] Minimum cap - verify 5% floor
- [ ] Maximum cap - verify 95% ceiling
- [ ] Real scenario (low level) - Poring matchup
- [ ] Real scenario (even match) - Orc Warrior matchup
- [ ] Flee rate consistency - verify inverse relationship
- [ ] Invalid inputs - verify errors
- [ ] Zero stats - verify edge case handling
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <1µs per call
- No allocations
- Simple arithmetic operations

---

## Definition of Done

- [ ] CalculateHitRates implemented in `rates.go`
- [ ] HitRates type defined in `types.go`
- [ ] Uses FormulaProvider for calculations
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Flee rates correctly calculated as inverse
- [ ] All rates bounded to 0.0-1.0
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Formula Integration
- ❌ Reimplementing hit rate formula
- ❌ Not using FormulaProvider
- ✅ Always use FormulaProvider.CalculateHitRate()
- ✅ Trust formula provider to apply caps

### Flee Rate Calculation
- ❌ Calculating flee rate independently
- ❌ Wrong formula for flee rate
- ✅ Flee rate = 1.0 - opponent's hit rate
- ✅ This maintains consistency

### Rate Ranges
- ❌ Not validating rates are 0.0-1.0
- ❌ Returning percentages instead of probabilities
- ✅ Return probabilities (0.0-1.0)
- ✅ Convert to percentage in presentation layer

---

## References

- [iROwiki: Hit](https://irowiki.org/wiki/HIT)
- [iROwiki: Flee](https://irowiki.org/wiki/FLEE)
- [iROwiki: Accuracy](https://irowiki.org/wiki/Accuracy)
- [Formula Abstraction LLD](../../design/2026-01-22_06_formula_abstraction_design.md)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.6**: Calculate Critical Hit Rate
2. **US-3.7**: Calculate Time-to-Kill (uses hit rates)
3. **US-3.9**: Calculate Overall Success Rate (uses hit/flee rates)
