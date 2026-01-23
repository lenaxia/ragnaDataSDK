# User Story 2.9: Physical Damage Calculation

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.9  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1.5 days

## User Story

**As a** formula implementer  
**I want to** calculate physical damage with all modifiers  
**So that** damage predictions are accurate

## Context

Physical damage formula (Renewal):
```
BaseDamage = ATK - DEF
Variance = BaseDamage * (0.95 to 1.05)
FinalDamage = Variance * ElementMod * SizeMod * RaceMod * CardMods
```

Returns DamageRange with Min, Max, Average.

## Acceptance Criteria

- [ ] Implement `CalculatePhysicalDamage(atk, def int, modifiers ...float64) DamageRange`
- [ ] Base damage with variance (±5%)
- [ ] Apply all modifiers (multiply together)
- [ ] Return DamageRange struct
- [ ] Validation: 5+ test scenarios
- [ ] Performance: <1µs

## Implementation

```go
func (p *Provider) CalculatePhysicalDamage(atk, def int, modifiers ...float64) formulas.DamageRange {
	// Base damage
	base := atk - def
	if base < 1 {
		base = 1
	}
	
	// Apply all modifiers
	totalMod := 1.0
	for _, mod := range modifiers {
		totalMod *= mod
	}
	
	// Variance ±5%
	minDmg := int(float64(base) * 0.95 * totalMod)
	maxDmg := int(float64(base) * 1.05 * totalMod)
	
	if minDmg < 1 { minDmg = 1 }
	if maxDmg < 1 { maxDmg = 1 }
	
	avg := float64(minDmg+maxDmg) / 2.0
	
	return formulas.DamageRange{
		Min:     minDmg,
		Max:     maxDmg,
		Average: avg,
	}
}
```

## Validation Test Cases

- Novice vs Poring → 13-18 damage
- Swordman vs Poring → 85-92 damage
- Swordman vs Orc Warrior → 55-68 damage  
- Fire weapon vs Earth monster (1.5x) → increased damage

## Definition of Done

- [ ] Method implemented
- [ ] All validation tests pass
- [ ] Test coverage ≥90%
- [ ] Benchmark < 1µs

**Next:** US-2.10 - Hit Rate Calculation
