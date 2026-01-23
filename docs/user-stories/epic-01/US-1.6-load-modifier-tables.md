# User Story 1.6: Load Modifier Tables

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.6  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.5: Generate Drop Tables](./US-1.5-generate-drop-tables.md)
- **Next Story:** [US-1.7: Database Error Handling](./US-1.7-database-error-handling.md)
- **Test Fixtures:** 
  - [test/fixtures/re/attr_fix.yml](../../../test/fixtures/re/attr_fix.yml)
  - [test/fixtures/re/size_fix.yml](../../../test/fixtures/re/size_fix.yml)

---

## User Story

**As a** SDK developer  
**I want to** load element and size modifier tables  
**So that** damage calculations have correct multipliers for combat

---

## Context & Background

Damage in Ragnarok Online is modified by two critical factors:

### 1. Element Modifiers (attr_fix.yml)

Elemental matchups affect damage dealt:
- **Fire vs Water**: 25-0% damage (weak)
- **Fire vs Wind**: 100% damage (neutral)
- **Fire vs Earth**: 150-200% damage (strong)
- **Fire vs Fire**: 0% damage (same element)

The modifier depends on:
- **Attack Element**: Weapon element (Neutral, Fire, Water, Earth, Wind, Poison, Holy, Dark, Ghost, Undead)
- **Defense Element**: Monster element
- **Defense Level**: Monster element level (1-4, higher = stronger element)

Example from attr_fix.yml:
```yaml
- Level: 1  # Defense element level
  Water:    # Attack element
    Fire: 150    # Water attack vs Fire defense = 150% damage
    Water: 25    # Water attack vs Water defense = 25% damage
```

### 2. Size Modifiers (size_fix.yml)

Weapon types have different effectiveness vs monster sizes:
- **Small** (Poring, Drops, Poporing)
- **Medium** (Orc, Skel Worker, Soldier)
- **Large** (Dragon, Gryphon, Boss monsters)

Example: Knuckles deal 75% damage to Large monsters (default 100% to Small/Medium).

```yaml
- Weapon: Knuckle
  Small: 100    # Default, can be omitted
  Medium: 100   # Default
  Large: 75     # Reduced against large targets
```

### Why These Tables Are Critical

Without modifier tables, damage calculations would be **wildly inaccurate**:

```go
// ❌ WITHOUT MODIFIERS - WRONG
baseDamage := 1000
finalDamage := baseDamage  // Incorrect!

// ✅ WITH MODIFIERS - CORRECT
baseDamage := 1000
elementMod := db.GetElementModifier("Fire", "Earth", 1)  // 150% (Fire strong vs Earth)
sizeMod := db.GetSizeModifier("Dagger", "Small")         // 100% (neutral)
finalDamage := baseDamage * elementMod * sizeMod         // 1000 * 1.5 * 1.0 = 1500
```

---

## Acceptance Criteria

### 1. Load Element Modifier Table (attr_fix.yml)
- [ ] Parse `attr_fix.yml` using `gopkg.in/yaml.v3`
- [ ] Support all 10 elements: Neutral, Water, Earth, Fire, Wind, Poison, Holy, Dark, Ghost, Undead
- [ ] Support 4 element levels (1-4)
- [ ] Store as nested map: `[attackElement][defenseElement][defenseLevel-1] → modifier`
- [ ] Convert percentages to decimal (100 → 1.0, 150 → 1.5)
- [ ] Handle missing values (default to 100 = 1.0)

### 2. Load Size Modifier Table (size_fix.yml)
- [ ] Parse `size_fix.yml` using `gopkg.in/yaml.v3`
- [ ] Support all weapon types: Bare Hands, Dagger, Sword, 2hSword, Spear, 2hSpear, Axe, 2hAxe, Mace, 2hMace, Rod, Bow, Knuckle, Instrument, Whip, Book, Katar, Revolver, Rifle, Gatling, Shotgun, Grenade, Huuma, 2hRod
- [ ] Support 3 sizes: Small, Medium, Large
- [ ] Store as nested map: `[weaponType][targetSize] → modifier`
- [ ] Convert percentages to decimal (100 → 1.0, 75 → 0.75)
- [ ] Default to 100 (1.0) if weapon/size combo not specified

