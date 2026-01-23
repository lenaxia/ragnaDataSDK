# User Story 2.8: Size Modifier Lookup

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.8  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 0.5 days

## User Story

**As a** formula implementer  
**I want to** get weapon size penalties  
**So that** size-based damage is calculated correctly

## Context

Weapons have size modifiers against Small/Medium/Large targets:
- Dagger: 100% / 75% / 50%
- Sword: 75% / 100% / 75%
- 2H Sword: 75% / 75% / 100%
- Spear: 75% / 100% / 100%
- Bow: 100% / 100% / 75%

## Acceptance Criteria

- [ ] Implement `GetSizeModifier(weaponType, targetSize string) float64`
- [ ] Support all weapon types
- [ ] Support Small/Medium/Large
- [ ] Validation: 15+ test cases
- [ ] Performance: <100ns

## Implementation

```go
var sizeTable = map[string]map[string]float64{
	"Dagger": {
		"Small": 1.0, "Medium": 0.75, "Large": 0.5,
	},
	"Sword": {
		"Small": 0.75, "Medium": 1.0, "Large": 0.75,
	},
	"TwoHandSword": {
		"Small": 0.75, "Medium": 0.75, "Large": 1.0,
	},
	// ... all weapon types
}

func (p *Provider) GetSizeModifier(weaponType, targetSize string) float64 {
	if weaponTable, ok := sizeTable[weaponType]; ok {
		if modifier, ok := weaponTable[targetSize]; ok {
			return modifier
		}
	}
	return 1.0 // Default: no penalty
}
```

## Definition of Done

- [ ] Size table defined (all weapon types)
- [ ] Method implemented
- [ ] All tests pass
- [ ] Test coverage ≥90%

**Next:** US-2.9 - Physical Damage Calculation
