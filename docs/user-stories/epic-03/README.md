# Epic 03: Combat Calculator Engine

**Epic ID:** epic-03  
**Status:** Not Started  
**Priority:** High  
**Effort:** 2 weeks  
**Dependencies:** Epic 01 (Database Loader), Epic 02 (Formula Abstraction)

## Overview

Build the Calculator domain that performs combat analysis and matchup predictions. This is the core business logic that combines database data with formula calculations to answer "Can I beat this monster?"

The Combat Calculator takes character state and monster data, applies combat formulas, and produces comprehensive matchup analysis including damage, hit rates, time-to-kill, and success rate predictions.

## Goals

- Calculate player combat stats from character + equipment
- Analyze monster matchups with damage predictions
- Calculate time-to-kill and survival rates
- Determine success rate based on multiple factors
- Provide detailed battle analysis
- Achieve 85%+ test coverage
- Performance: <100µs per matchup analysis

## Stories

| Story | Title | Status | Priority |
|-------|-------|--------|----------|
| 3.1 | Calculate Player Combat Stats | Not Started | Critical |
| 3.2 | Calculate Monster Combat Stats | Not Started | Critical |
| 3.3 | Calculate Player Damage to Monster | Not Started | Critical |
| 3.4 | Calculate Monster Damage to Player | Not Started | Critical |
| 3.5 | Calculate Hit and Miss Rates | Not Started | High |
| 3.6 | Calculate Critical Hit Rate | Not Started | High |
| 3.7 | Calculate Time-to-Kill | Not Started | High |
| 3.8 | Calculate Player Survival Rate | Not Started | High |
| 3.9 | Calculate Overall Success Rate | Not Started | Critical |
| 3.10 | Analyze Complete Matchup | Not Started | Critical |
| 3.11 | Validation Against Known Scenarios | Not Started | High |
| 3.12 | Calculator Performance Optimization | Not Started | Medium |

## Success Criteria

- [ ] Character stat calculation works correctly
- [ ] Damage ranges match validation data (±5% tolerance)
- [ ] Hit/flee/crit rates are accurate
- [ ] Time-to-kill calculations are realistic
- [ ] Success rate heuristics are sensible
- [ ] Performance: <100µs per matchup analysis
- [ ] 85%+ test coverage
- [ ] All validation scenarios pass

## Related Documents

- **Epic Document:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)

## Architecture Overview

The Calculator domain has the following structure:

```
internal/calculator/
├── calculator.go      # Main Calculator struct and initialization
├── types.go          # Domain types (CombatStats, MatchupResult, etc.)
├── stats.go          # Player and monster stat calculations
├── damage.go         # Damage calculations (player and monster)
├── matchup.go        # Complete matchup analysis
└── rates.go          # Success rate heuristics
```

## Related Epics

- **Epic 01:** Database Loader - Provides monster and item data
- **Epic 02:** Formula Abstraction - Provides formula calculations
- **Epic 04:** Search & Query - Will use Calculator for filtered searches
- **Epic 06:** SDK API Layer - Will expose Calculator through public API

## Definition of Done

- [ ] All 12 user stories completed and tested
- [ ] 85%+ test coverage achieved
- [ ] All validation scenarios pass (±10% tolerance)
- [ ] Performance benchmarks meet targets (<100µs)
- [ ] Code reviewed and approved
- [ ] Calculator documentation complete
- [ ] Success rate heuristics documented
- [ ] No critical/high priority bugs
