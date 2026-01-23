# User Story 2.1: FormulaProvider Interface

**Epic:** Epic 2 - Formula Abstraction Layer  
**Story ID:** US-2.1  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-02-formula-abstraction.md](../EPIC-02-formula-abstraction.md)
- **LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)

---

## User Story

**As a** SDK architect  
**I want to** define a clean formula abstraction interface  
**So that** different RO regions (iRO, kRO, jRO) can have different implementations

---

## Context & Background

Ragnarok Online has different formula implementations across regions:
- **iRO (International)** - Most popular, Renewal mechanics
- **kRO (Korean)** - Original region, may have variations
- **jRO (Japanese)** - Regional variations
- **Pre-Renewal** - Classic mechanics (different from Renewal)

This story creates the **FormulaProvider interface** that allows the SDK to support multiple formula implementations without coupling to any specific region.

### Design Principles

1. **Interface Segregation**: Clean, focused interface
2. **Implementation Agnostic**: No region-specific details in interface
3. **Dependency Injection**: Formulas injected into calculator
4. **Testability**: Easy to mock for testing

---

## Acceptance Criteria

### 1. Define FormulaProvider Interface
- [ ] Create `internal/formulas/provider.go`
- [ ] Define `FormulaProvider` interface with all methods
- [ ] Include region identification methods: `Region()` and `Mode()`
- [ ] Document interface contract with godoc comments

### 2. Stat Calculation Methods
- [ ] `CalculateATK(baseLevel int, str int, dex int, weaponATK int) int`
- [ ] `CalculateMATK(baseLevel int, intelligence int, dex int) int`
- [ ] `CalculateDEF(baseLevel int, vit int, equipmentDEF int) (hard int, soft int)`
- [ ] `CalculateMDEF(baseLevel int, intelligence int, equipmentMDEF int) (hard int, soft int)`
- [ ] `CalculateHIT(baseLevel int, dex int, luk int, bonus int) int`
- [ ] `CalculateFLEE(baseLevel int, agi int, luk int, bonus int) int`
- [ ] `CalculateCRIT(luk int, bonus int) float64`
- [ ] `CalculateASPD(baseASPD float64, agi int, dex int, jobClass string) float64`

### 3. Damage Calculation Methods
- [ ] `CalculatePhysicalDamage(atk int, def int, modifiers ...float64) DamageRange`
- [ ] `CalculateMagicalDamage(matk int, mdef int, modifiers ...float64) DamageRange`
- [ ] Define `DamageRange` struct with Min, Max, Average

### 4. Modifier Lookup Methods
- [ ] `GetElementModifier(attackElement string, defenseElement string, defenseLv int) float64`
- [ ] `GetSizeModifier(weaponType string, targetSize string) float64`
- [ ] `GetRaceModifier(attackerRace string, defenderRace string) float64`

### 5. Hit Rate Calculation
- [ ] `CalculateHitRate(attackerHIT int, defenderFLEE int) float64`
- [ ] `CalculateCritRate(attackerCRIT float64, defenderLUK int) float64`

### 6. Documentation
- [ ] Godoc comments on interface
- [ ] Godoc comments on all methods
- [ ] Document expected behavior and edge cases
- [ ] Document formula sources (iROwiki, kROwiki, etc.)

---

## Technical Implementation Guide

### Step 1: Define Core Types

**File:** `internal/formulas/types.go`

