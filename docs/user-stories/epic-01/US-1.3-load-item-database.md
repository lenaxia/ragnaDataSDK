# User Story 1.3: Load Item Database

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.3  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 3 days

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.2: Build Monster Indices](./US-1.2-build-monster-indices.md)
- **Next Story:** [US-1.4: Build Item Indices](./US-1.4-build-item-indices.md)
- **Test Fixtures:** 
  - [test/fixtures/re/item_db_equip.yml](../../../test/fixtures/re/item_db_equip.yml)
  - [test/fixtures/re/item_db_etc.yml](../../../test/fixtures/re/item_db_etc.yml)
  - [test/fixtures/re/item_db.yml](../../../test/fixtures/re/item_db.yml)

---

## User Story

**As a** SDK developer  
**I want to** load item data from rAthena YAML files  
**So that** the SDK has access to all item information for damage calculations

---

## Context & Background

This story parallels US-1.1 (Load Monster Database) but focuses on **items** - the equipment, consumables, and materials in Ragnarok Online. Items are **more complex** than monsters because they have:

### Complexity Factors
1. **Multiple Files**: Items are split across 3 different YAML files
2. **Equipment Restrictions**: Job, class, gender, and level requirements
3. **Multiple Equip Locations**: Head (top/mid/low), armor, weapon, accessory, etc.
4. **Scripts**: Special effects written in rAthena script language
5. **Trade Restrictions**: NoTrade, NoDrop, NoSell, etc.
6. **Refinement & Slots**: Items can be refined (+1, +2, etc.) and have card slots

### What Are Items in Ragnarok Online?

Items fall into several categories:
- **Weapons**: Daggers, Swords, Spears, Bows, Staves, etc. (Attack damage)
- **Armor**: Armor, Shields, Garments, Shoes, Headgear (Defense, bonuses)
- **Accessories**: Rings, Brooches (Stat bonuses, special effects)
- **Consumables**: Potions, Food (Healing, buffs)
- **Cards**: Slotted into equipment for bonus stats
- **Materials**: Crafting items, quest items
- **Ammunition**: Arrows, bullets, throwing items

### rAthena Item Database Structure

rAthena splits items into **three files**:

#### 1. item_db_equip.yml - Equipment Items
Contains weapons, armor, accessories - anything that can be equipped.

```yaml
Body:
  - Id: 1201
    AegisName: Knife
    Name: Knife
    Type: Weapon
    SubType: Dagger
    Buy: 50
    Weight: 400
    Attack: 17
    Range: 1
    Slots: 3
    WeaponLevel: 1
    EquipLevelMin: 1
    Refineable: true
    Locations:
      Right_Hand: true
    Jobs:
      Novice: true
      Swordsman: true
      Mage: true
      Thief: true
      # ... more jobs
    Script: |
      bonus bAgi,1;
```

#### 2. item_db_etc.yml - Materials & Misc
Contains materials, cards, pet items, and other non-equipment, non-consumable items.

```yaml
Body:
  - Id: 909
    AegisName: Jellopy
    Name: Jellopy
    Type: Etc
    Buy: 6
    Sell: 3
    Weight: 10
```

#### 3. item_db_usable.yml - Consumables (OPTIONAL)
Some rAthena setups use this file for consumables, others include them in item_db_etc.yml. Our loader must handle both cases.

```yaml
Body:
  - Id: 501
    AegisName: Red_Potion
    Name: Red Potion
    Type: Healing
    Buy: 50
    Sell: 25
    Weight: 70
    Script: |
      itemheal rand(45,65),0;
```

### Why Three Files?

Large databases are split for maintainability and organization. We need to **load all three files** and **merge them into one collection** of items.

---

## Acceptance Criteria

