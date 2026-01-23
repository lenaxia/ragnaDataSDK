# User Story 2.3: DEF/MDEF Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.3  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Reference:** [iROwiki - Defense](https://irowiki.org/wiki/Defense)

---

## User Story

**As a** formula implementer  
**I want to** calculate DEF and MDEF correctly for iRO Renewal  
**So that** defense stats are accurate for damage reduction calculations

---

## Context & Background

In Renewal, defense has two components:

### Hard DEF (Equipment DEF)
- From equipment only
- Reduces damage by percentage: `Damage × (1 - HardDEF/100)`
- Capped at 99% reduction

### Soft DEF (Stat-based DEF)
- From VIT stat
- Formula: `SoftDEF = VIT + VIT/2`
- Subtracts directly from damage after hard DEF

### Full Damage Reduction Formula
```
FinalDamage = (BaseDamage × (1 - HardDEF/100)) - SoftDEF
```

### MDEF works identically
- Hard MDEF from equipment
- Soft MDEF from INT: `SoftMDEF = INT + INT/2`

---

## Acceptance Criteria

### 1. Implement DEF Calculation
- [ ] `CalculateDEF(baseLevel, vit, equipmentDEF) (hard int, soft int)`
- [ ] Hard DEF = equipment DEF (passed as parameter)
- [ ] Soft DEF = `VIT + (VIT / 2)`
- [ ] Return both components separately

### 2. Implement MDEF Calculation
- [ ] `CalculateMDEF(baseLevel, intelligence, equipmentMDEF) (hard int, soft int)`
- [ ] Hard MDEF = equipment MDEF (passed as parameter)
- [ ] Soft MDEF = `INT + (INT / 2)`
- [ ] Return both components separately

### 3. Validation Test Cases
**DEF:**
- VIT 1, Equipment 0 → Hard 0, Soft 1
- VIT 50, Equipment 10 → Hard 10, Soft 75
- VIT 100, Equipment 50 → Hard 50, Soft 150
- VIT 999, Equipment 99 → Hard 99, Soft 1498

**MDEF:**
- INT 1, Equipment 0 → Hard 0, Soft 1
- INT 50, Equipment 10 → Hard 10, Soft 75
- INT 100, Equipment 50 → Hard 50, Soft 150

### 4. Edge Cases
- [ ] Minimum values (VIT/INT 1)
- [ ] Maximum values (VIT/INT 999)
- [ ] Zero equipment DEF
- [ ] Negative inputs (clamp to valid range)

### 5. Performance
- [ ] <100ns per calculation
- [ ] Zero allocations
- [ ] Integer operations only

---

## Technical Implementation

**File:** `internal/formulas/iro/stats.go` (add to existing)

```go
// CalculateDEF calculates Defense for iRO Renewal
//
// Returns (hardDEF, softDEF):
//   - hardDEF: From equipment (percentage reduction)
//   - softDEF: From VIT stat (flat reduction)
//
// Formula: SoftDEF = VIT + (VIT / 2)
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

	hardDEF := equipmentDEF
	softDEF := vit + (vit / 2) // Integer division

	return hardDEF, softDEF
}

// CalculateMDEF calculates Magic Defense for iRO Renewal
//
// Returns (hardMDEF, softMDEF):
//   - hardMDEF: From equipment (percentage reduction)
//   - softMDEF: From INT stat (flat reduction)
//
// Formula: SoftMDEF = INT + (INT / 2)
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

	hardMDEF := equipmentMDEF
	softMDEF := intelligence + (intelligence / 2) // Integer division

	return hardMDEF, softMDEF
}
```

**File:** `internal/formulas/iro/stats_test.go` (add tests)

```go
func TestCalculateDEF(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		level        int
		vit          int
		equipmentDEF int
		expectedHard int
		expectedSoft int
	}{
		{"VIT 1, Eq 0", 1, 1, 0, 0, 1},
		{"VIT 50, Eq 10", 50, 50, 10, 10, 75},
		{"VIT 100, Eq 50", 99, 100, 50, 50, 150},
		{"VIT 999, Eq 99", 200, 999, 99, 99, 1498},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateDEF(tt.level, tt.vit, tt.equipmentDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard DEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft DEF mismatch")
		})
	}
}

func TestCalculateMDEF(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name           string
		level          int
		intelligence   int
		equipmentMDEF  int
		expectedHard   int
		expectedSoft   int
	}{
		{"INT 1, Eq 0", 1, 1, 0, 0, 1},
		{"INT 50, Eq 10", 50, 50, 10, 10, 75},
		{"INT 100, Eq 50", 99, 100, 50, 50, 150},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateMDEF(tt.level, tt.intelligence, tt.equipmentMDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard MDEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft MDEF mismatch")
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] Valid inputs (4+ test cases each for DEF and MDEF)
- [ ] Edge cases (min/max values)
- [ ] Negative input handling
- [ ] Zero equipment DEF/MDEF
- [ ] Benchmark tests
- [ ] Coverage: 90%+

---

## Definition of Done

- [ ] `CalculateDEF` and `CalculateMDEF` implemented
- [ ] All unit tests pass
- [ ] Benchmark tests pass (<100ns)
- [ ] Test coverage ≥90%
- [ ] Godoc comments added
- [ ] Matches iROwiki formulas

---

## Next Steps

After completing: **US-2.4** - Implement HIT/FLEE calculation
