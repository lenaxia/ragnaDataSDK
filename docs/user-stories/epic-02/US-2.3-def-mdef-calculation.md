# User Story 2.3: DEF/MDEF Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.3  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Reference:** [iROwiki - Defense (Renewal)](https://irowiki.org/wiki/Defense#Renewal)

---

## User Story

**As a** formula implementer  
**I want to** calculate DEF and MDEF correctly for iRO Renewal  
**So that** defense stats are accurate for damage reduction calculations

---

## Context & Background

Defense in Ragnarok Online underwent a major overhaul in Renewal. Understanding the dual-component system is critical for accurate damage calculations.

### Renewal Defense System Overview

In Renewal, defense has **two separate components** that work differently:

#### Hard DEF (Equipment Defense)
- **Source:** Equipment only (armor, shield, garments, etc.)
- **Type:** Percentage-based reduction
- **Formula:** `Damage × (1 - HardDEF/100)`
- **Cap:** 99% maximum reduction (soft cap at ~95% in practice)
- **Example:** 50 Hard DEF = 50% damage reduction

#### Soft DEF (Stat Defense)
- **Source:** VIT stat (for physical) or INT stat (for magical)
- **Type:** Flat subtraction after percentage reduction
- **Formula DEF:** `SoftDEF = VIT + (VIT / 2)`
- **Formula MDEF:** `SoftMDEF = INT + (INT / 2)`
- **No Cap:** Can scale indefinitely with stats

### Complete Damage Reduction Flow

```
1. Calculate Base Damage
2. Apply Hard DEF (percentage): BaseDamage × (1 - HardDEF/100)
3. Apply Soft DEF (flat): Result - SoftDEF
4. Apply other modifiers (element, size, etc.)
5. Final Damage (minimum 1)
```

### Key Differences from Pre-Renewal

| Aspect | Pre-Renewal | Renewal |
|--------|-------------|---------|
| DEF Display | Single value | Split (Hard + Soft) |
| Hard DEF | VIT-based | Equipment-based |
| Soft DEF | Equipment-based | VIT/INT-based |
| Reduction Type | Complex formula | Simple percentage + flat |
| VIT Scaling | Linear | Quadratic-ish (VIT + VIT/2) |

### Example Calculations

**Example 1: Low Defense Novice**
- VIT: 10, Equipment DEF: 5
- Hard DEF: 5 (5% reduction)
- Soft DEF: 10 + (10/2) = 15
- Incoming 100 damage → 100 × 0.95 = 95 → 95 - 15 = 80 final damage

**Example 2: Tank Swordsman**
- VIT: 100, Equipment DEF: 50
- Hard DEF: 50 (50% reduction)
- Soft DEF: 100 + (100/2) = 150
- Incoming 500 damage → 500 × 0.5 = 250 → 250 - 150 = 100 final damage

**Example 3: Mage with High INT**
- INT: 99, Equipment MDEF: 30
- Hard MDEF: 30 (30% reduction)
- Soft MDEF: 99 + (99/2) = 148
- Incoming 300 magic damage → 300 × 0.7 = 210 → 210 - 148 = 62 final damage

---

## Acceptance Criteria

### 1. Implement DEF Calculation
- [ ] Method signature: `CalculateDEF(baseLevel, vit, equipmentDEF int) (hard int, soft int)`
- [ ] Hard DEF equals equipment DEF (passed as parameter)
- [ ] Soft DEF calculated as `VIT + (VIT / 2)` using integer division
- [ ] Return both components as separate values
- [ ] Use only integer operations (no floating point)

### 2. Implement MDEF Calculation
- [ ] Method signature: `CalculateMDEF(baseLevel, intelligence, equipmentMDEF int) (hard int, soft int)`
- [ ] Hard MDEF equals equipment MDEF (passed as parameter)
- [ ] Soft MDEF calculated as `INT + (INT / 2)` using integer division
- [ ] Return both components as separate values
- [ ] Use only integer operations (no floating point)

### 3. Validation Test Cases - DEF
- [ ] VIT 1, Equipment 0 → Hard 0, Soft 1
- [ ] VIT 10, Equipment 5 → Hard 5, Soft 15
- [ ] VIT 50, Equipment 10 → Hard 10, Soft 75
- [ ] VIT 100, Equipment 50 → Hard 50, Soft 150
- [ ] VIT 999, Equipment 99 → Hard 99, Soft 1498