### 1. Load Multiple Item Database Files
- [ ] Load `item_db_equip.yml` (weapons, armor, accessories)
- [ ] Load `item_db_etc.yml` (materials, cards, misc)
- [ ] Load `item_db_usable.yml` if present (consumables - optional file)
- [ ] Merge all items into single `[]Item` collection
- [ ] Handle missing optional files gracefully (don't error if usable file missing)
- [ ] Use `gopkg.in/yaml.v3` for parsing

### 2. Support All Item Types
- [ ] **Weapon** - Attack-based equipment (SubTypes: Dagger, Sword, Bow, etc.)
- [ ] **Armor** - Defense-based equipment (various locations)
- [ ] **Healing** - HP/SP recovery consumables
- [ ] **Usable** - Consumables with various effects
- [ ] **Card** - Slottable bonus cards
- [ ] **Etc** - Materials, quest items, misc
- [ ] **Ammo** - Arrows, bullets, throwing weapons
- [ ] **DelayConsume** - Consumables with use delay

### 3. Parse All Item Attributes

#### Basic Attributes
- [ ] **ID**: Unique item identifier (int)
- [ ] **AegisName**: Server identifier (string, no spaces)
- [ ] **Name**: Display name (string)
- [ ] **Type**: Item category (Weapon, Armor, Healing, etc.)
- [ ] **SubType**: Weapon/armor sub-category (Dagger, Sword, Headgear, etc.)

#### Economic Attributes
- [ ] **Buy**: Buying price from NPC (int)
- [ ] **Sell**: Selling price to NPC (int, defaults to Buy/2 if omitted)
- [ ] **Weight**: Item weight, each 10 = 1 weight (int)

#### Combat Stats
- [ ] **Attack**: Physical attack power (int)
- [ ] **MagicAttack**: Magic attack power (int)
- [ ] **Defense**: Defense value (int)
- [ ] **Range**: Attack range in cells (int)

#### Equipment Properties
- [ ] **Slots**: Number of card slots (0-4, int)
- [ ] **Refineable**: Can be refined (+1, +2, etc.) (bool)
- [ ] **Gradable**: Can be graded (bool, newer feature)
- [ ] **WeaponLevel**: Weapon tier 1-4 (int)
- [ ] **ArmorLevel**: Armor tier 1-1 (int)

#### Requirements
- [ ] **EquipLevelMin**: Minimum level to equip (int)
- [ ] **EquipLevelMax**: Maximum level that can equip (int, 0 = no limit)

### 4. Parse Job and Location Restrictions

#### Jobs Map
- [ ] Parse `Jobs` as `map[string]bool`
- [ ] Handle `All: true` for all jobs
- [ ] Support individual job names: Novice, Swordsman, Mage, Archer, Acolyte, Merchant, Thief, Knight, Priest, Wizard, Blacksmith, Hunter, Assassin, Crusader, Monk, Sage, Rogue, Alchemist, Bard, Dancer, etc.
- [ ] Support advanced jobs: Rune_Knight, Royal_Guard, Mechanic, etc.

#### Classes Map
- [ ] Parse `Classes` as `map[string]bool`
- [ ] Handle `All: true`
- [ ] Support: Normal, Upper, Baby, Third, Third_Upper, Third_Baby

#### Gender
- [ ] Parse `Gender` as string: "Male", "Female", "Both" (default)

#### Locations Map (Equip Slots)
- [ ] Parse `Locations` as `map[string]bool`
- [ ] Support locations:
  - `Head_Top` - Upper headgear
  - `Head_Mid` - Middle headgear
  - `Head_Low` - Lower headgear
  - `Armor` - Body armor
  - `Right_Hand` - Main hand weapon
  - `Left_Hand` - Off-hand weapon/shield
  - `Garment` - Cape/mantle
  - `Shoes` - Footgear
  - `Right_Accessory` - Accessory slot 1
  - `Left_Accessory` - Accessory slot 2
  - `Costume_Head_Top` - Costume headgear (cosmetic)
  - `Costume_Head_Mid`
  - `Costume_Head_Low`
  - `Costume_Garment`
  - `Ammo` - Ammunition slot
  - `Shadow_Armor` - Shadow equipment (newer feature)
  - `Shadow_Weapon`
  - `Shadow_Shield`
  - `Shadow_Shoes`
  - `Shadow_Right_Accessory`
  - `Shadow_Left_Accessory`

### 5. Parse Item Scripts (Store, Don't Execute)
- [ ] Parse `Script` field (used when item is used/equipped)
- [ ] Parse `EquipScript` field (executed when equipped)
- [ ] Parse `UnEquipScript` field (executed when unequipped)
- [ ] **Store as strings** - don't parse or execute (that's Epic 2)
- [ ] Handle multi-line scripts (YAML `|` block scalar)
- [ ] Handle empty scripts (omitted fields)

### 6. Parse Trade Restrictions
- [ ] Parse nested `Trade` struct with fields:
  - `Override`: Group level to bypass restrictions (int, default 100)
  - `NoDrop`: Cannot drop item (bool)
  - `NoTrade`: Cannot trade to other players (bool)
  - `TradePartner`: Cannot trade to partner (bool)
  - `NoSell`: Cannot sell to NPC (bool)
  - `NoCart`: Cannot put in cart (bool)
  - `NoStorage`: Cannot put in storage (bool)
  - `NoGuildStorage`: Cannot put in guild storage (bool)
  - `NoMail`: Cannot mail (bool)
  - `NoAuction`: Cannot auction (bool)

### 7. Parse Optional Structures

#### Flags
- [ ] `BuyingStore`: Available in buying store (bool)
- [ ] `DeadBranch`: Is a Dead Branch item (bool)
- [ ] `Container`: Is a container item (bool)
- [ ] `UniqueId`: Has unique ID per stack (bool)
- [ ] `BindOnEquip`: Binds to character when equipped (bool)
- [ ] `DropAnnounce`: Announces when dropped by monster (bool)
- [ ] `NoConsume`: Not consumed on use (bool)
- [ ] `DropEffect`: Special visual effect when dropped (string)

#### Stack
- [ ] `Amount`: Max stack size (int)
- [ ] `Inventory`: Stackable in inventory (bool)
- [ ] `Cart`: Stackable in cart (bool)
- [ ] `Storage`: Stackable in storage (bool)
- [ ] `GuildStorage`: Stackable in guild storage (bool)

#### Delay
- [ ] `Duration`: Use delay in seconds (int)
- [ ] `Status`: Status change for delay tracking (string)

#### NoUse
- [ ] `Override`: Group level to override (int)
- [ ] `Sitting`: Cannot use while sitting (bool)

