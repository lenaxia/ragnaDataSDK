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

// LoadItems loads items from multiple rAthena YAML files.
// Loads and merges: item_db_equip.yml, item_db_etc.yml, and optionally item_db_usable.yml.
// Returns a slice of validated items with defaults applied.
func LoadItems(dbPath string, mode string) ([]Item, error) {
	var allItems []Item

	// Files to load (in order)
	files := []struct {
		name     string
		required bool
	}{
		{"item_db_equip.yml", true},   // Weapons, armor - REQUIRED
		{"item_db_etc.yml", true},     // Materials, cards - REQUIRED
		{"item_db_usable.yml", false}, // Consumables - OPTIONAL
		{"item_db.yml", false},        // Additional items - OPTIONAL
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

		allItems = append(allItems, items...)
	}

	if len(allItems) == 0 {
		return nil, fmt.Errorf("no items loaded from %s/%s", dbPath, mode)
	}

	// Validate all items and apply defaults
	for i := range allItems {
		if err := validateItem(&allItems[i]); err != nil {
			return nil, fmt.Errorf("invalid item at index %d (ID: %d, Name: %s): %w",
				i, allItems[i].ID, allItems[i].Name, err)
		}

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

	// Verify header (if present)
	if db.Header.Type != "" && db.Header.Type != "ITEM_DB" {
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

	// Type defaults to "Etc" if not specified
	if item.Type == "" {
		item.Type = "Etc"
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
		"Cash":         true,
		"Petegg":       true, // Pet eggs (lowercase)
		"PetEgg":       true, // Pet eggs (PascalCase)
		"Petarmor":     true, // Pet armor (lowercase)
		"PetArmor":     true, // Pet armor (PascalCase)
		"ShadowGear":   true, // Shadow equipment (PascalCase)
		"Shadowgear":   true, // Shadow equipment (lowercase)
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

	// Validate weapon level (0-5, where 5 is for special/extended weapons)
	if item.WeaponLevel < 0 || item.WeaponLevel > 5 {
		return fmt.Errorf("WeaponLevel must be 0-5, got %d", item.WeaponLevel)
	}

	// Validate equip level (some servers allow extended levels up to 275)
	if item.EquipLevelMin < 0 || item.EquipLevelMin > 275 {
		return fmt.Errorf("EquipLevelMin must be 0-275, got %d", item.EquipLevelMin)
	}
	if item.EquipLevelMax > 275 {
		return fmt.Errorf("EquipLevelMax must be ≤275, got %d", item.EquipLevelMax)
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
