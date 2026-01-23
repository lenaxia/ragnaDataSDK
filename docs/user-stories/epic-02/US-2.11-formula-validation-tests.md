# User Story 2.11: Formula Validation Tests

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.11  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## User Story

**As a** QA engineer  
**I want to** verify all formulas against known data  
**So that** the SDK matches real RO behavior

## Context

Comprehensive validation using `test/fixtures/validation/iro_formulas.json`:
- Stat calculations (5 scenarios)
- Damage calculations (4 scenarios)
- Element modifiers (10 combinations)
- Size modifiers (22 combinations)
- Hit rates (4 scenarios)

All tests must pass within ±2% tolerance.

## Acceptance Criteria

- [ ] Load validation data from JSON fixture
- [ ] Test all stat calculations
- [ ] Test all damage calculations
- [ ] Test all modifiers
- [ ] Test all rates
- [ ] All tests pass within ±2% tolerance
- [ ] Table-driven tests with clear output

## Implementation

```go
func TestValidation_AllFormulas(t *testing.T) {
	provider := iro.NewProvider()
	
	// Load validation data
	validationData := loadValidationData(t)
	
	t.Run("Stat Calculations", func(t *testing.T) {
		for _, testCase := range validationData.Stats {
			t.Run(testCase.Name, func(t *testing.T) {
				result := calculateStat(provider, testCase)
				tolerance := float64(testCase.Expected) * 0.02
				assert.InDelta(t, testCase.Expected, result, tolerance)
			})
		}
	})
	
	// Similar for damage, modifiers, rates...
}
```

## Definition of Done

- [ ] Validation test file created
- [ ] All validation scenarios tested
- [ ] All tests pass (±2% tolerance)
- [ ] Clear error messages
- [ ] Coverage: validation data coverage

**Next:** US-2.12 - Formula Performance Benchmarks
