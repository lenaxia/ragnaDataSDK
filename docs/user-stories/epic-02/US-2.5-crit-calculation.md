# User Story 2.5: CRIT Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.5  
**Status:** Not Started  
**Priority:** High  
**Effort:** 0.5 days

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Reference:** [iROwiki - Critical](https://irowiki.org/wiki/Critical)

---

## User Story

**As a** formula implementer  
**I want to** calculate critical rate correctly for iRO Renewal  
**So that** crit chance is accurate for damage predictions

---

## Context & Background

Critical hits are special attacks that ignore DEF and have increased damage. Understanding critical rate is essential for combat analysis, especially for crit-focused builds like Assassins.

### What is Critical Rate?

**Critical Rate** (CRIT) is the base chance to land a critical hit on an attack. Critical hits:
- Ignore target's DEF (both hard and soft)
- Deal increased damage (typically 1.4x base damage)
- Cannot miss (always hit regardless of HIT vs FLEE)
- Are affected by target's LUK (reduces crit chance)

### Renewal CRIT Formula

```
CRIT = (LUK × 0.3) + Equipment/Skill Bonuses
```

**Converted to Percentage:**
```
CritRate% = CRIT / 10
```

**Example:**
- LUK 50, Bonus 10 → CRIT = (50 × 0.3) + 10 = 15 + 10 = 25
- Crit Rate = 25% chance to crit

### Critical vs Critical Rate

**Important Distinction:**
- **CRIT stat:** The raw critical value (e.g., 25)
- **Crit Rate:** The percentage chance (e.g., 25%)
- This story calculates the **raw CRIT value** as a percentage (0.0-1.0)

### Key Differences from Pre-Renewal

| Aspect | Pre-Renewal | Renewal |
|--------|-------------|---------|
| Base Formula | LUK × 0.3 | LUK × 0.3 (same) |
| Target LUK | No effect | Reduces crit chance |
| Perfect Dodge | Separate | Separate (still exists) |
| Display | CRIT value | CRIT value |

### How It's Used

The raw CRIT calculated here is used in **US-2.10** to calculate the actual crit rate against a specific target:

```
FinalCritRate = (AttackerCRIT - DefenderLUK × 0.2) / 10
```

### Example Scenarios

**Scenario 1: Low LUK Novice**
- LUK 5, Bonus 0
- CRIT = (5 × 0.3) + 0 = 1.5
- Crit Rate = 0.015 (1.5%)

**Scenario 2: Mid LUK Thief**
- LUK 50, Bonus 10
- CRIT = (50 × 0.3) + 10 = 15 + 10 = 25
- Crit Rate = 0.25 (25%)

**Scenario 3: High LUK Assassin**
- LUK 100, Bonus 30
- CRIT = (100 × 0.3) + 30 = 30 + 30 = 60
- Crit Rate = 0.60 (60%)

**Scenario 4: Critical Build**
- LUK 120, Bonus 50 (equipment + buffs)
- CRIT = (120 × 0.3) + 50 = 36 + 50 = 86
- Crit Rate = 0.86 (86%)

---

## Acceptance Criteria

### 1. Implement CRIT Calculation
- [ ] Method signature: `CalculateCRIT(luk, bonus int) float64`
- [ ] Formula: `(LUK × 0.3 + bonus) / 100`
- [ ] Return as percentage (0.0 to 1.0)
- [ ] Use floating point for the 0.3 multiplier
- [ ] Validate inputs (clamp negatives)

### 2. Validation Test Cases
- [ ] LUK 0, Bonus 0 → 0.0 (0%)
- [ ] LUK 10, Bonus 0 → 0.03 (3%)
- [ ] LUK 50, Bonus 10 → 0.25 (25%)
- [ ] LUK 100, Bonus 20 → 0.50 (50%)
- [ ] LUK 120, Bonus 30 → 0.66 (66%)
- [ ] LUK 150, Bonus 50 → 0.95 (95%)

### 3. Edge Cases
- [ ] Minimum values (LUK 0, bonus 0) → 0.0
- [ ] Negative LUK (clamp to 0) → 0.0
- [ ] Negative bonus (clamp to 0)
- [ ] Maximum values (LUK 999, bonus 100)
- [ ] Values over 100% (allowed, but rare in practice)

### 4. Floating Point Precision
- [ ] LUK 1 → 0.003 (0.3%)
- [ ] LUK 33 → 0.099 (9.9%)
- [ ] LUK 67 → 0.201 (20.1%)
- [ ] Precision to 3 decimal places minimum

### 5. Performance
- [ ] Calculation time: <100ns per call
- [ ] Minimal allocations
- [ ] Simple floating point operations

### 6. Documentation
- [ ] Godoc comments on method
- [ ] Explain critical hits
- [ ] Reference iROwiki
- [ ] Include example calculations
- [ ] Note return value is percentage (0.0-1.0)

---

## Technical Implementation Guide

### Step 1: Implement CRIT Calculation

**File:** `internal/formulas/iro/stats.go` (add to existing file)

```go
// CalculateCRIT calculates critical rate for iRO Renewal
//
// CRIT determines the base chance to land a critical hit. Critical hits:
//   - Ignore target's DEF (both hard and soft)
//   - Deal increased damage (typically 1.4x)
//   - Cannot miss (always hit)
//   - Are affected by target's LUK (reduces crit chance)
//
// Formula: CRIT = (LUK × 0.3 + Bonus) / 100
//
// Parameters:
//   - luk: LUK stat (0-999) - primary crit stat
//   - bonus: Equipment/skill crit bonuses
//
// Returns: Critical rate as percentage (0.0-1.0)
//   0.0 = 0% crit chance
//   0.25 = 25% crit chance
//   1.0 = 100% crit chance
//
// Final Crit Rate (vs target, see US-2.10):
//   FinalCritRate = (AttackerCRIT - DefenderLUK × 0.2) / 10
//
// Examples:
//   LUK 50, Bonus 10  → 0.25 (25% crit)
//   LUK 100, Bonus 20 → 0.50 (50% crit)
//   LUK 120, Bonus 30 → 0.66 (66% crit)
//
// Reference: https://irowiki.org/wiki/Critical
func (p *Provider) CalculateCRIT(luk, bonus int) float64 {
	// Validate inputs
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// CRIT = (LUK × 0.3) + Bonus
	crit := float64(luk)*0.3 + float64(bonus)

	// Convert to percentage (0.0-1.0)
	// Divide by 100 to convert CRIT value to rate
	critRate := crit / 100.0

	return critRate
}
```

### Step 2: Write Comprehensive Tests

**File:** `internal/formulas/iro/stats_test.go` (add to existing file)

```go
func TestCalculateCRIT_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		luk      int
		bonus    int
		expected float64
	}{
		{
			name:     "LUK 0, Bonus 0 (minimum)",
			luk:      0,
			bonus:    0,
			expected: 0.0, // (0 × 0.3 + 0) / 100 = 0
		},
		{
			name:     "LUK 10, Bonus 0",
			luk:      10,
			bonus:    0,
			expected: 0.03, // (10 × 0.3 + 0) / 100 = 3 / 100 = 0.03
		},
		{
			name:     "LUK 50, Bonus 10",
			luk:      50,
			bonus:    10,
			expected: 0.25, // (50 × 0.3 + 10) / 100 = 25 / 100 = 0.25
		},
		{
			name:     "LUK 100, Bonus 20",
			luk:      100,
			bonus:    20,
			expected: 0.50, // (100 × 0.3 + 20) / 100 = 50 / 100 = 0.50
		},
		{
			name:     "LUK 120, Bonus 30",
			luk:      120,
			bonus:    30,
			expected: 0.66, // (120 × 0.3 + 30) / 100 = 66 / 100 = 0.66
		},
		{
			name:     "LUK 150, Bonus 50",
			luk:      150,
			bonus:    50,
			expected: 0.95, // (150 × 0.3 + 50) / 100 = 95 / 100 = 0.95
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			crit := provider.CalculateCRIT(tt.luk, tt.bonus)
			assert.InDelta(t, tt.expected, crit, 0.001,
				"CRIT calculation mismatch")
		})
	}
}

func TestCalculateCRIT_FloatingPointPrecision(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		luk      int
		bonus    int
		expected float64
	}{
		{1, 0, 0.003},   // 0.3 / 100
		{5, 0, 0.015},   // 1.5 / 100
		{33, 0, 0.099},  // 9.9 / 100
		{67, 0, 0.201},  // 20.1 / 100
		{99, 0, 0.297},  // 29.7 / 100
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			crit := provider.CalculateCRIT(tt.luk, tt.bonus)
			assert.InDelta(t, tt.expected, crit, 0.001,
				"CRIT precision incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateCRIT_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Negative LUK (clamp to 0)", func(t *testing.T) {
		crit := provider.CalculateCRIT(-10, 0)
		assert.Equal(t, 0.0, crit, "Negative LUK should result in 0 crit")
	})

	t.Run("Negative bonus (clamp to 0)", func(t *testing.T) {
		crit := provider.CalculateCRIT(50, -20)
		expected := 50 * 0.3 / 100.0 // Only LUK contribution
		assert.InDelta(t, expected, crit, 0.001,
			"Negative bonus should clamp to 0")
	})

	t.Run("Zero LUK with bonus", func(t *testing.T) {
		crit := provider.CalculateCRIT(0, 30)
		expected := 0.30 // Only bonus: 30 / 100 = 0.30
		assert.Equal(t, expected, crit,
			"Zero LUK with bonus should give bonus crit")
	})

	t.Run("High values (over 100%)", func(t *testing.T) {
		crit := provider.CalculateCRIT(200, 100)
		// (200 × 0.3 + 100) / 100 = 160 / 100 = 1.6 (160%)
		assert.Greater(t, crit, 1.0,
			"Should allow crit rate over 100% (rare but possible)")
		assert.InDelta(t, 1.6, crit, 0.001, "High crit calculation incorrect")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		crit := provider.CalculateCRIT(999, 100)
		assert.Greater(t, crit, 0.0, "Should not overflow")
		assert.Less(t, crit, 10.0, "Result should be reasonable")
	})
}

func TestCalculateCRIT_RangeValidation(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Typical player ranges", func(t *testing.T) {
		// Low LUK build (STR/VIT focus)
		critLow := provider.CalculateCRIT(20, 5)
		assert.Less(t, critLow, 0.15,
			"Low LUK should have <15% crit")

		// Medium LUK build (balanced)
		critMed := provider.CalculateCRIT(50, 15)
		assert.InDelta(t, 0.30, critMed, 0.10,
			"Medium LUK should have ~30% crit")

		// High LUK build (crit-focused)
		critHigh := provider.CalculateCRIT(100, 30)
		assert.Greater(t, critHigh, 0.50,
			"High LUK should have >50% crit")
	})
}

func TestCalculateCRIT_BonusImpact(t *testing.T) {
	provider := iro.NewProvider()

	baseLuk := 50
	baseBonus := 0

	// Test bonus scaling
	crit0 := provider.CalculateCRIT(baseLuk, baseBonus)
	crit10 := provider.CalculateCRIT(baseLuk, baseBonus+10)
	crit20 := provider.CalculateCRIT(baseLuk, baseBonus+20)

	// Each +10 bonus should add 0.10 (10%) to crit rate
	assert.InDelta(t, 0.10, crit10-crit0, 0.001,
		"+10 bonus should add 10% crit")
	assert.InDelta(t, 0.20, crit20-crit0, 0.001,
		"+20 bonus should add 20% crit")
}
```

### Step 3: Write Benchmarks

**File:** `internal/formulas/iro/stats_bench_test.go` (add to existing file)

```go
func BenchmarkCalculateCRIT(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(20, 5)
		}
	})

	b.Run("Mid LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(50, 15)
		}
	})

	b.Run("High LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(100, 30)
		}
	})

	b.Run("Max LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(999, 100)
		}
	})
}
```

---

## Test Coverage Requirements

- [ ] Valid inputs (6+ test cases)
- [ ] Floating point precision (5+ test cases)
- [ ] Edge cases (negative, zero, high values)
- [ ] Range validation (typical player values)
- [ ] Bonus impact testing
- [ ] Benchmark tests (4 levels)
- [ ] Coverage: 90%+

---

## Performance Targets

- Calculation time: <100ns per call
- Minimal allocations (floating point operations)
- Simple arithmetic only

---

## Definition of Done

- [ ] `CalculateCRIT` implemented in `internal/formulas/iro/stats.go`
- [ ] All unit tests pass (20+ test cases)
- [ ] Floating point precision tests verify correctness
- [ ] Benchmark tests pass (<100ns)
- [ ] Test coverage ≥90%
- [ ] Godoc comments added with examples
- [ ] Returns percentage (0.0-1.0) not raw value
- [ ] Matches iROwiki formula exactly
- [ ] No compiler errors or warnings

---

## Common Pitfalls

### Formula Accuracy
- ❌ Returning raw CRIT value (25) instead of rate (0.25)
- ❌ Forgetting the 0.3 multiplier
- ❌ Using integer division
- ✅ Use floating point: `float64(luk) * 0.3`
- ✅ Divide by 100 to get percentage
- ✅ Return as 0.0-1.0 range

### Return Value Format
- ❌ Returning CRIT as integer (25 instead of 0.25)
- ❌ Returning as percentage string ("25%")
- ✅ Return as float64 in range 0.0-1.0
- ✅ 0.25 means 25% crit rate

### Edge Cases
- ❌ Not handling negative values
- ❌ Panicking on high values
- ✅ Clamp LUK to minimum 0
- ✅ Allow values over 1.0 (>100%)

### Testing
- ❌ Not testing floating point precision
- ❌ Only testing round numbers
- ❌ Missing bonus impact tests
- ✅ Test fractional results (0.003, 0.297)
- ✅ Test bonus scaling
- ✅ Use InDelta for float comparison

---

## References

- [iROwiki: Critical](https://irowiki.org/wiki/Critical)
- [iROwiki: Stats (LUK)](https://irowiki.org/wiki/Stats#LUK)
- [iROwiki: Critical Hit](https://irowiki.org/wiki/Critical_Hit)
- `test/fixtures/validation/iro_formulas.json` - Validation test cases

---

## Related Stories

- **Prerequisite:** US-2.1 (FormulaProvider Interface)
- **Related:** US-2.4 (HIT/FLEE) - Also LUK-based
- **Next:** US-2.6 (ASPD Calculation)
- **Uses in:** US-2.10 (Crit Rate vs Target)

---

## Notes for Implementers

### Why Float64?

CRIT is the only stat calculation that uses floating point because:
1. The 0.3 multiplier creates fractional values
2. Percentage representation requires decimal precision
3. Allows sub-1% crit rates (e.g., 0.003 = 0.3%)

### Return Value Convention

All rate calculations in this SDK return percentages as 0.0-1.0:
- **0.0** = 0% chance
- **0.5** = 50% chance
- **1.0** = 100% chance
- **1.5** = 150% chance (rare, but possible with extreme builds)

This convention is used consistently in US-2.10 (hit rate) and later stories.

### Can CRIT Exceed 100%?

Yes! While rare, it's mathematically possible with:
- Very high LUK (150+)
- Multiple crit bonus equipment
- Buffs and foods

The formula doesn't cap at 100% because the **actual** crit rate depends on the target's LUK (which reduces crit chance). A 150% base crit might become 100% against a high-LUK target.

---

## Next Steps

After completing this story:
1. **US-2.6**: Implement ASPD calculation
2. **US-2.7**: Implement element modifier lookup
3. **US-2.10**: Use CRIT in final crit rate vs target calculation
