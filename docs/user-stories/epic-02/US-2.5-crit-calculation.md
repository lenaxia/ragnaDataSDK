# User Story 2.5: CRIT Calculation (iRO Renewal)

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.5  
**Status:** Not Started  
**Priority:** High  
**Effort:** 0.5 days

## User Story

**As a** formula implementer  
**I want to** calculate critical rate correctly for iRO Renewal  
**So that** crit chance is accurate

## Context

**CRIT** (Critical Rate) - Base chance to land critical hits  
Formula: `CRIT = LUK * 0.3 + Bonuses`

Returns percentage as float64 (0.0 to 1.0)

## Acceptance Criteria

- [ ] Implement `CalculateCRIT(luk, bonus int) float64`
- [ ] Formula: `(LUK * 0.3 + bonus) / 100`
- [ ] Validation: LUK 50, bonus 10 → 0.25 (25%)
- [ ] Validation: LUK 100, bonus 20 → 0.50 (50%)
- [ ] Edge cases: min/max values
- [ ] Performance: <100ns

## Implementation

```go
func (p *Provider) CalculateCRIT(luk, bonus int) float64 {
	if luk < 0 { luk = 0 }
	if bonus < 0 { bonus = 0 }
	
	crit := float64(luk)*0.3 + float64(bonus)
	return crit / 100.0 // Return as percentage (0.0-1.0)
}
```

## Definition of Done

- [ ] Method implemented
- [ ] All tests pass
- [ ] Test coverage ≥90%
- [ ] Godoc comments added

**Next:** US-2.6 - ASPD Calculation
