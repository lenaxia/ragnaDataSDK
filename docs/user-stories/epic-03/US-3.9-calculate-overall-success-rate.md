# User Story 3.9: Calculate Overall Success Rate

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.9  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Previous Stories:** US-3.3 (Player Damage), US-3.4 (Monster Damage), US-3.5 (Hit Rates), US-3.7 (Time-to-Kill), US-3.8 (Survival Rate)

---

## User Story

**As a** SDK user  
**I want to** know my overall chance of winning the fight  
**So that** I can make informed decisions about which monsters to hunt

---

## Context & Background

The success rate is a heuristic that combines multiple factors into a single metric:
- **Offensive power**: Can I kill the monster efficiently?
- **Defensive power**: Can I survive long enough to win?
- **Accuracy**: Can I land my attacks?
- **Evasion**: Can I avoid taking damage?

This is **not a simulation** or precise probability. It's a simplified heuristic designed to give users a quick understanding of matchup difficulty.

### Success Rate Formula (Heuristic)

```
Component 1: Offensive Power (40% weight)
  OffensivePower = min(1.0, PlayerDPS / (MonsterHP / 30))
  Interpretation: Can kill monster in reasonable time (<30 seconds)

Component 2: Defensive Power (30% weight)
  DefensivePower = SurvivalRate
  Interpretation: Will survive the fight

Component 3: Hit Advantage (15% weight)
  HitAdvantage = (PlayerHitRate - 0.50) / 0.45
  Interpretation: Hit rate above minimum acceptable (50%)

Component 4: Flee Advantage (15% weight)
  FleeAdvantage = (PlayerFleeRate - 0.05) / 0.90
  Interpretation: Flee rate above minimum (5%)

Success Rate = (OffensivePower * 0.40) +
               (DefensivePower * 0.30) +
               (HitAdvantage * 0.15) +
               (FleeAdvantage * 0.15)

Capped at 0.0-1.0
```

### Success Rate Interpretation

| Success Rate | Interpretation | Recommended Action |
|--------------|----------------|-------------------|
| 0.90-1.00 | Very Easy | Safe to hunt, excellent farming spot |
| 0.70-0.89 | Favorable | Good matchup, manageable risk |
| 0.40-0.69 | Challenging | Moderate risk, watch HP carefully |
| 0.10-0.39 | Dangerous | High risk, consider avoiding |
| 0.00-0.09 | Nearly Impossible | Do not hunt, extreme danger |

### Example Calculations

**Level 25 Swordman vs Poring**
- Offensive: 0.95 (kills in <1 second, well under 30s)
- Defensive: 1.00 (100% survival)
- Hit: 1.00 (95% hit rate)
- Flee: 1.00 (high flee rate)
- **Success: 0.95 * 0.4 + 1.0 * 0.3 + 1.0 * 0.15 + 1.0 * 0.15 = 0.98 (98%)**

**Level 25 Swordman vs Orc Warrior**
- Offensive: 0.43 (kills in 13 seconds)
- Defensive: 0.36 (36% survival)
- Hit: 0.56 (75% hit rate, below ideal)
- Flee: 0.11 (poor flee rate)
- **Success: 0.43 * 0.4 + 0.36 * 0.3 + 0.56 * 0.15 + 0.11 * 0.15 = 0.37 (37%)**

---

## Acceptance Criteria

### 1. Implement CalculateSuccessRate Function

- [ ] Create `func (c *Calculator) CalculateSuccessRate(playerDamage, monsterDamage *DamageRange, hitRates *HitRates, ttk *TimeToKillResult, survival *SurvivalResult) (float64, error)`
- [ ] Calculate offensive power component (40% weight)
- [ ] Calculate defensive power component (30% weight)
- [ ] Calculate hit advantage component (15% weight)
- [ ] Calculate flee advantage component (15% weight)
- [ ] Combine with weighted sum
- [ ] Cap at 0.0-1.0
- [ ] Return success rate as float64

### 2. Offensive Power Calculation

