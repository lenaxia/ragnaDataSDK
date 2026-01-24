# User Story 3.8: Calculate Player Survival Rate

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.8  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Previous Stories:** US-3.2 (Monster Stats), US-3.4 (Monster Damage), US-3.5 (Hit Rates), US-3.7 (Time-to-Kill)

---

## User Story

**As a** SDK user  
**I want to** know if I'll survive the fight  
**So that** I can decide if a matchup is safe and avoid dying

---

## Context & Background

Survival analysis is the mirror of time-to-kill. Instead of "how fast can I kill the monster?", we ask "will I survive long enough to kill it?"

This calculation combines:
1. **Monster damage**: How much damage the monster deals per hit
2. **Player HP**: How much damage the player can take
3. **Monster hit rate**: Probability of monster landing attacks
4. **Time-to-kill**: How long combat lasts
5. **Monster attack speed**: How fast the monster attacks

### Survival Calculation Formula

```
Step 1: Calculate hits player can take
  HitsPlayerCanTake = floor(PlayerHP / MonsterAvgDamage)
  
Step 2: Calculate expected hits taken during combat
  MonsterAttacksPerSecond = MonsterASPD (estimated)
  TotalMonsterAttacks = MonsterASPD * TimeToKill
  ExpectedHitsTaken = TotalMonsterAttacks * MonsterHitRate
  
Step 3: Calculate survival probability
  If ExpectedHitsTaken < HitsPlayerCanTake:
    SurvivalRate = high (safe)
  If ExpectedHitsTaken ≈ HitsPlayerCanTake:
    SurvivalRate = moderate (risky)
  If ExpectedHitsTaken > HitsPlayerCanTake:
    SurvivalRate = low (dangerous)
    
  Formula:
  SurvivalRate = HitsPlayerCanTake / ExpectedHitsTaken
  Capped at 0.0-1.0
```

### Simplifying Assumptions

Since monster ASPD is not typically available in mob_db.yml, we estimate:
- **Default monster ASPD**: 1.5 attacks/second (conservative)
- **Fast monsters**: 2.0+ attacks/second
- **Slow monsters**: 1.0 attacks/second

Future enhancements could:
- Extract monster ASPD from game data
- Use monster AGI as proxy for ASPD
- Allow user to override ASPD estimate

### Example Calculations

**Level 25 Swordman (500 HP) vs Poring**
- Monster damage: 6-9 avg 7.5
- Hits player can take: 500 / 7.5 = 67 hits
- TTK: 0.5 seconds
- Monster attacks in TTK: 1.5 * 0.5 = 0.75 attacks
- Expected hits taken: 0.75 * 0.80 (80% monster hit rate) = 0.6 hits
- **Survival: 67 / 0.6 = 100% (capped at 100%, extremely safe)**

**Level 25 Swordman (500 HP) vs Orc Warrior**
- Monster damage: 61-90 avg 75.5
- Hits player can take: 500 / 75.5 = 6.6 hits
- TTK: 13 seconds
- Monster attacks in TTK: 1.5 * 13 = 19.5 attacks
- Expected hits taken: 19.5 * 0.85 (85% monster hit rate) = 16.6 hits
- **Survival: 6.6 / 16.6 = 0.40 = 40% (dangerous!)**

---

## Acceptance Criteria

### 1. Implement SurvivalResult Type

```go
type SurvivalResult struct {
    SurvivalRate      float64  // Probability of surviving (0.0-1.0)
    HitsPlayerCanTake int      // Hits player can survive
    ExpectedHitsTaken float64  // Expected hits taken during combat
    TimeUntilDeath    float64  // Estimated time until death (seconds)
    IsSafe            bool     // True if survival rate > 0.8
}
```

### 2. Implement CalculateSurvivalRate Function

- [ ] Create `func (c *Calculator) CalculateSurvivalRate(playerHP int, monsterDamage *DamageRange, monsterHitRate float64, timeToKill float64, monsterASPD float64) (*SurvivalResult, error)`
- [ ] Calculate hits player can take: floor(PlayerHP / MonsterAvgDamage)
- [ ] Calculate total monster attacks: MonsterASPD * TimeToKill
- [ ] Calculate expected hits taken: TotalAttacks * MonsterHitRate
- [ ] Calculate survival rate: HitsPlayerCanTake / ExpectedHitsTaken
- [ ] Cap survival rate at 0.0-1.0
- [ ] Calculate time until death: HitsPlayerCanTake / (MonsterASPD * MonsterHitRate)
- [ ] Determine safety: SurvivalRate > 0.8 = safe
- [ ] Return SurvivalResult

