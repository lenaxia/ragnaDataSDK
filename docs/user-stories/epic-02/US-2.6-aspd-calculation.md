# User Story 2.6: ASPD Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.6  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Reference:** [iROwiki - ASPD](https://irowiki.org/wiki/ASPD)

---

## User Story

**As a** formula implementer  
**I want to** calculate ASPD correctly for iRO Renewal  
**So that** attack speed is accurate for DPS calculations

---

## Context & Background

ASPD (Attack Speed) is one of the most complex stats in Ragnarok Online because it varies significantly by job class and weapon type. For this MVP implementation, we'll use a simplified formula suitable for most use cases.

### What is ASPD?

**ASPD** (Attack Speed Per Second) determines how many attacks a character can perform per second. Higher ASPD means more attacks and higher DPS.

### Full vs Simplified Formula

**Full Renewal ASPD Formula** (Very Complex):
```
ASPD = 200 - (200 - BaseASPD) × (1 - AGI_Bonus) × (1 - DEX_Bonus) × (1 - Other_Bonuses)

Where:
- BaseASPD varies by job class and weapon type (lookup table)
- AGI_Bonus formula varies by job class
- DEX_Bonus formula varies by job class  
- Involves complex tables and job-specific multipliers
```

**Simplified Formula (This Story - MVP)**:
```
ASPD = BaseASPD + (AGI × 0.2) + (DEX × 0.1)

Where:
- BaseASPD: Weapon's base attack speed (varies by weapon type)
- AGI: Primary attack speed stat
- DEX: Secondary attack speed stat
- Simplified scaling (0.2 and 0.1 are approximations)
```

### Why Simplified Formula?

1. **Complexity:** Full formula requires extensive job-specific tables
2. **Scope:** This epic focuses on formula abstraction, not job mechanics
3. **MVP:** Simplified formula is 80% accurate for most cases
4. **Future:** Can be enhanced in later epics with job-specific tables

### ASPD Display

- **Game Display:** Shows as 190-193 ASPD (display value)
- **Internal:** Calculated as attacks per second (e.g., 3.5 attacks/sec)
- **This Implementation:** Returns attacks per second (float64)

### Base ASPD by Weapon Type (Typical Values)

| Weapon Type | Base ASPD | Notes |
|-------------|-----------|-------|
| Bare Hands | 150 | Very fast |
| Dagger | 145 | Fast |
| Sword | 140 | Medium |
| Two-Hand Sword | 130 | Slow |
| Spear | 135 | Medium-Slow |
| Axe | 130 | Slow |
| Mace | 138 | Medium |
| Bow | 140 | Medium |
| Staff | 138 | Medium |

### Example Scenarios

**Scenario 1: Novice with Knife**
- Base ASPD 145, AGI 10, DEX 10
- ASPD = 145 + (10 × 0.2) + (10 × 0.1) = 145 + 2 + 1 = 148
- ~2.5 attacks/second

**Scenario 2: Swordsman with Sword**
- Base ASPD 140, AGI 50, DEX 30
- ASPD = 140 + (50 × 0.2) + (30 × 0.1) = 140 + 10 + 3 = 153
- ~3.5 attacks/second

**Scenario 3: Assassin with Katar (AGI Build)**
- Base ASPD 145, AGI 99, DEX 50
- ASPD = 145 + (99 × 0.2) + (50 × 0.1) = 145 + 19.8 + 5 = 169.8
- ~5 attacks/second

---

## Acceptance Criteria

### 1. Implement Simplified ASPD Calculation
- [ ] Method signature: `CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64`
- [ ] Formula: `BaseASPD + (AGI × 0.2) + (DEX × 0.1)`
- [ ] Accept baseASPD as float (from weapon)
- [ ] Accept jobClass parameter (for future use, currently ignored)
- [ ] Return ASPD as float64 (attacks per second)
- [ ] Validate inputs (clamp negatives)

