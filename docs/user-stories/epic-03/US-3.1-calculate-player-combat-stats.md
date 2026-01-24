# User Story 3.1: Calculate Player Combat Stats

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.1  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 2 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Epic 02:** Formula implementations for ATK, MATK, DEF, etc.

---

## User Story

**As a** SDK user  
**I want to** get calculated combat stats for my character  
**So that** I know my effective stats with equipment and can analyze matchups

---

## Context & Background

Before analyzing combat matchups, we need to calculate the character's effective combat statistics. This involves:

1. Taking base character attributes (level, stats, job)
2. Adding equipment bonuses (weapons, armor, accessories)
3. Applying card effects and special modifiers
4. Calculating derived stats (ATK, MATK, DEF, MDEF, HIT, FLEE, CRIT, ASPD)

The resulting `CombatStats` struct is used throughout the calculator for damage and matchup analysis.

### Key Calculations

- **ATK**: Base ATK from stats + Weapon ATK + Equipment bonuses
- **MATK**: Base MATK from INT/DEX + Equipment bonuses
- **DEF**: Soft DEF from stats + Hard DEF from equipment
- **MDEF**: Soft MDEF from stats + Hard MDEF from equipment
- **HIT**: Base HIT from DEX/LUK + Equipment bonuses
- **FLEE**: Base FLEE from AGI/LUK + Equipment bonuses
- **CRIT**: Critical rate from LUK + Equipment bonuses
- **ASPD**: Attack speed from AGI/DEX and job modifiers

---

## Acceptance Criteria

### 1. Create Calculator Package Structure

- [ ] Create `internal/calculator/calculator.go` with main Calculator struct
- [ ] Create `internal/calculator/types.go` with domain types
- [ ] Create `internal/calculator/stats.go` for stat calculations
- [ ] Calculator holds reference to FormulaProvider (injected dependency)

### 2. Implement CharacterInput Type

```go
type CharacterInput struct {
    // Base attributes
    BaseLevel int
    JobLevel  int
    JobClass  string
    
    // Primary stats
    STR int
    AGI int
    VIT int
    INT int
    DEX int
    LUK int
    
    // Equipment
    Equipment EquipmentSet
    
    // Optional buffs/debuffs (for future use)
    Buffs []Buff
}

type EquipmentSet struct {
    Weapon      *Item
    Shield      *Item
    Helm        *Item
    Armor       *Item
    Garment     *Item
    Boots       *Item
    Accessory1  *Item
    Accessory2  *Item
}
```

### 3. Implement CombatStats Type

```go
type CombatStats struct {
    // Attack stats
    ATK  int
    MATK int
    
    // Defense stats
    DEF  int  // Combined soft + hard DEF
    MDEF int  // Combined soft + hard MDEF
    
    // Accuracy stats
    HIT  int
    FLEE int
    CRIT int  // Critical hit value
    
    // Speed
    ASPD float64  // Attacks per second
    
    // Attributes
    Element string  // Player element (usually Neutral, can be changed by armor)
    Race    string  // Always "Human" for players
    Size    string  // Always "Medium" for players
    
    // Modifiers (from cards/equipment)
    ElementModifiers map[string]float64  // Bonus damage vs elements
    RaceModifiers    map[string]float64  // Bonus damage vs races
    SizeModifiers    map[string]float64  // Bonus damage vs sizes
}
```

### 4. Implement CalculatePlayerStats Function

- [ ] Create `func (c *Calculator) CalculatePlayerStats(input CharacterInput) (*CombatStats, error)`
- [ ] Validate input (levels > 0, stats > 0, valid job class)
- [ ] Calculate ATK using FormulaProvider
- [ ] Calculate MATK using FormulaProvider
- [ ] Calculate DEF using FormulaProvider
- [ ] Calculate MDEF using FormulaProvider
- [ ] Calculate HIT using FormulaProvider
- [ ] Calculate FLEE using FormulaProvider
- [ ] Calculate CRIT using FormulaProvider
- [ ] Calculate ASPD using FormulaProvider
- [ ] Extract element from armor (default: Neutral)
- [ ] Set race to "Human"
- [ ] Set size to "Medium"
- [ ] Sum all equipment bonuses
- [ ] Apply card effects (if items have cards)
- [ ] Return populated CombatStats struct