### 3. Monster ASPD Estimation

- [ ] Default monster ASPD: 1.5 attacks/second
- [ ] Accept optional ASPD parameter
- [ ] Document assumption clearly
- [ ] Future: Could estimate from monster AGI/DEX

### 4. Handle Edge Cases

- [ ] One-shot by monster (1 hit kills player) → 0% survival
- [ ] Monster deals 0 damage → 100% survival
- [ ] Instant kill (TTK < 0.1s) → 100% survival (no time for monster to attack)
- [ ] Very long fight (hundreds of monster attacks) → likely death
- [ ] Player dodges all attacks (0% monster hit rate) → 100% survival

### 5. Safety Threshold

- [ ] Survival > 80%: Safe (green)
- [ ] Survival 50-80%: Moderate risk (yellow)
- [ ] Survival 20-50%: High risk (orange)
- [ ] Survival < 20%: Extremely dangerous (red)

---

## Technical Implementation Guide

### Step 1: Define SurvivalResult Type

**File:** `internal/calculator/types.go` (add to existing file)

```go
// SurvivalResult represents player survival analysis
type SurvivalResult struct {
	SurvivalRate      float64  // Probability of surviving (0.0-1.0)
	HitsPlayerCanTake int      // Number of hits player can survive
	ExpectedHitsTaken float64  // Expected hits taken during combat
	TimeUntilDeath    float64  // Estimated time until death (seconds)
	IsSafe            bool     // True if survival rate > 0.8 (80%)
}
```

### Step 2: Implement CalculateSurvivalRate

**File:** `internal/calculator/matchup.go` (append to existing file)

```go
const (
	// DefaultMonsterASPD is the default monster attack speed (conservative estimate)
	DefaultMonsterASPD = 1.5 // attacks per second
	
	// SurvivalSafeThreshold is the survival rate threshold for "safe" matchups
	SurvivalSafeThreshold = 0.80 // 80%
)

// CalculateSurvivalRate calculates the player's chance of surviving the fight
func (c *Calculator) CalculateSurvivalRate(
	playerHP int,
	monsterDamage *DamageRange,
	monsterHitRate float64,
	timeToKill float64,
	monsterASPD float64,
) (*SurvivalResult, error) {
	// Validate inputs
	if err := c.validateSurvivalInputs(playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD); err != nil {
		return nil, err
	}
	
	// Calculate how many hits the player can take
	hitsPlayerCanTake := int(math.Floor(float64(playerHP) / monsterDamage.Average))
	if hitsPlayerCanTake < 1 {
		hitsPlayerCanTake = 1 // Always can take at least 1 hit
	}
	
	// Calculate total monster attacks during combat
	totalMonsterAttacks := monsterASPD * timeToKill
	
	// Calculate expected hits taken (accounting for misses)
	expectedHitsTaken := totalMonsterAttacks * monsterHitRate
	
	// Calculate survival rate
	var survivalRate float64
	if expectedHitsTaken == 0 {
		survivalRate = 1.0 // No hits taken = certain survival
	} else if expectedHitsTaken <= 0.5 {
		survivalRate = 1.0 // Very few hits = certain survival
	} else {
		survivalRate = float64(hitsPlayerCanTake) / expectedHitsTaken
		
		// Cap at 0.0-1.0
		if survivalRate > 1.0 {
			survivalRate = 1.0
		} else if survivalRate < 0.0 {
			survivalRate = 0.0
		}
	}
	
	// Calculate time until death
	var timeUntilDeath float64
	if monsterDamage.Average <= 0 || monsterHitRate <= 0 {
		timeUntilDeath = math.Inf(1) // Infinite time (never dies)
	} else {
		effectiveMonsterDPS := monsterASPD * monsterHitRate * monsterDamage.Average
		timeUntilDeath = float64(playerHP) / effectiveMonsterDPS
	}
	
	// Determine if matchup is safe
	isSafe := survivalRate >= SurvivalSafeThreshold
	
	return &SurvivalResult{
		SurvivalRate:      survivalRate,
		HitsPlayerCanTake: hitsPlayerCanTake,
		ExpectedHitsTaken: expectedHitsTaken,
		TimeUntilDeath:    timeUntilDeath,
		IsSafe:            isSafe,
	}, nil
}

// validateSurvivalInputs validates inputs for survival calculation
func (c *Calculator) validateSurvivalInputs(
	playerHP int,
	monsterDamage *DamageRange,
	monsterHitRate float64,
	timeToKill float64,
	monsterASPD float64,
) error {
	if playerHP <= 0 {
		return fmt.Errorf("player HP must be positive, got %d", playerHP)
	}
	if monsterDamage == nil {
		return fmt.Errorf("monsterDamage cannot be nil")
	}
	if monsterDamage.Average < 0 {
		return fmt.Errorf("monster damage cannot be negative, got %.2f", monsterDamage.Average)
	}
	if monsterHitRate < 0 || monsterHitRate > 1.0 {
		return fmt.Errorf("monster hit rate must be between 0 and 1, got %.2f", monsterHitRate)
	}
	if timeToKill < 0 {
		return fmt.Errorf("time to kill cannot be negative, got %.2f", timeToKill)
	}
	if monsterASPD < 0 {
		return fmt.Errorf("monster ASPD cannot be negative, got %.2f", monsterASPD)
	}
	
	return nil
}
```