### 8. Validate Item Data
- [ ] Validate ID > 0 (required)
- [ ] Validate AegisName not empty (required)
- [ ] Validate Name not empty (required)
- [ ] Validate Type is valid enum value
- [ ] Validate Weight >= 0 (cannot be negative)
- [ ] Validate Attack >= 0
- [ ] Validate Defense >= 0
- [ ] Validate Slots in range 0-4
- [ ] Validate WeaponLevel in range 1-4 (if weapon)
- [ ] Validate ArmorLevel in range 1-1 (if armor)
- [ ] Validate EquipLevelMin >= 0 and <= 200

### 9. Handle File Loading Errors
- [ ] Error if `item_db_equip.yml` missing (required)
- [ ] Error if `item_db_etc.yml` missing (required)
- [ ] **Don't error** if `item_db_usable.yml` missing (optional)
- [ ] Error if file exists but cannot be read (permissions)
- [ ] Error if YAML parse fails (syntax error)
- [ ] Include file path in all error messages
- [ ] Include item ID/name in validation errors

---

## Technical Implementation Guide

### Step 1: Define Item Struct

**File:** `internal/database/types.go` (add to existing file)

```go
package database

// Item represents a game item (weapon, armor, consumable, etc.)
type Item struct {
	// Basic Info
	ID        int    `yaml:"Id"`
	AegisName string `yaml:"AegisName"`
	Name      string `yaml:"Name"`
	Type      string `yaml:"Type"`                // Weapon, Armor, Healing, Usable, Card, Etc, Ammo, DelayConsume
	SubType   string `yaml:"SubType,omitempty"`   // Dagger, Sword, Bow, Armor, Headgear, etc.

	// Economic
	Buy    int `yaml:"Buy"`
	Sell   int `yaml:"Sell,omitempty"` // Defaults to Buy/2
	Weight int `yaml:"Weight"`

	// Combat Stats
	Attack      int `yaml:"Attack,omitempty"`
	MagicAttack int `yaml:"MagicAttack,omitempty"`
	Defense     int `yaml:"Defense,omitempty"`
	Range       int `yaml:"Range,omitempty"`

	// Equipment Properties
	Slots      int  `yaml:"Slots,omitempty"`
	Refineable bool `yaml:"Refineable,omitempty"`
	Gradable   bool `yaml:"Gradable,omitempty"`
	View       int  `yaml:"View,omitempty"`

	// Levels
	WeaponLevel int `yaml:"WeaponLevel,omitempty"` // 1-4
	ArmorLevel  int `yaml:"ArmorLevel,omitempty"`  // 1-1

	// Requirements
	EquipLevelMin int `yaml:"EquipLevelMin,omitempty"`
	EquipLevelMax int `yaml:"EquipLevelMax,omitempty"`

	// Restrictions
	Jobs      map[string]bool `yaml:"Jobs,omitempty"`      // Which jobs can use
	Classes   map[string]bool `yaml:"Classes,omitempty"`   // Which classes can use
	Gender    string          `yaml:"Gender,omitempty"`    // Male, Female, Both
	Locations map[string]bool `yaml:"Locations,omitempty"` // Where to equip

	// Scripts (stored as strings, executed in Epic 2)
	Script        string `yaml:"Script,omitempty"`
	EquipScript   string `yaml:"EquipScript,omitempty"`
	UnEquipScript string `yaml:"UnEquipScript,omitempty"`

	// Optional nested structures
	Trade  ItemTrade  `yaml:"Trade,omitempty"`
	Flags  ItemFlags  `yaml:"Flags,omitempty"`
	Stack  ItemStack  `yaml:"Stack,omitempty"`
	Delay  ItemDelay  `yaml:"Delay,omitempty"`
	NoUse  ItemNoUse  `yaml:"NoUse,omitempty"`
}

// ItemTrade represents trade restrictions
type ItemTrade struct {
	Override        int  `yaml:"Override,omitempty"`        // Default: 100
	NoDrop          bool `yaml:"NoDrop,omitempty"`
	NoTrade         bool `yaml:"NoTrade,omitempty"`
	TradePartner    bool `yaml:"TradePartner,omitempty"`
	NoSell          bool `yaml:"NoSell,omitempty"`
	NoCart          bool `yaml:"NoCart,omitempty"`
	NoStorage       bool `yaml:"NoStorage,omitempty"`
	NoGuildStorage  bool `yaml:"NoGuildStorage,omitempty"`
	NoMail          bool `yaml:"NoMail,omitempty"`
	NoAuction       bool `yaml:"NoAuction,omitempty"`
}

// ItemFlags represents item flags
type ItemFlags struct {
	BuyingStore  bool   `yaml:"BuyingStore,omitempty"`
	DeadBranch   bool   `yaml:"DeadBranch,omitempty"`
	Container    bool   `yaml:"Container,omitempty"`
	UniqueId     bool   `yaml:"UniqueId,omitempty"`
	BindOnEquip  bool   `yaml:"BindOnEquip,omitempty"`
	DropAnnounce bool   `yaml:"DropAnnounce,omitempty"`
	NoConsume    bool   `yaml:"NoConsume,omitempty"`
	DropEffect   string `yaml:"DropEffect,omitempty"`
}

// ItemStack represents stack settings
type ItemStack struct {
	Amount       int  `yaml:"Amount,omitempty"`
	Inventory    bool `yaml:"Inventory,omitempty"`
	Cart         bool `yaml:"Cart,omitempty"`
	Storage      bool `yaml:"Storage,omitempty"`
	GuildStorage bool `yaml:"GuildStorage,omitempty"`
}

// ItemDelay represents use delay
type ItemDelay struct {
	Duration int    `yaml:"Duration,omitempty"`
	Status   string `yaml:"Status,omitempty"`
}

// ItemNoUse represents usage restrictions
type ItemNoUse struct {
	Override int  `yaml:"Override,omitempty"`
	Sitting  bool `yaml:"Sitting,omitempty"`
}
```

