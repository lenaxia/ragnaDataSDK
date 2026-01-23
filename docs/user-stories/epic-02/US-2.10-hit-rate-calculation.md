# User Story 2.10: Hit Rate Calculation

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.10  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 0.5 days

## User Story

**As a** formula implementer  
**I want to** calculate hit rate accurately  
**So that** miss chance is correctly predicted

## Context

Hit rate formula:
```
HitRate = 80% + (AttackerHIT - DefenderFLEE)
Minimum: 5% (always small chance to hit)
Maximum: 95% (never guaranteed)
```

## Acceptance Criteria

- [ ] Implement `CalculateHitRate(attackerHIT, defenderFLEE int) float64`
- [ ] Base 80% hit rate
- [ ] Floor at 5%, cap at 95%
- [ ] Returns float64 (0.0 to 1.0)
- [ ] Validation: 5+ test cases

## Implementation

```go
func (p *Provider) CalculateHitRate(attackerHIT, defenderFLEE int) float64 {
	// Base 80% + (HIT - FLEE)
	rate := 0.80 + float64(attackerHIT-defenderFLEE)/100.0
	
	// Floor at 5%
	if rate < 0.05 {
		rate = 0.05
	}
	
	// Cap at 95%
	if rate > 0.95 {
		rate = 0.95
	}
	
	return rate
}
```

## Test Cases

- HIT 100, FLEE 50 → 95% (capped)
- HIT 50, FLEE 50 → 80% (base)
- HIT 30, FLEE 100 → 10%
- HIT 10, FLEE 200 → 5% (floor)

## Definition of Done

- [ ] Method implemented
- [ ] All tests pass
- [ ] Test coverage ≥90%
- [ ] Boundary tests (floor/cap)

**Next:** US-2.11 - Formula Validation Tests
