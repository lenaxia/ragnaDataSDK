# User Story 2.4: HIT/FLEE Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.4  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Reference:** [iROwiki - HIT](https://irowiki.org/wiki/HIT) and [FLEE](https://irowiki.org/wiki/FLEE)

---

## User Story

**As a** formula implementer  
**I want to** calculate HIT and FLEE accurately for iRO Renewal  
**So that** hit rate calculations are correct and combat outcomes can be predicted

---

## Context & Background

HIT and FLEE are the core stats that determine whether attacks land in Ragnarok Online. Understanding these stats is essential for combat analysis.

### HIT (Accuracy)

**Purpose:** Determines the chance to land physical attacks

**Renewal Formula:**
```
HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
```

**Components:**
- **BaseLevel:** Your character level (direct 1:1 contribution)
- **DEX:** Primary stat for accuracy
- **LUK:** Minor contribution (1/3 of value)
- **Bonuses:** Equipment, buffs, skills, food

**Example:**
- Level 50, DEX 50, LUK 30, Bonuses +10
- HIT = 50 + 50 + (30/3) + 10 = 50 + 50 + 10 + 10 = 120

### FLEE (Evasion)

**Purpose:** Determines the chance to dodge physical attacks

**Renewal Formula:**
```
FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
```

**Components:**
- **BaseLevel:** Your character level (direct 1:1 contribution)
- **AGI:** Primary stat for evasion
- **LUK:** Minor contribution (1/5 of value)
- **Bonuses:** Equipment, buffs, skills, food

**Example:**
- Level 50, AGI 50, LUK 30, Bonuses +10
- FLEE = 50 + 50 + (30/5) + 10 = 50 + 50 + 6 + 10 = 116

### Perfect Dodge

**Note:** Perfect Dodge is a separate mechanic calculated from LUK but is NOT part of the regular FLEE calculation. Perfect Dodge gives a percentage chance to completely avoid an attack regardless of HIT vs FLEE. This is implemented separately and not included in this story.

### Key Differences from Pre-Renewal

| Stat | Pre-Renewal | Renewal |
|------|-------------|---------|
| HIT Formula | DEX + BaseLevel | BaseLevel + DEX + LUK/3 |
| FLEE Formula | AGI + BaseLevel | BaseLevel + AGI + LUK/5 |
| LUK Impact | No direct impact | Contributes to both |

### Hit Rate Calculation (Preview)

The actual hit rate is calculated as:
```
HitRate = 80% + (AttackerHIT - DefenderFLEE)
```

This is implemented in **US-2.10**.

### Example Scenarios

**Scenario 1: Novice Character**
- Level 5, DEX 10, AGI 10, LUK 5, No bonuses
- HIT = 5 + 10 + (5/3) + 0 = 5 + 10 + 1 + 0 = 16
- FLEE = 5 + 10 + (5/5) + 0 = 5 + 10 + 1 + 0 = 16

**Scenario 2: DEX Archer**
- Level 70, DEX 99, AGI 40, LUK 30, Bonuses +20
- HIT = 70 + 99 + (30/3) + 20 = 70 + 99 + 10 + 20 = 199
- FLEE = 70 + 40 + (30/5) + 20 = 70 + 40 + 6 + 20 = 136

**Scenario 3: AGI Assassin**
- Level 85, DEX 50, AGI 99, LUK 50, Bonuses +15
- HIT = 85 + 50 + (50/3) + 15 = 85 + 50 + 16 + 15 = 166
- FLEE = 85 + 99 + (50/5) + 15 = 85 + 99 + 10 + 15 = 209

---

## Acceptance Criteria

### 1. Implement HIT Calculation
- [ ] Method signature: `CalculateHIT(baseLevel, dex, luk, bonus int) int`
- [ ] Formula: `BaseLevel + DEX + (LUK / 3) + Bonus`
- [ ] Use integer division for LUK/3
- [ ] Validate all inputs (clamp negatives)
- [ ] Return total HIT value as int

