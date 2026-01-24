# User Story 3.3: Calculate Player Damage to Monster

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.3  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 2 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Previous Stories:** US-3.1 (Player Stats), US-3.2 (Monster Stats)

---

## User Story

**As a** SDK user  
**I want to** know how much damage I deal to a monster  
**So that** I can estimate time-to-kill and evaluate matchup difficulty

---

## Context & Background

Damage calculation is the core of combat analysis. It combines:
1. Player's ATK (from US-3.1)
2. Monster's DEF (from US-3.2)
3. Element advantages/disadvantages
4. Size modifiers (weapon type vs monster size)
5. Race bonuses (from equipment cards)

### RO Damage Formula (Renewal)

```
Base Damage = ATK * (1 - DEF / (DEF + 4000))
Final Damage = Base Damage * ElementMod * SizeMod * RaceMod
Damage Range = [Min, Max] with ±5% variance
```

The formula provider (Epic 02) handles the base calculation. This story focuses on:
- Applying all relevant modifiers
- Calculating damage range (min/max/average)
- Handling critical hits (ignore DEF, +40% damage)
- Validating results against known scenarios

### Example Calculations

**Level 25 Swordman vs Poring (Water 1, Small)**
- Player ATK: 103
- Monster DEF: 0
- Element: Neutral vs Water = 1.0x
- Size: Sword vs Small = 0.75x
- Race: None = 1.0x
- **Result: 77-85 damage**

**Level 25 Swordman vs Orc Warrior (Earth 1, Medium)**
- Player ATK: 103
- Monster DEF: 52
- Element: Neutral vs Earth = 1.0x
- Size: Sword vs Medium = 1.0x
- Race: None = 1.0x
- **Result: 55-68 damage**

---

## Acceptance Criteria

### 1. Implement DamageRange Type

Already defined in US-3.1, verify:

```go
type DamageRange struct {
    Min     int
    Max     int
    Average float64
}
```

### 2. Implement CalculatePlayerDamage Function

- [ ] Create `func (c *Calculator) CalculatePlayerDamage(playerStats *CombatStats, monsterStats *MonsterStats) (*DamageRange, error)`
- [ ] Validate inputs (not nil, ATK > 0, HP > 0)
- [ ] Get base damage from FormulaProvider.CalculatePhysicalDamage()
- [ ] Apply element modifier (weapon element vs monster element)
- [ ] Apply size modifier (weapon type vs monster size)
- [ ] Apply race modifier (cards vs monster race)
- [ ] Apply equipment-specific modifiers (element/race/size bonuses)
- [ ] Calculate damage range (±5% variance)
- [ ] Return DamageRange with min, max, average

### 3. Element Modifier Application

- [ ] Get weapon element from player stats
- [ ] Get monster element and level from monster stats
- [ ] Look up modifier: FormulaProvider.GetElementModifier(weaponElem, monsterElem, monsterElemLv)
- [ ] Apply equipment element bonuses (e.g., +20% vs Fire)
- [ ] Multiply base damage by total element modifier

### 4. Size Modifier Application

- [ ] Determine weapon type from player equipment
- [ ] Get monster size from monster stats
- [ ] Look up modifier: FormulaProvider.GetSizeModifier(weaponType, monsterSize)
- [ ] Apply equipment size bonuses (e.g., +15% vs Large)
- [ ] Multiply damage by total size modifier

### 5. Race Modifier Application

- [ ] Get monster race from monster stats
- [ ] Apply equipment race bonuses from player stats (e.g., +30% vs Demon)
- [ ] Multiply damage by total race modifier

### 6. Damage Range Calculation

- [ ] Base damage has ±5% variance
- [ ] Min damage = Base * (1 - 0.05) = Base * 0.95
- [ ] Max damage = Base * (1 + 0.05) = Base * 1.05
- [ ] Average damage = Base
- [ ] Round to integers
- [ ] Minimum damage is always 1 (even vs high DEF)

### 7. Critical Hit Damage

- [ ] Create separate function for critical hits
- [ ] Critical damage ignores DEF
- [ ] Critical damage = ATK * 1.4 * ElementMod * SizeMod * RaceMod
- [ ] Return critical damage range