### 3. Provide Fast O(1) Lookup Methods
- [ ] `GetElementModifier(attackElement, defenseElement string, defenseLevel int) float64`
- [ ] `GetSizeModifier(weaponType, targetSize string) float64`
- [ ] Both methods return 1.0 (neutral) if element/weapon/size not found
- [ ] No locking needed (read-only after initialization)

### 4. Validate Table Completeness
- [ ] Verify all 10 elements present for each level
- [ ] Verify 4 levels present (1-4)
- [ ] Warn if element combinations missing (use default 100)
- [ ] Warn if weapon types missing (use default 100)
- [ ] Error if file cannot be loaded or parsed

### 5. Handle RE vs Pre-RE Modes
- [ ] Load from correct directory: `db/re/` or `db/pre-re/`
- [ ] Tables may differ between modes (different balance)
- [ ] Store separate tables for RE and Pre-RE if needed

---

## Technical Implementation Guide

### Step 1: Define Modifier Table Structures

**File:** `internal/database/types.go` (add to existing)

```go
// ElementTable stores element modifier data for damage calculations
// Structure: [attackElement][defenseElement][defenseLevel-1] → modifier (0.0-2.0+)
type ElementTable struct {
	// Modifiers[AttackElement][DefenseElement][DefenseLevelIndex]
	// Example: Modifiers["Fire"]["Water"][0] = 0.9 (Fire vs Water Lv1 = 90%)
	Modifiers map[string]map[string][]float64
}

// SizeTable stores size modifier data for physical damage
// Structure: [weaponType][targetSize] → modifier (typically 0.75-1.0)
type SizeTable struct {
	// Modifiers[WeaponType][TargetSize]
	// Example: Modifiers["Knuckle"]["Large"] = 0.75 (Knuckle vs Large = 75%)
	Modifiers map[string]map[string]float64
}
```

### Step 2: Add Modifier Tables to Database

**File:** `internal/database/database.go` (extend existing)

```go
type Database struct {
	// ... existing fields ...

	// Modifier tables (NEW in US-1.6)
	elementTable *ElementTable
	sizeTable    *SizeTable

	// ... rest of struct ...
}

func NewDatabase(mode string) *Database {
	return &Database{
		// ... existing initializations ...
		elementTable: &ElementTable{Modifiers: make(map[string]map[string][]float64)},
		sizeTable:    &SizeTable{Modifiers: make(map[string]map[string]float64)},
	}
}
```

### Step 3: Implement Modifier Table Loaders

**File:** `internal/database/modifiers.go` (NEW FILE)