### 2. Implement FLEE Calculation
- [ ] Method signature: `CalculateFLEE(baseLevel, agi, luk, bonus int) int`
- [ ] Formula: `BaseLevel + AGI + (LUK / 5) + Bonus`
- [ ] Use integer division for LUK/5
- [ ] Validate all inputs (clamp negatives)
- [ ] Return total FLEE value as int

### 3. Validation Test Cases - HIT
- [ ] Level 1, DEX 1, LUK 0, Bonus 0 → HIT 2
- [ ] Level 10, DEX 10, LUK 15, Bonus 0 → HIT 25
- [ ] Level 50, DEX 50, LUK 30, Bonus 10 → HIT 120
- [ ] Level 99, DEX 99, LUK 50, Bonus 20 → HIT 234
- [ ] Level 150, DEX 120, LUK 99, Bonus 30 → HIT 333

### 4. Validation Test Cases - FLEE
- [ ] Level 1, AGI 1, LUK 0, Bonus 0 → FLEE 2
- [ ] Level 10, AGI 10, LUK 25, Bonus 0 → FLEE 25
- [ ] Level 50, AGI 50, LUK 30, Bonus 10 → FLEE 116
- [ ] Level 99, AGI 99, LUK 50, Bonus 20 → FLEE 228
- [ ] Level 150, AGI 120, LUK 99, Bonus 30 → FLEE 319

### 5. Integer Division Verification
- [ ] LUK 0 → HIT bonus 0, FLEE bonus 0
- [ ] LUK 2 → HIT bonus 0, FLEE bonus 0
- [ ] LUK 3 → HIT bonus 1, FLEE bonus 0
- [ ] LUK 5 → HIT bonus 1, FLEE bonus 1
- [ ] LUK 15 → HIT bonus 5, FLEE bonus 3
- [ ] LUK 99 → HIT bonus 33, FLEE bonus 19

### 6. Edge Cases
- [ ] Minimum values (Level 1, stats 1, bonus 0)
- [ ] Maximum values (Level 200, stats 999, bonus 100)
- [ ] Zero stats (should clamp appropriately)
- [ ] Negative values (should clamp to valid range)
- [ ] Large bonus values

### 7. Performance
- [ ] Calculation time: <100ns per call
- [ ] Zero memory allocations
- [ ] Integer operations only

### 8. Documentation
- [ ] Godoc comments on both methods
- [ ] Explain HIT vs FLEE
- [ ] Reference iROwiki
- [ ] Include example calculations
- [ ] Note LUK division differences (÷3 vs ÷5)

---

## Technical Implementation Guide

### Step 1: Implement HIT Calculation

**File:** `internal/formulas/iro/stats.go` (add to existing file)

```go
// CalculateHIT calculates accuracy (hit chance stat) for iRO Renewal
//
// HIT determines the chance to land physical attacks. Higher HIT increases
// hit rate against targets with FLEE.
//
// Formula: HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - dex: DEX stat (1-999) - primary accuracy stat
//   - luk: LUK stat (0-999) - minor accuracy bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total HIT value
//
// Hit Rate Formula (see US-2.10):
//   HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//   Level 50, DEX 50, LUK 30, Bonus 10 → HIT 120
//   Level 99, DEX 99, LUK 50, Bonus 20 → HIT 234
//
// Reference: https://irowiki.org/wiki/HIT
func (p *Provider) CalculateHIT(baseLevel, dex, luk, bonus int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if dex < 1 {
		dex = 1
	}
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
	// Use integer division for LUK bonus
	lukBonus := luk / 3

	hit := baseLevel + dex + lukBonus + bonus

	return hit
}
```

### Step 2: Implement FLEE Calculation

**File:** `internal/formulas/iro/stats.go` (continue in same file)