### 5. Equipment Bonus Aggregation

- [ ] Sum weapon ATK (base + refinement + cards)
- [ ] Sum equipment DEF/MDEF bonuses
- [ ] Sum HIT/FLEE/CRIT bonuses from all equipment
- [ ] Extract element modifiers from cards (e.g., +20% vs Fire)
- [ ] Extract race modifiers from cards (e.g., +30% vs Demon)
- [ ] Extract size modifiers from cards (e.g., +15% vs Large)

### 6. Handle Edge Cases

- [ ] Missing equipment slots (nil) → treat as 0 bonus
- [ ] Invalid job class → return error
- [ ] Negative stats → return error
- [ ] Level 0 or negative → return error
- [ ] Weapon with no ATK → use base ATK only

---

## Technical Implementation Guide

### Step 1: Create Calculator Package

**File:** `internal/calculator/calculator.go`

```go
package calculator

import (
	"fmt"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas"
)

// Calculator performs combat calculations and matchup analysis
type Calculator struct {
	formulas formulas.FormulaProvider
}

// NewCalculator creates a new Calculator with the given formula provider
func NewCalculator(formulaProvider formulas.FormulaProvider) *Calculator {
	if formulaProvider == nil {
		panic("formulaProvider cannot be nil")
	}
	
	return &Calculator{
		formulas: formulaProvider,
	}
}
```

### Step 2: Define Domain Types

**File:** `internal/calculator/types.go`

```go
package calculator

import "time"

// CharacterInput represents the input for player stat calculations
type CharacterInput struct {
	BaseLevel int
	JobLevel  int
	JobClass  string
	
	STR int
	AGI int
	VIT int
	INT int
	DEX int
	LUK int
	
	Equipment EquipmentSet
}

// EquipmentSet represents all equipped items
type EquipmentSet struct {
	Weapon      *Item
	Shield      *Item
	Helm        *Item
	Armor       *Item
	Garment     *Item
	Boots       *Item
	Accessory1  *Item
	Accessory2  *Item
}

// Item represents an equipped item (simplified for now)
// This will be replaced with actual Item type from database package
type Item struct {
	ID          int
	Name        string
	ATK         int
	MATK        int
	DEF         int
	MDEF        int
	Refinement  int
	Element     string
	Bonuses     map[string]int
	CardEffects []CardEffect
}

// CardEffect represents a card bonus
type CardEffect struct {
	Type   string  // "element_mod", "race_mod", "size_mod", "stat_bonus"
	Target string  // "Fire", "Demon", "Large", "STR", etc.
	Value  float64 // Modifier value (1.2 = +20%)
}

// CombatStats represents calculated player combat statistics
type CombatStats struct {
	ATK  int
	MATK int
	DEF  int
	MDEF int
	HIT  int
	FLEE int
	CRIT int
	ASPD float64
	
	Element string
	Race    string
	Size    string
	
	ElementModifiers map[string]float64
	RaceModifiers    map[string]float64
	SizeModifiers    map[string]float64
}

// DamageRange represents min/max/average damage
type DamageRange struct {
	Min     int
	Max     int
	Average float64
}

// MatchupResult represents complete combat analysis
type MatchupResult struct {
	PlayerDamage   DamageRange
	MonsterDamage  DamageRange
	
	PlayerHitRate  float64
	PlayerFleeRate float64
	PlayerCritRate float64
	MonsterHitRate float64
	MonsterFleeRate float64
	
	HitsToKill      int
	TimeToKill      float64
	PlayerSurvival  float64
	SuccessRate     float64
	
	PlayerStats  CombatStats
	MonsterStats MonsterStats
	Timestamp    time.Time
}

// MonsterStats represents monster combat statistics
type MonsterStats struct {
	ATK1         int
	ATK2         int
	DEF          int
	MDEF         int
	HIT          int
	FLEE         int
	HP           int
	Element      string
	ElementLevel int
	Size         string
	Race         string
}
```