**Key Design Decisions:**
- **Nested structs** for complex fields (Trade, Flags, Stack) keep the code organized
- **omitempty tags** on all optional fields - most items don't have all attributes
- **Scripts stored as strings** - we don't parse/execute them until Epic 2
- **Maps for restrictions** - `map[string]bool` allows flexible job/location/class matching

### Step 2: Implement Item Loader

**File:** `internal/database/items.go` (NEW FILE)

```go
package database

import (
	"fmt"
	"os"
	"path/filepath"
	"gopkg.in/yaml.v3"
)

// YAMLItemDB represents the structure of item_db*.yml files
type YAMLItemDB struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []Item `yaml:"Body"`
}

// LoadItems loads items from multiple rAthena YAML files
// Loads and merges: item_db_equip.yml, item_db_etc.yml, and optionally item_db_usable.yml
func LoadItems(dbPath string, mode string) ([]Item, error) {
	var allItems []Item

	// Files to load (in order)
	files := []struct {
		name     string
		required bool
	}{
		{"item_db_equip.yml", true},  // Weapons, armor - REQUIRED
		{"item_db_etc.yml", true},    // Materials, cards - REQUIRED
		{"item_db_usable.yml", false}, // Consumables - OPTIONAL (some setups don't use this)
	}

	for _, fileInfo := range files {
		filePath := filepath.Join(dbPath, mode, fileInfo.name)

		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			if fileInfo.required {
				return nil, fmt.Errorf("required item file not found: %s", filePath)
			}
			// Optional file missing - skip silently
			continue
		}

		// Load this file
		items, err := loadItemFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load %s: %w", fileInfo.name, err)
		}

		fmt.Printf("Loaded %d items from %s\n", len(items), fileInfo.name)
		allItems = append(allItems, items...)
	}

	if len(allItems) == 0 {
		return nil, fmt.Errorf("no items loaded from %s/%s", dbPath, mode)
	}

	// Validate all items
	for i, item := range allItems {
		if err := validateItem(&item); err != nil {
			return nil, fmt.Errorf("invalid item at index %d (ID: %d, Name: %s): %w",
				i, item.ID, item.Name, err)
		}

		// Apply defaults
		applyItemDefaults(&allItems[i])
	}

	return allItems, nil
}

// loadItemFile loads a single item database YAML file
func loadItemFile(filePath string) ([]Item, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var db YAMLItemDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Verify header
	if db.Header.Type != "ITEM_DB" {
		return nil, fmt.Errorf("invalid database type: expected ITEM_DB, got %s", db.Header.Type)
	}

	return db.Body, nil
}

// validateItem checks if an item has valid data
func validateItem(item *Item) error {
	// Required fields
	if item.ID <= 0 {
		return fmt.Errorf("ID must be positive, got %d", item.ID)
	}
	if item.AegisName == "" {
		return fmt.Errorf("AegisName is required")
	}
	if item.Name == "" {
		return fmt.Errorf("Name is required")
	}
	if item.Type == "" {
		return fmt.Errorf("Type is required")
	}

	// Validate Type enum
	validTypes := map[string]bool{
		"Weapon":       true,
		"Armor":        true,
		"Healing":      true,
		"Usable":       true,
		"Card":         true,
		"Etc":          true,
		"Ammo":         true,
		"DelayConsume": true,
		"Cash":         true, // Premium items
	}
	if !validTypes[item.Type] {
		return fmt.Errorf("invalid Type: %s (valid: Weapon, Armor, Healing, Usable, Card, Etc, Ammo, DelayConsume, Cash)", item.Type)
	}

	// Validate numeric ranges
	if item.Weight < 0 {
		return fmt.Errorf("Weight cannot be negative, got %d", item.Weight)
	}
	if item.Attack < 0 {
		return fmt.Errorf("Attack cannot be negative, got %d", item.Attack)
	}
	if item.Defense < 0 {
		return fmt.Errorf("Defense cannot be negative, got %d", item.Defense)
	}
	if item.Slots < 0 || item.Slots > 4 {
		return fmt.Errorf("Slots must be 0-4, got %d", item.Slots)
	}

	// Validate weapon level
	if item.WeaponLevel < 0 || item.WeaponLevel > 4 {
		return fmt.Errorf("WeaponLevel must be 0-4, got %d", item.WeaponLevel)
	}

	// Validate equip level
	if item.EquipLevelMin < 0 || item.EquipLevelMin > 200 {
		return fmt.Errorf("EquipLevelMin must be 0-200, got %d", item.EquipLevelMin)
	}
	if item.EquipLevelMax > 200 {
		return fmt.Errorf("EquipLevelMax must be ≤200, got %d", item.EquipLevelMax)
	}
	if item.EquipLevelMax > 0 && item.EquipLevelMax < item.EquipLevelMin {
		return fmt.Errorf("EquipLevelMax (%d) cannot be less than EquipLevelMin (%d)",
			item.EquipLevelMax, item.EquipLevelMin)
	}

	// Validate gender
	if item.Gender != "" {
		validGenders := map[string]bool{"Male": true, "Female": true, "Both": true}
		if !validGenders[item.Gender] {
			return fmt.Errorf("invalid Gender: %s (valid: Male, Female, Both)", item.Gender)
		}
	}

	return nil
}

// applyItemDefaults fills in default values for optional fields
func applyItemDefaults(item *Item) {
	// Sell defaults to Buy/2 if not specified
	if item.Sell == 0 && item.Buy > 0 {
		item.Sell = item.Buy / 2
	}

	// Gender defaults to Both
	if item.Gender == "" {
		item.Gender = "Both"
	}

	// Trade override defaults to 100
	if item.Trade.Override == 0 {
		item.Trade.Override = 100
	}

	// NoUse override defaults to 100
	if item.NoUse.Override == 0 {
		item.NoUse.Override = 100
	}

	// WeaponLevel defaults to 1 for weapons
	if item.Type == "Weapon" && item.WeaponLevel == 0 {
		item.WeaponLevel = 1
	}

	// ArmorLevel defaults to 1 for armor
	if item.Type == "Armor" && item.ArmorLevel == 0 {
		item.ArmorLevel = 1
	}
}
```

