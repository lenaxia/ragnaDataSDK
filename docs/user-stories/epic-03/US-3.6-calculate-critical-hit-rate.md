# User Story 3.6: Calculate Critical Hit Rate

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.6  
**Status:** Not Started  
**Priority:** High  
**Effort:** 0.5 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Epic 02:** US-2.5 (CRIT calculation)
- **Previous Stories:** US-3.1 (Player Stats), US-3.2 (Monster Stats), US-3.3 (Player Damage)

---

## User Story

**As a** SDK user  
**I want to** know my critical hit chance  
**So that** I can factor burst damage potential into matchup evaluations

---

## Context & Background

Critical hits are powerful attacks that:
1. Ignore target's DEF (defense bypass)
2. Deal 140% damage (1.4x multiplier)
3. Apply element/size/race modifiers normally

Critical hit mechanics affect:
- **Burst damage**: Occasional high damage spikes
- **Average DPS**: Higher crit rate = higher average damage
- **Consistency**: Low crit rate = predictable damage, high crit rate = variable damage

### RO Critical Hit Formula (Renewal)

```
Base Crit Rate = LUK * 0.3 + Bonuses

Critical Hit Chance = (Player_CRIT - Monster_LUK) * 0.1%

Capped at:
- Minimum: 1% (always have a small crit chance)
- Maximum: 100% (can achieve perfect crit rate with enough CRIT)

Examples:
- CRIT 40 vs LUK 10 → (40 - 10) * 0.1% = 3%
- CRIT 100 vs LUK 10 → (100 - 10) * 0.1% = 9%
- CRIT 200 vs LUK 10 → (200 - 10) * 0.1% = 19%

Note: Critical hits cannot miss (always 100% hit rate)
```

### Critical Damage Calculation

Critical hits have already been implemented in US-3.3:
```go
func (c *Calculator) CalculatePlayerCriticalDamage(...)
```

This story focuses on calculating the probability of landing a critical hit.

### Why This Matters

**Low Crit Rate (5%):**
- Occasional damage spikes
- Mostly consistent damage
- Less affected by monster DEF

**Medium Crit Rate (20%):**
- Frequent crits
- Noticeably higher average damage
- More variable combat outcomes

**High Crit Rate (50%+):**
- Half of attacks are crits
- Very high average damage
- Extremely valuable vs high DEF monsters

---

## Acceptance Criteria

### 1. Implement CalculateCritRate Function

- [ ] Create `func (c *Calculator) CalculateCritRate(playerStats *CombatStats, monsterStats *MonsterStats) (float64, error)`
- [ ] Use FormulaProvider.CalculateCritRate(playerCRIT, monsterLUK)
- [ ] Return rate as float64 (0.0-1.0)
- [ ] Validate inputs (non-negative CRIT and LUK)

### 2. Integration with FormulaProvider

- [ ] Use FormulaProvider.CalculateCritRate() for calculation
- [ ] Do not reimplement crit rate formula
- [ ] Pass player CRIT value and monster LUK
- [ ] Formula provider applies 1-100% caps

### 3. Handle Player CRIT Value

- [ ] Player CRIT comes from CombatStats (calculated in US-3.1)
- [ ] CRIT = base from LUK + equipment bonuses
- [ ] Pass CRIT value directly to formula provider

### 4. Handle Monster LUK

- [ ] Monster LUK reduces crit chance
- [ ] Extract from MonsterStats
- [ ] Higher monster LUK = lower crit rate

### 5. Validate Rate Bounds

- [ ] Crit rate is between 0.01 and 1.0 (1% to 100%)
- [ ] Formula provider should enforce caps
- [ ] Return rate as probability, not percentage

---

## Technical Implementation Guide

### Step 1: Implement CalculateCritRate

**File:** `internal/calculator/rates.go` (append to existing file)

```go
// CalculateCritRate calculates the player's critical hit rate vs monster
func (c *Calculator) CalculateCritRate(playerStats *CombatStats, monsterStats *MonsterStats) (float64, error) {
	if err := c.validateCritRateInputs(playerStats, monsterStats); err != nil {
		return 0.0, err
	}
	
	// Get player CRIT value (already calculated in CombatStats)
	playerCRIT := playerStats.CRIT
	
	// Get monster LUK (reduces crit chance)
	monsterLUK := monsterStats.LUK
	
	// Calculate crit rate using formula provider
	critRate := c.formulas.CalculateCritRate(float64(playerCRIT), monsterLUK)
	
	return critRate, nil
}

// validateCritRateInputs validates inputs for crit rate calculation
func (c *Calculator) validateCritRateInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.CRIT < 0 {
		return fmt.Errorf("player CRIT cannot be negative, got %d", playerStats.CRIT)
	}
	
	return nil
}
```

### Step 2: Update MonsterStats to Include LUK

**File:** `internal/calculator/types.go` (update MonsterStats if needed)

