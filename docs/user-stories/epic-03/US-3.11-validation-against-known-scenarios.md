# User Story 3.11: Validation Against Known Scenarios

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.11  
**Status:** Not Started  
**Priority:** High  
**Effort:** 2 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Previous Story:** US-3.10 (Analyze Complete Matchup)

---

## User Story

**As a** QA engineer  
**I want to** verify matchup calculations against known data  
**So that** the SDK predictions are accurate and trustworthy

---

## Context & Background

This story validates the entire calculator implementation against known RO combat scenarios. The validation data comes from:
1. **test/fixtures/validation/iro_formulas.json** - Pre-calculated scenarios
2. **iROwiki examples** - Documented RO calculations
3. **Manual testing** - In-game verification (future)

### Validation Scenarios

The validation file should include 3 complete scenarios:

1. **Easy Matchup**: Level 25 Swordman vs Poring
   - Expected: 95%+ success, <1s TTK, 100% survival
   
2. **Moderate Matchup**: Level 25 Swordman vs Orc Warrior
   - Expected: 30-40% success, 12-15s TTK, 30-40% survival
   
3. **Hard Matchup**: Level 10 Novice vs Orc Warrior
   - Expected: <10% success, >60s TTK (if survives), <5% survival

### Tolerance Levels

Different calculations have different tolerance requirements:
- **Damage**: ±10% (formulas vary slightly across RO versions)
- **Hit/flee rates**: ±5% (well-defined formulas)
- **Time-to-kill**: ±15% (affected by ASPD rounding)
- **Success rate**: ±15% (heuristic, not precise)

---

## Acceptance Criteria

### 1. Create Validation Test File

- [ ] Create `test/fixtures/validation/iro_formulas.json`
- [ ] Include 3 complete combat scenarios
- [ ] Each scenario includes:
  - Character data (level, stats, equipment)
  - Monster data (ID or stats)
  - Expected results (damage, rates, TTK, survival, success)
  - Tolerance levels for each metric

### 2. Validation Test Structure

```go
type ValidationScenario struct {
    Name        string
    Description string
    Character   CharacterInput
    MonsterID   int
    Expected    ExpectedResults
}

type ExpectedResults struct {
    PlayerDamage     DamageRange
    MonsterDamage    DamageRange
    PlayerHitRate    float64
    TimeToKill       float64
    SurvivalRate     float64
    SuccessRate      float64
    
    // Tolerance (as fraction, e.g., 0.10 = ±10%)
    DamageTolerance  float64
    RateTolerance    float64
    TTKTolerance     float64
    SuccessTolerance float64
}
```

### 3. Implement Validation Tests

- [ ] Create `internal/calculator/validation_test.go`
- [ ] Load validation scenarios from JSON file
- [ ] For each scenario:
  - Run AnalyzeMatchup
  - Compare results against expected values
  - Assert within tolerance
  - Log detailed comparison
- [ ] All validation tests must pass

### 4. Validation Metrics

Compare the following metrics:
- [ ] Player damage (min, max, average)
- [ ] Monster damage (min, max, average)
- [ ] Player hit rate
- [ ] Monster hit rate
- [ ] Time-to-kill
- [ ] Survival rate
- [ ] Success rate

### 5. Test Output

- [ ] Pass/fail for each metric
- [ ] Actual vs expected values
- [ ] Percentage difference
- [ ] Overall scenario pass/fail
- [ ] Summary of all scenarios

---

## Technical Implementation Guide

### Step 1: Create Validation Data File

**File:** `test/fixtures/validation/iro_formulas.json`