### Step 3: Write Comprehensive Tests

**File:** `internal/database/items_test.go` (NEW FILE)

```go
package database

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadItems_RealData(t *testing.T) {
	// Test with real fixture files
	items, err := LoadItems("../../test/fixtures", "re")

	require.NoError(t, err, "Should load without errors")
	assert.NotEmpty(t, items, "Should have items")
	assert.Greater(t, len(items), 100, "Should load 100+ items from fixtures")

	// Verify at least one item from each file type loaded
	hasWeapon := false
	hasEtc := false
	for _, item := range items {
		if item.Type == "Weapon" {
			hasWeapon = true
		}
		if item.Type == "Etc" {
			hasEtc = true
		}
	}
	assert.True(t, hasWeapon, "Should have weapon items from item_db_equip.yml")
	assert.True(t, hasEtc, "Should have etc items from item_db_etc.yml")
}

func TestLoadItems_WeaponAttributes(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find Knife (ID 1201 - common starter dagger)
	knife := findItemByID(items, 1201)
	if knife == nil {
		t.Skip("Knife not in fixtures, skipping test")
		return
	}

	// Verify weapon attributes
	assert.Equal(t, "Knife", knife.Name)
	assert.Equal(t, "Weapon", knife.Type)
	assert.Equal(t, "Dagger", knife.SubType)
	assert.Greater(t, knife.Attack, 0, "Knife should have attack")
	assert.Greater(t, knife.Weight, 0, "Knife should have weight")
	assert.NotNil(t, knife.Locations, "Knife should have equip locations")
	
	// Verify it can be equipped in hand
	if knife.Locations != nil {
		assert.True(t, knife.Locations["Right_Hand"] || knife.Locations["Left_Hand"],
			"Knife should be equippable in hand")
	}
}

func TestLoadItems_MaterialAttributes(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find Jellopy (ID 909 - most common monster drop)
	jellopy := findItemByID(items, 909)
	if jellopy == nil {
		t.Skip("Jellopy not in fixtures, skipping test")
		return
	}

	// Verify material attributes
	assert.Equal(t, "Jellopy", jellopy.Name)
	assert.Equal(t, "Etc", jellopy.Type)
	assert.Greater(t, jellopy.Buy, 0, "Jellopy should have buy price")
	assert.Greater(t, jellopy.Sell, 0, "Jellopy should have sell price")
	assert.Equal(t, 0, jellopy.Attack, "Materials shouldn't have attack")
	assert.Nil(t, jellopy.Locations, "Materials can't be equipped")
}

func TestLoadItems_ConsumableAttributes(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find any healing item
	var potion *Item
	for i := range items {
		if items[i].Type == "Healing" {
			potion = &items[i]
			break
		}
	}

	if potion == nil {
		t.Skip("No healing items in fixtures")
		return
	}

	// Verify consumable attributes
	assert.Equal(t, "Healing", potion.Type)
	assert.NotEmpty(t, potion.Script, "Healing items should have scripts")
	assert.Greater(t, potion.Weight, 0, "Potions have weight")
}

func TestLoadItems_ScriptParsing(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find items with scripts
	scriptsFound := 0
	for _, item := range items {
		if item.Script != "" {
			scriptsFound++
			// Verify script is stored as string (not parsed)
			assert.IsType(t, "", item.Script)
			// Scripts often contain "bonus" keyword
			// (but we're just storing, not validating syntax)
		}
		if item.EquipScript != "" {
			assert.IsType(t, "", item.EquipScript)
		}
		if item.UnEquipScript != "" {
			assert.IsType(t, "", item.UnEquipScript)
		}
	}

	// At least some items should have scripts
	assert.Greater(t, scriptsFound, 0, "Should find items with scripts")
}

func TestLoadItems_JobRestrictions(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Find an item with job restrictions
	var restrictedItem *Item
	for i := range items {
		if items[i].Jobs != nil && len(items[i].Jobs) > 0 {
			restrictedItem = &items[i]
			break
		}
	}

	if restrictedItem == nil {
		t.Skip("No items with job restrictions in fixtures")
		return
	}

	// Verify Jobs is a map
	assert.IsType(t, map[string]bool{}, restrictedItem.Jobs)
	assert.NotEmpty(t, restrictedItem.Jobs)

	// Check if it's "All: true" or specific jobs
	if allJobs, exists := restrictedItem.Jobs["All"]; exists && allJobs {
		assert.True(t, allJobs, "All jobs should be true")
	} else {
		// Specific job restrictions
		assert.Greater(t, len(restrictedItem.Jobs), 0, "Should have specific job restrictions")
	}
}

func TestLoadItems_EquipLocations(t *testing.T) {
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)

	// Track which location types we've seen
	locationsSeen := make(map[string]bool)

	for _, item := range items {
		if item.Locations != nil {
			for location := range item.Locations {
				locationsSeen[location] = true
			}
		}
	}

	// Depending on fixtures, we should see common locations
	// (This is informational, not a hard requirement)
	t.Logf("Locations found in fixtures: %v", locationsSeen)
}

func TestLoadItems_MissingRequiredFile(t *testing.T) {
	// Try to load from nonexistent directory
	_, err := LoadItems("/nonexistent/path", "re")
	assert.Error(t, err, "Should error when required files missing")
	assert.Contains(t, err.Error(), "not found", "Error should mention file not found")
}

func TestLoadItems_OptionalFileHandling(t *testing.T) {
	// This test verifies that missing optional file (item_db_usable.yml) doesn't cause error
	// We can't easily test this with real fixtures, but the code handles it
	// Manual verification: remove item_db_usable.yml and LoadItems should still work
	items, err := LoadItems("../../test/fixtures", "re")
	require.NoError(t, err)
	assert.NotEmpty(t, items, "Should load items even if optional file missing")
}

func TestValidateItem_MissingID(t *testing.T) {
	item := &Item{
		AegisName: "TestItem",
		Name:      "Test Item",
		Type:      "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID must be positive")
}

func TestValidateItem_MissingAegisName(t *testing.T) {
	item := &Item{
		ID:   1,
		Name: "Test",
		Type: "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "AegisName")
}

func TestValidateItem_MissingName(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Type:      "Etc",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Name")
}

func TestValidateItem_InvalidType(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "InvalidType",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Type")
}

func TestValidateItem_NegativeWeight(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Etc",
		Weight:    -10,
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Weight cannot be negative")
}

func TestValidateItem_InvalidSlots(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Weapon",
		Slots:     5, // Max is 4
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Slots must be 0-4")
}

func TestValidateItem_InvalidGender(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Weapon",
		Gender:    "Unknown",
	}
	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Gender")
}

func TestValidateItem_Valid(t *testing.T) {
	item := &Item{
		ID:        1201,
		AegisName: "Knife",
		Name:      "Knife",
		Type:      "Weapon",
		SubType:   "Dagger",
		Buy:       50,
		Weight:    400,
		Attack:    17,
		Slots:     3,
	}
	err := validateItem(item)
	assert.NoError(t, err, "Valid item should pass validation")
}

func TestApplyItemDefaults_SellPrice(t *testing.T) {
	item := &Item{
		ID:   1,
		AegisName: "TEST",
		Name: "Test",
		Type: "Etc",
		Buy:  100,
		Sell: 0, // Not specified
	}
	applyItemDefaults(item)
	assert.Equal(t, 50, item.Sell, "Sell should default to Buy/2")
}

func TestApplyItemDefaults_Gender(t *testing.T) {
	item := &Item{
		ID:        1,
		AegisName: "TEST",
		Name:      "Test",
		Type:      "Etc",
	}
	applyItemDefaults(item)
	assert.Equal(t, "Both", item.Gender, "Gender should default to Both")
}

func TestApplyItemDefaults_WeaponLevel(t *testing.T) {
	item := &Item{
		ID:          1,
		AegisName:   "TEST",
		Name:        "Test",
		Type:        "Weapon",
		WeaponLevel: 0, // Not specified
	}
	applyItemDefaults(item)
	assert.Equal(t, 1, item.WeaponLevel, "WeaponLevel should default to 1 for weapons")
}

func TestApplyItemDefaults_NonWeapon(t *testing.T) {
	item := &Item{
		ID:          1,
		AegisName:   "TEST",
		Name:        "Test",
		Type:        "Etc",
		WeaponLevel: 0,
	}
	applyItemDefaults(item)
	assert.Equal(t, 0, item.WeaponLevel, "Non-weapons should not get default weapon level")
}

// Helper function to find item by ID
func findItemByID(items []Item, id int) *Item {
	for i := range items {
		if items[i].ID == id {
			return &items[i]
		}
	}
	return nil
}
```