```go
package formulas

// DamageRange represents min/max damage with average
type DamageRange struct {
	Min     int     `json:"min"`
	Max     int     `json:"max"`
	Average float64 `json:"average"`
}

// CharacterStats represents calculated character stats
type CharacterStats struct {
	ATK      int
	MATK     int
	HardDEF  int
	SoftDEF  int
	HardMDEF int
	SoftMDEF int
	HIT      int
	FLEE     int
	CRIT     float64
	ASPD     float64
}

// Element types
const (
	ElementNeutral = "Neutral"
	ElementWater   = "Water"
	ElementEarth   = "Earth"
	ElementFire    = "Fire"
	ElementWind    = "Wind"
	ElementPoison  = "Poison"
	ElementHoly    = "Holy"
	ElementDark    = "Dark"
	ElementGhost   = "Ghost"
	ElementUndead  = "Undead"
)

// Size types
const (
	SizeSmall  = "Small"
	SizeMedium = "Medium"
	SizeLarge  = "Large"
)

// Race types
const (
	RaceFormless  = "Formless"
	RaceUndead    = "Undead"
	RaceBrute     = "Brute"
	RacePlant     = "Plant"
	RaceInsect    = "Insect"
	RaceFish      = "Fish"
	RaceDemon     = "Demon"
	RaceDemiHuman = "DemiHuman"
	RaceAngel     = "Angel"
	RaceDragon    = "Dragon"
)
```

### Step 2: Define FormulaProvider Interface

**File:** `internal/formulas/provider.go`

