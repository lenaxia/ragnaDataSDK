# User Story 2.7: Element Modifier Lookup

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.7  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## User Story

**As a** formula implementer  
**I want to** get element advantage multipliers  
**So that** elemental damage is calculated correctly

## Context

Elements interact with advantages/disadvantages:
- Fire vs Earth Lv1 → 150% damage
- Fire vs Water Lv1 → 50% damage  
- Neutral vs Ghost → 0% damage (immune)

Element levels 1-4 increase advantage/disadvantage.

## Acceptance Criteria

- [ ] Implement `GetElementModifier(attackElem, defenseElem string, defenseLv int) float64`
- [ ] Load element table from constants/data
- [ ] Support all 10 elements
- [ ] Support defense levels 1-4
- [ ] Validation test cases (10+ combinations)
- [ ] Performance: <100ns

## Implementation

```go
// Element modifier table (partial example)
var elementTable = map[string]map[string][]float64{
	"Neutral": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Ghost":   {0.0, 0.0, 0.0, 0.0}, // Immune
	},
	"Fire": {
		"Earth": {1.5, 1.75, 2.0, 2.0},
		"Water": {0.5, 0.25, 0.0, 0.0},
		"Fire":  {0.25, 0.0, 0.0, 0.0},
	},
	// ... all combinations
}

func (p *Provider) GetElementModifier(attackElement, defenseElement string, defenseLv int) float64 {
	// Validate level (1-4)
	if defenseLv < 1 { defenseLv = 1 }
	if defenseLv > 4 { defenseLv = 4 }
	
	// Lookup modifier
	if attackTable, ok := elementTable[attackElement]; ok {
		if defenseModifiers, ok := attackTable[defenseElement]; ok {
			return defenseModifiers[defenseLv-1]
		}
	}
	
	// Default: neutral
	return 1.0
}
```

## Definition of Done

- [ ] Element table defined (all 10x10 combinations)
- [ ] Method implemented
- [ ] All validation tests pass
- [ ] Test coverage ≥90%
- [ ] Matches iRO element table

**Next:** US-2.8 - Size Modifier Lookup