### Step 3: Implement Player Stat Calculation

**File:** `internal/calculator/stats.go`

```go
package calculator

import (
	"fmt"
)

// CalculatePlayerStats calculates combat stats from character input
func (c *Calculator) CalculatePlayerStats(input CharacterInput) (*CombatStats, error) {
	// Validate input
	if err := c.validateCharacterInput(input); err != nil {
		return nil, fmt.Errorf("invalid character input: %w", err)
	}
	
	// Aggregate equipment bonuses
	equipmentATK := c.sumEquipmentATK(input.Equipment)
	equipmentMATK := c.sumEquipmentMATK(input.Equipment)
	equipmentDEF := c.sumEquipmentDEF(input.Equipment)
	equipmentMDEF := c.sumEquipmentMDEF(input.Equipment)
	equipmentHIT := c.sumEquipmentBonus(input.Equipment, "HIT")
	equipmentFLEE := c.sumEquipmentBonus(input.Equipment, "FLEE")
	equipmentCRIT := c.sumEquipmentBonus(input.Equipment, "CRIT")
	
	// Calculate stats using formulas
	atk := c.formulas.CalculateATK(input.BaseLevel, input.STR, input.DEX, equipmentATK)
	matk := c.formulas.CalculateMATK(input.BaseLevel, input.INT, input.DEX)
	matk += equipmentMATK
	
	softDEF, hardDEF := c.formulas.CalculateDEF(input.BaseLevel, input.VIT, equipmentDEF)
	def := softDEF + hardDEF
	
	softMDEF, hardMDEF := c.formulas.CalculateMDEF(input.BaseLevel, input.INT, equipmentMDEF)
	mdef := softMDEF + hardMDEF
	
	hit := c.formulas.CalculateHIT(input.BaseLevel, input.DEX, input.LUK, equipmentHIT)
	flee := c.formulas.CalculateFLEE(input.BaseLevel, input.AGI, input.LUK, equipmentFLEE)
	critRate := c.formulas.CalculateCRIT(input.LUK, equipmentCRIT)
	
	// Convert crit rate to CRIT value for storage
	crit := int(critRate * 100)
	
	// Get base ASPD for job class
	baseASPD := c.getBaseASPD(input.JobClass)
	aspd := c.formulas.CalculateASPD(baseASPD, input.AGI, input.DEX, input.JobClass)
	
	// Extract element from armor
	element := c.getPlayerElement(input.Equipment)
	
	// Extract card modifiers
	elementMods := c.extractElementModifiers(input.Equipment)
	raceMods := c.extractRaceModifiers(input.Equipment)
	sizeMods := c.extractSizeModifiers(input.Equipment)
	
	return &CombatStats{
		ATK:              atk,
		MATK:             matk,
		DEF:              def,
		MDEF:             mdef,
		HIT:              hit,
		FLEE:             flee,
		CRIT:             crit,
		ASPD:             aspd,
		Element:          element,
		Race:             "Human",
		Size:             "Medium",
		ElementModifiers: elementMods,
		RaceModifiers:    raceMods,
		SizeModifiers:    sizeMods,
	}, nil
}

// validateCharacterInput checks if character input is valid
func (c *Calculator) validateCharacterInput(input CharacterInput) error {
	if input.BaseLevel < 1 {
		return fmt.Errorf("base level must be >= 1, got %d", input.BaseLevel)
	}
	if input.JobLevel < 0 {
		return fmt.Errorf("job level must be >= 0, got %d", input.JobLevel)
	}
	if input.JobClass == "" {
		return fmt.Errorf("job class cannot be empty")
	}
	if input.STR < 1 || input.AGI < 1 || input.VIT < 1 ||
	   input.INT < 1 || input.DEX < 1 || input.LUK < 1 {
		return fmt.Errorf("all stats must be >= 1")
	}
	
	return nil
}

// sumEquipmentATK sums weapon ATK and refinement bonuses
func (c *Calculator) sumEquipmentATK(eq EquipmentSet) int {
	total := 0
	
	if eq.Weapon != nil {
		total += eq.Weapon.ATK
		total += eq.Weapon.Refinement * 2 // +2 ATK per refinement
		
		if bonus, ok := eq.Weapon.Bonuses["ATK"]; ok {
			total += bonus
		}
	}
	
	return total
}

// sumEquipmentMATK sums MATK bonuses from equipment
func (c *Calculator) sumEquipmentMATK(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor, 
	                 eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}
	
	for _, item := range items {
		if item != nil {
			total += item.MATK
			if bonus, ok := item.Bonuses["MATK"]; ok {
				total += bonus
			}
		}
	}
	
	return total
}

// sumEquipmentDEF sums DEF bonuses from equipment
func (c *Calculator) sumEquipmentDEF(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Shield, eq.Helm, eq.Armor, eq.Garment, eq.Boots}
	
	for _, item := range items {
		if item != nil {
			total += item.DEF
			total += item.Refinement // +1 DEF per refinement
			
			if bonus, ok := item.Bonuses["DEF"]; ok {
				total += bonus
			}
		}
	}
	
	return total
}

// sumEquipmentMDEF sums MDEF bonuses from equipment
func (c *Calculator) sumEquipmentMDEF(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Shield, eq.Helm, eq.Armor, eq.Garment, eq.Boots}
	
	for _, item := range items {
		if item != nil {
			total += item.MDEF
			if bonus, ok := item.Bonuses["MDEF"]; ok {
				total += bonus
			}
		}
	}
	
	return total
}

// sumEquipmentBonus sums a specific bonus type from all equipment
func (c *Calculator) sumEquipmentBonus(eq EquipmentSet, bonusType string) int {
	total := 0
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor, 
	                 eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}
	
	for _, item := range items {
		if item != nil {
			if bonus, ok := item.Bonuses[bonusType]; ok {
				total += bonus
			}
		}
	}
	
	return total
}

// getBaseASPD returns base ASPD for a job class
func (c *Calculator) getBaseASPD(jobClass string) float64 {
	// Simplified base ASPD table
	baseASPDs := map[string]float64{
		"Novice":   150.0,
		"Swordman": 150.0,
		"Mage":     140.0,
		"Archer":   160.0,
		"Acolyte":  145.0,
		"Merchant": 148.0,
		"Thief":    165.0,
	}
	
	if aspd, ok := baseASPDs[jobClass]; ok {
		return aspd
	}
	
	return 150.0 // Default
}

// getPlayerElement returns player element from armor
func (c *Calculator) getPlayerElement(eq EquipmentSet) string {
	if eq.Armor != nil && eq.Armor.Element != "" {
		return eq.Armor.Element
	}
	return "Neutral"
}

// extractElementModifiers extracts element damage modifiers from cards
func (c *Calculator) extractElementModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor, 
	                 eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}
	
	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "element_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}
	
	return mods
}

// extractRaceModifiers extracts race damage modifiers from cards
func (c *Calculator) extractRaceModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor, 
	                 eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}
	
	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "race_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}
	
	return mods
}

// extractSizeModifiers extracts size damage modifiers from cards
func (c *Calculator) extractSizeModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor, 
	                 eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}
	
	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "size_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}
	
	return mods
}
```