```go
// CalculateFLEE calculates evasion (dodge chance stat) for iRO Renewal
//
// FLEE determines the chance to dodge physical attacks. Higher FLEE reduces
// enemy hit rate.
//
// Formula: FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - agi: AGI stat (1-999) - primary evasion stat
//   - luk: LUK stat (0-999) - minor evasion bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total FLEE value
//
// Note: This is regular FLEE. Perfect Dodge (LUK-based) is calculated
// separately and gives a flat % chance to dodge regardless of HIT.
//
// Hit Rate Formula (see US-2.10):
//   HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//   Level 50, AGI 50, LUK 30, Bonus 10 → FLEE 116
//   Level 99, AGI 99, LUK 50, Bonus 20 → FLEE 228
//
// Reference: https://irowiki.org/wiki/FLEE
func (p *Provider) CalculateFLEE(baseLevel, agi, luk, bonus int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if agi < 1 {
		agi = 1
	}
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
	// Use integer division for LUK bonus
	lukBonus := luk / 5

	flee := baseLevel + agi + lukBonus + bonus

	return flee
}
```

### Step 3: Write Comprehensive Tests

**File:** `internal/formulas/iro/stats_test.go` (add to existing file)

```go
func TestCalculateHIT_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		level    int
		dex      int
		luk      int
		bonus    int
		expected int
	}{
		{
			name:     "Level 1, DEX 1, LUK 0 (minimum)",
			level:    1,
			dex:      1,
			luk:      0,
			bonus:    0,
			expected: 2, // 1 + 1 + 0 + 0 = 2
		},
		{
			name:     "Level 10, DEX 10, LUK 15",
			level:    10,
			dex:      10,
			luk:      15,
			bonus:    0,
			expected: 25, // 10 + 10 + (15/3) + 0 = 10 + 10 + 5 + 0 = 25
		},
		{
			name:     "Level 50, DEX 50, LUK 30, Bonus 10",
			level:    50,
			dex:      50,
			luk:      30,
			bonus:    10,
			expected: 120, // 50 + 50 + (30/3) + 10 = 50 + 50 + 10 + 10 = 120
		},
		{
			name:     "Level 99, DEX 99, LUK 50, Bonus 20",
			level:    99,
			dex:      99,
			luk:      50,
			bonus:    20,
			expected: 234, // 99 + 99 + (50/3) + 20 = 99 + 99 + 16 + 20 = 234
		},
		{
			name:     "Level 150, DEX 120, LUK 99, Bonus 30",
			level:    150,
			dex:      120,
			luk:      99,
			bonus:    30,
			expected: 333, // 150 + 120 + (99/3) + 30 = 150 + 120 + 33 + 30 = 333
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hit := provider.CalculateHIT(tt.level, tt.dex, tt.luk, tt.bonus)
			assert.Equal(t, tt.expected, hit, "HIT calculation mismatch")
		})
	}
}

func TestCalculateHIT_LUKDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify LUK/3 integer division
	tests := []struct {
		luk          int
		expectedBonus int
	}{
		{0, 0},   // 0/3 = 0
		{1, 0},   // 1/3 = 0
		{2, 0},   // 2/3 = 0
		{3, 1},   // 3/3 = 1
		{5, 1},   // 5/3 = 1
		{9, 3},   // 9/3 = 3
		{15, 5},  // 15/3 = 5
		{30, 10}, // 30/3 = 10
		{50, 16}, // 50/3 = 16
		{99, 33}, // 99/3 = 33
	}

	baseLevel := 50
	dex := 50
	bonus := 0

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			hit := provider.CalculateHIT(baseLevel, dex, tt.luk, bonus)
			expected := baseLevel + dex + tt.expectedBonus + bonus
			assert.Equal(t, expected, hit,
				"HIT calculation incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateHIT_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		hit := provider.CalculateHIT(0, 10, 10, 0)
		assert.GreaterOrEqual(t, hit, 1, "HIT should include level 1 minimum")

		hit = provider.CalculateHIT(-5, 10, 10, 0)
		assert.GreaterOrEqual(t, hit, 1, "HIT should include level 1 minimum")
	})

	t.Run("Zero/negative DEX (clamp to 1)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 0, 10, 0)
		assert.GreaterOrEqual(t, hit, 50+1, "DEX should clamp to 1")

		hit = provider.CalculateHIT(50, -5, 10, 0)
		assert.GreaterOrEqual(t, hit, 50+1, "DEX should clamp to 1")
	})

	t.Run("Negative LUK (clamp to 0)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 50, -10, 0)
		expected := 50 + 50 + 0 + 0
		assert.Equal(t, expected, hit, "Negative LUK should clamp to 0")
	})

	t.Run("Negative bonus (clamp to 0)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 50, 10, -20)
		expected := 50 + 50 + (10/3) + 0
		assert.Equal(t, expected, hit, "Negative bonus should clamp to 0")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		hit := provider.CalculateHIT(200, 999, 999, 100)
		assert.Greater(t, hit, 0, "Should not overflow")
		assert.Less(t, hit, 100000, "Result should be reasonable")
	})
}

func TestCalculateFLEE_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		level    int
		agi      int
		luk      int
		bonus    int
		expected int
	}{
		{
			name:     "Level 1, AGI 1, LUK 0 (minimum)",
			level:    1,
			agi:      1,
			luk:      0,
			bonus:    0,
			expected: 2, // 1 + 1 + 0 + 0 = 2
		},
		{
			name:     "Level 10, AGI 10, LUK 25",
			level:    10,
			agi:      10,
			luk:      25,
			bonus:    0,
			expected: 25, // 10 + 10 + (25/5) + 0 = 10 + 10 + 5 + 0 = 25
		},
		{
			name:     "Level 50, AGI 50, LUK 30, Bonus 10",
			level:    50,
			agi:      50,
			luk:      30,
			bonus:    10,
			expected: 116, // 50 + 50 + (30/5) + 10 = 50 + 50 + 6 + 10 = 116
		},
		{
			name:     "Level 99, AGI 99, LUK 50, Bonus 20",
			level:    99,
			agi:      99,
			luk:      50,
			bonus:    20,
			expected: 228, // 99 + 99 + (50/5) + 20 = 99 + 99 + 10 + 20 = 228
		},
		{
			name:     "Level 150, AGI 120, LUK 99, Bonus 30",
			level:    150,
			agi:      120,
			luk:      99,
			bonus:    30,
			expected: 319, // 150 + 120 + (99/5) + 30 = 150 + 120 + 19 + 30 = 319
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flee := provider.CalculateFLEE(tt.level, tt.agi, tt.luk, tt.bonus)
			assert.Equal(t, tt.expected, flee, "FLEE calculation mismatch")
		})
	}
}

func TestCalculateFLEE_LUKDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify LUK/5 integer division
	tests := []struct {
		luk          int
		expectedBonus int
	}{
		{0, 0},   // 0/5 = 0
		{4, 0},   // 4/5 = 0
		{5, 1},   // 5/5 = 1
		{9, 1},   // 9/5 = 1
		{10, 2},  // 10/5 = 2
		{25, 5},  // 25/5 = 5
		{30, 6},  // 30/5 = 6
		{50, 10}, // 50/5 = 10
		{99, 19}, // 99/5 = 19
	}

	baseLevel := 50
	agi := 50
	bonus := 0

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			flee := provider.CalculateFLEE(baseLevel, agi, tt.luk, bonus)
			expected := baseLevel + agi + tt.expectedBonus + bonus
			assert.Equal(t, expected, flee,
				"FLEE calculation incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateFLEE_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		flee := provider.CalculateFLEE(0, 10, 10, 0)
		assert.GreaterOrEqual(t, flee, 1, "FLEE should include level 1 minimum")
	})

	t.Run("Zero/negative AGI (clamp to 1)", func(t *testing.T) {
		flee := provider.CalculateFLEE(50, 0, 10, 0)
		assert.GreaterOrEqual(t, flee, 50+1, "AGI should clamp to 1")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		flee := provider.CalculateFLEE(200, 999, 999, 100)
		assert.Greater(t, flee, 0, "Should not overflow")
	})
}

func TestHIT_FLEE_LUKDifference(t *testing.T) {
	provider := iro.NewProvider()

	// Verify that LUK contributes differently to HIT vs FLEE
	level := 50
	stat := 50
	luk := 30
	bonus := 0

	hit := provider.CalculateHIT(level, stat, luk, bonus)
	flee := provider.CalculateFLEE(level, stat, luk, bonus)

	// With LUK 30:
	// HIT gets 30/3 = 10 bonus
	// FLEE gets 30/5 = 6 bonus
	// So HIT should be 4 higher than FLEE
	assert.Equal(t, hit-4, flee,
		"HIT should be 4 higher than FLEE with same stats and LUK 30")
}
```