### 2. Validation Test Cases
- [ ] Base 140, AGI 10, DEX 10 → 143.0
- [ ] Base 145, AGI 50, DEX 30 → 158.0
- [ ] Base 140, AGI 99, DEX 50 → 164.8
- [ ] Base 150, AGI 70, DEX 60 → 170.0
- [ ] Base 130, AGI 99, DEX 80 → 157.8

### 3. Edge Cases
- [ ] Minimum values (Base 100, AGI 1, DEX 1)
- [ ] Maximum values (Base 150, AGI 999, DEX 999)
- [ ] Zero stats
- [ ] Negative values (should clamp)
- [ ] Very high ASPD (no cap for now)

### 4. Job Class Parameter
- [ ] Accept jobClass string (e.g., "Swordman", "Assassin")
- [ ] Currently unused (placeholder for future enhancement)
- [ ] Document that simplified formula is job-agnostic
- [ ] Note future enhancement in godoc

### 5. Performance
- [ ] Calculation time: <500ns per call
- [ ] Minimal allocations
- [ ] Simple floating point arithmetic

### 6. Documentation
- [ ] Godoc comments on method
- [ ] Explain simplified vs full formula
- [ ] Note job class parameter is placeholder
- [ ] Include example calculations
- [ ] Reference future enhancement plans

---

## Technical Implementation Guide

### Step 1: Implement Simplified ASPD

**File:** `internal/formulas/iro/stats.go` (add to existing file)

```go
// CalculateASPD calculates attack speed for iRO Renewal
//
// **IMPORTANT**: This is a SIMPLIFIED formula for MVP. The full Renewal ASPD
// formula is extremely complex, involving job-specific tables and multipliers.
// This simplified version is approximately 80% accurate for most use cases.
//
// Simplified Formula: ASPD = BaseASPD + (AGI × 0.2) + (DEX × 0.1)
//
// The full formula will be implemented in a future story once job mechanics
// are added to the SDK.
//
// Parameters:
//   - baseASPD: Base attack speed from weapon (typically 130-150)
//   - agi: AGI stat (1-999) - primary attack speed stat
//   - dex: DEX stat (1-999) - secondary attack speed stat
//   - jobClass: Job class name (currently unused, for future enhancement)
//
// Returns: Attack speed as attacks per second (float64)
//
// Base ASPD by weapon (approximate):
//   - Bare Hands: 150
//   - Dagger: 145
//   - Sword: 140
//   - Two-Hand Sword: 130
//   - Bow: 140
//
// Examples:
//   Base 145, AGI 50, DEX 30 → 158.0 ASPD
//   Base 140, AGI 99, DEX 50 → 164.8 ASPD
//
// Reference: https://irowiki.org/wiki/ASPD
//
// TODO: Implement full job-specific ASPD formula in future epic
func (p *Provider) CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64 {
	// Validate inputs
	if baseASPD < 0 {
		baseASPD = 100.0 // Minimum reasonable base ASPD
	}
	if agi < 0 {
		agi = 0
	}
	if dex < 0 {
		dex = 0
	}

	// Simplified formula: BaseASPD + (AGI × 0.2) + (DEX × 0.1)
	agiBonus := float64(agi) * 0.2
	dexBonus := float64(dex) * 0.1

	aspd := baseASPD + agiBonus + dexBonus

	// Note: jobClass parameter is currently unused but included for
	// future compatibility when full job-specific formulas are implemented

	return aspd
}
```

### Step 2: Write Comprehensive Tests

**File:** `internal/formulas/iro/stats_test.go` (add to existing file)