```go
package database

import (
	"fmt"
	"os"
	"path/filepath"
	"gopkg.in/yaml.v3"
)

// YAMLAttributeDB represents the structure of attr_fix.yml
type YAMLAttributeDB struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []YAMLElementLevel `yaml:"Body"`
}

// YAMLElementLevel represents one element level in attr_fix.yml
type YAMLElementLevel struct {
	Level   int                        `yaml:"Level"`
	Neutral map[string]int             `yaml:"Neutral,omitempty"`
	Water   map[string]int             `yaml:"Water,omitempty"`
	Earth   map[string]int             `yaml:"Earth,omitempty"`
	Fire    map[string]int             `yaml:"Fire,omitempty"`
	Wind    map[string]int             `yaml:"Wind,omitempty"`
	Poison  map[string]int             `yaml:"Poison,omitempty"`
	Holy    map[string]int             `yaml:"Holy,omitempty"`
	Dark    map[string]int             `yaml:"Dark,omitempty"`
	Ghost   map[string]int             `yaml:"Ghost,omitempty"`
	Undead  map[string]int             `yaml:"Undead,omitempty"`
}

// YAMLSizeDB represents the structure of size_fix.yml
type YAMLSizeDB struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []YAMLSizeFix `yaml:"Body"`
}

// YAMLSizeFix represents one weapon's size modifiers
type YAMLSizeFix struct {
	Weapon string `yaml:"Weapon"`
	Small  int    `yaml:"Small,omitempty"`  // Default: 100
	Medium int    `yaml:"Medium,omitempty"` // Default: 100
	Large  int    `yaml:"Large,omitempty"`  // Default: 100
}

// LoadElementTable loads element modifiers from attr_fix.yml
func LoadElementTable(filePath string) (*ElementTable, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read attr_fix.yml: %w", err)
	}

	var db YAMLAttributeDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("failed to parse attr_fix.yml: %w", err)
	}

	// Verify header
	if db.Header.Type != "ATTRIBUTE_DB" {
		return nil, fmt.Errorf("invalid attribute database type: %s", db.Header.Type)
	}

	// Build element table
	table := &ElementTable{
		Modifiers: make(map[string]map[string][]float64),
	}

	// List of all elements (order matters for validation)
	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"}

	// Initialize nested maps for all attack elements
	for _, attackElem := range elements {
		table.Modifiers[attackElem] = make(map[string][]float64)
		for _, defenseElem := range elements {
			// Initialize 4 levels (indices 0-3 for levels 1-4)
			table.Modifiers[attackElem][defenseElem] = make([]float64, 4)
			// Default to 1.0 (100%)
			for i := 0; i < 4; i++ {
				table.Modifiers[attackElem][defenseElem][i] = 1.0
			}
		}
	}

	// Parse each level
	for _, levelData := range db.Body {
		if levelData.Level < 1 || levelData.Level > 4 {
			return nil, fmt.Errorf("invalid element level: %d (must be 1-4)", levelData.Level)
		}

		levelIndex := levelData.Level - 1 // Convert to 0-based index

		// Process each attack element
		attackElementMaps := map[string]map[string]int{
			"Neutral": levelData.Neutral,
			"Water":   levelData.Water,
			"Earth":   levelData.Earth,
			"Fire":    levelData.Fire,
			"Wind":    levelData.Wind,
			"Poison":  levelData.Poison,
			"Holy":    levelData.Holy,
			"Dark":    levelData.Dark,
			"Ghost":   levelData.Ghost,
			"Undead":  levelData.Undead,
		}

		for attackElem, defenseMap := range attackElementMaps {
			if defenseMap == nil {
				continue // Element not present in this level
			}

			for defenseElem, modifier := range defenseMap {
				// Convert percentage to decimal (100 → 1.0, 150 → 1.5)
				modifierDecimal := float64(modifier) / 100.0
				table.Modifiers[attackElem][defenseElem][levelIndex] = modifierDecimal
			}
		}
	}

	return table, nil
}

// LoadSizeTable loads size modifiers from size_fix.yml
func LoadSizeTable(filePath string) (*SizeTable, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read size_fix.yml: %w", err)
	}

	var db YAMLSizeDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("failed to parse size_fix.yml: %w", err)
	}

	// Verify header
	if db.Header.Type != "SIZE_FIX_DB" {
		return nil, fmt.Errorf("invalid size fix database type: %s", db.Header.Type)
	}

	// Build size table
	table := &SizeTable{
		Modifiers: make(map[string]map[string]float64),
	}

	// Process each weapon type
	for _, sizeFix := range db.Body {
		weaponType := sizeFix.Weapon

		// Initialize size map for this weapon
		table.Modifiers[weaponType] = make(map[string]float64)

		// Apply size modifiers (default to 100 if not specified)
		small := sizeFix.Small
		if small == 0 {
			small = 100 // Default
		}
		medium := sizeFix.Medium
		if medium == 0 {
			medium = 100 // Default
		}
		large := sizeFix.Large
		if large == 0 {
			large = 100 // Default
		}

		// Convert to decimal
		table.Modifiers[weaponType]["Small"] = float64(small) / 100.0
		table.Modifiers[weaponType]["Medium"] = float64(medium) / 100.0
		table.Modifiers[weaponType]["Large"] = float64(large) / 100.0
	}

	return table, nil
}

// GetElementModifier returns the element damage modifier
// Returns 1.0 (neutral) if element or level is invalid
func (et *ElementTable) GetModifier(attackElement, defenseElement string, defenseLevel int) float64 {
	// Validate defense level
	if defenseLevel < 1 || defenseLevel > 4 {
		return 1.0
	}

	// Check if attack element exists
	defenseMap, exists := et.Modifiers[attackElement]
	if !exists {
		return 1.0
	}

	// Check if defense element exists
	modifiers, exists := defenseMap[defenseElement]
	if !exists {
		return 1.0
	}

	// Return modifier for this level (convert 1-based to 0-based index)
	return modifiers[defenseLevel-1]
}

// GetSizeModifier returns the size damage modifier
// Returns 1.0 (neutral) if weapon type or size is invalid/not found
func (st *SizeTable) GetModifier(weaponType, targetSize string) float64 {
	// Check if weapon type exists
	sizeMap, exists := st.Modifiers[weaponType]
	if !exists {
		// Weapon type not in table = use default 100% for all sizes
		return 1.0
	}

	// Check if size exists for this weapon
	modifier, exists := sizeMap[targetSize]
	if !exists {
		// Size not specified = use default 100%
		return 1.0
	}

	return modifier
}

// ValidateElementTable checks if the element table is complete
func (et *ElementTable) Validate() []string {
	warnings := make([]string, 0)
	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"}

	// Check if all elements exist
	for _, attackElem := range elements {
		if _, exists := et.Modifiers[attackElem]; !exists {
			warnings = append(warnings, fmt.Sprintf("Missing attack element: %s", attackElem))
			continue
		}

		for _, defenseElem := range elements {
			if _, exists := et.Modifiers[attackElem][defenseElem]; !exists {
				warnings = append(warnings, fmt.Sprintf("Missing defense element: %s vs %s", attackElem, defenseElem))
				continue
			}

			// Check if all 4 levels exist
			if len(et.Modifiers[attackElem][defenseElem]) != 4 {
				warnings = append(warnings, fmt.Sprintf("Element %s vs %s has %d levels (expected 4)",
					attackElem, defenseElem, len(et.Modifiers[attackElem][defenseElem])))
			}
		}
	}

	return warnings
}
```