### Step 4: Write Benchmarks

**File:** `internal/formulas/iro/stats_bench_test.go` (add to existing file)

```go
func BenchmarkCalculateHIT(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(10, 20, 10, 5)
		}
	})

	b.Run("Mid level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(50, 60, 30, 15)
		}
	})

	b.Run("High level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(99, 99, 50, 25)
		}
	})
}

func BenchmarkCalculateFLEE(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateFLEE(10, 20, 10, 5)
		}
	})

	b.Run("High level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateFLEE(99, 99, 50, 25)
		}
	})
}
```

---

## Test Coverage Requirements

- [ ] Valid inputs (5+ test cases each for HIT and FLEE)
- [ ] LUK division verification (10+ test cases each)
- [ ] Edge cases (min/max, zero, negative values)
- [ ] HIT vs FLEE LUK difference test
- [ ] Benchmark tests
- [ ] Coverage: 90%+

---

## Performance Targets

- Calculation time: <100ns per call
- Zero allocations
- Integer operations only (no floating point)
- Simple addition and division

---

## Definition of Done

- [ ] `CalculateHIT` implemented in `internal/formulas/iro/stats.go`
- [ ] `CalculateFLEE` implemented in `internal/formulas/iro/stats.go`
- [ ] All unit tests pass (30+ test cases)
- [ ] LUK division tests verify correctness
- [ ] Benchmark tests pass (<100ns)
- [ ] Test coverage ≥90%
- [ ] Godoc comments added with examples
- [ ] Matches iROwiki formulas exactly
- [ ] No compiler errors or warnings