```go
package formulas

// FormulaProvider defines the interface for regional formula implementations.
// Different RO regions (iRO, kRO, jRO) have different formulas for stats and damage.
// This interface allows the SDK to support multiple regions.
type FormulaProvider interface {
	// Region returns the region identifier (e.g., "iro", "kro", "jro")
	Region() string

	// Mode returns the mode identifier (e.g., "renewal", "pre-renewal")
	Mode() string

	// --- Stat Calculations ---

	// CalculateATK calculates total Attack (physical damage stat)
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - str: STR stat (1-999)
	//   - dex: DEX stat (1-999)
	//   - weaponATK: Weapon's attack value
	// Returns: Total ATK value
	CalculateATK(baseLevel int, str int, dex int, weaponATK int) int

	// CalculateMATK calculates total Magic Attack
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - intelligence: INT stat (1-999)
	//   - dex: DEX stat (1-999)
	// Returns: Total MATK value
	CalculateMATK(baseLevel int, intelligence int, dex int) int

	// CalculateDEF calculates Defense (damage reduction)
	// Returns both hard DEF (from equipment) and soft DEF (from VIT)
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - vit: VIT stat (1-999)
	//   - equipmentDEF: DEF from equipment
	// Returns: (hardDEF, softDEF)
	CalculateDEF(baseLevel int, vit int, equipmentDEF int) (hard int, soft int)

	// CalculateMDEF calculates Magic Defense
	// Returns both hard MDEF (from equipment) and soft MDEF (from INT)
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - intelligence: INT stat (1-999)
	//   - equipmentMDEF: MDEF from equipment
	// Returns: (hardMDEF, softMDEF)
	CalculateMDEF(baseLevel int, intelligence int, equipmentMDEF int) (hard int, soft int)

	// CalculateHIT calculates accuracy (hit chance modifier)
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - dex: DEX stat (1-999)
	//   - luk: LUK stat (1-999)
	//   - bonus: Equipment/buff bonuses
	// Returns: Total HIT value
	CalculateHIT(baseLevel int, dex int, luk int, bonus int) int

	// CalculateFLEE calculates evasion (dodge chance modifier)
	// Parameters:
	//   - baseLevel: Character base level (1-200)
	//   - agi: AGI stat (1-999)
	//   - luk: LUK stat (1-999)
	//   - bonus: Equipment/buff bonuses
	// Returns: Total FLEE value
	CalculateFLEE(baseLevel int, agi int, luk int, bonus int) int

	// CalculateCRIT calculates critical rate
	// Parameters:
	//   - luk: LUK stat (1-999)
	//   - bonus: Equipment/buff bonuses
	// Returns: Critical rate as percentage (0.0-1.0)
	CalculateCRIT(luk int, bonus int) float64

	// CalculateASPD calculates attack speed (attacks per second)
	// Parameters:
	//   - baseASPD: Base ASPD from weapon
	//   - agi: AGI stat (1-999)
	//   - dex: DEX stat (1-999)
	//   - jobClass: Job class name (affects formula)
	// Returns: Attacks per second
	CalculateASPD(baseASPD float64, agi int, dex int, jobClass string) float64

	// --- Damage Calculations ---

	// CalculatePhysicalDamage calculates physical damage range
	// Parameters:
	//   - atk: Attacker's ATK
	//   - def: Defender's DEF
	//   - modifiers: Element, size, race modifiers (multiplied together)
	// Returns: Damage range (min, max, average)
	CalculatePhysicalDamage(atk int, def int, modifiers ...float64) DamageRange

	// CalculateMagicalDamage calculates magical damage range
	// Parameters:
	//   - matk: Attacker's MATK
	//   - mdef: Defender's MDEF
	//   - modifiers: Element, race modifiers (multiplied together)
	// Returns: Damage range (min, max, average)
	CalculateMagicalDamage(matk int, mdef int, modifiers ...float64) DamageRange

	// --- Modifier Lookups ---

	// GetElementModifier returns damage multiplier for element matchup
	// Parameters:
	//   - attackElement: Attacker's element (e.g., "Fire")
	//   - defenseElement: Defender's element (e.g., "Earth")
	//   - defenseLv: Defender's element level (1-4)
	// Returns: Damage multiplier (0.0-2.0, or 0.0 for immune)
	GetElementModifier(attackElement string, defenseElement string, defenseLv int) float64

	// GetSizeModifier returns damage multiplier for weapon vs target size
	// Parameters:
	//   - weaponType: Weapon type (e.g., "Dagger", "Sword", "Bow")
	//   - targetSize: Target size ("Small", "Medium", "Large")
	// Returns: Damage multiplier (0.5-1.0)
	GetSizeModifier(weaponType string, targetSize string) float64

	// GetRaceModifier returns damage multiplier for race matchup
	// Parameters:
	//   - attackerRace: Attacker's race (if applicable)
	//   - defenderRace: Defender's race (e.g., "Undead", "Demon")
	// Returns: Damage multiplier (1.0 = neutral)
	GetRaceModifier(attackerRace string, defenderRace string) float64

	// --- Combat Rates ---

	// CalculateHitRate calculates hit chance
	// Parameters:
	//   - attackerHIT: Attacker's HIT stat
	//   - defenderFLEE: Defender's FLEE stat
	// Returns: Hit rate as percentage (0.05-0.95, floor 5%, cap 95%)
	CalculateHitRate(attackerHIT int, defenderFLEE int) float64

	// CalculateCritRate calculates critical hit chance
	// Parameters:
	//   - attackerCRIT: Attacker's CRIT stat
	//   - defenderLUK: Defender's LUK stat (reduces crit chance)
	// Returns: Crit rate as percentage (0.0-1.0)
	CalculateCritRate(attackerCRIT float64, defenderLUK int) float64
}
```

### Step 3: Create Mock Implementation for Testing

**File:** `test/mocks/formula_provider_mock.go`