### Step 4: Integrate with Loader

**File:** `internal/database/loader.go` (extend existing)

```go
func (db *Database) Load(dbPath string) error {
	// ... existing loading code for monsters and items ...

	// Step 8: Load element modifier table (US-1.6) - NEW
	elementTablePath := filepath.Join(dbPath, db.mode, "attr_fix.yml")
	elementTable, err := LoadElementTable(elementTablePath)
	if err != nil {
		return fmt.Errorf("failed to load element table: %w", err)
	}
	db.elementTable = elementTable

	// Validate element table
	warnings := elementTable.Validate()
	if len(warnings) > 0 {
		fmt.Printf("Element table warnings: %d issues\n", len(warnings))
		for _, warning := range warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	// Step 9: Load size modifier table (US-1.6) - NEW
	sizeTablePath := filepath.Join(dbPath, db.mode, "size_fix.yml")
	sizeTable, err := LoadSizeTable(sizeTablePath)
	if err != nil {
		return fmt.Errorf("failed to load size table: %w", err)
	}
	db.sizeTable = sizeTable

	fmt.Printf("Loaded modifier tables: %d element combos, %d weapon types\n",
		len(elementTable.Modifiers)*len(elementTable.Modifiers), len(sizeTable.Modifiers))

	return nil
}

// GetElementModifier is a convenience method on Database
func (db *Database) GetElementModifier(attackElement, defenseElement string, defenseLevel int) float64 {
	if db.elementTable == nil {
		return 1.0
	}
	return db.elementTable.GetModifier(attackElement, defenseElement, defenseLevel)
}

// GetSizeModifier is a convenience method on Database
func (db *Database) GetSizeModifier(weaponType, targetSize string) float64 {
	if db.sizeTable == nil {
		return 1.0
	}
	return db.sizeTable.GetModifier(weaponType, targetSize)
}
```

### Step 5: Write Comprehensive Tests

**File:** `internal/database/modifiers_test.go` (NEW FILE)