```go
type MonsterStats struct {
	ATK1         int
	ATK2         int
	DEF          int
	MDEF         int
	HIT          int
	FLEE         int
	HP           int
	LUK          int     // Add if not already present
	Element      string
	ElementLevel int
	Size         string
	Race         string
}
```

### Step 3: Update CalculateMonsterStats to Extract LUK

**File:** `internal/calculator/stats.go` (update if needed)

```go
// In CalculateMonsterStats function, add:
return &MonsterStats{
	ATK1:         atk1,
	ATK2:         atk2,
	DEF:          def,
	MDEF:         mdef,
	HIT:          hit,
	FLEE:         flee,
	HP:           hp,
	LUK:          monster.LUK,  // Add this line
	Element:      element,
	ElementLevel: elementLevel,
	Size:         size,
	Race:         monster.Race,
}, nil
```

### Step 4: Write Tests

**File:** `internal/calculator/rates_test.go` (append to existing file)

```go
func TestCalculateCritRate_BasicScenario(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		CRIT: 40,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	assert.GreaterOrEqual(t, critRate, 0.01, "Crit rate should be at least 1%")
	assert.LessOrEqual(t, critRate, 1.0, "Crit rate should be at most 100%")
}

func TestCalculateCritRate_LowCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Low CRIT character
	playerStats := &calculator.CombatStats{
		CRIT: 20,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Low CRIT should result in low crit rate
	// (20 - 10) * 0.1% = 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "Low CRIT should give ~1% crit rate")
	assert.GreaterOrEqual(t, critRate, 0.01, "Should be at least 1%")
}

func TestCalculateCritRate_MediumCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Medium CRIT character (common with LUK builds)
	playerStats := &calculator.CombatStats{
		CRIT: 80,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 20,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// (80 - 20) * 0.1% = 6%
	assert.InDelta(t, 0.06, critRate, 0.03, "Medium CRIT should give ~6% crit rate")
	assert.Greater(t, critRate, 0.03, "Should be noticeably above minimum")
}

func TestCalculateCritRate_HighCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// High CRIT character (assassin/critical build)
	playerStats := &calculator.CombatStats{
		CRIT: 200,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// (200 - 10) * 0.1% = 19%
	assert.InDelta(t, 0.19, critRate, 0.05, "High CRIT should give ~19% crit rate")
	assert.Greater(t, critRate, 0.10, "Should be significantly above minimum")
}

func TestCalculateCritRate_VeryHighCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Very high CRIT (endgame critical build)
	playerStats := &calculator.CombatStats{
		CRIT: 500,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// (500 - 10) * 0.1% = 49%
	assert.Greater(t, critRate, 0.30, "Very high CRIT should give high crit rate")
	assert.LessOrEqual(t, critRate, 1.0, "Should not exceed 100%")
}

func TestCalculateCritRate_PerfectCrit(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Perfect crit build (theoretical maximum)
	playerStats := &calculator.CombatStats{
		CRIT: 1010, // Enough to reach 100% vs LUK 10
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Should be capped at 100%
	assert.LessOrEqual(t, critRate, 1.0, "Crit rate should be capped at 100%")
	assert.Greater(t, critRate, 0.90, "Should be close to or at 100%")
}

func TestCalculateCritRate_HighMonsterLUK(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		CRIT: 80,
	}
	
	// Monster with high LUK
	monsterStats := &calculator.MonsterStats{
		LUK: 70,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// (80 - 70) * 0.1% = 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "High monster LUK should reduce crit rate")
	assert.GreaterOrEqual(t, critRate, 0.01, "Should still have minimum 1% crit rate")
}

func TestCalculateCritRate_MonsterLUKExceedsCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		CRIT: 30,
	}
	
	// Monster LUK exceeds player CRIT
	monsterStats := &calculator.MonsterStats{
		LUK: 100,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Even if CRIT < LUK, should have minimum 1% crit rate
	assert.GreaterOrEqual(t, critRate, 0.01, "Should have minimum 1% crit rate")
	assert.Less(t, critRate, 0.05, "Should be very low crit rate")
}

func TestCalculateCritRate_ZeroCRIT(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Character with no CRIT (no LUK, no crit equipment)
	playerStats := &calculator.CombatStats{
		CRIT: 0,
	}
	
	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Should still have minimum 1% crit rate
	assert.GreaterOrEqual(t, critRate, 0.01, "Should have minimum 1% crit rate even with 0 CRIT")
}

func TestCalculateCritRate_RealScenarioSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman (moderate LUK)
	// CRIT from LUK 10 * 0.3 + bonuses = ~30-40
	playerStats := &calculator.CombatStats{
		CRIT: 35,
	}
	
	// Poring (low LUK)
	poringStats := &calculator.MonsterStats{
		LUK: 30,
		HP:  50,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, poringStats)
	
	require.NoError(t, err)
	
	// (35 - 30) * 0.1% = 0.5%, capped at 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "Low crit build vs Poring should have ~1% crit rate")
}

func TestCalculateCritRate_RealScenarioAssassin(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Assassin (high LUK build, crit gear)
	// CRIT from LUK 80 * 0.3 + bonuses = ~120+
	playerStats := &calculator.CombatStats{
		CRIT: 150,
	}
	
	// Orc Warrior (moderate LUK)
	orcStats := &calculator.MonsterStats{
		LUK: 35,
		HP:  1434,
	}
	
	critRate, err := calc.CalculateCritRate(playerStats, orcStats)
	
	require.NoError(t, err)
	
	// (150 - 35) * 0.1% = 11.5%
	assert.InDelta(t, 0.115, critRate, 0.05, "Crit build vs Orc Warrior should have ~11.5% crit rate")
	assert.Greater(t, critRate, 0.08, "Should be noticeably high")
}

func TestCalculateCritRate_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validPlayer := &calculator.CombatStats{CRIT: 50}
	validMonster := &calculator.MonsterStats{LUK: 10, HP: 100}
	
	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{"Nil player", nil, validMonster},
		{"Nil monster", validPlayer, nil},
		{
			"Negative CRIT",
			&calculator.CombatStats{CRIT: -10},
			validMonster,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateCritRate(tt.player, tt.monster)
			assert.Error(t, err)
		})
	}
}

func TestCalculateCritRate_ImpactOnDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ATK:              100,
		CRIT:             150,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		DEF:          50,
		HP:           1000,
		LUK:          20,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	normalDamage, _ := calc.CalculatePlayerDamage(playerStats, monsterStats)
	critDamage, _ := calc.CalculatePlayerCriticalDamage(playerStats, monsterStats)
	critRate, _ := calc.CalculateCritRate(playerStats, monsterStats)
	
	// Verify crit damage is higher (from US-3.3)
	assert.Greater(t, critDamage.Average, normalDamage.Average)
	
	// Calculate expected average damage with crits
	expectedAvgDamage := (normalDamage.Average * (1.0 - critRate)) + (critDamage.Average * critRate)
	
	// With ~13% crit rate, average damage should be higher than pure normal damage
	assert.Greater(t, expectedAvgDamage, normalDamage.Average, 
		"Expected average damage with crits should be higher than normal damage")
	
	t.Logf("Normal: %.1f, Crit: %.1f, Crit Rate: %.1f%%, Avg with crits: %.1f",
		normalDamage.Average, critDamage.Average, critRate*100, expectedAvgDamage)
}
```