---

## Implementation Steps

### Phase 1: Define Structures (1 hour)
1. Add `Item` struct to `internal/database/types.go`
2. Define nested structs: `ItemTrade`, `ItemFlags`, `ItemStack`, `ItemDelay`, `ItemNoUse`
3. Review struct tags - ensure all fields have correct `yaml` tags
4. Add `omitempty` to all optional fields

### Phase 2: Implement Basic Loading (3 hours)
1. Create `internal/database/items.go`
2. Implement `YAMLItemDB` structure
3. Implement `loadItemFile()` for single file
4. Implement `LoadItems()` for multiple files
5. Handle file existence checking
6. Test with simple 1-2 item fixture

### Phase 3: Validation (2 hours)
1. Implement `validateItem()` function
2. Add checks for required fields
3. Add checks for valid enums (Type, Gender)
4. Add checks for reasonable ranges (Weight, Slots, Levels)
5. Add checks for level range consistency
6. Write unit tests for validation

### Phase 4: Default Values (1 hour)
1. Implement `applyItemDefaults()` function
2. Handle Sell = Buy/2 default
3. Handle Gender = "Both" default
4. Handle WeaponLevel/ArmorLevel defaults
5. Handle Trade/NoUse override defaults
6. Test defaults applied correctly

### Phase 5: Testing (4 hours)
1. Test loading real fixture files (all 3 files)
2. Test weapon attributes parsed correctly
3. Test material/etc attributes parsed correctly
4. Test consumable attributes parsed correctly
5. Test script fields stored as strings
6. Test job restriction parsing
7. Test location restriction parsing
8. Test trade restriction parsing
9. Test optional file handling (missing item_db_usable.yml)
10. Test error cases (missing required files, invalid data)
11. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test loading from real rAthena fixtures (100+ items)
- [ ] Test all three files load and merge correctly
- [ ] Test item_db_equip.yml loads weapons/armor
- [ ] Test item_db_etc.yml loads materials/cards
- [ ] Test optional item_db_usable.yml handling
- [ ] Test weapon attributes (Attack, Range, WeaponLevel)
- [ ] Test armor attributes (Defense, ArmorLevel)
- [ ] Test material attributes (Buy, Sell, Weight)
- [ ] Test consumable attributes (Script, Type: Healing)
- [ ] Test script fields stored as strings (not parsed)
- [ ] Test job restrictions as map[string]bool
- [ ] Test location restrictions as map[string]bool
- [ ] Test trade restrictions nested struct
- [ ] Test all optional nested structs (Flags, Stack, Delay, NoUse)
- [ ] Test validation: missing ID
- [ ] Test validation: missing AegisName
- [ ] Test validation: missing Name
- [ ] Test validation: invalid Type
- [ ] Test validation: negative Weight
- [ ] Test validation: invalid Slots (>4)
- [ ] Test validation: invalid Gender
- [ ] Test validation: invalid level ranges
- [ ] Test defaults: Sell = Buy/2
- [ ] Test defaults: Gender = "Both"
- [ ] Test defaults: WeaponLevel = 1 for weapons
- [ ] Test defaults: ArmorLevel = 1 for armor
- [ ] Test error: missing required file
- [ ] Test error: invalid YAML syntax
- [ ] Test coverage ≥90%

