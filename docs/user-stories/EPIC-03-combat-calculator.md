# Epic 3: Combat Calculator Engine

**Status:** Not Started  
**Priority:** High  
**Effort:** 2 weeks  
**Dependencies:** Epic 1 (Database), Epic 2 (Formulas)

## Related Documents

- **LLD:** [Combat Calculator Domain](../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../design/2026-01-22_06_formula_abstraction_design.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../test/fixtures/validation/iro_formulas.json)

## Overview

Build the Calculator domain that performs combat analysis and matchup predictions. This is the core business logic that combines database data with formula calculations to answer "Can I beat this monster?"

## Goals

- Calculate player combat stats from character + equipment
- Analyze monster matchups with damage predictions
- Calculate time-to-kill and survival rates
- Determine success rate based on multiple factors
- Provide detailed battle analysis
- Achieve 85%+ test coverage

## Success Criteria

- [ ] Character stat calculation works correctly
- [ ] Damage ranges match validation data (±5% tolerance)
- [ ] Hit/flee/crit rates are accurate
- [ ] Time-to-kill calculations are realistic
- [ ] Success rate heuristics are sensible
- [ ] Performance: <100µs per matchup analysis
- [ ] 85%+ test coverage
- [ ] All validation scenarios pass

## User Stories

### US-3.1: Calculate Player Combat Stats
**As a** SDK user  
**I want to** get calculated combat stats for my character  
**So that** I know my effective stats with equipment

**Acceptance Criteria:**
- Calculate ATK from base + equipment + bonuses
- Calculate MATK from base + equipment + bonuses
- Calculate DEF from base + equipment
- Calculate MDEF from base + equipment
- Calculate HIT, FLEE, CRIT
- Calculate ASPD
- Return CombatStats struct
- Include element/race/size from equipment

**Input:**
```go
type CharacterInput struct {
    BaseLevel int
    JobLevel  int
    STR, AGI, VIT, INT, DEX, LUK int
    Equipment EquipmentSet
}
```

**Output:**
```go
type CombatStats struct {
    ATK, MATK, DEF, MDEF int
    HIT, FLEE, CRIT int
    ASPD float64
    Element string
    Race string // Player race (Human)
}
```

**Technical Notes:**
- Use FormulaProvider for calculations
- Sum all equipment bonuses
- Handle card effects
- Implement in `internal/calculator/stats.go`

---

### US-3.2: Calculate Monster Combat Stats
**As a** SDK developer  
**I want to** extract combat-relevant stats from monsters  
**So that** they can be used in matchup analysis

**Acceptance Criteria:**
- Extract ATK (min/max from ATK1/ATK2)
- Extract DEF, MDEF
- Calculate HIT from level + DEX
- Calculate FLEE from level + AGI
- Extract element, size, race
- Return MonsterStats struct

**Output:**
```go
type MonsterStats struct {
    ATK1, ATK2 int
    DEF, MDEF int
    HIT, FLEE int
    HP int
    Element string
    ElementLevel int
    Size string
    Race string
}
```

---

### US-3.3: Calculate Player Damage to Monster
**As a** SDK user  
**I want to** know how much damage I deal to a monster  
**So that** I can estimate time-to-kill

**Acceptance Criteria:**
- Use FormulaProvider.CalculatePhysicalDamage()
- Apply element advantage/disadvantage
- Apply size penalties (weapon vs monster size)
- Apply race bonuses (if applicable)
- Return DamageRange (min, max, average)
- Account for variance (±5%)
- Match validation data

**Technical Notes:**
- Get element modifier from weapon element vs monster element
- Get size modifier from weapon type vs monster size
- Apply all multipliers to base damage
- Reference: test/fixtures/validation/iro_formulas.json

**Test Cases:**
- Level 25 Swordman vs Poring → 85-92 damage
- Level 25 Swordman vs Orc Warrior → 55-68 damage
- Fire weapon vs Earth monster → 1.5x damage
- Dagger vs Large monster → 0.5x damage

---

### US-3.4: Calculate Monster Damage to Player
**As a** SDK user  
**I want to** know how much damage the monster deals to me  
**So that** I can estimate survival chances