---

## Technical Implementation Guide

### Step 1: Create Damage Calculation Module

**File:** `internal/calculator/damage.go`

```go
package calculator

import (
	"fmt"
	"math"
)

// CalculatePlayerDamage calculates damage dealt by player to monster
func (c *Calculator) CalculatePlayerDamage(playerStats *CombatStats, monsterStats *MonsterStats) (*DamageRange, error) {
	if err := c.validateDamageInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}
	
	// Get base damage from formula (ATK vs DEF)
	baseDamage := c.formulas.CalculatePhysicalDamage(playerStats.ATK, monsterStats.DEF)
	
	// Apply all modifiers
	finalDamage := c.applyAllModifiers(baseDamage, playerStats, monsterStats)
	
	return finalDamage, nil
}

// CalculatePlayerCriticalDamage calculates critical hit damage
func (c *Calculator) CalculatePlayerCriticalDamage(playerStats *CombatStats, monsterStats *MonsterStats) (*DamageRange, error) {
	if err := c.validateDamageInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}
	
	// Critical hits ignore DEF
	baseDamage := c.formulas.CalculatePhysicalDamage(playerStats.ATK, 0)
	
	// Apply 1.4x critical multiplier
	baseDamage.Min = int(float64(baseDamage.Min) * 1.4)
	baseDamage.Max = int(float64(baseDamage.Max) * 1.4)
	baseDamage.Average *= 1.4
	
	// Apply all other modifiers
	finalDamage := c.applyAllModifiers(baseDamage, playerStats, monsterStats)
	
	return finalDamage, nil
}

// applyAllModifiers applies element, size, and race modifiers to damage
func (c *Calculator) applyAllModifiers(baseDamage DamageRange, playerStats *CombatStats, monsterStats *MonsterStats) *DamageRange {
	// Get element modifier
	elementMod := c.getElementModifier(playerStats, monsterStats)
	
	// Get size modifier
	sizeMod := c.getSizeModifier(playerStats, monsterStats)
	
	// Get race modifier
	raceMod := c.getRaceModifier(playerStats, monsterStats)
	
	// Total modifier
	totalMod := elementMod * sizeMod * raceMod
	
	// Apply to damage range
	min := int(math.Round(float64(baseDamage.Min) * totalMod))
	max := int(math.Round(float64(baseDamage.Max) * totalMod))
	avg := baseDamage.Average * totalMod
	
	// Ensure minimum damage of 1
	if min < 1 {
		min = 1
	}
	if max < 1 {
		max = 1
	}
	if avg < 1.0 {
		avg = 1.0
	}
	
	return &DamageRange{
		Min:     min,
		Max:     max,
		Average: avg,
	}
}

// getElementModifier calculates total element modifier
func (c *Calculator) getElementModifier(playerStats *CombatStats, monsterStats *MonsterStats) float64 {
	// Base element modifier from table
	baseMod := c.formulas.GetElementModifier(
		playerStats.Element,
		monsterStats.Element,
		monsterStats.ElementLevel,
	)
	
	// Add equipment bonuses (e.g., +20% vs Fire)
	equipmentMod := 0.0
	if bonus, ok := playerStats.ElementModifiers[monsterStats.Element]; ok {
		equipmentMod = bonus
	}
	
	// Total modifier (1.0 + equipment bonus) * base
	totalMod := (1.0 + equipmentMod) * baseMod
	
	return totalMod
}

// getSizeModifier calculates total size modifier
func (c *Calculator) getSizeModifier(playerStats *CombatStats, monsterStats *MonsterStats) float64 {
	// Determine weapon type from equipment
	weaponType := c.getWeaponType(playerStats)
	
	// Base size modifier from table
	baseMod := c.formulas.GetSizeModifier(weaponType, monsterStats.Size)
	
	// Add equipment bonuses (e.g., +15% vs Large)
	equipmentMod := 0.0
	if bonus, ok := playerStats.SizeModifiers[monsterStats.Size]; ok {
		equipmentMod = bonus
	}
	
	// Total modifier
	totalMod := baseMod * (1.0 + equipmentMod)
	
	return totalMod
}

// getRaceModifier calculates total race modifier
func (c *Calculator) getRaceModifier(playerStats *CombatStats, monsterStats *MonsterStats) float64 {
	// Base race modifier is 1.0 (no inherent advantage)
	baseMod := 1.0
	
	// Add equipment bonuses (e.g., +30% vs Demon)
	equipmentMod := 0.0
	if bonus, ok := playerStats.RaceModifiers[monsterStats.Race]; ok {
		equipmentMod = bonus
	}
	
	// Total modifier
	totalMod := baseMod * (1.0 + equipmentMod)
	
	return totalMod
}

// getWeaponType determines weapon type for size modifier lookup
func (c *Calculator) getWeaponType(playerStats *CombatStats) string {
	// TODO: Extract from equipment
	// For now, default to Sword (1.0x Medium, 0.75x Small, 0.75x Large)
	return "Sword"
}

// validateDamageInputs validates damage calculation inputs
func (c *Calculator) validateDamageInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.ATK <= 0 {
		return fmt.Errorf("player ATK must be > 0, got %d", playerStats.ATK)
	}
	if monsterStats.HP <= 0 {
		return fmt.Errorf("monster HP must be > 0, got %d", monsterStats.HP)
	}
	
	return nil
}
```

