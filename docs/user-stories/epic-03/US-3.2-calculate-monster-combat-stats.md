# User Story 3.2: Calculate Monster Combat Stats

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.2  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Epic 01:** Database loader provides monster data
- **Previous Story:** US-3.1 (Player Combat Stats)

---

## User Story

**As a** SDK developer  
**I want to** extract combat-relevant stats from monster data  
**So that** they can be used in matchup analysis and damage calculations

---

## Context & Background

Monster data comes from the rAthena database (Epic 01) in a raw format. Before we can perform combat calculations, we need to:

1. Extract relevant combat stats from the monster struct
2. Calculate derived stats (HIT, FLEE) from monster level and base stats
3. Normalize data into a consistent format
4. Handle missing or special case data

The resulting `MonsterStats` struct contains only the combat-relevant information needed for matchup calculations.

### Monster Stat Sources

From rAthena `mob_db.yml`:
- **ATK1/ATK2**: Min/max physical attack
- **DEF/MDEF**: Physical and magical defense
- **HP**: Total hit points
- **Level**: Monster level
- **Stats**: STR, AGI, VIT, INT, DEX, LUK
- **Element**: Element type and level (e.g., "Fire 2")
- **Size**: Small, Medium, Large
- **Race**: Formless, Undead, Brute, Plant, Insect, Fish, Demon, Demi-Human, Angel, Dragon

### Derived Stats

- **HIT** = Level + DEX (simplified RO formula)
- **FLEE** = Level + AGI (simplified RO formula)

---

## Acceptance Criteria

### 1. Implement MonsterStats Type

Already defined in US-3.1 `types.go`, but verify structure:

```go
type MonsterStats struct {
    ATK1         int     // Minimum attack
    ATK2         int     // Maximum attack
    DEF          int     // Physical defense
    MDEF         int     // Magical defense
    HIT          int     // Calculated: Level + DEX
    FLEE         int     // Calculated: Level + AGI
    HP           int     // Total hit points
    Element      string  // Element name (Fire, Water, Earth, etc.)
    ElementLevel int     // Element level (1-4)
    Size         string  // Small, Medium, Large
    Race         string  // Monster race
}
```

### 2. Implement CalculateMonsterStats Function

- [ ] Create `func (c *Calculator) CalculateMonsterStats(monster *database.Monster) (*MonsterStats, error)`
- [ ] Extract ATK1, ATK2 from monster data
- [ ] Extract DEF, MDEF from monster data
- [ ] Extract HP from monster data
- [ ] Calculate HIT = Level + DEX
- [ ] Calculate FLEE = Level + AGI
- [ ] Parse element string (e.g., "Fire 2" → Element="Fire", ElementLevel=2)
- [ ] Extract size (Small, Medium, Large)
- [ ] Extract race
- [ ] Validate all extracted values
- [ ] Return populated MonsterStats struct

### 3. Handle Element Parsing

- [ ] Parse element format: "ElementName Level"
- [ ] Extract element name (Fire, Water, Earth, Wind, Poison, Holy, Dark, Ghost, Undead, Neutral)
- [ ] Extract element level (1-4)
- [ ] Handle edge cases (no element → Neutral 1, invalid format)
- [ ] Case-insensitive matching

### 4. Handle Missing Data

- [ ] Missing ATK values → use 0
- [ ] Missing DEF/MDEF → use 0
- [ ] Missing stats (STR/AGI/DEX) → use 1
- [ ] Invalid element → default to "Neutral 1"
- [ ] Invalid size → default to "Medium"
- [ ] Invalid race → return error (race is required)

### 5. Validate Monster Data

- [ ] Check if monster is nil → return error
- [ ] Check if HP <= 0 → return error
- [ ] Check if Level < 1 → return error
- [ ] Warn if ATK1 > ATK2 (data inconsistency)

---

## Technical Implementation Guide

### Step 1: Add CalculateMonsterStats to stats.go

**File:** `internal/calculator/stats.go` (append to existing file)