- [ ] Calculate player DPS: EffectiveDamage * ASPD * HitRate
- [ ] Compare to monster HP / 30 seconds (reasonable kill time)
- [ ] Formula: min(1.0, PlayerDPS / (MonsterHP / 30))
- [ ] Values near 1.0 = can kill quickly
- [ ] Values near 0.0 = takes very long to kill

### 3. Defensive Power Calculation

- [ ] Use survival rate directly
- [ ] Already capped at 0.0-1.0
- [ ] High survival = high defensive power

### 4. Hit Advantage Calculation

- [ ] Normalize player hit rate to 0.0-1.0 scale
- [ ] 50% hit rate = minimum acceptable (0.0)
- [ ] 95% hit rate = ideal (1.0)
- [ ] Formula: (PlayerHitRate - 0.50) / 0.45
- [ ] Cap at 0.0-1.0

### 5. Flee Advantage Calculation

- [ ] Normalize player flee rate to 0.0-1.0 scale
- [ ] 5% flee rate = minimum (0.0)
- [ ] 95% flee rate = ideal (1.0)
- [ ] Formula: (PlayerFleeRate - 0.05) / 0.90
- [ ] Cap at 0.0-1.0

### 6. Document Limitations

- [ ] This is a heuristic, not a simulation
- [ ] Does not account for skills, items, healing
- [ ] Does not account for mob assist, kiting, terrain
- [ ] Optimistic estimate (assumes perfect play)
- [ ] Use as relative comparison, not absolute probability

---

## Technical Implementation Guide

### Step 1: Implement CalculateSuccessRate

**File:** `internal/calculator/rates.go` (append to existing file)