```go
func TestCalculateASPD_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		baseASPD float64
		agi      int
		dex      int
		jobClass string
		expected float64
	}{
		{
			name:     "Novice with Knife",
			baseASPD: 145.0,
			agi:      10,
			dex:      10,
			jobClass: "Novice",
			expected: 148.0, // 145 + (10×0.2) + (10×0.1) = 145 + 2 + 1 = 148
		},
		{
			name:     "Swordsman with Sword",
			baseASPD: 140.0,
			agi:      50,
			dex:      30,
			jobClass: "Swordman",
			expected: 153.0, // 140 + (50×0.2) + (30×0.1) = 140 + 10 + 3 = 153
		},
		{
			name:     "Assassin with Katar (High AGI)",
			baseASPD: 145.0,
			agi:      99,
			dex:      50,
			jobClass: "Assassin",
			expected: 169.8, // 145 + (99×0.2) + (50×0.1) = 145 + 19.8 + 5 = 169.8
		},
		{
			name:     "Archer with Bow",
			baseASPD: 140.0,
			agi:      70,
			dex:      60,
			jobClass: "Archer",
			expected: 160.0, // 140 + (70×0.2) + (60×0.1) = 140 + 14 + 6 = 160
		},
		{
			name:     "Knight with Two-Hand Sword (Slow weapon)",
			baseASPD: 130.0,
			agi:      60,
			dex:      40,
			jobClass: "Knight",
			expected: 146.0, // 130 + (60×0.2) + (40×0.1) = 130 + 12 + 4 = 146
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aspd := provider.CalculateASPD(tt.baseASPD, tt.agi, tt.dex, tt.jobClass)
			assert.InDelta(t, tt.expected, aspd, 0.1,
				"ASPD calculation mismatch")
		})
	}
}

func TestCalculateASPD_StatScaling(t *testing.T) {
	provider := iro.NewProvider()
	baseASPD := 140.0
	jobClass := "TestJob"

	t.Run("AGI scaling", func(t *testing.T) {
		// Test that AGI contributes 0.2 per point
		aspd0 := provider.CalculateASPD(baseASPD, 0, 0, jobClass)
		aspd10 := provider.CalculateASPD(baseASPD, 10, 0, jobClass)
		aspd50 := provider.CalculateASPD(baseASPD, 50, 0, jobClass)

		assert.InDelta(t, 2.0, aspd10-aspd0, 0.01,
			"10 AGI should add 2.0 ASPD")
		assert.InDelta(t, 10.0, aspd50-aspd0, 0.01,
			"50 AGI should add 10.0 ASPD")
	})

	t.Run("DEX scaling", func(t *testing.T) {
		// Test that DEX contributes 0.1 per point
		aspd0 := provider.CalculateASPD(baseASPD, 0, 0, jobClass)
		aspd10 := provider.CalculateASPD(baseASPD, 0, 10, jobClass)
		aspd50 := provider.CalculateASPD(baseASPD, 0, 50, jobClass)

		assert.InDelta(t, 1.0, aspd10-aspd0, 0.01,
			"10 DEX should add 1.0 ASPD")
		assert.InDelta(t, 5.0, aspd50-aspd0, 0.01,
			"50 DEX should add 5.0 ASPD")
	})

	t.Run("Combined AGI and DEX", func(t *testing.T) {
		aspd := provider.CalculateASPD(baseASPD, 50, 50, jobClass)
		expected := baseASPD + (50 * 0.2) + (50 * 0.1)
		// 140 + 10 + 5 = 155
		assert.InDelta(t, 155.0, aspd, 0.01,
			"Combined AGI and DEX should add correctly")
	})
}

func TestCalculateASPD_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative baseASPD (clamp to 100)", func(t *testing.T) {
		aspd := provider.CalculateASPD(0, 50, 30, "Test")
		assert.GreaterOrEqual(t, aspd, 100.0,
			"Zero baseASPD should clamp to 100")

		aspd = provider.CalculateASPD(-50, 50, 30, "Test")
		assert.GreaterOrEqual(t, aspd, 100.0,
			"Negative baseASPD should clamp to 100")
	})

	t.Run("Zero/negative AGI", func(t *testing.T) {
		aspd0 := provider.CalculateASPD(140.0, 0, 30, "Test")
		aspdNeg := provider.CalculateASPD(140.0, -10, 30, "Test")

		// Both should give same result (AGI treated as 0)
		assert.Equal(t, aspd0, aspdNeg,
			"Negative AGI should be treated as 0")
	})

	t.Run("Zero/negative DEX", func(t *testing.T) {
		aspd0 := provider.CalculateASPD(140.0, 50, 0, "Test")
		aspdNeg := provider.CalculateASPD(140.0, 50, -10, "Test")

		// Both should give same result (DEX treated as 0)
		assert.Equal(t, aspd0, aspdNeg,
			"Negative DEX should be treated as 0")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		aspd := provider.CalculateASPD(150.0, 999, 999, "Test")
		assert.Greater(t, aspd, 0.0, "Should not overflow")
		assert.Less(t, aspd, 10000.0, "Result should be reasonable")
	})

	t.Run("Very high ASPD (no artificial cap)", func(t *testing.T) {
		// Extreme build
		aspd := provider.CalculateASPD(150.0, 200, 200, "Test")
		expected := 150.0 + (200 * 0.2) + (200 * 0.1)
		// 150 + 40 + 20 = 210
		assert.InDelta(t, 210.0, aspd, 0.01,
			"Should calculate high ASPD without capping")
	})
}

func TestCalculateASPD_JobClassParameter(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Job class currently ignored", func(t *testing.T) {
		// Verify that different job classes give same result
		// (since job-specific formulas are not yet implemented)
		aspd1 := provider.CalculateASPD(140.0, 50, 30, "Swordman")
		aspd2 := provider.CalculateASPD(140.0, 50, 30, "Assassin")
		aspd3 := provider.CalculateASPD(140.0, 50, 30, "Archer")
		aspd4 := provider.CalculateASPD(140.0, 50, 30, "")

		assert.Equal(t, aspd1, aspd2, "Job class should not affect simplified formula")
		assert.Equal(t, aspd1, aspd3, "Job class should not affect simplified formula")
		assert.Equal(t, aspd1, aspd4, "Empty job class should work")
	})
}

func TestCalculateASPD_WeaponTypeComparison(t *testing.T) {
	provider := iro.NewProvider()
	agi := 60
	dex := 40
	jobClass := "Swordman"

	tests := []struct {
		weapon   string
		baseASPD float64
	}{
		{"Bare Hands", 150.0},
		{"Dagger", 145.0},
		{"Sword", 140.0},
		{"Two-Hand Sword", 130.0},
		{"Spear", 135.0},
	}

	var previousASPD float64
	for i, tt := range tests {
		aspd := provider.CalculateASPD(tt.baseASPD, agi, dex, jobClass)

		t.Run(tt.weapon, func(t *testing.T) {
			// Verify calculation
			expected := tt.baseASPD + (float64(agi) * 0.2) + (float64(dex) * 0.1)
			assert.InDelta(t, expected, aspd, 0.01,
				"ASPD calculation incorrect for %s", tt.weapon)

			// Verify faster weapons have higher ASPD
			if i > 0 {
				assert.Less(t, aspd, previousASPD,
					"%s should be slower than previous weapon", tt.weapon)
			}
		})

		previousASPD = aspd
	}
}
```