```go
package calculator

import (
	"fmt"
	"strconv"
	"strings"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// CalculateMonsterStats extracts combat stats from monster data
func (c *Calculator) CalculateMonsterStats(monster *database.Monster) (*MonsterStats, error) {
	if monster == nil {
		return nil, fmt.Errorf("monster cannot be nil")
	}
	
	// Validate required fields
	if monster.Level < 1 {
		return nil, fmt.Errorf("monster level must be >= 1, got %d", monster.Level)
	}
	if monster.HP <= 0 {
		return nil, fmt.Errorf("monster HP must be > 0, got %d", monster.HP)
	}
	if monster.Race == "" {
		return nil, fmt.Errorf("monster race cannot be empty")
	}
	
	// Extract basic stats
	atk1 := monster.ATK1
	atk2 := monster.ATK2
	
	// Warn if ATK range is inverted
	if atk1 > atk2 {
		atk1, atk2 = atk2, atk1 // Swap
	}
	
	def := monster.DEF
	mdef := monster.MDEF
	hp := monster.HP
	
	// Calculate derived stats
	hit := monster.Level + monster.DEX
	flee := monster.Level + monster.AGI
	
	// Parse element
	element, elementLevel := c.parseElement(monster.Element)
	
	// Normalize size
	size := c.normalizeSize(monster.Size)
	
	return &MonsterStats{
		ATK1:         atk1,
		ATK2:         atk2,
		DEF:          def,
		MDEF:         mdef,
		HIT:          hit,
		FLEE:         flee,
		HP:           hp,
		Element:      element,
		ElementLevel: elementLevel,
		Size:         size,
		Race:         monster.Race,
	}, nil
}

// parseElement parses element string like "Fire 2" into name and level
func (c *Calculator) parseElement(elementStr string) (string, int) {
	if elementStr == "" {
		return "Neutral", 1
	}
	
	// Split by space
	parts := strings.Fields(elementStr)
	
	if len(parts) == 0 {
		return "Neutral", 1
	}
	
	// Element name is first part
	element := strings.TrimSpace(parts[0])
	
	// Element level is second part (if present)
	level := 1
	if len(parts) >= 2 {
		if lvl, err := strconv.Atoi(parts[1]); err == nil && lvl >= 1 && lvl <= 4 {
			level = lvl
		}
	}
	
	// Validate element name
	validElements := map[string]bool{
		"Neutral": true, "Water": true, "Earth": true, "Fire": true,
		"Wind": true, "Poison": true, "Holy": true, "Dark": true,
		"Ghost": true, "Undead": true,
	}
	
	if !validElements[element] {
		return "Neutral", 1
	}
	
	return element, level
}

// normalizeSize normalizes size string to standard format
func (c *Calculator) normalizeSize(size string) string {
	size = strings.ToLower(strings.TrimSpace(size))
	
	switch size {
	case "small", "s":
		return "Small"
	case "medium", "m", "":
		return "Medium"
	case "large", "l":
		return "Large"
	default:
		return "Medium" // Default
	}
}
```

### Step 2: Define Monster Type Interface

Since we're using database.Monster, we need to ensure the database package exports the Monster struct with all required fields. For testing purposes, create a minimal interface:

**File:** `internal/calculator/types.go` (add to existing file)

```go
// MonsterData interface for dependency injection (testing)
type MonsterData interface {
	GetLevel() int
	GetHP() int
	GetATK1() int
	GetATK2() int
	GetDEF() int
	GetMDEF() int
	GetSTR() int
	GetAGI() int
	GetVIT() int
	GetINT() int
	GetDEX() int
	GetLUK() int
	GetElement() string
	GetSize() string
	GetRace() string
}
```

### Step 3: Write Tests

**File:** `internal/calculator/stats_test.go` (append to existing file)

