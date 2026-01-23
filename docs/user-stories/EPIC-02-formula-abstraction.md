# Epic 2: Formula Abstraction Layer

**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1.5 weeks  
**Dependencies:** Epic 1 (Database Loader)

## Related Documents

- **LLD:** [Formula Abstraction Design](../design/2026-01-22_06_formula_abstraction_design.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../test/fixtures/validation/iro_formulas.json)

## Overview

Implement the FormulaProvider abstraction layer with iRO Renewal formulas as the reference implementation. This enables support for multiple RO regions (iRO, kRO, jRO) with different formula implementations.

## Goals

- Define FormulaProvider interface for regional formula variations
- Implement iRO Renewal formulas (reference implementation)
- Calculate character stats (ATK, MATK, DEF, MDEF, HIT, FLEE, CRIT, ASPD)
- Calculate damage with modifiers (element, size, race)
- Calculate combat rates (hit rate, crit rate)
- Achieve 90%+ test coverage with validation data

## Success Criteria

- [ ] FormulaProvider interface is clean and extensible
- [ ] iRO Renewal formulas match validation data (±2% tolerance)
- [ ] All stat calculations verified against iROwiki
- [ ] All damage calculations verified against game data
- [ ] Element/size/race modifiers are correct
- [ ] Performance: <1µs per calculation
- [ ] 90%+ test coverage with validation scenarios
- [ ] Ready to add kRO/jRO implementations

## User Stories

### US-2.1: FormulaProvider Interface
**As a** SDK architect  
**I want to** define a clean formula abstraction  
**So that** different RO regions can have different implementations

**Acceptance Criteria:**
- Define FormulaProvider interface in `internal/formulas/provider.go`
- Include all stat calculation methods
- Include all damage calculation methods
- Include all modifier lookup methods
- Support dependency injection
- Document interface contract
- Region() and Mode() methods for identification

**Technical Notes:**
- Interface should be implementation-agnostic
- No region-specific details in interface
- Clean separation of concerns
- Reference: docs/design/2026-01-22_06_formula_abstraction_design.md

---

### US-2.2: Base ATK Calculation (Renewal)
**As a** formula implementer  
**I want to** calculate base ATK correctly for iRO Renewal  
**So that** damage calculations have correct foundation

**Acceptance Criteria:**
- Formula: `(BaseLevel / 4) + STR + (STR / 10)^2`
- Weapon ATK added separately
- Equipment bonuses included
- Buffs/status effects considered
- Matches validation data (test/fixtures/validation/iro_formulas.json)
- Handles edge cases (level 1, max stats)

**Test Cases:**
- Level 1, STR 1 → ATK 1
- Level 10, STR 10 → ATK 13
- Level 25, STR 35 → ATK 53
- Level 99, STR 120 → ATK 288

**Technical Notes:**
- Implement in `internal/formulas/iro/stats.go`
- Use integer math (no floating point)
- Reference: iROwiki renewal mechanics

---

### US-2.3: DEF/MDEF Calculation (Renewal)
**As a** formula implementer  
**I want to** calculate DEF and MDEF for iRO Renewal  
**So that** defense stats are accurate

**Acceptance Criteria:**
- Hard DEF from equipment
- Soft DEF from VIT: `VIT + (VIT / 2)`
- Hard MDEF from equipment
- Soft MDEF from INT: `INT + (INT / 2)`
- Both components tracked separately
- Matches iRO behavior

---

### US-2.4: HIT/FLEE Calculation (Renewal)
**As a** formula implementer  
**I want to** calculate HIT and FLEE accurately  
**So that** hit rate calculations are correct

**Acceptance Criteria:**
- HIT: `BaseLevel + DEX + bonus from equipment`
- FLEE: `BaseLevel + AGI + bonus from equipment`
- Perfect Dodge (LUK-based) calculated separately
- Matches validation data

---

### US-2.5: CRIT Calculation (Renewal)
**As a** formula implementer  
**I want to** calculate critical rate correctly  
**So that** crit chance is accurate

**Acceptance Criteria:**
- Base CRIT: `LUK * 0.3`
- Equipment bonuses added
- Skill bonuses considered
- Matches iRO behavior

---

### US-2.6: ASPD Calculation (Renewal)
**As a** formula implementer  
**I want to** calculate ASPD for iRO Renewal  
**So that** attack speed is accurate

**Acceptance Criteria:**
- Base ASPD from weapon type
- AGI bonus: complex formula by job class
- DEX bonus: complex formula by job class
- Equipment bonuses applied
- Returns attacks per second (float64)
- Matches iRO behavior

**Technical Notes:**
- Complex formula varies by job
- Need weapon delay tables
- AGI/DEX scaling differs by job
- Reference: iROwiki ASPD mechanics

---

### US-2.7: Element Modifier Lookup
**As a** formula implementer  
**I want to** get element advantage multipliers  
**So that** elemental damage is calculated correctly

**Acceptance Criteria:**
- Load modifier table from database
- GetElementModifier(attack, defense, defenseLv) → float64
- Support all 10 elements
- Support defense levels 1-4
- Handle neutral vs ghost (0% damage)
- Fire vs Water (50%), Fire vs Earth (150%), etc.
- Matches validation data