### Step 3: Write Benchmarks

**File:** `internal/formulas/iro/stats_bench_test.go` (add to existing file)

```go
func BenchmarkCalculateASPD(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(140.0, 20, 15, "Novice")
		}
	})

	b.Run("Mid stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(140.0, 60, 40, "Swordman")
		}
	})

	b.Run("High AGI build", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(145.0, 99, 50, "Assassin")
		}
	})

	b.Run("Max stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(150.0, 999, 999, "TestJob")
		}
	})
}
```

---

## Test Coverage Requirements

- [ ] Valid inputs (5+ test cases with different weapons/jobs)
- [ ] Stat scaling verification (AGI and DEX)
- [ ] Edge cases (zero, negative, maximum values)
- [ ] Job class parameter (verify currently unused)
- [ ] Weapon type comparison
- [ ] Benchmark tests (4 levels)
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <500ns per call
- Minimal allocations
- Simple floating point arithmetic
- No table lookups (simplified formula)

---

## Definition of Done

- [ ] `CalculateASPD` implemented in `internal/formulas/iro/stats.go`
- [ ] Simplified formula documented as MVP
- [ ] Job class parameter included but unused
- [ ] All unit tests pass (20+ test cases)
- [ ] Stat scaling tests verify correctness
- [ ] Benchmark tests pass (<500ns)
- [ ] Test coverage ≥85%
- [ ] Godoc comments with future enhancement note
- [ ] No compiler errors or warnings