```go
package mocks

import "github.com/yourusername/goKoreCalcSDK/internal/formulas"

// MockFormulaProvider is a mock implementation of FormulaProvider
type MockFormulaProvider struct {
	region string
	mode   string

	// Preset values for testing
	atk      int
	matk     int
	hardDEF  int
	softDEF  int
	hardMDEF int
	softMDEF int
	hit      int
	flee     int
	crit     float64
	aspd     float64

	physicalDamage formulas.DamageRange
	magicalDamage  formulas.DamageRange

	elementModifier float64
	sizeModifier    float64
	raceModifier    float64

	hitRate  float64
	critRate float64
}

// NewMockFormulaProvider creates a new mock provider
func NewMockFormulaProvider(region, mode string) *MockFormulaProvider {
	return &MockFormulaProvider{
		region: region,
		mode:   mode,
		// Default values
		elementModifier: 1.0,
		sizeModifier:    1.0,
		raceModifier:    1.0,
	}
}

func (m *MockFormulaProvider) Region() string { return m.region }
func (m *MockFormulaProvider) Mode() string   { return m.mode }

func (m *MockFormulaProvider) CalculateATK(baseLevel, str, dex, weaponATK int) int {
	if m.atk != 0 {
		return m.atk
	}
	// Simple mock formula
	return baseLevel + str + weaponATK
}

func (m *MockFormulaProvider) CalculateMATK(baseLevel, intelligence, dex int) int {
	if m.matk != 0 {
		return m.matk
	}
	return baseLevel + intelligence
}

func (m *MockFormulaProvider) CalculateDEF(baseLevel, vit, equipmentDEF int) (int, int) {
	if m.hardDEF != 0 || m.softDEF != 0 {
		return m.hardDEF, m.softDEF
	}
	return equipmentDEF, vit
}

func (m *MockFormulaProvider) CalculateMDEF(baseLevel, intelligence, equipmentMDEF int) (int, int) {
	if m.hardMDEF != 0 || m.softMDEF != 0 {
		return m.hardMDEF, m.softMDEF
	}
	return equipmentMDEF, intelligence
}

func (m *MockFormulaProvider) CalculateHIT(baseLevel, dex, luk, bonus int) int {
	if m.hit != 0 {
		return m.hit
	}
	return baseLevel + dex + bonus
}

func (m *MockFormulaProvider) CalculateFLEE(baseLevel, agi, luk, bonus int) int {
	if m.flee != 0 {
		return m.flee
	}
	return baseLevel + agi + bonus
}

func (m *MockFormulaProvider) CalculateCRIT(luk, bonus int) float64 {
	if m.crit != 0 {
		return m.crit
	}
	return float64(luk) * 0.003
}

func (m *MockFormulaProvider) CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64 {
	if m.aspd != 0 {
		return m.aspd
	}
	return baseASPD + float64(agi)/10.0
}

func (m *MockFormulaProvider) CalculatePhysicalDamage(atk, def int, modifiers ...float64) formulas.DamageRange {
	if m.physicalDamage.Max != 0 {
		return m.physicalDamage
	}
	base := atk - def
	if base < 1 {
		base = 1
	}
	totalMod := 1.0
	for _, mod := range modifiers {
		totalMod *= mod
	}
	min := int(float64(base)*0.95*totalMod) + 1
	max := int(float64(base)*1.05*totalMod) + 1
	return formulas.DamageRange{
		Min:     min,
		Max:     max,
		Average: float64(min+max) / 2.0,
	}
}

func (m *MockFormulaProvider) CalculateMagicalDamage(matk, mdef int, modifiers ...float64) formulas.DamageRange {
	if m.magicalDamage.Max != 0 {
		return m.magicalDamage
	}
	base := matk - mdef
	if base < 1 {
		base = 1
	}
	totalMod := 1.0
	for _, mod := range modifiers {
		totalMod *= mod
	}
	damage := int(float64(base) * totalMod)
	return formulas.DamageRange{
		Min:     damage,
		Max:     damage,
		Average: float64(damage),
	}
}

func (m *MockFormulaProvider) GetElementModifier(attackElement, defenseElement string, defenseLv int) float64 {
	return m.elementModifier
}

func (m *MockFormulaProvider) GetSizeModifier(weaponType, targetSize string) float64 {
	return m.sizeModifier
}

func (m *MockFormulaProvider) GetRaceModifier(attackerRace, defenderRace string) float64 {
	return m.raceModifier
}

func (m *MockFormulaProvider) CalculateHitRate(attackerHIT, defenderFLEE int) float64 {
	if m.hitRate != 0 {
		return m.hitRate
	}
	rate := 0.80 + float64(attackerHIT-defenderFLEE)/100.0
	if rate < 0.05 {
		rate = 0.05
	}
	if rate > 0.95 {
		rate = 0.95
	}
	return rate
}

func (m *MockFormulaProvider) CalculateCritRate(attackerCRIT float64, defenderLUK int) float64 {
	if m.critRate != 0 {
		return m.critRate
	}
	return attackerCRIT - float64(defenderLUK)*0.002
}

// Setters for testing
func (m *MockFormulaProvider) SetATK(atk int)               { m.atk = atk }
func (m *MockFormulaProvider) SetMATK(matk int)             { m.matk = matk }
func (m *MockFormulaProvider) SetDEF(hard, soft int)        { m.hardDEF = hard; m.softDEF = soft }
func (m *MockFormulaProvider) SetMDEF(hard, soft int)       { m.hardMDEF = hard; m.softMDEF = soft }
func (m *MockFormulaProvider) SetHIT(hit int)               { m.hit = hit }
func (m *MockFormulaProvider) SetFLEE(flee int)             { m.flee = flee }
func (m *MockFormulaProvider) SetCRIT(crit float64)         { m.crit = crit }
func (m *MockFormulaProvider) SetASPD(aspd float64)         { m.aspd = aspd }
func (m *MockFormulaProvider) SetPhysicalDamage(dr formulas.DamageRange) { m.physicalDamage = dr }
func (m *MockFormulaProvider) SetMagicalDamage(dr formulas.DamageRange)  { m.magicalDamage = dr }
func (m *MockFormulaProvider) SetElementModifier(mod float64)            { m.elementModifier = mod }
func (m *MockFormulaProvider) SetSizeModifier(mod float64)               { m.sizeModifier = mod }
func (m *MockFormulaProvider) SetRaceModifier(mod float64)               { m.raceModifier = mod }
func (m *MockFormulaProvider) SetHitRate(rate float64)                   { m.hitRate = rate }
func (m *MockFormulaProvider) SetCritRate(rate float64)                  { m.critRate = rate }
```