### Step 4: Write Tests

**File:** `internal/calculator/stats_test.go`

```go
package calculator_test

import (
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculatePlayerStats_BasicCharacter(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{},
	}
	
	stats, err := calc.CalculatePlayerStats(input)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	assert.Greater(t, stats.ATK, 0, "ATK should be positive")
	assert.Greater(t, stats.MATK, 0, "MATK should be positive")
	assert.Greater(t, stats.DEF, 0, "DEF should be positive")
	assert.Greater(t, stats.MDEF, 0, "MDEF should be positive")
	assert.Greater(t, stats.HIT, 0, "HIT should be positive")
	assert.Greater(t, stats.FLEE, 0, "FLEE should be positive")
	assert.GreaterOrEqual(t, stats.CRIT, 0, "CRIT should be non-negative")
	assert.Greater(t, stats.ASPD, 0.0, "ASPD should be positive")
	
	assert.Equal(t, "Neutral", stats.Element)
	assert.Equal(t, "Human", stats.Race)
	assert.Equal(t, "Medium", stats.Size)
}

func TestCalculatePlayerStats_WithWeapon(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	weapon := &calculator.Item{
		Name: "Bastard Sword",
		ATK:  50,
		Refinement: 4,
		Bonuses: map[string]int{"HIT": 5},
	}
	
	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}
	
	stats, err := calc.CalculatePlayerStats(input)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	// ATK should include weapon (50) + refinement (4*2=8)
	assert.Greater(t, stats.ATK, 58, "ATK should include weapon and refinement")
	
	// HIT should include weapon bonus (+5)
	statsNoWeapon, _ := calc.CalculatePlayerStats(calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		Equipment: calculator.EquipmentSet{},
	})
	
	assert.Equal(t, statsNoWeapon.HIT+5, stats.HIT, "HIT should include weapon bonus")
}

func TestCalculatePlayerStats_WithCards(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	weapon := &calculator.Item{
		Name: "Fire Sword",
		ATK:  50,
		CardEffects: []calculator.CardEffect{
			{Type: "element_mod", Target: "Fire", Value: 0.20}, // +20% vs Fire
			{Type: "race_mod", Target: "Demon", Value: 0.30},   // +30% vs Demon
		},
	}
	
	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}
	
	stats, err := calc.CalculatePlayerStats(input)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	assert.Equal(t, 0.20, stats.ElementModifiers["Fire"], "Should have Fire modifier")
	assert.Equal(t, 0.30, stats.RaceModifiers["Demon"], "Should have Demon modifier")
}

func TestCalculatePlayerStats_InvalidInput(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	tests := []struct {
		name  string
		input calculator.CharacterInput
	}{
		{
			name: "Zero level",
			input: calculator.CharacterInput{
				BaseLevel: 0, JobLevel: 0, JobClass: "Novice",
				STR: 10, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
			},
		},
		{
			name: "Empty job class",
			input: calculator.CharacterInput{
				BaseLevel: 10, JobLevel: 5, JobClass: "",
				STR: 10, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
			},
		},
		{
			name: "Zero stat",
			input: calculator.CharacterInput{
				BaseLevel: 10, JobLevel: 5, JobClass: "Novice",
				STR: 0, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculatePlayerStats(tt.input)
			assert.Error(t, err, "Should return error for invalid input")
		})
	}
}
```