```json
{
  "scenarios": [
    {
      "name": "Easy: Level 25 Swordman vs Poring",
      "description": "Beginner player fighting weak monster, should be very easy",
      "character": {
        "base_level": 25,
        "job_level": 15,
        "job_class": "Swordman",
        "str": 35,
        "agi": 20,
        "vit": 30,
        "int": 10,
        "dex": 15,
        "luk": 10,
        "max_hp": 500,
        "equipment": {
          "weapon": {
            "name": "Bastard Sword",
            "atk": 50,
            "refinement": 0
          }
        }
      },
      "monster_id": 1002,
      "monster_name": "Poring",
      "expected": {
        "player_damage": {
          "min": 75,
          "max": 85,
          "average": 80
        },
        "monster_damage": {
          "min": 6,
          "max": 9,
          "average": 7.5
        },
        "player_hit_rate": 0.95,
        "monster_hit_rate": 0.20,
        "time_to_kill": 0.5,
        "survival_rate": 0.99,
        "success_rate": 0.97,
        "tolerance": {
          "damage": 0.10,
          "rate": 0.05,
          "ttk": 0.15,
          "success": 0.10
        }
      }
    },
    {
      "name": "Moderate: Level 25 Swordman vs Orc Warrior",
      "description": "Mid-level player fighting strong monster, challenging but possible",
      "character": {
        "base_level": 25,
        "job_level": 15,
        "job_class": "Swordman",
        "str": 35,
        "agi": 20,
        "vit": 30,
        "int": 10,
        "dex": 15,
        "luk": 10,
        "max_hp": 500,
        "equipment": {
          "weapon": {
            "name": "Bastard Sword",
            "atk": 50,
            "refinement": 0
          }
        }
      },
      "monster_id": 1023,
      "monster_name": "Orc Warrior",
      "expected": {
        "player_damage": {
          "min": 55,
          "max": 68,
          "average": 61
        },
        "monster_damage": {
          "min": 61,
          "max": 90,
          "average": 75
        },
        "player_hit_rate": 0.75,
        "monster_hit_rate": 0.85,
        "time_to_kill": 13.0,
        "survival_rate": 0.36,
        "success_rate": 0.37,
        "tolerance": {
          "damage": 0.10,
          "rate": 0.05,
          "ttk": 0.15,
          "success": 0.15
        }
      }
    },
    {
      "name": "Hard: Level 10 Novice vs Orc Warrior",
      "description": "Beginner player vs strong monster, nearly impossible",
      "character": {
        "base_level": 10,
        "job_level": 5,
        "job_class": "Novice",
        "str": 10,
        "agi": 10,
        "vit": 10,
        "int": 10,
        "dex": 10,
        "luk": 10,
        "max_hp": 150,
        "equipment": {
          "weapon": {
            "name": "Knife",
            "atk": 15,
            "refinement": 0
          }
        }
      },
      "monster_id": 1023,
      "monster_name": "Orc Warrior",
      "expected": {
        "player_damage": {
          "min": 5,
          "max": 10,
          "average": 7.5
        },
        "monster_damage": {
          "min": 65,
          "max": 95,
          "average": 80
        },
        "player_hit_rate": 0.40,
        "monster_hit_rate": 0.95,
        "time_to_kill": 80.0,
        "survival_rate": 0.02,
        "success_rate": 0.05,
        "tolerance": {
          "damage": 0.15,
          "rate": 0.10,
          "ttk": 0.25,
          "success": 0.15
        }
      }
    }
  ]
}
```

### Step 2: Implement Validation Test

**File:** `internal/calculator/validation_test.go`