```go
package database

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadElementTable_Success(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)
	assert.NotNil(t, table)

	// Verify structure
	assert.NotNil(t, table.Modifiers)
	assert.NotEmpty(t, table.Modifiers)
}

func TestLoadElementTable_FireVsWater(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Fire vs Water Level 1 should be 90% (weak)
	mod := table.GetModifier("Fire", "Water", 1)
	assert.InDelta(t, 0.9, mod, 0.01, "Fire vs Water Lv1 should be 90%%")
}

func TestLoadElementTable_WaterVsFire(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Water vs Fire Level 1 should be 150% (strong)
	mod := table.GetModifier("Water", "Fire", 1)
	assert.InDelta(t, 1.5, mod, 0.01, "Water vs Fire Lv1 should be 150%%")
}

func TestLoadElementTable_SameElement(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Same element vs same element should be very low (often 0%)
	// Water vs Water Level 1
	mod := table.GetModifier("Water", "Water", 1)
	assert.LessOrEqual(t, mod, 0.25, "Water vs Water should be 25%% or less")
}

func TestLoadElementTable_AllLevels(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Test Fire vs Earth across all 4 levels (should increase with level)
	level1 := table.GetModifier("Fire", "Earth", 1)
	level2 := table.GetModifier("Fire", "Earth", 2)
	level3 := table.GetModifier("Fire", "Earth", 3)
	level4 := table.GetModifier("Fire", "Earth", 4)

	assert.Greater(t, level1, 1.0, "Fire vs Earth should be strong")
	assert.GreaterOrEqual(t, level2, level1, "Higher levels should be >= lower levels")
	assert.GreaterOrEqual(t, level3, level2)
	assert.GreaterOrEqual(t, level4, level3)

	t.Logf("Fire vs Earth: Lv1=%.2f, Lv2=%.2f, Lv3=%.2f, Lv4=%.2f",
		level1, level2, level3, level4)
}

func TestElementTable_GetModifier_InvalidLevel(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Level 0 should return 1.0 (neutral)
	mod := table.GetModifier("Fire", "Water", 0)
	assert.Equal(t, 1.0, mod)

	// Level 5 should return 1.0 (neutral)
	mod = table.GetModifier("Fire", "Water", 5)
	assert.Equal(t, 1.0, mod)
}

func TestElementTable_GetModifier_InvalidElement(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	// Invalid attack element
	mod := table.GetModifier("InvalidElement", "Fire", 1)
	assert.Equal(t, 1.0, mod)

	// Invalid defense element
	mod = table.GetModifier("Fire", "InvalidElement", 1)
	assert.Equal(t, 1.0, mod)
}

func TestElementTable_Validate(t *testing.T) {
	table, err := LoadElementTable("../../test/fixtures/re/attr_fix.yml")
	require.NoError(t, err)

	warnings := table.Validate()
	
	// Real rAthena file should have no warnings
	if len(warnings) > 0 {
		t.Logf("Element table validation warnings: %d", len(warnings))
		for _, warning := range warnings {
			t.Logf("  - %s", warning)
		}
	}

	// Should have all 10 elements
	assert.Len(t, table.Modifiers, 10, "Should have 10 attack elements")
}

func TestLoadSizeTable_Success(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)
	assert.NotNil(t, table)

	// Verify structure
	assert.NotNil(t, table.Modifiers)
}

func TestLoadSizeTable_KnuckleVsLarge(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Knuckle vs Large should be 75%
	mod := table.GetModifier("Knuckle", "Large")
	assert.InDelta(t, 0.75, mod, 0.01, "Knuckle vs Large should be 75%%")

	// Knuckle vs Small/Medium should be 100% (default)
	modSmall := table.GetModifier("Knuckle", "Small")
	assert.InDelta(t, 1.0, modSmall, 0.01, "Knuckle vs Small should be 100%%")

	modMedium := table.GetModifier("Knuckle", "Medium")
	assert.InDelta(t, 1.0, modMedium, 0.01, "Knuckle vs Medium should be 100%%")
}

func TestLoadSizeTable_WhipVsLarge(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Whip vs Large should be 75%
	mod := table.GetModifier("Whip", "Large")
	assert.InDelta(t, 0.75, mod, 0.01, "Whip vs Large should be 75%%")
}

func TestSizeTable_GetModifier_WeaponNotInTable(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Weapon not in table should default to 1.0 for all sizes
	mod := table.GetModifier("Dagger", "Small")
	assert.Equal(t, 1.0, mod, "Weapon not in table should default to 1.0")

	mod = table.GetModifier("Dagger", "Medium")
	assert.Equal(t, 1.0, mod)

	mod = table.GetModifier("Dagger", "Large")
	assert.Equal(t, 1.0, mod)
}

func TestSizeTable_GetModifier_InvalidSize(t *testing.T) {
	table, err := LoadSizeTable("../../test/fixtures/re/size_fix.yml")
	require.NoError(t, err)

	// Invalid size should return 1.0
	mod := table.GetModifier("Knuckle", "InvalidSize")
	assert.Equal(t, 1.0, mod)
}

func TestDatabase_LoadModifierTables(t *testing.T) {
	db := NewDatabase("re")

	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Verify element table loaded
	assert.NotNil(t, db.elementTable)
	
	// Test convenience method
	mod := db.GetElementModifier("Fire", "Water", 1)
	assert.Greater(t, mod, 0.0)
	assert.LessOrEqual(t, mod, 2.0)

	// Verify size table loaded
	assert.NotNil(t, db.sizeTable)

	// Test convenience method
	mod = db.GetSizeModifier("Knuckle", "Large")
	assert.InDelta(t, 0.75, mod, 0.01)
}

func TestDatabase_GetElementModifier_Convenience(t *testing.T) {
	db := NewDatabase("re")
	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Test various element combinations
	testCases := []struct {
		attack  string
		defense string
		level   int
		min     float64
		max     float64
	}{
		{"Fire", "Water", 1, 0.0, 1.0},     // Fire weak vs Water
		{"Water", "Fire", 1, 1.0, 2.0},     // Water strong vs Fire
		{"Neutral", "Neutral", 1, 0.9, 1.1}, // Neutral vs Neutral ~100%
		{"Holy", "Undead", 1, 1.0, 2.0},    // Holy strong vs Undead
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s_vs_%s_Lv%d", tc.attack, tc.defense, tc.level), func(t *testing.T) {
			mod := db.GetElementModifier(tc.attack, tc.defense, tc.level)
			assert.GreaterOrEqual(t, mod, tc.min, "Modifier should be >= min")
			assert.LessOrEqual(t, mod, tc.max, "Modifier should be <= max")
			t.Logf("%s vs %s Lv%d = %.2f", tc.attack, tc.defense, tc.level, mod)
		})
	}
}

func TestDatabase_GetSizeModifier_Convenience(t *testing.T) {
	db := NewDatabase("re")
	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	// Test size modifiers
	testCases := []struct {
		weapon string
		size   string
	}{
		{"Knuckle", "Small"},
		{"Knuckle", "Medium"},
		{"Knuckle", "Large"},
		{"Dagger", "Small"}, // Not in table, should default to 1.0
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s_vs_%s", tc.weapon, tc.size), func(t *testing.T) {
			mod := db.GetSizeModifier(tc.weapon, tc.size)
			assert.GreaterOrEqual(t, mod, 0.0)
			assert.LessOrEqual(t, mod, 2.0)
			t.Logf("%s vs %s = %.2f", tc.weapon, tc.size, mod)
		})
	}
}

func TestLoadElementTable_InvalidFile(t *testing.T) {
	_, err := LoadElementTable("/nonexistent/file.yml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}

func TestLoadSizeTable_InvalidFile(t *testing.T) {
	_, err := LoadSizeTable("/nonexistent/file.yml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}
```

