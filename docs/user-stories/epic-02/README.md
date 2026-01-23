# Epic 2: Formula Abstraction Layer - User Stories

**Epic Status:** Not Started  
**Priority:** Critical  
**Total Effort:** ~1.5 weeks (10 days)

## Overview

Implement the FormulaProvider abstraction layer with iRO Renewal formulas as the reference implementation. This enables support for multiple RO regions (iRO, kRO, jRO) with different formula implementations.

---

## User Stories

| ID | Story | Status | Priority | Effort | Dependencies |
|----|-------|--------|----------|--------|--------------|
| US-2.1 | [FormulaProvider Interface](./US-2.1-formula-provider-interface.md) | Not Started | Critical | 1 day | Epic 1 |
| US-2.2 | [Base ATK Calculation](./US-2.2-base-atk-calculation.md) | Not Started | Critical | 1 day | US-2.1 |
| US-2.3 | [DEF/MDEF Calculation](./US-2.3-def-mdef-calculation.md) | Not Started | Critical | 1 day | US-2.1 |
| US-2.4 | [HIT/FLEE Calculation](./US-2.4-hit-flee-calculation.md) | Not Started | Critical | 1 day | US-2.1 |
| US-2.5 | [CRIT Calculation](./US-2.5-crit-calculation.md) | Not Started | High | 0.5 days | US-2.1 |
| US-2.6 | [ASPD Calculation](./US-2.6-aspd-calculation.md) | Not Started | High | 1 day | US-2.1 |
| US-2.7 | [Element Modifier Lookup](./US-2.7-element-modifier-lookup.md) | Not Started | Critical | 1 day | US-2.1 |
| US-2.8 | [Size Modifier Lookup](./US-2.8-size-modifier-lookup.md) | Not Started | Critical | 0.5 days | US-2.1 |
| US-2.9 | [Physical Damage Calculation](./US-2.9-physical-damage-calculation.md) | Not Started | Critical | 1.5 days | US-2.2, US-2.7, US-2.8 |
| US-2.10 | [Hit Rate Calculation](./US-2.10-hit-rate-calculation.md) | Not Started | Critical | 0.5 days | US-2.4 |
| US-2.11 | [Formula Validation Tests](./US-2.11-formula-validation-tests.md) | Not Started | Critical | 1 day | All above |
| US-2.12 | [Formula Performance Benchmarks](./US-2.12-formula-performance-benchmarks.md) | Not Started | Medium | 0.5 days | All above |

**Total:** 12 user stories, ~10 days of work

---

## Dependencies

- ✅ Epic 1: Database Loader (for modifier table data)
- ✅ Test infrastructure (complete)
- ✅ Validation fixtures (iro_formulas.json)

---

## Success Criteria

- [ ] All 12 user stories completed
- [ ] FormulaProvider interface is clean and extensible
- [ ] iRO Renewal formulas match validation data (±2% tolerance)
- [ ] All stat calculations verified against iROwiki
- [ ] Performance: <1µs per calculation
- [ ] 90%+ test coverage
- [ ] Ready to add kRO/jRO implementations

---

## Implementation Order

**Phase 1: Interface & Core Stats (US-2.1 to US-2.6)** - 5 days
1. US-2.1: FormulaProvider Interface (foundation)
2. US-2.2: Base ATK Calculation
3. US-2.3: DEF/MDEF Calculation
4. US-2.4: HIT/FLEE Calculation
5. US-2.5: CRIT Calculation
6. US-2.6: ASPD Calculation

**Phase 2: Modifiers (US-2.7 to US-2.8)** - 1.5 days
7. US-2.7: Element Modifier Lookup
8. US-2.8: Size Modifier Lookup

**Phase 3: Damage & Rates (US-2.9 to US-2.10)** - 2 days
9. US-2.9: Physical Damage Calculation
10. US-2.10: Hit Rate Calculation

**Phase 4: Validation & Performance (US-2.11 to US-2.12)** - 1.5 days
11. US-2.11: Formula Validation Tests
12. US-2.12: Formula Performance Benchmarks

---

## Key Files

### Interface Layer
- `internal/formulas/provider.go` - FormulaProvider interface
- `internal/formulas/types.go` - DamageRange, CharacterStats, constants

### iRO Implementation
- `internal/formulas/iro/iro.go` - iRO Provider struct
- `internal/formulas/iro/stats.go` - Stat calculations (ATK, DEF, HIT, etc.)
- `internal/formulas/iro/damage.go` - Damage calculations
- `internal/formulas/iro/modifiers.go` - Element/size/race modifier lookups
- `internal/formulas/iro/tables.go` - Element and size modifier tables