### Step 3: Write Tests

**File:** `internal/calculator/matchup_test.go` (append to existing file)

```go
func TestCalculateSurvivalRate_Safe(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Easy matchup: high HP, low damage, fast kill
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 6, Max: 9, Average: 7.5,
	}
	monsterHitRate := 0.80
	timeToKill := 0.5 // Fast kill
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	assert.Greater(t, result.SurvivalRate, 0.95, "Should have very high survival rate")
	assert.True(t, result.IsSafe, "Matchup should be marked as safe")
	assert.Greater(t, result.HitsPlayerCanTake, 60, "Should be able to take many hits")
	assert.Less(t, result.ExpectedHitsTaken, 2.0, "Should take very few hits")
}

func TestCalculateSurvivalRate_Dangerous(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Dangerous matchup: moderate HP, high damage, slow kill
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 61, Max: 90, Average: 75.5,
	}
	monsterHitRate := 0.85
	timeToKill := 13.0 // Long fight
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	assert.Less(t, result.SurvivalRate, 0.60, "Should have low survival rate")
	assert.False(t, result.IsSafe, "Matchup should not be marked as safe")
	assert.Less(t, result.HitsPlayerCanTake, 10, "Can only take a few hits")
	assert.Greater(t, result.ExpectedHitsTaken, 10.0, "Will take many hits")
	
	t.Logf("Dangerous matchup: %.0f%% survival, %.1f hits taken vs %.1f tolerable",
		result.SurvivalRate*100, result.ExpectedHitsTaken, float64(result.HitsPlayerCanTake))
}

func TestCalculateSurvivalRate_PoringVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Poring
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 6, Max: 9, Average: 7.5,
	}
	monsterHitRate := 0.80
	timeToKill := 0.5
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Equal(t, 66, result.HitsPlayerCanTake, "Should be able to take 66 hits")
	assert.Less(t, result.ExpectedHitsTaken, 1.0, "Should take <1 hit on average")
	assert.Greater(t, result.SurvivalRate, 0.99, "Should be virtually guaranteed survival")
	assert.True(t, result.IsSafe)
}

func TestCalculateSurvivalRate_OrcWarriorVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Orc Warrior
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 61, Max: 90, Average: 75.5,
	}
	monsterHitRate := 0.85
	timeToKill := 13.0
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Equal(t, 6, result.HitsPlayerCanTake, "Should be able to take 6 hits")
	assert.InDelta(t, 16.6, result.ExpectedHitsTaken, 2.0, "Should take ~17 hits")
	assert.InDelta(t, 0.36, result.SurvivalRate, 0.10, "Should have ~36% survival rate")
	assert.False(t, result.IsSafe, "Matchup is dangerous")
	
	t.Logf("Orc Warrior survival: %.0f%% (takes %.1f hits, can survive %.1f)",
		result.SurvivalRate*100, result.ExpectedHitsTaken, float64(result.HitsPlayerCanTake))
}

func TestCalculateSurvivalRate_OneShot(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Monster can one-shot the player
	playerHP := 100
	monsterDamage := &calculator.DamageRange{
		Min: 150, Max: 200, Average: 175.0,
	}
	monsterHitRate := 0.90
	timeToKill := 5.0
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Equal(t, 1, result.HitsPlayerCanTake, "Can only take 1 hit (one-shot)")
	assert.Less(t, result.SurvivalRate, 0.20, "Very low survival rate")
	assert.False(t, result.IsSafe)
}

func TestCalculateSurvivalRate_InstantKill(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Player kills monster almost instantly
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 50, Max: 70, Average: 60.0,
	}
	monsterHitRate := 0.85
	timeToKill := 0.1 // Instant kill
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Less(t, result.ExpectedHitsTaken, 0.5, "Should take <0.5 hits")
	assert.Greater(t, result.SurvivalRate, 0.99, "Should be guaranteed survival")
	assert.True(t, result.IsSafe)
}

func TestCalculateSurvivalRate_HighFleeRate(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Player has high flee, monster rarely hits
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 50, Max: 70, Average: 60.0,
	}
	monsterHitRate := 0.10 // Only 10% hit rate
	timeToKill := 10.0
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Less(t, result.ExpectedHitsTaken, 2.0, "Should take very few hits")
	assert.Greater(t, result.SurvivalRate, 0.90, "High flee rate increases survival")
	assert.True(t, result.IsSafe)
}

func TestCalculateSurvivalRate_LongFight(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Very long fight
	playerHP := 1000
	monsterDamage := &calculator.DamageRange{
		Min: 30, Max: 40, Average: 35.0,
	}
	monsterHitRate := 0.80
	timeToKill := 60.0 // 1 minute fight
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Greater(t, result.ExpectedHitsTaken, 50.0, "Long fight = many hits taken")
	assert.Less(t, result.SurvivalRate, 0.70, "Long fights are risky")
	
	t.Logf("Long fight: %.0f%% survival over %.0f seconds",
		result.SurvivalRate*100, timeToKill)
}

func TestCalculateSurvivalRate_ZeroDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Monster deals no damage (theoretical)
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 0, Max: 0, Average: 0.0,
	}
	monsterHitRate := 1.0
	timeToKill := 10.0
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	assert.Equal(t, 1.0, result.SurvivalRate, "Zero damage = 100% survival")
	assert.True(t, result.IsSafe)
	assert.Equal(t, math.Inf(1), result.TimeUntilDeath, "Never dies")
}

func TestCalculateSurvivalRate_FastMonster(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 40, Max: 60, Average: 50.0,
	}
	monsterHitRate := 0.85
	timeToKill := 10.0
	
	// Compare slow vs fast monster
	slowASPD := 1.0
	fastASPD := 2.5
	
	slowResult, _ := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, slowASPD,
	)
	
	fastResult, _ := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, fastASPD,
	)
	
	// Fast monster should reduce survival rate
	assert.Greater(t, fastResult.ExpectedHitsTaken, slowResult.ExpectedHitsTaken,
		"Fast monster should land more hits")
	assert.Less(t, fastResult.SurvivalRate, slowResult.SurvivalRate,
		"Fast monster should reduce survival rate")
}

func TestCalculateSurvivalRate_TimeUntilDeath(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 50, Max: 70, Average: 60.0,
	}
	monsterHitRate := 0.80
	timeToKill := 20.0
	monsterASPD := 1.5
	
	result, err := calc.CalculateSurvivalRate(
		playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD,
	)
	
	require.NoError(t, err)
	
	// Time until death should be calculated
	// Effective monster DPS = 1.5 * 0.8 * 60 = 72 damage/sec
	// Time until death = 500 / 72 = 6.94 seconds
	assert.InDelta(t, 6.94, result.TimeUntilDeath, 1.0, "Time until death should be ~7 seconds")
	
	// Since TTK (20s) > TimeUntilDeath (7s), survival rate should be low
	assert.Less(t, result.SurvivalRate, 0.50, "Will die before killing monster")
}

func TestCalculateSurvivalRate_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validDamage := &calculator.DamageRange{Min: 10, Max: 20, Average: 15.0}
	
	tests := []struct {
		name           string
		hp             int
		damage         *calculator.DamageRange
		hitRate        float64
		ttk            float64
		aspd           float64
	}{
		{"Zero HP", 0, validDamage, 0.8, 10.0, 1.5},
		{"Negative HP", -100, validDamage, 0.8, 10.0, 1.5},
		{"Nil damage", 500, nil, 0.8, 10.0, 1.5},
		{"Negative damage", 500, &calculator.DamageRange{Average: -10}, 0.8, 10.0, 1.5},
		{"Hit rate < 0", 500, validDamage, -0.1, 10.0, 1.5},
		{"Hit rate > 1", 500, validDamage, 1.5, 10.0, 1.5},
		{"Negative TTK", 500, validDamage, 0.8, -5.0, 1.5},
		{"Negative ASPD", 500, validDamage, 0.8, 10.0, -1.0},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateSurvivalRate(
				tt.hp, tt.damage, tt.hitRate, tt.ttk, tt.aspd,
			)
			assert.Error(t, err)
		})
	}
}

func TestCalculateSurvivalRate_ThresholdBoundaries(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerHP := 500
	monsterDamage := &calculator.DamageRange{
		Min: 50, Max: 70, Average: 60.0,
	}
	monsterHitRate := 0.80
	monsterASPD := 1.5
	
	// Test different TTK values to hit different survival rate thresholds
	tests := []struct {
		name       string
		ttk        float64
		shouldSafe bool
	}{
		{"Very fast kill", 1.0, true},   // High survival
		{"Moderate kill", 5.0, false},   // Medium survival
		{"Slow kill", 10.0, false},      // Low survival
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.CalculateSurvivalRate(
				playerHP, monsterDamage, monsterHitRate, tt.ttk, monsterASPD,
			)
			
			require.NoError(t, err)
			assert.Equal(t, tt.shouldSafe, result.IsSafe, 
				"Safety flag should match expected for %s", tt.name)
			
			t.Logf("%s: %.0f%% survival, safe=%v",
				tt.name, result.SurvivalRate*100, result.IsSafe)
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] Safe matchup - verify high survival rate, IsSafe=true
- [ ] Dangerous matchup - verify low survival rate, IsSafe=false
- [ ] Poring vs Swordman - verify validation data
- [ ] Orc Warrior vs Swordman - verify validation data
- [ ] One-shot scenario - verify 1 hit = death
- [ ] Instant kill - verify 100% survival
- [ ] High flee rate - verify increased survival
- [ ] Long fight - verify decreased survival
- [ ] Zero damage - verify 100% survival
- [ ] Fast monster - verify reduced survival
- [ ] Time until death - verify calculation
- [ ] Invalid inputs - verify errors
- [ ] Threshold boundaries - verify IsSafe flag
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <2µs per call
- No allocations
- Simple arithmetic operations

---

## Definition of Done

- [ ] CalculateSurvivalRate implemented in `matchup.go`
- [ ] SurvivalResult type defined in `types.go`
- [ ] DefaultMonsterASPD constant defined
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Survival rate capped at 0.0-1.0
- [ ] IsSafe flag correctly set
- [ ] TimeUntilDeath calculated
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Monster ASPD
- ❌ Assuming monster ASPD is available
- ❌ Using player ASPD for monster
- ✅ Use conservative default (1.5)
- ✅ Document assumption clearly
- ✅ Allow override parameter

### Survival Calculation
- ❌ Not accounting for monster hit rate
- ❌ Forgetting to cap at 0.0-1.0
- ✅ Expected hits = TotalAttacks * HitRate
- ✅ Always cap survival rate

### Time Until Death
- ❌ Using theoretical damage (ignoring hit rate)
- ❌ Division by zero with 0 damage
- ✅ Use effective DPS: ASPD * HitRate * Damage
- ✅ Handle zero damage (infinite time)

---

## References

- [iROwiki: HP](https://irowiki.org/wiki/HP)
- [iROwiki: ASPD](https://irowiki.org/wiki/ASPD)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)
- [Validation Data](../../../test/fixtures/validation/iro_formulas.json)

---

## Next Steps

After completing this story:
1. **US-3.9**: Calculate Overall Success Rate (combines TTK and survival)
2. **US-3.10**: Analyze Complete Matchup (includes survival in results)
3. Consider future enhancement: Extract monster ASPD from game data
