package database

import (
	"fmt"
	"os"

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
	Level   int            `yaml:"Level"`
	Neutral map[string]int `yaml:"Neutral,omitempty"`
	Water   map[string]int `yaml:"Water,omitempty"`
	Earth   map[string]int `yaml:"Earth,omitempty"`
	Fire    map[string]int `yaml:"Fire,omitempty"`
	Wind    map[string]int `yaml:"Wind,omitempty"`
	Poison  map[string]int `yaml:"Poison,omitempty"`
	Holy    map[string]int `yaml:"Holy,omitempty"`
	Dark    map[string]int `yaml:"Dark,omitempty"`
	Ghost   map[string]int `yaml:"Ghost,omitempty"`
	Undead  map[string]int `yaml:"Undead,omitempty"`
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

	if db.Header.Type != "ATTRIBUTE_DB" {
		return nil, fmt.Errorf("invalid attribute database type: %s", db.Header.Type)
	}

	table := &ElementTable{
		Modifiers: make(map[string]map[string][]float64),
	}

	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"}

	for _, attackElem := range elements {
		table.Modifiers[attackElem] = make(map[string][]float64)
		for _, defenseElem := range elements {
			table.Modifiers[attackElem][defenseElem] = make([]float64, 4)
			for i := 0; i < 4; i++ {
				table.Modifiers[attackElem][defenseElem][i] = 1.0
			}
		}
	}

	for _, levelData := range db.Body {
		if levelData.Level < 1 || levelData.Level > 4 {
			return nil, fmt.Errorf("invalid element level: %d (must be 1-4)", levelData.Level)
		}

		levelIndex := levelData.Level - 1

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
				continue
			}

			for defenseElem, modifier := range defenseMap {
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

	if db.Header.Type != "SIZE_FIX_DB" {
		return nil, fmt.Errorf("invalid size fix database type: %s", db.Header.Type)
	}

	table := &SizeTable{
		Modifiers: make(map[string]map[string]float64),
	}

	for _, sizeFix := range db.Body {
		weaponType := sizeFix.Weapon

		table.Modifiers[weaponType] = make(map[string]float64)

		small := sizeFix.Small
		if small == 0 {
			small = 100
		}
		medium := sizeFix.Medium
		if medium == 0 {
			medium = 100
		}
		large := sizeFix.Large
		if large == 0 {
			large = 100
		}

		table.Modifiers[weaponType]["Small"] = float64(small) / 100.0
		table.Modifiers[weaponType]["Medium"] = float64(medium) / 100.0
		table.Modifiers[weaponType]["Large"] = float64(large) / 100.0
	}

	return table, nil
}

// GetModifier returns the element damage modifier
// Returns 1.0 (neutral) if element or level is invalid
func (et *ElementTable) GetModifier(attackElement, defenseElement string, defenseLevel int) float64 {
	if defenseLevel < 1 || defenseLevel > 4 {
		return 1.0
	}

	defenseMap, exists := et.Modifiers[attackElement]
	if !exists {
		return 1.0
	}

	modifiers, exists := defenseMap[defenseElement]
	if !exists {
		return 1.0
	}

	return modifiers[defenseLevel-1]
}

// GetModifier returns the size damage modifier
// Returns 1.0 (neutral) if weapon type or size is invalid/not found
func (st *SizeTable) GetModifier(weaponType, targetSize string) float64 {
	sizeMap, exists := st.Modifiers[weaponType]
	if !exists {
		return 1.0
	}

	modifier, exists := sizeMap[targetSize]
	if !exists {
		return 1.0
	}

	return modifier
}

// Validate checks if the element table is complete
func (et *ElementTable) Validate() []string {
	warnings := make([]string, 0)
	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"}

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

			if len(et.Modifiers[attackElem][defenseElem]) != 4 {
				warnings = append(warnings, fmt.Sprintf("Element %s vs %s has %d levels (expected 4)",
					attackElem, defenseElem, len(et.Modifiers[attackElem][defenseElem])))
			}
		}
	}

	return warnings
}