---

## Implementation Steps

### Phase 1: Define Structures (1 hour)
1. Add `ElementTable` and `SizeTable` structs to `types.go`
2. Add fields to `Database` struct
3. Define YAML parsing structures

### Phase 2: Implement Element Table Loading (2 hours)
1. Create `modifiers.go` file
2. Implement `LoadElementTable()` function
3. Parse YAML structure (4 levels × 10 elements × 10 elements = 400 values)
4. Convert percentages to decimals (100 → 1.0)
5. Handle missing values (default to 1.0)
6. Implement `GetModifier()` method

### Phase 3: Implement Size Table Loading (1 hour)
1. Implement `LoadSizeTable()` function
2. Parse YAML structure (weapon types × 3 sizes)
3. Convert percentages to decimals
4. Handle missing values (default to 1.0)
5. Implement `GetModifier()` method

### Phase 4: Validation (1 hour)
1. Implement `Validate()` method for ElementTable
2. Check for missing elements
3. Check for missing levels
4. Report warnings (don't error)

### Phase 5: Integration (30 minutes)
1. Add loading to `Load()` method
2. Add convenience methods to Database
3. Handle errors properly

### Phase 6: Testing (3 hours)
1. Test loading element table from real fixture
2. Test known element matchups (Fire vs Water, etc.)
3. Test all 4 element levels
4. Test invalid elements/levels (return 1.0)
5. Test size table loading
6. Test known size modifiers (Knuckle vs Large = 75%)
7. Test weapons not in table (default 1.0)
8. Test invalid sizes (return 1.0)
9. Test integration with Database
10. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test loading attr_fix.yml successfully
- [ ] Test Fire vs Water modifier (weak)
- [ ] Test Water vs Fire modifier (strong)
- [ ] Test same element vs same element (very weak)
- [ ] Test all 4 element levels
- [ ] Test invalid element returns 1.0
- [ ] Test invalid level returns 1.0
- [ ] Test element table validation
- [ ] Test loading size_fix.yml successfully
- [ ] Test Knuckle vs Large = 75%
- [ ] Test Knuckle vs Small/Medium = 100%
- [ ] Test Whip vs Large = 75%
- [ ] Test weapon not in table defaults to 1.0
- [ ] Test invalid size returns 1.0
- [ ] Test Database integration (convenience methods)
- [ ] Test various element combinations
- [ ] Test missing file errors
- [ ] Achieve 90%+ code coverage

---

## Performance Requirements

- [ ] Load element table in <10ms (400 values)
- [ ] Load size table in <1ms (small file)
- [ ] Lookup time: O(1), <50ns per lookup
- [ ] Memory: ~50KB for element table, ~5KB for size table
- [ ] No locking needed (read-only after initialization)

---

## Common Pitfalls to Avoid

### 1. Not Converting Percentages
```go
// ❌ WRONG - values are 0-200 scale, not 0.0-2.0
modifier := drop.Rate  // 150, not 1.5

// ✅ CORRECT - convert to decimal
modifier := float64(drop.Rate) / 100.0  // 1.5
```

### 2. Wrong Element Level Index
```go
// ❌ WRONG - level 1 uses index 1
modifier := table.Modifiers[attack][defense][level]

// ✅ CORRECT - level 1 uses index 0
modifier := table.Modifiers[attack][defense][level-1]
```

### 3. Not Handling Missing Values
```go
// ❌ WRONG - panics if element missing
return table.Modifiers[attack][defense][level]

// ✅ CORRECT - check existence, return default
if defenseMap, exists := table.Modifiers[attack]; exists {
    if modifiers, exists := defenseMap[defense]; exists {
        return modifiers[level-1]
    }
}
return 1.0  // Default neutral
```

### 4. Not Initializing Nested Maps
```go
// ❌ WRONG - panics on nil map
table.Modifiers[attack][defense][level] = mod

// ✅ CORRECT - initialize nested maps first
if table.Modifiers[attack] == nil {
    table.Modifiers[attack] = make(map[string][]float64)
}
if table.Modifiers[attack][defense] == nil {
    table.Modifiers[attack][defense] = make([]float64, 4)
}
table.Modifiers[attack][defense][level] = mod
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] ElementTable and SizeTable structs defined
- [ ] LoadElementTable() implemented
- [ ] LoadSizeTable() implemented
- [ ] GetModifier() methods implemented
- [ ] Validation method implemented
- [ ] Integration with Database.Load()
- [ ] Convenience methods on Database
- [ ] All unit tests written and passing (20+ tests)
- [ ] Integration test with real data passes
- [ ] Test coverage ≥90%
- [ ] Known matchups verified (Fire vs Water, Knuckle vs Large)
- [ ] Invalid inputs return 1.0 (neutral)
- [ ] Code reviewed
- [ ] No linting errors
- [ ] Documentation comments added
- [ ] Performance requirements met

---

## Example Usage

```go
package main

import (
	"fmt"
	"log"
	"myproject/internal/database"
)

func main() {
	// Load database with modifier tables
	db := database.NewDatabase("re")
	if err := db.Load("~/rathena/db"); err != nil {
		log.Fatal(err)
	}

	// Example 1: Calculate elemental damage
	baseDamage := 1000.0
	attackElement := "Fire"
	defenseElement := "Earth"
	defenseLevel := 1

	elementMod := db.GetElementModifier(attackElement, defenseElement, defenseLevel)
	elementalDamage := baseDamage * elementMod

	fmt.Printf("\n=== Elemental Damage Calculation ===\n")
	fmt.Printf("Base Damage: %.0f\n", baseDamage)
	fmt.Printf("%s vs %s Lv%d: %.2fx\n", attackElement, defenseElement, defenseLevel, elementMod)
	fmt.Printf("Final Damage: %.0f\n", elementalDamage)

	// Example 2: Size modifier
	weaponType := "Knuckle"
	targetSize := "Large"

	sizeMod := db.GetSizeModifier(weaponType, targetSize)
	sizedDamage := baseDamage * sizeMod

	fmt.Printf("\n=== Size Damage Calculation ===\n")
	fmt.Printf("Base Damage: %.0f\n", baseDamage)
	fmt.Printf("%s vs %s: %.2fx\n", weaponType, targetSize, sizeMod)
	fmt.Printf("Final Damage: %.0f\n", sizedDamage)

	// Example 3: Combined modifiers
	finalDamage := baseDamage * elementMod * sizeMod

	fmt.Printf("\n=== Combined Modifiers ===\n")
	fmt.Printf("Base Damage: %.0f\n", baseDamage)
	fmt.Printf("Element Modifier: %.2fx\n", elementMod)
	fmt.Printf("Size Modifier: %.2fx\n", sizeMod)
	fmt.Printf("Total Modifier: %.2fx\n", elementMod*sizeMod)
	fmt.Printf("Final Damage: %.0f\n", finalDamage)

	// Example 4: Element matchup table
	fmt.Printf("\n=== Element Matchup Table (Level 1) ===\n")
	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind"}
	
	fmt.Printf("%-10s", "Atk\\Def")
	for _, def := range elements {
		fmt.Printf("%-10s", def)
	}
	fmt.Println()

	for _, atk := range elements {
		fmt.Printf("%-10s", atk)
		for _, def := range elements {
			mod := db.GetElementModifier(atk, def, 1)
			fmt.Printf("%-10.0f", mod*100) // Show as percentage
		}
		fmt.Println()
	}
}
```

**Sample Output:**
```
=== Elemental Damage Calculation ===
Base Damage: 1000
Fire vs Earth Lv1: 1.50x
Final Damage: 1500

=== Size Damage Calculation ===
Base Damage: 1000
Knuckle vs Large: 0.75x
Final Damage: 750

=== Combined Modifiers ===
Base Damage: 1000
Element Modifier: 1.50x
Size Modifier: 0.75x
Total Modifier: 1.12x
Final Damage: 1125

=== Element Matchup Table (Level 1) ===
Atk\Def    Neutral   Water     Earth     Fire      Wind      
Neutral    100       100       100       100       100       
Water      100       25        100       150       90        
Earth      100       100       25        90        150       
Fire       100       90        150       25        100       
Wind       100       150       90        100       25        
```

---

## Next Steps

After completing this story:
1. Verify all tests pass: `go test ./internal/database/...`
2. Verify modifiers match official rAthena values
3. Create reference tables for common matchups (documentation)
4. Move to **US-1.7: Database Error Handling** (custom error types)
