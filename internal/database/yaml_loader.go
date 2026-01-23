package database

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// YAMLMonsterDB represents the structure of rAthena's mob_db.yml file
type YAMLMonsterDB struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []Monster `yaml:"Body"`
}

// LoadMonsters loads and parses monsters from a rAthena mob_db.yml file.
// It validates each monster's data and returns an error if any validation fails.
func LoadMonsters(filepath string) ([]Monster, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read monster database: %w", err)
	}

	var db YAMLMonsterDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("failed to parse monster database: %w", err)
	}

	for i, monster := range db.Body {
		if err := validateMonster(&monster); err != nil {
			return nil, fmt.Errorf("invalid monster at index %d (ID: %d, Name: %s): %w",
				i, monster.ID, monster.Name, err)
		}
	}

	return db.Body, nil
}

// validateMonster checks if a monster has valid required fields and data values
func validateMonster(m *Monster) error {
	if m.ID == 0 {
		return fmt.Errorf("missing ID")
	}
	if m.Name == "" {
		return fmt.Errorf("missing Name")
	}

	validElements := map[string]bool{
		"Neutral": true, "Water": true, "Earth": true, "Fire": true,
		"Wind": true, "Poison": true, "Holy": true, "Dark": true,
		"Ghost": true, "Undead": true,
	}
	if m.Element != "" && !validElements[m.Element] {
		return fmt.Errorf("invalid Element: %s", m.Element)
	}

	validSizes := map[string]bool{"Small": true, "Medium": true, "Large": true}
	if m.Size != "" && !validSizes[m.Size] {
		return fmt.Errorf("invalid Size: %s", m.Size)
	}

	if m.Level < 0 {
		return fmt.Errorf("Level cannot be negative: %d", m.Level)
	}

	if m.HP < 0 {
		return fmt.Errorf("HP cannot be negative: %d", m.HP)
	}

	return nil
}