---

## Test Coverage Requirements

- [ ] Basic character (no equipment) - verify all stats calculated
- [ ] Character with weapon - verify ATK includes weapon + refinement
- [ ] Character with full equipment - verify all bonuses summed
- [ ] Character with cards - verify modifiers extracted correctly
- [ ] Different job classes - verify ASPD varies by class
- [ ] Element armor - verify player element changes
- [ ] Invalid inputs - verify errors returned
- [ ] Edge cases (level 1, max stats)
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <10µs per call
- Zero unnecessary allocations
- Efficient map operations for modifiers

---

## Definition of Done

- [ ] Calculator package created with proper structure
- [ ] CalculatePlayerStats implemented in `stats.go`
- [ ] All domain types defined in `types.go`
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Equipment bonuses correctly aggregated
- [ ] Card effects correctly extracted
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Equipment Handling
- ❌ Null pointer dereference on nil equipment
- ❌ Not checking if map keys exist before accessing
- ✅ Check for nil before accessing item fields
- ✅ Use `ok` pattern for map lookups

### Formula Integration
- ❌ Forgetting to use FormulaProvider
- ❌ Hardcoding formula calculations
- ✅ Always call formulas through interface
- ✅ Pass correct parameters to formula functions

### Validation
- ❌ Allowing invalid stats through
- ❌ Not validating job class
- ✅ Validate all inputs before calculation
- ✅ Return descriptive errors

---

## References

- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)
- [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- [iROwiki: Stats](https://irowiki.org/wiki/Stats)
- [iROwiki: Equipment](https://irowiki.org/wiki/Equipment)

---

## Next Steps

After completing this story:
1. **US-3.2**: Calculate Monster Combat Stats
2. **US-3.3**: Calculate Player Damage to Monster
3. Continue with damage and matchup calculations