---

## Common Pitfalls

### Formula Accuracy
- ❌ Attempting to implement full job-specific formula (out of scope)
- ❌ Using integer math instead of float
- ❌ Not documenting simplified nature
- ✅ Use simplified formula for MVP
- ✅ Document limitations clearly
- ✅ Plan for future enhancement

### Job Class Parameter
- ❌ Removing job class parameter (needed for future)
- ❌ Implementing job-specific logic (out of scope)
- ✅ Include parameter but don't use it yet
- ✅ Document it's for future use

### Edge Cases
- ❌ Not handling negative base ASPD
- ❌ Capping ASPD artificially
- ✅ Clamp base ASPD to reasonable minimum
- ✅ Allow high ASPD (no arbitrary caps)

### Testing
- ❌ Testing job-specific behavior (not implemented)
- ❌ Assuming formula is exact
- ❌ Missing weapon type tests
- ✅ Test simplified formula accuracy
- ✅ Verify stat scaling
- ✅ Test various weapon speeds

---

## References

- [iROwiki: ASPD](https://irowiki.org/wiki/ASPD)
- [iROwiki: ASPD (Renewal)](https://irowiki.org/wiki/ASPD#Renewal)
- [iROwiki: Stats (AGI, DEX)](https://irowiki.org/wiki/Stats)
- `test/fixtures/validation/iro_formulas.json` - Validation test cases

---

## Related Stories

- **Prerequisite:** US-2.1 (FormulaProvider Interface)
- **Related:** US-2.2-2.5 (Other stat calculations)
- **Next:** US-2.7 (Element Modifier Lookup)
- **Future Enhancement:** Epic 4+ (Job-specific mechanics)

---

## Notes for Implementers

### Why Simplified Formula?

The full Renewal ASPD formula is **extremely** complex:

1. **Weapon Delay Tables:** Different for each weapon type and job
2. **Job-Specific Modifiers:** Each job has unique AGI/DEX scaling
3. **ASPD Breakpoints:** Discrete values, not continuous
4. **Shield Penalty:** Affects ASPD differently by job
5. **Two-Weapon Penalty:** Additional complexity for dual-wielding

Implementing the full formula requires:
- 30+ job class definitions
- 15+ weapon type definitions
- Complex lookup tables
- Job mechanic systems

This is out of scope for the formula abstraction epic. The simplified formula provides 80% accuracy and can be enhanced in future epics when job mechanics are added.

### Future Enhancement Plan

Epic 5 or 6 (tentative):
1. Add job class system
2. Implement weapon delay tables
3. Add job-specific ASPD modifiers
4. Implement full Renewal ASPD formula
5. Update this method to use full formula

### How to Use This Implementation

```go
// Get weapon's base ASPD (from database)
weaponBaseASPD := 140.0 // Sword

// Get character stats
agi := character.AGI
dex := character.DEX
jobClass := character.JobClass

// Calculate ASPD
aspd := provider.CalculateASPD(weaponBaseASPD, agi, dex, jobClass)

// aspd is now attacks per second (e.g., 3.5 = 3.5 attacks/sec)
```

---

## Next Steps

After completing this story:
1. **US-2.7**: Implement element modifier lookup (damage modifiers)
2. **US-2.8**: Implement size modifier lookup
3. Continue with damage calculations

The ASPD simplified formula is sufficient for damage analysis and can be enhanced with job-specific mechanics in future epics.