```go
package calculator_test

import (
	"encoding/json"
	"os"
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ValidationData represents the validation file structure
type ValidationData struct {
	Scenarios []ValidationScenario `json:"scenarios"`
}

type ValidationScenario struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Character   CharacterData       `json:"character"`
	MonsterID   int                 `json:"monster_id"`
	MonsterName string              `json:"monster_name"`
	Expected    ExpectedResults     `json:"expected"`
}

type CharacterData struct {
	BaseLevel int            `json:"base_level"`
	JobLevel  int            `json:"job_level"`
	JobClass  string         `json:"job_class"`
	STR       int            `json:"str"`
	AGI       int            `json:"agi"`
	VIT       int            `json:"vit"`
	INT       int            `json:"int"`
	DEX       int            `json:"dex"`
	LUK       int            `json:"luk"`
	MaxHP     int            `json:"max_hp"`
	Equipment EquipmentData  `json:"equipment"`
}

type EquipmentData struct {
	Weapon *ItemData `json:"weapon,omitempty"`
}

type ItemData struct {
	Name       string `json:"name"`
	ATK        int    `json:"atk"`
	Refinement int    `json:"refinement"`
}

type ExpectedResults struct {
	PlayerDamage  DamageData    `json:"player_damage"`
	MonsterDamage DamageData    `json:"monster_damage"`
	PlayerHitRate float64       `json:"player_hit_rate"`
	MonsterHitRate float64      `json:"monster_hit_rate"`
	TimeToKill    float64       `json:"time_to_kill"`
	SurvivalRate  float64       `json:"survival_rate"`
	SuccessRate   float64       `json:"success_rate"`
	Tolerance     ToleranceData `json:"tolerance"`
}

type DamageData struct {
	Min     int     `json:"min"`
	Max     int     `json:"max"`
	Average float64 `json:"average"`
}

type ToleranceData struct {
	Damage  float64 `json:"damage"`
	Rate    float64 `json:"rate"`
	TTK     float64 `json:"ttk"`
	Success float64 `json:"success"`
}

func TestValidation_CompleteScenarios(t *testing.T) {
	// Load validation data
	validationFile := "../../../test/fixtures/validation/iro_formulas.json"
	data, err := loadValidationData(validationFile)
	if err != nil {
		t.Skipf("Skipping validation tests: %v", err)
		return
	}
	
	// Setup calculator
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// TODO: Load monster database
	// For now, create test monsters inline
	monsters := createTestMonsters()
	
	// Test each scenario
	passCount := 0
	failCount := 0
	
	for _, scenario := range data.Scenarios {
		t.Run(scenario.Name, func(t *testing.T) {
			// Convert character data
			charInput := convertCharacterData(scenario.Character)
			
			// Get monster
			monster, ok := monsters[scenario.MonsterID]
			if !ok {
				t.Fatalf("Monster %d not found", scenario.MonsterID)
			}
			
			// Run matchup analysis
			result, err := calc.AnalyzeMatchup(charInput, monster)
			require.NoError(t, err)
			
			// Validate results
			passed := true
			
			// Player damage
			if !validateDamage(t, "Player damage", result.PlayerDamage, scenario.Expected.PlayerDamage, scenario.Expected.Tolerance.Damage) {
				passed = false
			}
			
			// Monster damage
			if !validateDamage(t, "Monster damage", result.MonsterDamage, scenario.Expected.MonsterDamage, scenario.Expected.Tolerance.Damage) {
				passed = false
			}
			
			// Player hit rate
			if !validateRate(t, "Player hit rate", result.PlayerHitRate, scenario.Expected.PlayerHitRate, scenario.Expected.Tolerance.Rate) {
				passed = false
			}
			
			// Monster hit rate
			if !validateRate(t, "Monster hit rate", result.MonsterHitRate, scenario.Expected.MonsterHitRate, scenario.Expected.Tolerance.Rate) {
				passed = false
			}
			
			// Time-to-kill
			if !validateTTK(t, "Time-to-kill", result.TimeToKill, scenario.Expected.TimeToKill, scenario.Expected.Tolerance.TTK) {
				passed = false
			}
			
			// Survival rate
			if !validateRate(t, "Survival rate", result.SurvivalRate, scenario.Expected.SurvivalRate, scenario.Expected.Tolerance.Success) {
				passed = false
			}
			
			// Success rate
			if !validateRate(t, "Success rate", result.SuccessRate, scenario.Expected.SuccessRate, scenario.Expected.Tolerance.Success) {
				passed = false
			}
			
			if passed {
				passCount++
				t.Logf("✓ Scenario PASSED: %s", scenario.Name)
			} else {
				failCount++
				t.Errorf("✗ Scenario FAILED: %s", scenario.Name)
			}
		})
	}
	
	t.Logf("\n=== Validation Summary ===")
	t.Logf("Scenarios passed: %d", passCount)
	t.Logf("Scenarios failed: %d", failCount)
	t.Logf("Total scenarios: %d", len(data.Scenarios))
	t.Logf("Success rate: %.0f%%", float64(passCount)/float64(len(data.Scenarios))*100)
}

func loadValidationData(filename string) (*ValidationData, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	var data ValidationData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return nil, err
	}
	
	return &data, nil
}

func convertCharacterData(data CharacterData) calculator.CharacterInput {
	input := calculator.CharacterInput{
		BaseLevel: data.BaseLevel,
		JobLevel:  data.JobLevel,
		JobClass:  data.JobClass,
		STR:       data.STR,
		AGI:       data.AGI,
		VIT:       data.VIT,
		INT:       data.INT,
		DEX:       data.DEX,
		LUK:       data.LUK,
		MaxHP:     data.MaxHP,
		Equipment: calculator.EquipmentSet{},
	}
	
	if data.Equipment.Weapon != nil {
		input.Equipment.Weapon = &calculator.Item{
			Name:       data.Equipment.Weapon.Name,
			ATK:        data.Equipment.Weapon.ATK,
			Refinement: data.Equipment.Weapon.Refinement,
		}
	}
	
	return input
}

func createTestMonsters() map[int]*database.Monster {
	return map[int]*database.Monster{
		1002: {
			ID: 1002, Name: "Poring", Level: 1, HP: 50,
			ATK1: 7, ATK2: 10, DEF: 0, MDEF: 5,
			STR: 1, AGI: 1, VIT: 1, INT: 1, DEX: 6, LUK: 30,
			Element: "Water 1", Size: "Medium", Race: "Plant",
		},
		1023: {
			ID: 1023, Name: "Orc Warrior", Level: 44, HP: 1434,
			ATK1: 71, ATK2: 104, DEF: 52, MDEF: 15,
			STR: 58, AGI: 24, VIT: 25, INT: 10, DEX: 36, LUK: 35,
			Element: "Earth 1", Size: "Medium", Race: "Demi-Human",
		},
	}
}

func validateDamage(t *testing.T, name string, actual calculator.DamageRange, expected DamageData, tolerance float64) bool {
	passed := true
	
	// Validate average
	diff := abs(actual.Average - expected.Average)
	maxDiff := expected.Average * tolerance
	
	if diff > maxDiff {
		t.Errorf("%s average: expected %.1f ±%.1f, got %.1f (diff: %.1f)",
			name, expected.Average, maxDiff, actual.Average, diff)
		passed = false
	} else {
		t.Logf("%s average: %.1f (expected %.1f ±%.1f) ✓",
			name, actual.Average, expected.Average, maxDiff)
	}
	
	return passed
}

func validateRate(t *testing.T, name string, actual, expected, tolerance float64) bool {
	diff := abs(actual - expected)
	maxDiff := tolerance
	
	if diff > maxDiff {
		t.Errorf("%s: expected %.2f ±%.2f, got %.2f (diff: %.2f)",
			name, expected, maxDiff, actual, diff)
		return false
	}
	
	t.Logf("%s: %.2f (expected %.2f ±%.2f) ✓",
		name, actual, expected, maxDiff)
	return true
}

func validateTTK(t *testing.T, name string, actual, expected, tolerance float64) bool {
	diff := abs(actual - expected)
	maxDiff := expected * tolerance
	
	if diff > maxDiff {
		t.Errorf("%s: expected %.1fs ±%.1fs, got %.1fs (diff: %.1fs)",
			name, expected, maxDiff, actual, diff)
		return false
	}
	
	t.Logf("%s: %.1fs (expected %.1fs ±%.1fs) ✓",
		name, actual, expected, maxDiff)
	return true
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
```