```go
const (
	// Success rate component weights
	WeightOffensive = 0.40
	WeightDefensive = 0.30
	WeightHit       = 0.15
	WeightFlee      = 0.15
	
	// Normalization thresholds
	ReasonableKillTime = 30.0  // 30 seconds
	MinAcceptableHitRate = 0.50  // 50%
	MaxIdealHitRate = 0.95       // 95%
	MinFleeRate = 0.05           // 5%
	MaxFleeRate = 0.95           // 95%
)

// CalculateSuccessRate calculates overall matchup success rate (heuristic)
func (c *Calculator) CalculateSuccessRate(
	playerDamage *DamageRange,
	monsterHP int,
	aspd float64,
	hitRates *HitRates,
	survival *SurvivalResult,
) (float64, error) {
	// Validate inputs
	if err := c.validateSuccessRateInputs(playerDamage, monsterHP, aspd, hitRates, survival); err != nil {
		return 0.0, err
	}
	
	// Component 1: Offensive Power (40%)
	offensivePower := c.calculateOffensivePower(playerDamage, monsterHP, aspd, hitRates.PlayerHitRate)
	
	// Component 2: Defensive Power (30%)
	defensivePower := survival.SurvivalRate
	
	// Component 3: Hit Advantage (15%)
	hitAdvantage := c.calculateHitAdvantage(hitRates.PlayerHitRate)
	
	// Component 4: Flee Advantage (15%)
	fleeAdvantage := c.calculateFleeAdvantage(hitRates.PlayerFleeRate)
	
	// Weighted sum
	successRate := (offensivePower * WeightOffensive) +
		(defensivePower * WeightDefensive) +
		(hitAdvantage * WeightHit) +
		(fleeAdvantage * WeightFlee)
	
	// Cap at 0.0-1.0
	if successRate > 1.0 {
		successRate = 1.0
	} else if successRate < 0.0 {
		successRate = 0.0
	}
	
	return successRate, nil
}

// calculateOffensivePower calculates offensive power component
func (c *Calculator) calculateOffensivePower(damage *DamageRange, monsterHP int, aspd, hitRate float64) float64 {
	// Calculate effective DPS (damage * attacks/sec * hit rate)
	effectiveDPS := damage.Average * aspd * hitRate
	
	// Compare to "reasonable kill time" (30 seconds)
	expectedDPS := float64(monsterHP) / ReasonableKillTime
	
	// Offensive power = actual DPS / expected DPS
	offensivePower := effectiveDPS / expectedDPS
	
	// Cap at 1.0
	if offensivePower > 1.0 {
		offensivePower = 1.0
	} else if offensivePower < 0.0 {
		offensivePower = 0.0
	}
	
	return offensivePower
}

// calculateHitAdvantage normalizes hit rate to 0.0-1.0 scale
func (c *Calculator) calculateHitAdvantage(hitRate float64) float64 {
	// Normalize: 50% hit rate = 0.0, 95% hit rate = 1.0
	hitAdvantage := (hitRate - MinAcceptableHitRate) / (MaxIdealHitRate - MinAcceptableHitRate)
	
	// Cap at 0.0-1.0
	if hitAdvantage > 1.0 {
		hitAdvantage = 1.0
	} else if hitAdvantage < 0.0 {
		hitAdvantage = 0.0
	}
	
	return hitAdvantage
}

// calculateFleeAdvantage normalizes flee rate to 0.0-1.0 scale
func (c *Calculator) calculateFleeAdvantage(fleeRate float64) float64 {
	// Normalize: 5% flee rate = 0.0, 95% flee rate = 1.0
	fleeAdvantage := (fleeRate - MinFleeRate) / (MaxFleeRate - MinFleeRate)
	
	// Cap at 0.0-1.0
	if fleeAdvantage > 1.0 {
		fleeAdvantage = 1.0
	} else if fleeAdvantage < 0.0 {
		fleeAdvantage = 0.0
	}
	
	return fleeAdvantage
}

// validateSuccessRateInputs validates inputs for success rate calculation
func (c *Calculator) validateSuccessRateInputs(
	playerDamage *DamageRange,
	monsterHP int,
	aspd float64,
	hitRates *HitRates,
	survival *SurvivalResult,
) error {
	if playerDamage == nil {
		return fmt.Errorf("playerDamage cannot be nil")
	}
	if monsterHP <= 0 {
		return fmt.Errorf("monsterHP must be positive, got %d", monsterHP)
	}
	if aspd <= 0 {
		return fmt.Errorf("ASPD must be positive, got %.2f", aspd)
	}
	if hitRates == nil {
		return fmt.Errorf("hitRates cannot be nil")
	}
	if survival == nil {
		return fmt.Errorf("survival cannot be nil")
	}
	
	return nil
}
```

### Step 2: Write Tests

**File:** `internal/calculator/rates_test.go` (append to existing file)