---

## Test Coverage Requirements

- [ ] Basic scenario - verify crit rate calculated
- [ ] Low CRIT - verify ~1% rate
- [ ] Medium CRIT - verify ~5-10% rate
- [ ] High CRIT - verify ~15-25% rate
- [ ] Very high CRIT - verify ~30-50% rate
- [ ] Perfect crit - verify 100% cap
- [ ] High monster LUK - verify reduced crit rate
- [ ] Monster LUK exceeds CRIT - verify 1% minimum
- [ ] Zero CRIT - verify 1% minimum
- [ ] Real scenario (Swordman) - verify realistic values
- [ ] Real scenario (Assassin) - verify crit build values
- [ ] Invalid inputs - verify errors
- [ ] Impact on damage - verify crit increases average DPS
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <0.5µs per call
- No allocations
- Simple formula lookup

---

## Definition of Done

- [ ] CalculateCritRate implemented in `rates.go`
- [ ] MonsterStats includes LUK field
- [ ] CalculateMonsterStats extracts LUK
- [ ] Uses FormulaProvider for calculation
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Crit rate bounded to 0.01-1.0
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### CRIT Value
- ❌ Confusing CRIT (stat) with crit rate (probability)
- ❌ Using raw LUK instead of CRIT value
- ✅ CRIT is pre-calculated in CombatStats
- ✅ Pass CRIT value to formula provider

### Monster LUK
- ❌ Forgetting to include LUK in MonsterStats
- ❌ Not extracting LUK from monster data
- ✅ Update CalculateMonsterStats to include LUK
- ✅ Validate LUK is non-negative

### Rate Ranges
- ❌ Returning CRIT value instead of rate
- ❌ Not enforcing 1% minimum
- ✅ Return probability (0.01-1.0)
- ✅ Trust formula provider to apply caps

---

## References

- [iROwiki: Critical](https://irowiki.org/wiki/Critical)
- [iROwiki: LUK](https://irowiki.org/wiki/LUK)
- [iROwiki: Critical Rate](https://irowiki.org/wiki/Critical_rate)
- [Formula Abstraction LLD](../../design/2026-01-22_06_formula_abstraction_design.md)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.7**: Calculate Time-to-Kill (uses crit rate for average DPS)
2. **US-3.9**: Calculate Overall Success Rate (factors in crit potential)
3. **US-3.10**: Analyze Complete Matchup (includes crit rate in results)