### Step 2: Write Tests

**File:** `internal/calculator/damage_test.go`

```go
package calculator_test

import (
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculatePlayerDamage_BasicScenario(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats)
	
	require.NoError(t, err)
	require.NotNil(t, damage)
	
	assert.Greater(t, damage.Min, 0, "Min damage should be positive")
	assert.Greater(t, damage.Max, damage.Min, "Max should be > Min")
	assert.Greater(t, damage.Average, float64(damage.Min), "Average should be >= Min")
	assert.LessOrEqual(t, damage.Average, float64(damage.Max), "Average should be <= Max")
}

func TestCalculatePlayerDamage_Validation(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Poring (from validation data)
	playerStats := &calculator.CombatStats{
		ATK:              103,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	poringStats := &calculator.MonsterStats{
		DEF:          0,
		HP:           50,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Plant",
	}
	
	damage, err := calc.CalculatePlayerDamage(playerStats, poringStats)
	
	require.NoError(t, err)
	
	// Expected: 77-85 damage (accounting for size penalty)
	// Allow ±10% tolerance for formula differences
	assert.InDelta(t, 81, damage.Average, 8, "Average damage should match validation data")
	assert.InDelta(t, 77, damage.Min, 8, "Min damage should match validation data")
	assert.InDelta(t, 85, damage.Max, 9, "Max damage should match validation data")
}

func TestCalculatePlayerDamage_HighDEF(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman vs Orc Warrior
	playerStats := &calculator.CombatStats{
		ATK:              103,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	orcWarriorStats := &calculator.MonsterStats{
		DEF:          52,
		HP:           1434,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Demi-Human",
	}
	
	damage, err := calc.CalculatePlayerDamage(playerStats, orcWarriorStats)
	
	require.NoError(t, err)
	
	// Expected: 55-68 damage (high DEF reduces damage significantly)
	assert.InDelta(t, 61, damage.Average, 10, "Average damage should match validation data")
	assert.Greater(t, damage.Min, 0, "Should still deal damage despite high DEF")
}

func TestCalculatePlayerDamage_ElementAdvantage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Fire weapon vs Earth monster
	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Fire",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	neutralDamage, _ := calc.CalculatePlayerDamage(&calculator.CombatStats{
		ATK: 100, Element: "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}, monsterStats)
	
	fireDamage, _ := calc.CalculatePlayerDamage(playerStats, monsterStats)
	
	// Fire vs Earth should deal more damage (1.5x typically)
	assert.Greater(t, fireDamage.Average, neutralDamage.Average, 
		"Fire should deal more damage vs Earth")
}

func TestCalculatePlayerDamage_RaceBonus(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// With +30% vs Demon card
	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    map[string]float64{"Demon": 0.30},
		SizeModifiers:    make(map[string]float64),
	}
	
	demonStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Demon",
	}
	
	noBonusDamage, _ := calc.CalculatePlayerDamage(&calculator.CombatStats{
		ATK: 100, Element: "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}, demonStats)
	
	bonusDamage, _ := calc.CalculatePlayerDamage(playerStats, demonStats)
	
	// Should deal ~30% more damage
	expectedIncrease := noBonusDamage.Average * 0.30
	assert.InDelta(t, expectedIncrease, bonusDamage.Average-noBonusDamage.Average, 5,
		"Race bonus should increase damage by ~30%")
}

func TestCalculatePlayerCriticalDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		DEF:          50, // High DEF
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	normalDamage, _ := calc.CalculatePlayerDamage(playerStats, monsterStats)
	critDamage, _ := calc.CalculatePlayerCriticalDamage(playerStats, monsterStats)
	
	// Critical should ignore DEF and deal 1.4x damage
	assert.Greater(t, critDamage.Average, normalDamage.Average,
		"Critical should deal more damage (ignores DEF + 1.4x)")
}

func TestCalculatePlayerDamage_MinimumDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Very low ATK vs very high DEF
	playerStats := &calculator.CombatStats{
		ATK:              10,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		DEF:          999,
		HP:           1000,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats)
	
	require.NoError(t, err)
	
	// Should still deal at least 1 damage
	assert.GreaterOrEqual(t, damage.Min, 1, "Minimum damage should be 1")
}

func TestCalculatePlayerDamage_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validPlayer := &calculator.CombatStats{ATK: 100, Element: "Neutral"}
	validMonster := &calculator.MonsterStats{HP: 100, DEF: 10, Element: "Neutral", Size: "Medium", Race: "Plant"}
	
	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{"Nil player", nil, validMonster},
		{"Nil monster", validPlayer, nil},
		{"Zero ATK", &calculator.CombatStats{ATK: 0, Element: "Neutral"}, validMonster},
		{"Zero HP", validPlayer, &calculator.MonsterStats{HP: 0, DEF: 10}},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculatePlayerDamage(tt.player, tt.monster)
			assert.Error(t, err)
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] Basic damage calculation - verify damage range
- [ ] Validation scenarios - match known damage values (±10%)
- [ ] High DEF monster - verify damage reduction
- [ ] Element advantage - verify increased damage
- [ ] Element disadvantage - verify reduced damage
- [ ] Race bonuses - verify card effects
- [ ] Size penalties - verify weapon vs size modifiers
- [ ] Critical hits - verify DEF ignored and 1.4x multiplier
- [ ] Minimum damage - verify always >= 1
- [ ] Invalid inputs - verify errors returned
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <5µs per call
- No unnecessary allocations
- Efficient modifier lookups

---

## Definition of Done

- [ ] CalculatePlayerDamage implemented in `damage.go`
- [ ] CalculatePlayerCriticalDamage implemented
- [ ] All modifiers applied correctly (element, size, race)
- [ ] All unit tests pass
- [ ] Validation tests pass (±10% tolerance)
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Minimum damage enforced (always >= 1)
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Modifier Application
- ❌ Adding modifiers instead of multiplying
- ❌ Wrong order of operations
- ❌ Not handling missing modifiers (nil maps)
- ✅ Multiply all modifiers together
- ✅ Initialize maps before use

### Formula Integration
- ❌ Reimplementing damage formula
- ❌ Not using FormulaProvider
- ✅ Use FormulaProvider.CalculatePhysicalDamage()
- ✅ Only apply modifiers in Calculator

### Edge Cases
- ❌ Allowing zero or negative damage
- ❌ Not clamping to minimum damage
- ✅ Always return at least 1 damage
- ✅ Handle extreme ATK/DEF values

---

## References

- [iROwiki: Damage](https://irowiki.org/wiki/Damage)
- [iROwiki: Elements](https://irowiki.org/wiki/Elements)
- [iROwiki: Size Penalties](https://irowiki.org/wiki/Size_Penalties)
- [Validation Data](../../../test/fixtures/validation/iro_formulas.json)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.4**: Calculate Monster Damage to Player
2. **US-3.5**: Calculate Hit and Miss Rates
3. **US-3.7**: Calculate Time-to-Kill (depends on damage)