### 4. Validation Test Cases - MDEF
- [ ] INT 1, Equipment 0 → Hard 0, Soft 1
- [ ] INT 10, Equipment 5 → Hard 5, Soft 15
- [ ] INT 50, Equipment 10 → Hard 10, Soft 75
- [ ] INT 100, Equipment 50 → Hard 50, Soft 150
- [ ] INT 999, Equipment 99 → Hard 99, Soft 1498

### 5. Edge Cases
- [ ] Minimum values (VIT/INT = 1, equipment = 0)
- [ ] Maximum values (VIT/INT = 999, equipment = 99)
- [ ] Zero equipment DEF/MDEF
- [ ] Negative VIT/INT (clamp to 1)
- [ ] Negative equipment DEF/MDEF (clamp to 0)
- [ ] Odd vs even stat values (integer division)

### 6. Integer Division Verification
- [ ] VIT 1 → Soft DEF 1 (1 + 0 = 1)
- [ ] VIT 2 → Soft DEF 3 (2 + 1 = 3)
- [ ] VIT 3 → Soft DEF 4 (3 + 1 = 4)
- [ ] VIT 99 → Soft DEF 148 (99 + 49 = 148)
- [ ] VIT 100 → Soft DEF 150 (100 + 50 = 150)

### 7. Performance
- [ ] Calculation time: <100ns per call
- [ ] Zero memory allocations
- [ ] Use integer operations only
- [ ] No division by zero checks needed

### 8. Documentation
- [ ] Godoc comments on both methods
- [ ] Explain hard vs soft DEF
- [ ] Reference iROwiki
- [ ] Include example calculations
- [ ] Note that baseLevel is unused (for future compatibility)

---

## Technical Implementation Guide

### Step 1: Implement DEF Calculation

**File:** `internal/formulas/iro/stats.go` (add to existing file)

```go
// CalculateDEF calculates Defense for iRO Renewal
//
// Defense in Renewal has two components:
//   - Hard DEF (equipment): Percentage-based reduction (e.g., 50 DEF = 50% reduction)
//   - Soft DEF (VIT stat): Flat reduction applied after percentage
//
// Returns (hardDEF, softDEF):
//   - hardDEF: From equipment (percentage reduction)
//   - softDEF: From VIT stat (flat reduction)
//
// Formula: SoftDEF = VIT + (VIT / 2)
//
// Damage reduction flow:
//   1. FinalDamage = BaseDamage × (1 - HardDEF/100)
//   2. FinalDamage = FinalDamage - SoftDEF
//
// Parameters:
//   - baseLevel: Character base level (unused, for future compatibility)
//   - vit: VIT stat (1-999)
//   - equipmentDEF: Total DEF from equipment
//
// Returns: (hardDEF, softDEF)
//
// Examples:
//   VIT 1, Equipment 0   → (0, 1)
//   VIT 50, Equipment 10 → (10, 75)
//   VIT 100, Equipment 50 → (50, 150)
//
// Reference: https://irowiki.org/wiki/Defense#Renewal
func (p *Provider) CalculateDEF(baseLevel, vit, equipmentDEF int) (int, int) {
	// Validate inputs
	if vit < 1 {
		vit = 1
	}
	if equipmentDEF < 0 {
		equipmentDEF = 0
	}

	// Hard DEF comes directly from equipment
	hardDEF := equipmentDEF

	// Soft DEF calculated from VIT stat
	// Formula: VIT + (VIT / 2)
	// Use integer division: 50 VIT → 50 + 25 = 75
	softDEF := vit + (vit / 2)

	return hardDEF, softDEF
}
```

### Step 2: Implement MDEF Calculation

**File:** `internal/formulas/iro/stats.go` (continue in same file)