---

## Test Coverage Requirements

- [ ] All 3 validation scenarios pass
- [ ] Each metric validated within tolerance
- [ ] Detailed logging of actual vs expected
- [ ] Summary report of validation results
- [ ] Failures indicate specific metrics
- [ ] Validation file loads successfully
- [ ] Coverage: Validates entire AnalyzeMatchup flow

---

## Performance Targets

- Validation tests should complete in <1 second
- No special performance requirements (this is QA testing)

---

## Definition of Done

- [ ] Validation data file created with 3 scenarios
- [ ] Validation test implemented in `validation_test.go`
- [ ] All validation scenarios pass
- [ ] Each metric validated with appropriate tolerance
- [ ] Detailed logging implemented
- [ ] Summary report generated
- [ ] Failures clearly indicate problems
- [ ] Documentation added to test file
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Tolerance Levels
- ❌ Too strict tolerance (causes false failures)
- ❌ Too loose tolerance (hides real errors)
- ✅ Use 10% for damage (formula variations)
- ✅ Use 5% for rates (well-defined)
- ✅ Use 15% for heuristics (success rate)

### Expected Values
- ❌ Using incorrect expected values
- ❌ Not updating after formula changes
- ✅ Cross-reference with iROwiki
- ✅ Document source of expected values
- ✅ Review expected values regularly

### Test Data
- ❌ Using unrealistic scenarios
- ❌ Not covering edge cases
- ✅ Include easy, moderate, hard scenarios
- ✅ Use actual RO monsters/stats
- ✅ Verify scenarios are achievable

---

## References

- [iROwiki: Attack](https://irowiki.org/wiki/Attack)
- [iROwiki: Damage](https://irowiki.org/wiki/Damage)
- [Test Strategy](../../design/2026-01-22_07_test_architecture_strategy.md)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.12**: Calculator Performance Optimization
2. Monitor validation tests for regressions
3. Add more scenarios as needed
4. Consider in-game verification (manual testing)