```go
func TestCalculateSuccessRate_VeryEasy(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Poring (very easy matchup)
	playerDamage := &calculator.DamageRange{
		Min: 77, Max: 85, Average: 81.0,
	}
	monsterHP := 50
	aspd := 2.5
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.95,
		PlayerFleeRate: 0.80,
	}
	survival := &calculator.SurvivalResult{
		SurvivalRate: 1.0,
	}
	
	successRate, err := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, survival,
	)
	
	require.NoError(t, err)
	
	assert.Greater(t, successRate, 0.90, "Should be very easy matchup (>90%)")
	assert.LessOrEqual(t, successRate, 1.0, "Should be capped at 100%")
	
	t.Logf("Poring success rate: %.0f%%", successRate*100)
}

func TestCalculateSuccessRate_Dangerous(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Orc Warrior (dangerous matchup)
	playerDamage := &calculator.DamageRange{
		Min: 55, Max: 68, Average: 61.5,
	}
	monsterHP := 1434
	aspd := 2.5
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.75,
		PlayerFleeRate: 0.15,
	}
	survival := &calculator.SurvivalResult{
		SurvivalRate: 0.36,
	}
	
	successRate, err := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, survival,
	)
	
	require.NoError(t, err)
	
	assert.Less(t, successRate, 0.50, "Should be dangerous matchup (<50%)")
	assert.Greater(t, successRate, 0.20, "Should not be impossible")
	
	t.Logf("Orc Warrior success rate: %.0f%%", successRate*100)
}

func TestCalculateSuccessRate_ComponentWeights(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Test with known component values
	playerDamage := &calculator.DamageRange{Average: 100.0}
	monsterHP := 1000
	aspd := 2.0
	
	// Perfect offensive (kills in 5s, well under 30s)
	// DPS = 100 * 2.0 * 1.0 = 200
	// Expected DPS = 1000 / 30 = 33.3
	// Offensive = min(1.0, 200/33.3) = 1.0
	
	hitRates := &calculator.HitRates{
		PlayerHitRate:  1.0,  // Perfect hit rate
		PlayerFleeRate: 1.0,  // Perfect flee rate
	}
	
	survival := &calculator.SurvivalResult{
		SurvivalRate: 1.0,  // Perfect survival
	}
	
	successRate, err := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, survival,
	)
	
	require.NoError(t, err)
	
	// With all components at 1.0, success rate should be 1.0
	// 1.0*0.4 + 1.0*0.3 + 1.0*0.15 + 1.0*0.15 = 1.0
	assert.InDelta(t, 1.0, successRate, 0.01, "Perfect stats should give 100% success")
}

func TestCalculateSuccessRate_OffensivePowerVariation(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monsterHP := 1000
	aspd := 2.0
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.50,
	}
	survival := &calculator.SurvivalResult{
		SurvivalRate: 0.80,
	}
	
	// Test with different damage values
	tests := []struct {
		name   string
		damage float64
		minSuccess float64
		maxSuccess float64
	}{
		{"Very high damage", 200.0, 0.75, 0.90}, // Kills quickly
		{"High damage", 100.0, 0.65, 0.80},      // Kills in reasonable time
		{"Low damage", 20.0, 0.30, 0.50},        // Takes long to kill
		{"Very low damage", 5.0, 0.20, 0.40},    // Takes very long
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			playerDamage := &calculator.DamageRange{Average: tt.damage}
			
			successRate, err := calc.CalculateSuccessRate(
				playerDamage, monsterHP, aspd, hitRates, survival,
			)
			
			require.NoError(t, err)
			assert.GreaterOrEqual(t, successRate, tt.minSuccess)
			assert.LessOrEqual(t, successRate, tt.maxSuccess)
			
			t.Logf("%s (%.0f dmg): %.0f%% success", tt.name, tt.damage, successRate*100)
		})
	}
}

func TestCalculateSuccessRate_DefensivePowerImpact(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerDamage := &calculator.DamageRange{Average: 100.0}
	monsterHP := 1000
	aspd := 2.0
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.50,
	}
	
	// Test with different survival rates
	highSurvival := &calculator.SurvivalResult{SurvivalRate: 0.95}
	lowSurvival := &calculator.SurvivalResult{SurvivalRate: 0.20}
	
	highSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, highSurvival,
	)
	
	lowSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, lowSurvival,
	)
	
	// High survival should increase success rate
	assert.Greater(t, highSuccess, lowSuccess,
		"High survival rate should increase overall success")
	
	// Difference should be approximately 30% of survival difference (due to 30% weight)
	survivalDiff := highSurvival.SurvivalRate - lowSurvival.SurvivalRate
	successDiff := highSuccess - lowSuccess
	assert.InDelta(t, survivalDiff*0.30, successDiff, 0.10,
		"Success difference should reflect 30% weight of survival")
}

func TestCalculateSuccessRate_HitRateImpact(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerDamage := &calculator.DamageRange{Average: 100.0}
	monsterHP := 1000
	aspd := 2.0
	survival := &calculator.SurvivalResult{SurvivalRate: 0.80}
	
	// Test with different hit rates
	highHitRates := &calculator.HitRates{
		PlayerHitRate:  0.95,
		PlayerFleeRate: 0.50,
	}
	
	lowHitRates := &calculator.HitRates{
		PlayerHitRate:  0.60,
		PlayerFleeRate: 0.50,
	}
	
	highSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, highHitRates, survival,
	)
	
	lowSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, lowHitRates, survival,
	)
	
	// High hit rate should increase success
	assert.Greater(t, highSuccess, lowSuccess,
		"High hit rate should increase overall success")
}

func TestCalculateSuccessRate_FleeRateImpact(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerDamage := &calculator.DamageRange{Average: 100.0}
	monsterHP := 1000
	aspd := 2.0
	survival := &calculator.SurvivalResult{SurvivalRate: 0.80}
	
	// Test with different flee rates
	highFleeRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.90,
	}
	
	lowFleeRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.10,
	}
	
	highSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, highFleeRates, survival,
	)
	
	lowSuccess, _ := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, lowFleeRates, survival,
	)
	
	// High flee rate should increase success
	assert.Greater(t, highSuccess, lowSuccess,
		"High flee rate should increase overall success")
}

func TestCalculateSuccessRate_BalancedMatchup(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Balanced matchup (all components moderate)
	playerDamage := &calculator.DamageRange{Average: 50.0}
	monsterHP := 1000
	aspd := 2.0
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.75,
		PlayerFleeRate: 0.40,
	}
	survival := &calculator.SurvivalResult{
		SurvivalRate: 0.60,
	}
	
	successRate, err := calc.CalculateSuccessRate(
		playerDamage, monsterHP, aspd, hitRates, survival,
	)
	
	require.NoError(t, err)
	
	// Balanced matchup should be around 40-60%
	assert.Greater(t, successRate, 0.30)
	assert.Less(t, successRate, 0.70)
	
	t.Logf("Balanced matchup: %.0f%%", successRate*100)
}

func TestCalculateSuccessRate_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validDamage := &calculator.DamageRange{Average: 100.0}
	validHP := 1000
	validASPD := 2.0
	validRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.50,
	}
	validSurvival := &calculator.SurvivalResult{SurvivalRate: 0.80}
	
	tests := []struct {
		name     string
		damage   *calculator.DamageRange
		hp       int
		aspd     float64
		rates    *calculator.HitRates
		survival *calculator.SurvivalResult
	}{
		{"Nil damage", nil, validHP, validASPD, validRates, validSurvival},
		{"Zero HP", validDamage, 0, validASPD, validRates, validSurvival},
		{"Negative HP", validDamage, -100, validASPD, validRates, validSurvival},
		{"Zero ASPD", validDamage, validHP, 0.0, validRates, validSurvival},
		{"Negative ASPD", validDamage, validHP, -1.0, validRates, validSurvival},
		{"Nil hit rates", validDamage, validHP, validASPD, nil, validSurvival},
		{"Nil survival", validDamage, validHP, validASPD, validRates, nil},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateSuccessRate(
				tt.damage, tt.hp, tt.aspd, tt.rates, tt.survival,
			)
			assert.Error(t, err)
		})
	}
}

func TestCalculateSuccessRate_RangeBounds(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monsterHP := 1000
	aspd := 2.0
	
	// Test extreme scenarios to ensure 0.0-1.0 bounds
	tests := []struct {
		name     string
		damage   float64
		rates    *calculator.HitRates
		survival float64
	}{
		{
			"Perfect scenario",
			1000.0,
			&calculator.HitRates{PlayerHitRate: 1.0, PlayerFleeRate: 1.0},
			1.0,
		},
		{
			"Terrible scenario",
			1.0,
			&calculator.HitRates{PlayerHitRate: 0.05, PlayerFleeRate: 0.05},
			0.0,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			playerDamage := &calculator.DamageRange{Average: tt.damage}
			survival := &calculator.SurvivalResult{SurvivalRate: tt.survival}
			
			successRate, err := calc.CalculateSuccessRate(
				playerDamage, monsterHP, aspd, tt.rates, survival,
			)
			
			require.NoError(t, err)
			assert.GreaterOrEqual(t, successRate, 0.0, "Should not be below 0%")
			assert.LessOrEqual(t, successRate, 1.0, "Should not exceed 100%")
		})
	}
}

func TestCalculateSuccessRate_RealisticScenarios(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	scenarios := []struct {
		name           string
		damage         float64
		hp             int
		aspd           float64
		hitRate        float64
		fleeRate       float64
		survival       float64
		expectedMin    float64
		expectedMax    float64
	}{
		{
			name: "Easy farm (Poring)",
			damage: 81.0, hp: 50, aspd: 2.5,
			hitRate: 0.95, fleeRate: 0.80, survival: 1.0,
			expectedMin: 0.90, expectedMax: 1.0,
		},
		{
			name: "Moderate challenge",
			damage: 75.0, hp: 800, aspd: 2.0,
			hitRate: 0.80, fleeRate: 0.50, survival: 0.70,
			expectedMin: 0.55, expectedMax: 0.75,
		},
		{
			name: "Dangerous fight (Orc Warrior)",
			damage: 61.5, hp: 1434, aspd: 2.5,
			hitRate: 0.75, fleeRate: 0.15, survival: 0.36,
			expectedMin: 0.30, expectedMax: 0.45,
		},
		{
			name: "Extremely difficult",
			damage: 30.0, hp: 2000, aspd: 1.5,
			hitRate: 0.60, fleeRate: 0.10, survival: 0.15,
			expectedMin: 0.10, expectedMax: 0.30,
		},
	}
	
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			playerDamage := &calculator.DamageRange{Average: scenario.damage}
			hitRates := &calculator.HitRates{
				PlayerHitRate:  scenario.hitRate,
				PlayerFleeRate: scenario.fleeRate,
			}
			survival := &calculator.SurvivalResult{
				SurvivalRate: scenario.survival,
			}
			
			successRate, err := calc.CalculateSuccessRate(
				playerDamage, scenario.hp, scenario.aspd, hitRates, survival,
			)
			
			require.NoError(t, err)
			assert.GreaterOrEqual(t, successRate, scenario.expectedMin,
				"%s: success rate too low", scenario.name)
			assert.LessOrEqual(t, successRate, scenario.expectedMax,
				"%s: success rate too high", scenario.name)
			
			t.Logf("%s: %.0f%% success", scenario.name, successRate*100)
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] Very easy matchup - verify >90% success
- [ ] Dangerous matchup - verify 20-50% success
- [ ] Component weights - verify formula correctness
- [ ] Offensive power variation - verify impact on success
- [ ] Defensive power impact - verify 30% weight
- [ ] Hit rate impact - verify affects success
- [ ] Flee rate impact - verify affects success
- [ ] Balanced matchup - verify moderate success
- [ ] Invalid inputs - verify errors
- [ ] Range bounds - verify 0.0-1.0 capping
- [ ] Realistic scenarios - verify against validation data
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <1µs per call
- No allocations
- Simple arithmetic operations

---

## Definition of Done

- [ ] CalculateSuccessRate implemented in `rates.go`
- [ ] Component calculation functions implemented
- [ ] Weight constants defined
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Success rate capped at 0.0-1.0
- [ ] Realistic results for validation scenarios
- [ ] Heuristic limitations documented
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Heuristic Nature
- ❌ Treating as precise probability
- ❌ Expecting exact predictions
- ✅ Document as relative comparison
- ✅ Use for ranking/sorting, not guarantees

### Component Weights
- ❌ Equal weighting (all 25%)
- ❌ Arbitrary weights
- ✅ Offense most important (40%)
- ✅ Defense second (30%)
- ✅ Accuracy matters less (15% each)

### Normalization
- ❌ Using raw values without normalization
- ❌ Wrong min/max thresholds
- ✅ Normalize all components to 0.0-1.0
- ✅ Use meaningful thresholds (50% hit rate minimum)

---

## References

- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)
- [Validation Data](../../../test/fixtures/validation/iro_formulas.json)
- All previous US-3.x stories

---

## Next Steps

After completing this story:
1. **US-3.10**: Analyze Complete Matchup (uses success rate as main metric)
2. **US-3.11**: Validation Against Known Scenarios (validates success rate predictions)
3. Future: Refine weights based on user feedback