```go
func TestCalculateMonsterStats_BasicMonster(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monster := &database.Monster{
		ID:      1002,
		Name:    "Poring",
		Level:   1,
		HP:      50,
		ATK1:    7,
		ATK2:    10,
		DEF:     0,
		MDEF:    5,
		STR:     1,
		AGI:     1,
		VIT:     1,
		INT:     1,
		DEX:     6,
		LUK:     30,
		Element: "Water 1",
		Size:    "Medium",
		Race:    "Plant",
	}
	
	stats, err := calc.CalculateMonsterStats(monster)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	assert.Equal(t, 7, stats.ATK1)
	assert.Equal(t, 10, stats.ATK2)
	assert.Equal(t, 0, stats.DEF)
	assert.Equal(t, 5, stats.MDEF)
	assert.Equal(t, 50, stats.HP)
	assert.Equal(t, 7, stats.HIT) // Level 1 + DEX 6
	assert.Equal(t, 2, stats.FLEE) // Level 1 + AGI 1
	assert.Equal(t, "Water", stats.Element)
	assert.Equal(t, 1, stats.ElementLevel)
	assert.Equal(t, "Medium", stats.Size)
	assert.Equal(t, "Plant", stats.Race)
}

func TestCalculateMonsterStats_HighLevelMonster(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monster := &database.Monster{
		ID:      1023,
		Name:    "Orc Warrior",
		Level:   44,
		HP:      1434,
		ATK1:    71,
		ATK2:    104,
		DEF:     52,
		MDEF:    15,
		STR:     58,
		AGI:     24,
		VIT:     25,
		INT:     10,
		DEX:     36,
		LUK:     35,
		Element: "Earth 1",
		Size:    "Medium",
		Race:    "Demi-Human",
	}
	
	stats, err := calc.CalculateMonsterStats(monster)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	assert.Equal(t, 1434, stats.HP)
	assert.Equal(t, 80, stats.HIT) // Level 44 + DEX 36
	assert.Equal(t, 68, stats.FLEE) // Level 44 + AGI 24
	assert.Equal(t, "Earth", stats.Element)
	assert.Equal(t, 1, stats.ElementLevel)
}

func TestCalculateMonsterStats_ElementParsing(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	tests := []struct {
		name         string
		element      string
		wantElement  string
		wantLevel    int
	}{
		{"Fire level 2", "Fire 2", "Fire", 2},
		{"Water level 3", "Water 3", "Water", 3},
		{"Earth level 4", "Earth 4", "Earth", 4},
		{"Wind no level", "Wind", "Wind", 1},
		{"Empty string", "", "Neutral", 1},
		{"Invalid element", "Invalid 2", "Neutral", 1},
		{"Neutral default", "Neutral 1", "Neutral", 1},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster := &database.Monster{
				ID:      1,
				Name:    "Test",
				Level:   10,
				HP:      100,
				DEX:     10,
				AGI:     10,
				Element: tt.element,
				Size:    "Medium",
				Race:    "Formless",
			}
			
			stats, err := calc.CalculateMonsterStats(monster)
			
			require.NoError(t, err)
			assert.Equal(t, tt.wantElement, stats.Element)
			assert.Equal(t, tt.wantLevel, stats.ElementLevel)
		})
	}
}

func TestCalculateMonsterStats_SizeNormalization(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	tests := []struct {
		name     string
		size     string
		wantSize string
	}{
		{"Small lowercase", "small", "Small"},
		{"Medium lowercase", "medium", "Medium"},
		{"Large lowercase", "large", "Large"},
		{"Small abbreviated", "s", "Small"},
		{"Medium abbreviated", "m", "Medium"},
		{"Large abbreviated", "l", "Large"},
		{"Empty defaults to Medium", "", "Medium"},
		{"Invalid defaults to Medium", "huge", "Medium"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster := &database.Monster{
				ID:      1,
				Name:    "Test",
				Level:   10,
				HP:      100,
				DEX:     10,
				AGI:     10,
				Element: "Neutral 1",
				Size:    tt.size,
				Race:    "Formless",
			}
			
			stats, err := calc.CalculateMonsterStats(monster)
			
			require.NoError(t, err)
			assert.Equal(t, tt.wantSize, stats.Size)
		})
	}
}

func TestCalculateMonsterStats_InvalidInput(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	tests := []struct {
		name    string
		monster *database.Monster
	}{
		{
			name:    "Nil monster",
			monster: nil,
		},
		{
			name: "Zero HP",
			monster: &database.Monster{
				Level: 10, HP: 0, Race: "Formless",
			},
		},
		{
			name: "Zero level",
			monster: &database.Monster{
				Level: 0, HP: 100, Race: "Formless",
			},
		},
		{
			name: "Missing race",
			monster: &database.Monster{
				Level: 10, HP: 100, Race: "",
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateMonsterStats(tt.monster)
			assert.Error(t, err, "Should return error for invalid input")
		})
	}
}

func TestCalculateMonsterStats_InvertedATK(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monster := &database.Monster{
		ID:      1,
		Name:    "Buggy Monster",
		Level:   10,
		HP:      100,
		ATK1:    50, // Max is less than min (data error)
		ATK2:    30,
		DEX:     10,
		AGI:     10,
		Element: "Neutral 1",
		Size:    "Medium",
		Race:    "Formless",
	}
	
	stats, err := calc.CalculateMonsterStats(monster)
	
	require.NoError(t, err)
	require.NotNil(t, stats)
	
	// Should swap ATK1 and ATK2
	assert.Equal(t, 30, stats.ATK1, "ATK1 should be minimum")
	assert.Equal(t, 50, stats.ATK2, "ATK2 should be maximum")
}
```

---

## Test Coverage Requirements

- [ ] Basic monster - verify all stats extracted correctly
- [ ] High level monster - verify calculated stats (HIT/FLEE)
- [ ] Element parsing - test all element types and levels
- [ ] Size normalization - test all size formats
- [ ] Invalid inputs - nil, zero HP, zero level, missing race
- [ ] Inverted ATK range - verify swapping
- [ ] Edge cases (missing DEX/AGI → use 0)
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <5µs per call
- No unnecessary allocations
- Simple string parsing (no regex)

---

## Definition of Done

- [ ] CalculateMonsterStats implemented in `stats.go`
- [ ] Element parsing handles all valid elements
- [ ] Size normalization handles all formats
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Validates required fields
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Element Parsing
- ❌ Not handling missing element level
- ❌ Case-sensitive element matching
- ❌ Not validating element names
- ✅ Default to Neutral 1 for invalid input
- ✅ Handle both "Fire" and "Fire 2" formats

### Data Validation
- ❌ Not checking for nil monster
- ❌ Allowing zero HP or level
- ❌ Not handling missing stats
- ✅ Validate all required fields
- ✅ Return descriptive errors

### Stat Calculation
- ❌ Using complex formulas for HIT/FLEE
- ❌ Not handling missing DEX/AGI
- ✅ Use simple Level + Stat formula
- ✅ Default missing stats to 0 or 1

---

## References

- [rAthena mob_db.yml format](https://github.com/rathena/rathena/blob/master/db/re/mob_db.yml)
- [iROwiki: Monsters](https://irowiki.org/wiki/Monsters)
- [iROwiki: Elements](https://irowiki.org/wiki/Elements)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.3**: Calculate Player Damage to Monster
2. **US-3.4**: Calculate Monster Damage to Player
3. Continue with damage calculations using both player and monster stats