```go
// CalculateMDEF calculates Magic Defense for iRO Renewal
//
// MDEF works identically to DEF but for magical damage:
//   - Hard MDEF (equipment): Percentage-based reduction
//   - Soft MDEF (INT stat): Flat reduction applied after percentage
//
// Returns (hardMDEF, softMDEF):
//   - hardMDEF: From equipment (percentage reduction)
//   - softMDEF: From INT stat (flat reduction)
//
// Formula: SoftMDEF = INT + (INT / 2)
//
// Damage reduction flow:
//   1. FinalDamage = BaseMagicDamage × (1 - HardMDEF/100)
//   2. FinalDamage = FinalDamage - SoftMDEF
//
// Parameters:
//   - baseLevel: Character base level (unused, for future compatibility)
//   - intelligence: INT stat (1-999)
//   - equipmentMDEF: Total MDEF from equipment
//
// Returns: (hardMDEF, softMDEF)
//
// Examples:
//   INT 1, Equipment 0   → (0, 1)
//   INT 50, Equipment 10 → (10, 75)
//   INT 100, Equipment 50 → (50, 150)
//
// Reference: https://irowiki.org/wiki/Magic_Defense
func (p *Provider) CalculateMDEF(baseLevel, intelligence, equipmentMDEF int) (int, int) {
	// Validate inputs
	if intelligence < 1 {
		intelligence = 1
	}
	if equipmentMDEF < 0 {
		equipmentMDEF = 0
	}

	// Hard MDEF comes directly from equipment
	hardMDEF := equipmentMDEF

	// Soft MDEF calculated from INT stat
	// Formula: INT + (INT / 2)
	// Use integer division: 50 INT → 50 + 25 = 75
	softMDEF := intelligence + (intelligence / 2)

	return hardMDEF, softMDEF
}
```

### Step 3: Write Comprehensive Tests

**File:** `internal/formulas/iro/stats_test.go` (add to existing file)