**Test Cases:**
- Fire vs Earth Lv1 → 1.5 (advantage)
- Fire vs Water Lv1 → 0.5 (disadvantage)
- Fire vs Fire Lv1 → 0.25 (strong disadvantage)
- Neutral vs Ghost → 0.0 (cannot hit)

---

### US-2.8: Size Modifier Lookup
**As a** formula implementer  
**I want to** get weapon size penalties  
**So that** size-based damage is calculated correctly

**Acceptance Criteria:**
- Load modifier table from database
- GetSizeModifier(weaponType, targetSize) → float64
- Support all weapon types
- Support Small/Medium/Large sizes
- Dagger: 100%/75%/50%
- Sword: 75%/100%/75%
- 2H Sword: 75%/75%/100%
- Matches validation data

---

### US-2.9: Physical Damage Calculation
**As a** formula implementer  
**I want to** calculate physical damage with all modifiers  
**So that** damage predictions are accurate

**Acceptance Criteria:**
- Base damage: `ATK - DEF`
- Apply element modifier
- Apply size modifier
- Apply race modifier (if applicable)
- Apply card modifiers (if applicable)
- Return DamageRange (min, max, average)
- Variance: ±5% for weapons
- Matches validation scenarios

**Formula:**
```
BaseDamage = (ATK - DEF) * 0.95-1.05 (variance)
FinalDamage = BaseDamage * ElementMod * SizeMod * RaceMod * CardMods
```

**Test Cases:**
- Novice vs Poring → 13-18 damage
- Swordman vs Poring → 85-92 damage (one-shot)
- Swordman vs Orc Warrior → 55-68 damage
- Fire weapon vs Earth monster → 1.5x multiplier

---

### US-2.10: Hit Rate Calculation
**As a** formula implementer  
**I want to** calculate hit rate accurately  
**So that** miss chance is correctly predicted

**Acceptance Criteria:**
- Formula: `80 + (AttackerHIT - DefenderFLEE)`
- Minimum: 5% (always have a chance)
- Maximum: 95% (never guaranteed)
- Returns float64 (0.0 to 1.0)
- Matches validation data

**Test Cases:**
- HIT 100, FLEE 50 → 95% (capped)
- HIT 50, FLEE 50 → 80%
- HIT 30, FLEE 100 → 10%
- HIT 10, FLEE 200 → 5% (floor)

---

### US-2.11: Formula Validation Tests
**As a** QA engineer  
**I want to** verify all formulas against known data  
**So that** the SDK matches real RO behavior

**Acceptance Criteria:**
- Load test/fixtures/validation/iro_formulas.json
- Run all stat calculation tests (5 scenarios)
- Run all damage calculation tests (4 scenarios)
- Run all element modifier tests (10 combinations)
- Run all size modifier tests (22 combinations)
- Run all hit rate tests (4 scenarios)
- All tests pass within tolerance (±2%)

**Technical Notes:**
- Use helpers.LoadValidationFormulas()
- Table-driven tests
- Clear error messages showing expected vs actual

---

### US-2.12: Formula Performance Benchmarks
**As a** performance engineer  
**I want to** ensure formula calculations are fast  
**So that** the SDK can handle high throughput

**Acceptance Criteria:**
- Benchmark all stat calculations
- Benchmark damage calculations
- Benchmark modifier lookups
- Target: <1µs per calculation
- Target: 1M+ calculations per second
- No memory allocations in hot path

**Technical Notes:**
- Use Go benchmarking (testing.B)
- Profile with pprof
- Optimize hot paths

---

## Technical Specifications

### Key Files
- `internal/formulas/provider.go` - FormulaProvider interface
- `internal/formulas/iro/iro.go` - iRO implementation
- `internal/formulas/iro/stats.go` - Stat calculations
- `internal/formulas/iro/damage.go` - Damage calculations
- `internal/formulas/iro/modifiers.go` - Modifier lookups
- `internal/formulas/iro/tables.go` - Formula constants

### External Dependencies
- `math` package for pow(), floor(), etc.

### Test Coverage Requirements
- Unit tests for all formulas (90%+)
- Validation tests against known data
- Edge case tests (min/max values)
- Benchmark tests for performance

### Performance Targets
- Stat calculation: <500ns
- Damage calculation: <1µs
- Modifier lookup: <100ns
- Memory: Zero allocations in calculations

## Dependencies

- ✅ Test infrastructure (completed)
- ✅ Validation fixtures (completed)
- ⏳ Epic 1: Database Loader (in progress)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Formula inaccuracies | High | Extensive validation against iROwiki |
| Regional variations unknown | Medium | Start with iRO, document assumptions |
| Performance issues | Low | Benchmark early, optimize hot paths |
| Integer overflow | Low | Use int64, validate ranges |

## Future Extensions

After this epic, we can add:
- **kRO formulas** - Korean RO variations
- **jRO formulas** - Japanese RO variations  
- **Pre-Renewal formulas** - Classic RO mechanics
- **Skill damage** - Multi-hit skills, elemental skills

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 90%+ test coverage achieved
- [ ] All validation tests pass (±2% tolerance)
- [ ] Performance benchmarks meet targets
- [ ] Code reviewed and approved
- [ ] Formula documentation complete
- [ ] Ready for kRO/jRO implementations
- [ ] No critical/high priority bugs