### Testing
- `test/mocks/formula_provider_mock.go` - Mock implementation
- `test/fixtures/validation/iro_formulas.json` - Validation data
- `internal/formulas/iro/*_test.go` - Unit tests
- `internal/formulas/iro/*_bench_test.go` - Benchmarks

---

## Testing Strategy

### Unit Tests
- Each formula tested individually
- Happy path + edge cases
- Boundary conditions (min/max values)
- Input validation

### Validation Tests
- Load validation data from JSON
- Compare against expected results
- Tolerance: ±2% for calculations
- All element/size combinations tested

### Benchmark Tests
- Stat calculations: <500ns
- Damage calculations: <1µs
- Modifier lookups: <100ns
- Zero allocations in hot paths

### Coverage Goal
- Overall: 90%+
- Critical paths: 100%

---

## Performance Targets

| Operation | Target | Importance |
|-----------|--------|------------|
| ATK calculation | <500ns | Critical |
| DEF/MDEF calculation | <500ns | Critical |
| HIT/FLEE calculation | <500ns | High |
| CRIT calculation | <100ns | Medium |
| Damage calculation | <1µs | Critical |
| Element modifier lookup | <100ns | Critical |
| Size modifier lookup | <100ns | Critical |
| Hit rate calculation | <100ns | High |

**Memory:** Zero allocations in all calculation hot paths

---

## Formula References

### iROwiki
- [Attack (Renewal)](https://irowiki.org/wiki/Attack#Renewal)
- [Defense](https://irowiki.org/wiki/Defense)
- [Stats](https://irowiki.org/wiki/Stats)
- [Element Table](https://irowiki.org/wiki/Element)
- [Size Modifier](https://irowiki.org/wiki/Size_modifier)

### Validation Data
- `test/fixtures/validation/iro_formulas.json` - Known correct values

---

## Common Pitfalls

### Formula Accuracy
- ❌ Wrong order of operations
- ❌ Floating point when should be integer
- ❌ Not matching iROwiki formulas
- ✅ Use integer division where specified
- ✅ Validate against known test cases
- ✅ Document formula sources

### Performance
- ❌ Allocations in hot paths
- ❌ Complex calculations without benchmarks
- ❌ String operations in loops
- ✅ Use integer math
- ✅ Pre-allocate lookup tables
- ✅ Benchmark early

### Testing
- ❌ Only testing happy paths
- ❌ Not using validation data
- ❌ Ignoring edge cases
- ✅ Test boundary conditions
- ✅ Verify with real game data
- ✅ Use table-driven tests

### Interface Design
- ❌ Too many methods
- ❌ Region-specific in interface
- ❌ Mutable state
- ✅ Keep interface minimal
- ✅ Pure functions where possible
- ✅ Easy to mock

---

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)
- **Validation Data:** [iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)

---

## Getting Started

1. Start with **US-2.1**: [FormulaProvider Interface](./US-2.1-formula-provider-interface.md)
2. Follow TDD workflow (tests first!)
3. Use validation data to verify correctness
4. Run benchmarks to ensure performance
5. Check coverage: `go test -cover ./internal/formulas/...`
6. Verify with race detector: `go test -race ./internal/formulas/...`

---

## Future Extensions

After completing this epic, we can add:

### Additional Regions
- **kRO (Korean RO)** - Regional formula variations
- **jRO (Japanese RO)** - Regional formula variations
- **bRO (Brazilian RO)** - Regional formula variations

### Pre-Renewal Support
- Pre-Renewal ATK formula (different from Renewal)
- Pre-Renewal DEF (VIT-based only)
- Different modifier tables

### Advanced Features
- Skill damage formulas (multi-hit, elemental skills)
- Card effect calculations
- Combo damage bonuses
- Status effect modifiers

---

## Epic Completion Checklist

- [ ] All 12 user stories completed and tested
- [ ] 90%+ test coverage achieved
- [ ] All validation tests pass (±2% tolerance)
- [ ] All performance benchmarks meet targets
- [ ] Code reviewed and approved
- [ ] Formula documentation complete
- [ ] Ready for kRO/jRO implementations
- [ ] No critical/high priority bugs
- [ ] Integration tests with Epic 1 (Database) pass
- [ ] Ready for Epic 3 (Combat Calculator)

---

**Last Updated:** January 22, 2026  
**Next Epic:** Epic 3 - Combat Calculator Engine