```go
func TestCalculateDEF_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		level        int
		vit          int
		equipmentDEF int
		expectedHard int
		expectedSoft int
	}{
		{
			name:         "VIT 1, Equipment 0 (minimum)",
			level:        1,
			vit:          1,
			equipmentDEF: 0,
			expectedHard: 0,
			expectedSoft: 1, // 1 + (1/2) = 1 + 0 = 1
		},
		{
			name:         "VIT 10, Equipment 5",
			level:        10,
			vit:          10,
			equipmentDEF: 5,
			expectedHard: 5,
			expectedSoft: 15, // 10 + (10/2) = 10 + 5 = 15
		},
		{
			name:         "VIT 50, Equipment 10",
			level:        50,
			vit:          50,
			equipmentDEF: 10,
			expectedHard: 10,
			expectedSoft: 75, // 50 + (50/2) = 50 + 25 = 75
		},
		{
			name:         "VIT 99, Equipment 30",
			level:        99,
			vit:          99,
			equipmentDEF: 30,
			expectedHard: 30,
			expectedSoft: 148, // 99 + (99/2) = 99 + 49 = 148
		},
		{
			name:         "VIT 100, Equipment 50",
			level:        99,
			vit:          100,
			equipmentDEF: 50,
			expectedHard: 50,
			expectedSoft: 150, // 100 + (100/2) = 100 + 50 = 150
		},
		{
			name:         "VIT 999, Equipment 99 (maximum)",
			level:        200,
			vit:          999,
			equipmentDEF: 99,
			expectedHard: 99,
			expectedSoft: 1498, // 999 + (999/2) = 999 + 499 = 1498
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateDEF(tt.level, tt.vit, tt.equipmentDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard DEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft DEF mismatch")
		})
	}
}

func TestCalculateDEF_IntegerDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify integer division works correctly for odd/even values
	tests := []struct {
		vit          int
		expectedSoft int
	}{
		{1, 1},    // 1 + 0 = 1
		{2, 3},    // 2 + 1 = 3
		{3, 4},    // 3 + 1 = 4
		{5, 7},    // 5 + 2 = 7
		{11, 16},  // 11 + 5 = 16
		{51, 76},  // 51 + 25 = 76
		{99, 148}, // 99 + 49 = 148
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("VIT %d", tt.vit), func(t *testing.T) {
			_, soft := provider.CalculateDEF(50, tt.vit, 0)
			assert.Equal(t, tt.expectedSoft, soft,
				"Soft DEF calculation incorrect for VIT %d", tt.vit)
		})
	}
}

func TestCalculateDEF_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative VIT (should clamp to 1)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(10, 0, 10)
		assert.Equal(t, 10, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft DEF should be 1 with VIT clamped to 1")

		hard, soft = provider.CalculateDEF(10, -5, 10)
		assert.Equal(t, 10, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft DEF should be 1 with negative VIT clamped to 1")
	})

	t.Run("Zero equipment DEF", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(50, 50, 0)
		assert.Equal(t, 0, hard, "Hard DEF should be 0")
		assert.Equal(t, 75, soft, "Soft DEF should still calculate from VIT")
	})

	t.Run("Negative equipment DEF (should clamp to 0)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(50, 50, -10)
		assert.Equal(t, 0, hard, "Hard DEF should clamp to 0")
		assert.Equal(t, 75, soft, "Soft DEF should calculate normally")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(200, 999, 99)
		assert.Equal(t, 99, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1498, soft, "Soft DEF should be 999 + 499")
		assert.Greater(t, soft, 0, "Should not overflow")
	})
}

func TestCalculateMDEF_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name          string
		level         int
		intelligence  int
		equipmentMDEF int
		expectedHard  int
		expectedSoft  int
	}{
		{
			name:          "INT 1, Equipment 0 (minimum)",
			level:         1,
			intelligence:  1,
			equipmentMDEF: 0,
			expectedHard:  0,
			expectedSoft:  1, // 1 + (1/2) = 1 + 0 = 1
		},
		{
			name:          "INT 10, Equipment 5",
			level:         10,
			intelligence:  10,
			equipmentMDEF: 5,
			expectedHard:  5,
			expectedSoft:  15, // 10 + (10/2) = 10 + 5 = 15
		},
		{
			name:          "INT 50, Equipment 10",
			level:         50,
			intelligence:  50,
			equipmentMDEF: 10,
			expectedHard:  10,
			expectedSoft:  75, // 50 + (50/2) = 50 + 25 = 75
		},
		{
			name:          "INT 99, Equipment 30",
			level:         99,
			intelligence:  99,
			equipmentMDEF: 30,
			expectedHard:  30,
			expectedSoft:  148, // 99 + (99/2) = 99 + 49 = 148
		},
		{
			name:          "INT 100, Equipment 50",
			level:         99,
			intelligence:  100,
			equipmentMDEF: 50,
			expectedHard:  50,
			expectedSoft:  150, // 100 + (100/2) = 100 + 50 = 150
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateMDEF(tt.level, tt.intelligence, tt.equipmentMDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard MDEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft MDEF mismatch")
		})
	}
}

func TestCalculateMDEF_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative INT (should clamp to 1)", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(10, 0, 10)
		assert.Equal(t, 10, hard, "Hard MDEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft MDEF should be 1 with INT clamped to 1")

		hard, soft = provider.CalculateMDEF(10, -5, 10)
		assert.Equal(t, 10, hard, "Hard MDEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft MDEF should be 1 with negative INT clamped to 1")
	})

	t.Run("Zero equipment MDEF", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(50, 50, 0)
		assert.Equal(t, 0, hard, "Hard MDEF should be 0")
		assert.Equal(t, 75, soft, "Soft MDEF should still calculate from INT")
	})

	t.Run("Negative equipment MDEF (should clamp to 0)", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(50, 50, -10)
		assert.Equal(t, 0, hard, "Hard MDEF should clamp to 0")
		assert.Equal(t, 75, soft, "Soft MDEF should calculate normally")
	})
}

func TestDEF_MDEF_Symmetry(t *testing.T) {
	provider := iro.NewProvider()

	// DEF and MDEF should work identically with same inputs
	tests := []struct {
		stat     int
		equipment int
	}{
		{1, 0},
		{50, 10},
		{100, 50},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Stat %d, Equipment %d", tt.stat, tt.equipment), func(t *testing.T) {
			defHard, defSoft := provider.CalculateDEF(50, tt.stat, tt.equipment)
			mdefHard, mdefSoft := provider.CalculateMDEF(50, tt.stat, tt.equipment)

			assert.Equal(t, defHard, mdefHard, "Hard values should match")
			assert.Equal(t, defSoft, mdefSoft, "Soft values should match with same stat")
		})
	}
}
```

### Step 4: Write Benchmarks

**File:** `internal/formulas/iro/stats_bench_test.go` (add to existing file)