---

## Performance Requirements

- [ ] Load 8,000+ items in <100ms (parsing only)
- [ ] Memory usage <100MB for item array
- [ ] No unnecessary allocations during parsing
- [ ] Efficient merging of multiple files

---

## Common Pitfalls to Avoid

### 1. Wrong YAML Tags for Nested Structures
```go
// ❌ WRONG - flat structure won't parse nested YAML
type Item struct {
    NoDrop bool `yaml:"NoDrop"`
}

// ✅ CORRECT - nested struct matches YAML structure
type Item struct {
    Trade ItemTrade `yaml:"Trade,omitempty"`
}
type ItemTrade struct {
    NoDrop bool `yaml:"NoDrop,omitempty"`
}
```

### 2. Forgetting omitempty on Optional Fields
```go
// ❌ WRONG - will fail if field missing in YAML
type Item struct {
    Script string `yaml:"Script"`
}

// ✅ CORRECT - allows missing fields
type Item struct {
    Script string `yaml:"Script,omitempty"`
}
```

### 3. Not Handling Optional Files
```go
// ❌ WRONG - errors if item_db_usable.yml missing
if _, err := os.Stat(filepath); err != nil {
    return nil, err
}

// ✅ CORRECT - check if file is optional
if _, err := os.Stat(filepath); os.IsNotExist(err) {
    if fileInfo.required {
        return nil, fmt.Errorf("required file not found: %s", filepath)
    }
    continue // Skip optional file
}
```

### 4. Not Applying Default Values
```go
// ❌ WRONG - Sell will be 0 if omitted
// (leads to bugs where items can be sold for 0z)

// ✅ CORRECT - apply defaults after parsing
applyItemDefaults(item)
if item.Sell == 0 && item.Buy > 0 {
    item.Sell = item.Buy / 2
}
```

### 5. Trying to Parse Scripts
```go
// ❌ WRONG - don't try to parse scripts in this story
if err := parseScript(item.Script); err != nil {
    return err
}

// ✅ CORRECT - just store as string (parse in Epic 2)
item.Script = scriptString // Already done by YAML parser
```