**Acceptance Criteria:**
- Calculate monster's ATK range
- Apply player's DEF reduction
- Consider player's element (usually Neutral)
- Consider player's size (usually Medium)
- Return DamageRange (min, max, average)
- Account for variance

---

### US-3.5: Calculate Hit and Miss Rates
**As a** SDK user  
**I want to** know my chance to hit and dodge  
**So that** I can factor accuracy into matchups

**Acceptance Criteria:**
- Calculate player hit rate vs monster flee
- Calculate monster hit rate vs player flee
- Use FormulaProvider.CalculateHitRate()
- Return rates as float64 (0.0 to 1.0)
- 5% minimum, 95% maximum
- Match validation data

**Test Cases:**
- High HIT vs low FLEE → 95% (capped)
- Equal HIT and FLEE → 80%
- Low HIT vs high FLEE → 5-20%

---

### US-3.6: Calculate Critical Hit Rate
**As a** SDK user  
**I want to** know my critical hit chance  
**So that** I can factor burst damage

**Acceptance Criteria:**
- Use FormulaProvider.CalculateCritRate()
- Consider player CRIT vs monster LUK
- Return rate as float64 (0.0 to 1.0)
- Crits bypass DEF and deal more damage

---

### US-3.7: Calculate Time-to-Kill
**As a** SDK user  
**I want to** know how long it takes to kill a monster  
**So that** I can estimate farming efficiency

**Acceptance Criteria:**
- Calculate hits needed: `ceil(MonsterHP / AvgDamage)`
- Calculate time per hit: `1 / ASPD`
- Account for miss rate
- Account for crit rate (if applicable)
- Return time in seconds (float64)
- Consider delays (hit animation, monster respawn)

**Formula:**
```
HitsToKill = ceil(MonsterHP / PlayerAvgDamage)
EffectiveHits = HitsToKill / HitRate
TimeToKill = EffectiveHits * (1 / ASPD)
```

**Test Cases:**
- Poring (50 HP) vs 88 damage → 1 hit
- Orc Warrior (1200 HP) vs 61 damage → ~20 hits
- With 0.80 hit rate → ~25 actual hits

---

### US-3.8: Calculate Player Survival Rate
**As a** SDK user  
**I want to** know if I'll survive the fight  
**So that** I can decide if it's safe

**Acceptance Criteria:**
- Calculate hits player can take: `floor(PlayerHP / MonsterAvgDamage)`
- Calculate hits monster takes to die
- Consider player flee rate (dodging attacks)
- Consider healing items (if applicable)
- Return survival rate as float64 (0.0 to 1.0)

**Formula:**
```
MonsterHitsToKill = ceil(PlayerHP / MonsterAvgDamage)
PlayerHitsToKill = ceil(MonsterHP / PlayerAvgDamage)
SurvivalRate = MonsterHitsToKill / (PlayerHitsToKill * MonsterHitRate)
```

---

### US-3.9: Calculate Overall Success Rate
**As a** SDK user  
**I want to** know my overall chance of winning  
**So that** I can make informed decisions

**Acceptance Criteria:**
- Combine multiple factors:
  - Damage output (player vs monster HP)
  - Damage taken (monster vs player HP)
  - Hit rates (chance to land hits)
  - Flee rates (chance to dodge)
  - Time-to-kill vs time-to-die
- Use FormulaProvider.CalculateSuccessRate()
- Return rate as float64 (0.0 to 1.0)
- Heuristic-based (not simulation)

**Heuristic Formula:**
```
OffensivePower = PlayerDamage / MonsterHP
DefensivePower = PlayerHP / MonsterDamage
HitAdvantage = PlayerHitRate - MonsterHitRate
FleeAdvantage = PlayerFleeRate - MonsterFleeRate

SuccessRate = (OffensivePower * 0.4) + 
              (DefensivePower * 0.3) + 
              (HitAdvantage * 0.15) + 
              (FleeAdvantage * 0.15)
              
SuccessRate = clamp(SuccessRate, 0.0, 1.0)
```

**Interpretation:**
- 0.90-1.00: Very easy, low risk
- 0.70-0.89: Favorable, manageable
- 0.40-0.69: Challenging, moderate risk
- 0.10-0.39: Dangerous, high risk
- 0.00-0.09: Nearly impossible

---