### Step 4: Write Tests

**File:** `internal/formulas/provider_test.go`

```go
package formulas_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourusername/goKoreCalcSDK/internal/formulas"
	"github.com/yourusername/goKoreCalcSDK/test/mocks"
)

func TestFormulaProvider_Interface(t *testing.T) {
	// Verify mock implements interface
	var _ formulas.FormulaProvider = (*mocks.MockFormulaProvider)(nil)

	mock := mocks.NewMockFormulaProvider("iro", "renewal")

	assert.Equal(t, "iro", mock.Region())
	assert.Equal(t, "renewal", mock.Mode())
}

func TestDamageRange_Structure(t *testing.T) {
	dr := formulas.DamageRange{
		Min:     100,
		Max:     150,
		Average: 125.0,
	}

	assert.Equal(t, 100, dr.Min)
	assert.Equal(t, 150, dr.Max)
	assert.Equal(t, 125.0, dr.Average)
}

func TestMockFormulaProvider_DefaultBehavior(t *testing.T) {
	mock := mocks.NewMockFormulaProvider("test", "renewal")

	// Test default calculations
	atk := mock.CalculateATK(10, 20, 15, 50)
	assert.Greater(t, atk, 0, "ATK should be calculated")

	matk := mock.CalculateMATK(10, 30, 15)
	assert.Greater(t, matk, 0, "MATK should be calculated")

	hit := mock.CalculateHIT(10, 50, 20, 5)
	assert.Greater(t, hit, 0, "HIT should be calculated")

	flee := mock.CalculateFLEE(10, 40, 20, 5)
	assert.Greater(t, flee, 0, "FLEE should be calculated")

	crit := mock.CalculateCRIT(50, 10)
	assert.Greater(t, crit, 0.0, "CRIT should be calculated")

	aspd := mock.CalculateASPD(140.0, 50, 30, "Swordman")
	assert.Greater(t, aspd, 0.0, "ASPD should be calculated")
}

func TestMockFormulaProvider_CustomValues(t *testing.T) {
	mock := mocks.NewMockFormulaProvider("test", "renewal")

	// Set custom values
	mock.SetATK(250)
	mock.SetHIT(150)
	mock.SetElementModifier(1.5)

	// Verify custom values are returned
	assert.Equal(t, 250, mock.CalculateATK(1, 1, 1, 1))
	assert.Equal(t, 150, mock.CalculateHIT(1, 1, 1, 1))
	assert.Equal(t, 1.5, mock.GetElementModifier("Fire", "Earth", 1))
}

func TestFormulaProvider_DamageCalculation(t *testing.T) {
	mock := mocks.NewMockFormulaProvider("test", "renewal")

	// Test physical damage
	dmg := mock.CalculatePhysicalDamage(200, 50, 1.5, 0.75)
	assert.Greater(t, dmg.Max, dmg.Min, "Max should be greater than min")
	assert.Greater(t, dmg.Average, 0.0, "Average should be positive")

	// Test magical damage
	magicDmg := mock.CalculateMagicalDamage(300, 100, 2.0)
	assert.Greater(t, magicDmg.Average, 0.0, "Magic damage should be positive")
}

func TestFormulaProvider_HitRates(t *testing.T) {
	mock := mocks.NewMockFormulaProvider("test", "renewal")

	// Test hit rate with advantage
	hitRate := mock.CalculateHitRate(150, 50)
	assert.Greater(t, hitRate, 0.8, "Hit rate should be above base 80%")
	assert.LessOrEqual(t, hitRate, 0.95, "Hit rate should be capped at 95%")

	// Test hit rate with disadvantage
	missRate := mock.CalculateHitRate(50, 150)
	assert.GreaterOrEqual(t, missRate, 0.05, "Hit rate should be floored at 5%")
}
```

