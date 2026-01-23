# User Story 2.6: ASPD Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.6  
**Status:** Not Started  
**Priority:** High  
**Effort:** 1 day

## User Story

**As a** formula implementer  
**I want to** calculate ASPD correctly for iRO Renewal  
**So that** attack speed is accurate

## Context

**ASPD** (Attack Speed) - Attacks per second  
Complex formula that varies by job class and weapon type.

For MVP (minimum viable): Simplified formula
```
ASPD = BaseASPD + (AGI * 0.2) + (DEX * 0.1)
```

Full implementation with job-specific tables deferred to later stories.

## Acceptance Criteria

- [ ] Implement `CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64`
- [ ] Simplified formula for MVP
- [ ] Validation: Base 140, AGI 50, DEX 30 → 153.0
- [ ] Returns attacks per second as float64
- [ ] Performance: <500ns

## Implementation

```go
func (p *Provider) CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64 {
	if baseASPD < 0 { baseASPD = 100.0 }
	if agi < 0 { agi = 0 }
	if dex < 0 { dex = 0 }
	
	// Simplified formula (full implementation in later story)
	agiBonus := float64(agi) * 0.2
	dexBonus := float64(dex) * 0.1
	
	return baseASPD + agiBonus + dexBonus
}
```

## Definition of Done

- [ ] Simplified method implemented
- [ ] All tests pass
- [ ] Test coverage ≥85%
- [ ] Note in godoc about future job-specific implementation

**Next:** US-2.7 - Element Modifier Lookup