### US-3.10: Analyze Complete Matchup
**As a** SDK user  
**I want to** get comprehensive matchup analysis  
**So that** I have all information to make decisions

**Acceptance Criteria:**
- Combine all calculations into one result
- Return MatchupResult struct with all data
- Include player and monster damage
- Include hit/flee/crit rates
- Include time-to-kill
- Include success rate
- Include warnings (if dangerous)

**Output:**
```go
type MatchupResult struct {
    // Damage
    PlayerDamage DamageRange
    MonsterDamage DamageRange
    
    // Rates
    PlayerHitRate float64
    PlayerFleeRate float64
    PlayerCritRate float64
    MonsterHitRate float64
    MonsterFleeRate float64
    
    // Analysis
    HitsToKill int
    TimeToKill float64
    PlayerSurvival float64
    SuccessRate float64
    
    // Metadata
    PlayerStats CombatStats
    MonsterStats MonsterStats
    Timestamp time.Time
}
```

**Technical Notes:**
- Implement in `internal/calculator/matchup.go`
- Main entry point for SDK API

---

### US-3.11: Validation Against Known Scenarios
**As a** QA engineer  
**I want to** verify matchup calculations against known data  
**So that** the SDK predictions are accurate

**Acceptance Criteria:**
- Load test/fixtures/validation/iro_formulas.json
- Test "complete_scenarios" section (3 scenarios)
- Verify player damage ranges
- Verify monster damage ranges
- Verify success rates
- Verify time-to-kill estimates
- All tests pass within ±10% tolerance

**Test Scenarios:**
1. **Easy Matchup**: Lv25 Swordman vs Poring
   - Expected: 98%+ success, 1-shot kill, <3s
2. **Moderate Matchup**: Lv25 Swordman vs Orc Warrior
   - Expected: 60-85% success, ~20 hits, 15-25s
3. **Hard Matchup**: Lv10 Novice vs Orc Warrior
   - Expected: <10% success, very dangerous

---

### US-3.12: Calculator Performance Optimization
**As a** performance engineer  
**I want to** ensure matchup analysis is fast  
**So that** the SDK can handle many requests

**Acceptance Criteria:**
- Benchmark matchup analysis
- Target: <100µs per analysis
- No unnecessary allocations
- Cache commonly used calculations
- Profile with pprof
- Optimize hot paths

---

## Technical Specifications

### Key Files
- `internal/calculator/calculator.go` - Main Calculator struct
- `internal/calculator/stats.go` - Stat calculations
- `internal/calculator/damage.go` - Damage calculations
- `internal/calculator/matchup.go` - Matchup analysis
- `internal/calculator/rates.go` - Success rate heuristics
- `internal/calculator/types.go` - Domain types

### External Dependencies
- `internal/database` - Monster and item data
- `internal/formulas` - Formula calculations
- `math` - Mathematical operations

### Test Coverage Requirements
- Unit tests for all calculations (85%+)
- Integration tests with real data
- Validation tests against known scenarios
- Edge case tests (extreme stats)

### Performance Targets
- Matchup analysis: <100µs
- Stat calculation: <10µs
- Damage calculation: <5µs
- Success rate: <5µs

## Dependencies

- ✅ Test infrastructure (completed)
- ✅ Validation fixtures (completed)
- ⏳ Epic 1: Database Loader (required)
- ⏳ Epic 2: Formula Abstraction (required)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Success rate inaccuracy | Medium | Document as heuristic, not guarantee |
| Time-to-kill oversimplified | Low | Note assumptions (no kiting, etc.) |
| Performance issues | Low | Benchmark early, profile |
| Edge cases not handled | Medium | Extensive validation testing |

## Future Extensions

After this epic, we can add:
- **PvP calculations** - Player vs player combat
- **Skill damage** - Multi-hit skills, AoE
- **Boss mechanics** - Special abilities, phases
- **Party calculations** - Group buffs, tank/healer
- **Equipment swapping** - Compare different setups

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 85%+ test coverage achieved
- [ ] All validation scenarios pass (±10% tolerance)
- [ ] Performance benchmarks meet targets
- [ ] Code reviewed and approved
- [ ] Calculator documentation complete
- [ ] Success rate heuristics documented
- [ ] No critical/high priority bugs