---

## Test Coverage Requirements

- [ ] Interface definition (compile-time verification)
- [ ] Mock implementation satisfies interface
- [ ] All methods have basic tests
- [ ] DamageRange structure tests
- [ ] Element/Size/Race modifier tests
- [ ] Hit rate boundary tests (5% floor, 95% cap)
- [ ] Coverage: 90%+

---

## Performance Targets

- Interface overhead: Negligible (interface dispatch in Go is fast)
- Mock calculations: <100ns per call
- Real implementations (US-2.2+): <1µs per calculation

---

## Definition of Done

- [ ] FormulaProvider interface defined in `internal/formulas/provider.go`
- [ ] DamageRange and supporting types defined in `internal/formulas/types.go`
- [ ] MockFormulaProvider created in `test/mocks/formula_provider_mock.go`
- [ ] All tests pass
- [ ] Test coverage ≥90%
- [ ] Godoc comments on all exported types
- [ ] Interface reviewed for extensibility
- [ ] Ready for iRO implementation (US-2.2+)

---

## Common Pitfalls

### Interface Design
- ❌ Too many methods (violates ISP)
- ❌ Region-specific methods in interface
- ❌ Returning concrete types instead of interfaces
- ✅ Keep interface focused and minimal
- ✅ Use value types for simple returns
- ✅ Use pointer receivers for implementations

### Mock Implementation
- ❌ Mock too complex (defeats purpose)
- ❌ Not implementing all methods
- ✅ Simple, predictable behavior
- ✅ Setters for test customization

### Testing
- ❌ Testing mock behavior instead of interface
- ❌ No boundary tests
- ✅ Test interface contract
- ✅ Test edge cases (min/max values)

---

## Next Steps

After completing this story:
1. **US-2.2**: Implement iRO ATK calculation
2. **US-2.3**: Implement iRO DEF/MDEF calculation
3. Continue with remaining stat calculations

This interface will be used by all formula implementations throughout the SDK.