```go
func BenchmarkCalculateDEF(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(10, 10, 5)
		}
	})

	b.Run("Mid VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(50, 50, 20)
		}
	})

	b.Run("High VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(99, 100, 50)
		}
	})

	b.Run("Max VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(200, 999, 99)
		}
	})
}

func BenchmarkCalculateMDEF(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low INT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateMDEF(10, 10, 5)
		}
	})

	b.Run("High INT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateMDEF(99, 100, 50)
		}
	})
}
```

---

## Test Coverage Requirements

- [ ] Valid inputs (6+ test cases each for DEF and MDEF)
- [ ] Integer division verification (7+ test cases)
- [ ] Edge cases (min/max values, zero, negative)
- [ ] Symmetry tests (DEF and MDEF behave identically)
- [ ] Benchmark tests (4 levels of VIT/INT)
- [ ] Coverage: 90%+

---

## Performance Targets

- Calculation time: <100ns per call
- Zero allocations
- Integer operations only (no floating point)
- No branching beyond input validation

---

## Definition of Done

- [ ] `CalculateDEF` implemented in `internal/formulas/iro/stats.go`
- [ ] `CalculateMDEF` implemented in `internal/formulas/iro/stats.go`
- [ ] All unit tests pass (25+ test cases)
- [ ] Integer division tests verify correctness
- [ ] Benchmark tests pass (<100ns)
- [ ] Test coverage ≥90%
- [ ] Godoc comments added with examples
- [ ] Matches iROwiki formulas exactly
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Formula Accuracy
- ❌ Confusing hard/soft DEF (equipment vs stat)
- ❌ Using floating point division (0.5 * VIT)
- ❌ Forgetting integer division truncation
- ✅ Use integer division: `vit / 2`
- ✅ Remember: VIT 99 → 99/2 = 49 (not 49.5)
- ✅ Hard DEF always equals equipment value

### Edge Cases
- ❌ Not handling zero/negative inputs
- ❌ Assuming stats are always valid
- ✅ Clamp VIT/INT to minimum 1
- ✅ Clamp equipment DEF/MDEF to minimum 0

### Testing
- ❌ Only testing even stat values
- ❌ Not verifying integer division
- ❌ Missing symmetry between DEF/MDEF
- ✅ Test both odd and even stat values
- ✅ Verify DEF and MDEF work identically
- ✅ Test boundary conditions

### Performance
- ❌ Using floating point operations
- ❌ Unnecessary function calls
- ✅ Simple integer arithmetic only
- ✅ Inline calculations

---

## References

- [iROwiki: Defense (Renewal)](https://irowiki.org/wiki/Defense#Renewal)
- [iROwiki: Magic Defense](https://irowiki.org/wiki/Magic_Defense)
- [iROwiki: Stats (VIT and INT)](https://irowiki.org/wiki/Stats)
- `test/fixtures/validation/iro_formulas.json` - Validation test cases

---

## Related Stories

- **Prerequisite:** US-2.1 (FormulaProvider Interface)
- **Prerequisite:** US-2.2 (ATK Calculation) - Similar pattern
- **Next:** US-2.4 (HIT/FLEE Calculation)
- **Uses in:** US-2.9 (Physical Damage Calculation)

---

## Notes for Implementers

### Why baseLevel Parameter?
The `baseLevel` parameter is currently unused in DEF/MDEF calculations but is included for:
1. **Consistency:** All stat methods have the same signature
2. **Future Compatibility:** Some RO versions may use level in defense
3. **Interface Compliance:** Matches FormulaProvider interface

### Why Return Two Values?
Returning `(hard, soft)` separately allows:
1. **Damage Calculation:** Apply percentage then flat reduction
2. **Display:** Show both values to users (e.g., "50 + 150 DEF")
3. **Analysis:** Compare equipment vs stat-based defense
4. **Flexibility:** Different calculations may need only one component

### Integer Division Behavior
```go
// Integer division in Go truncates (rounds down)
1 / 2  = 0
2 / 2  = 1
3 / 2  = 1
99 / 2 = 49
100 / 2 = 50
```

This matches iRO's behavior exactly. Do NOT use floating point.

---

## Next Steps

After completing this story:
1. **US-2.4**: Implement HIT/FLEE calculation (similar stat-based formulas)
2. **US-2.5**: Implement CRIT calculation
3. Continue with remaining stat calculations

The DEF/MDEF implementation provides a template for other stat calculations.