---

## Common Pitfalls

### Formula Accuracy
- ❌ Using LUK/2 instead of LUK/3 for HIT
- ❌ Using LUK/3 instead of LUK/5 for FLEE
- ❌ Forgetting integer division truncation
- ✅ HIT uses LUK/3, FLEE uses LUK/5
- ✅ Integer division: 4/5 = 0, 5/5 = 1
- ✅ Both formulas include BaseLevel + Stat

### Edge Cases
- ❌ Not clamping negative values
- ❌ Allowing zero level
- ✅ Clamp level to minimum 1
- ✅ Clamp DEX/AGI to minimum 1
- ✅ Clamp LUK to minimum 0 (can be zero)

### Testing
- ❌ Not testing LUK division edge cases
- ❌ Missing HIT vs FLEE comparison
- ❌ Only testing round numbers
- ✅ Test various LUK values (0-99)
- ✅ Verify LUK contributes differently
- ✅ Test non-round-number stats

---

## References

- [iROwiki: HIT](https://irowiki.org/wiki/HIT)
- [iROwiki: FLEE](https://irowiki.org/wiki/FLEE)
- [iROwiki: Stats (DEX, AGI, LUK)](https://irowiki.org/wiki/Stats)
- `test/fixtures/validation/iro_formulas.json` - Validation test cases

---

## Related Stories

- **Prerequisite:** US-2.1 (FormulaProvider Interface)
- **Related:** US-2.2 (ATK), US-2.3 (DEF/MDEF) - Similar stat patterns
- **Next:** US-2.5 (CRIT Calculation)
- **Uses in:** US-2.10 (Hit Rate Calculation)

---

## Next Steps

After completing this story:
1. **US-2.5**: Implement CRIT calculation (also LUK-based)
2. **US-2.6**: Implement ASPD calculation
3. **US-2.10**: Implement hit rate formula using HIT and FLEE
