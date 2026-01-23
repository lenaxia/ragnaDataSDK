# User Story 2.4: HIT/FLEE Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.4  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## User Story

**As a** formula implementer  
**I want to** calculate HIT and FLEE accurately for iRO Renewal  
**So that** hit rate calculations are correct

## Context

**HIT** (Accuracy) - Determines chance to land attacks  
Formula: `HIT = BaseLevel + DEX + (LUK / 3) + Bonuses`

**FLEE** (Evasion) - Determines chance to dodge attacks  
Formula: `FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses`

**Perfect Dodge** - Calculated separately from LUK

## Acceptance Criteria

- [ ] Implement `CalculateHIT(baseLevel, dex, luk, bonus) int`
- [ ] Implement `CalculateFLEE(baseLevel, agi, luk, bonus) int`
- [ ] Validation: Level 50, DEX 50, LUK 30, bonus 10 → HIT 120
- [ ] Validation: Level 50, AGI 50, LUK 30, bonus 10 → FLEE 116
- [ ] Edge cases: min/max values
- [ ] Performance: <100ns

## Implementation

```go
func (p *Provider) CalculateHIT(baseLevel, dex, luk, bonus int) int {
	if baseLevel < 1 { baseLevel = 1 }
	if dex < 1 { dex = 1 }
	if luk < 0 { luk = 0 }
	if bonus < 0 { bonus = 0 }
	return baseLevel + dex + (luk / 3) + bonus
}

func (p *Provider) CalculateFLEE(baseLevel, agi, luk, bonus int) int {
	if baseLevel < 1 { baseLevel = 1 }
	if agi < 1 { agi = 1 }
	if luk < 0 { luk = 0 }
	if bonus < 0 { bonus = 0 }
	return baseLevel + agi + (luk / 5) + bonus
}
```

## Definition of Done

- [ ] Both methods implemented
- [ ] All tests pass
- [ ] Test coverage ≥90%
- [ ] Godoc comments added

**Next:** US-2.5 - CRIT Calculation