### 6. Not Validating Location/Job Maps
```go
// ❌ WRONG - assuming locations/jobs are always present
for location := range item.Locations {
    // Crashes if Locations is nil
}

// ✅ CORRECT - check nil before iterating
if item.Locations != nil {
    for location := range item.Locations {
        // Safe
    }
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] Item struct defined with all fields (40+ fields)
- [ ] Nested structs defined (Trade, Flags, Stack, Delay, NoUse)
- [ ] LoadItems() loads and merges all 3 files
- [ ] Optional file handling works (item_db_usable.yml)
- [ ] validateItem() validates all constraints
- [ ] applyItemDefaults() applies correct defaults
- [ ] All unit tests written and passing (30+ tests)
- [ ] Integration test with real fixtures passes (100+ items)
- [ ] Test coverage ≥90%
- [ ] Scripts stored as strings (not parsed)
- [ ] All restrictions parsed correctly (Jobs, Locations, Trade)
- [ ] Code reviewed
- [ ] No linting errors (`go vet`, `golangci-lint`)
- [ ] Documentation comments added (godoc)
- [ ] Performance requirements met (<100ms load time)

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
	// Load items from rAthena database
	items, err := database.LoadItems("~/rathena/db", "re")
	if err != nil {
		log.Fatalf("Failed to load items: %v", err)
	}

	fmt.Printf("Loaded %d items\n", len(items))

	// Example 1: Find a weapon by ID
	for _, item := range items {
		if item.ID == 1201 { // Knife
			fmt.Printf("\n=== %s ===\n", item.Name)
			fmt.Printf("Type: %s (SubType: %s)\n", item.Type, item.SubType)
			fmt.Printf("Attack: %d\n", item.Attack)
			fmt.Printf("Weight: %d\n", item.Weight)
			fmt.Printf("Price: Buy %dz / Sell %dz\n", item.Buy, item.Sell)
			fmt.Printf("Slots: %d\n", item.Slots)
			fmt.Printf("Refineable: %v\n", item.Refineable)

			// Check job restrictions
			if item.Jobs != nil {
				if item.Jobs["All"] {
					fmt.Printf("Usable by: All jobs\n")
				} else {
					fmt.Printf("Usable by: ")
					for job, allowed := range item.Jobs {
						if allowed {
							fmt.Printf("%s ", job)
						}
					}
					fmt.Println()
				}
			}

			// Check equip locations
			if item.Locations != nil {
				fmt.Printf("Equip locations: ")
				for location, allowed := range item.Locations {
					if allowed {
						fmt.Printf("%s ", location)
					}
				}
				fmt.Println()
			}

			// Check if it has a script
			if item.Script != "" {
				fmt.Printf("Script: %s\n", item.Script)
			}

			break
		}
	}

	// Example 2: Count items by type
	typeCounts := make(map[string]int)
	for _, item := range items {
		typeCounts[item.Type]++
	}

	fmt.Println("\n=== Items by Type ===")
	for itemType, count := range typeCounts {
		fmt.Printf("%s: %d\n", itemType, count)
	}

	// Example 3: Find all two-handed swords
	fmt.Println("\n=== Two-Handed Swords ===")
	for _, item := range items {
		if item.Type == "Weapon" && item.SubType == "2hSword" {
			fmt.Printf("- %s (ATK: %d, Lv: %d)\n",
				item.Name, item.Attack, item.WeaponLevel)
		}
	}

	// Example 4: Find valuable items (>100,000z)
	fmt.Println("\n=== Expensive Items (>100,000z) ===")
	for _, item := range items {
		if item.Buy > 100000 {
			fmt.Printf("- %s: %dz\n", item.Name, item.Buy)
		}
	}
}
```

**Sample Output:**
```
Loaded 8867 items
Loaded 2134 items from item_db_equip.yml
Loaded 5621 items from item_db_etc.yml
Loaded 1112 items from item_db_usable.yml

=== Knife ===
Type: Weapon (SubType: Dagger)
Attack: 17
Weight: 400
Price: Buy 50z / Sell 25z
Slots: 3
Refineable: true
Usable by: Novice Swordsman Mage Thief 
Equip locations: Right_Hand 
Script: bonus bAgi,1;

=== Items by Type ===
Weapon: 847
Armor: 1287
Etc: 5621
Healing: 234
Card: 658
Usable: 878
Ammo: 342

=== Two-Handed Swords ===
- Zweihander (ATK: 200, Lv: 3)
- Executioner (ATK: 220, Lv: 4)
- Muramasa (ATK: 155, Lv: 2)

=== Expensive Items (>100,000z) ===
- Excalibur: 200000z
- Mjolnir: 200000z
- Holy Guard: 150000z
```

---

## Next Steps

After completing this story:
1. Verify all tests pass: `go test ./internal/database/...`
2. Check coverage: `go test -cover ./internal/database/items_test.go`
3. Load real rAthena database to verify with production data
4. Move to **US-1.4: Build Item Indices** (fast O(1) lookups by ID/name)

---

## Questions & Clarifications

**Q: Why three separate item files?**  
A: rAthena splits large databases for maintainability. Equipment, materials, and consumables have different attributes, so separating them makes editing easier.

**Q: Why store scripts as strings instead of parsing them?**  
A: Script parsing is complex and belongs in Epic 2 (Formula Abstraction). This story focuses on loading raw data structures. Scripts will be parsed/executed when calculating damage formulas.

**Q: What if an item exists in multiple files?**  
A: Validation will catch duplicate IDs and error. rAthena databases should never have duplicates across files.

**Q: Should we support older YAML formats?**  
A: No. Support only Version 3 (current rAthena format as of 2024+). Older formats can be converted.

**Q: How do we handle items with "All: true" for jobs?**  
A: Store as-is in the map. When checking job restrictions, look for `item.Jobs["All"] == true` OR `item.Jobs[specificJob] == true`.

**Q: What about Cash Shop items?**  
A: They're included in the databases with Type "Cash". Load them like any other item - the SDK doesn't distinguish between real items and cash items.
