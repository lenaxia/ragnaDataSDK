package helpers

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lenaxia/goKoreCalcSDK/test/mocks"
	"gopkg.in/yaml.v3"
)

// LoadJSONFixture loads a JSON fixture file
func LoadJSONFixture(path string, target interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read fixture file %s: %w", path, err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("failed to parse JSON fixture %s: %w", path, err)
	}

	return nil
}

// LoadYAMLFixture loads a YAML fixture file
func LoadYAMLFixture(path string, target interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read fixture file %s: %w", path, err)
	}

	if err := yaml.Unmarshal(data, target); err != nil {
		return fmt.Errorf("failed to parse YAML fixture %s: %w", path, err)
	}

	return nil
}

// ValidationFormulas represents the structure of iro_formulas.json
type ValidationFormulas struct {
	Meta struct {
		Region      string `json:"region"`
		Mode        string `json:"mode"`
		Source      string `json:"source"`
		Date        string `json:"date"`
		Description string `json:"description"`
	} `json:"meta"`
	StatCalculations    []StatCalculationTest    `json:"stat_calculations"`
	DamageCalculations  []DamageCalculationTest  `json:"damage_calculations"`
	ElementModifiers    []ElementModifierTest    `json:"element_modifiers"`
	SizeModifiers       []SizeModifierTest       `json:"size_modifiers"`
	HitRateCalculations []HitRateCalculationTest `json:"hit_rate_calculations"`
	CompleteScenarios   []CompleteScenarioTest   `json:"complete_scenarios"`
}

// StatCalculationTest represents a stat calculation test case
type StatCalculationTest struct {
	TestName  string `json:"test_name"`
	Character struct {
		BaseLevel int `json:"base_level"`
		STR       int `json:"str"`
	} `json:"character"`
	Equipment map[string]string `json:"equipment,omitempty"`
	Expected  struct {
		BaseATK   int    `json:"base_atk"`
		WeaponATK int    `json:"weapon_atk,omitempty"`
		TotalATK  int    `json:"total_atk,omitempty"`
		Comment   string `json:"comment"`
	} `json:"expected"`
}

// DamageCalculationTest represents a damage calculation test case
type DamageCalculationTest struct {
	TestName string `json:"test_name"`
	Attacker struct {
		BaseLevel     int    `json:"base_level"`
		STR           int    `json:"str"`
		DEX           int    `json:"dex"`
		ATK           int    `json:"atk"`
		WeaponType    string `json:"weapon_type"`
		WeaponElement string `json:"weapon_element,omitempty"`
	} `json:"attacker"`
	Defender struct {
		MonsterName  string `json:"monster_name"`
		MonsterID    int    `json:"monster_id"`
		Level        int    `json:"level"`
		DEF          int    `json:"def"`
		VIT          int    `json:"vit"`
		HP           int    `json:"hp"`
		Size         string `json:"size"`
		Element      string `json:"element"`
		ElementLevel int    `json:"element_level"`
		Race         string `json:"race,omitempty"`
	} `json:"defender"`
	Expected struct {
		DamageMin  int     `json:"damage_min"`
		DamageMax  int     `json:"damage_max"`
		DamageAvg  float64 `json:"damage_avg"`
		HitsToKill int     `json:"hits_to_kill"`
		Tolerance  int     `json:"tolerance"`
		Comment    string  `json:"comment"`
	} `json:"expected"`
}

// ElementModifierTest represents an element modifier test case
type ElementModifierTest struct {
	AttackElement    string  `json:"attack_element"`
	DefenseElement   string  `json:"defense_element"`
	DefenseLevel     int     `json:"defense_level"`
	ExpectedModifier float64 `json:"expected_modifier"`
	Comment          string  `json:"comment"`
}

// SizeModifierTest represents a size modifier test case
type SizeModifierTest struct {
	WeaponType       string  `json:"weapon_type"`
	TargetSize       string  `json:"target_size"`
	ExpectedModifier float64 `json:"expected_modifier"`
	Comment          string  `json:"comment"`
}

// HitRateCalculationTest represents a hit rate test case
type HitRateCalculationTest struct {
	TestName     string  `json:"test_name"`
	AttackerHit  int     `json:"attacker_hit"`
	DefenderFlee int     `json:"defender_flee"`
	ExpectedRate float64 `json:"expected_rate"`
	Comment      string  `json:"comment"`
}

// CompleteScenarioTest represents a complete combat scenario test
type CompleteScenarioTest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Character   struct {
		BaseLevel int    `json:"base_level"`
		JobLevel  int    `json:"job_level"`
		JobClass  string `json:"job_class"`
		STR       int    `json:"str"`
		AGI       int    `json:"agi"`
		VIT       int    `json:"vit"`
		INT       int    `json:"int"`
		DEX       int    `json:"dex"`
		LUK       int    `json:"luk"`
		CurrentHP int    `json:"current_hp"`
		MaxHP     int    `json:"max_hp"`
		Weapon    string `json:"weapon"`
		Armor     string `json:"armor,omitempty"`
	} `json:"character"`
	Monster        string `json:"monster"`
	ExpectedResult struct {
		SuccessRateMin   float64 `json:"success_rate_min,omitempty"`
		SuccessRateMax   float64 `json:"success_rate_max,omitempty"`
		TimeToKillMin    float64 `json:"time_to_kill_min,omitempty"`
		TimeToKillMax    float64 `json:"time_to_kill_max,omitempty"`
		HitsToKill       int     `json:"hits_to_kill,omitempty"`
		PlayerDamageMin  int     `json:"player_damage_min,omitempty"`
		PlayerDamageAvg  int     `json:"player_damage_avg,omitempty"`
		MonsterDamageMin int     `json:"monster_damage_min,omitempty"`
		MonsterDamageMax int     `json:"monster_damage_max,omitempty"`
		HitRateMin       float64 `json:"hit_rate_min,omitempty"`
		FleeRateMin      float64 `json:"flee_rate_min,omitempty"`
		TolerancePercent int     `json:"tolerance_percent"`
		Comment          string  `json:"comment"`
	} `json:"expected_result"`
}

// LoadValidationFormulas loads the validation formulas fixture
func LoadValidationFormulas() (*ValidationFormulas, error) {
	// Try multiple possible paths to handle different working directories
	possiblePaths := []string{
		filepath.Join("test", "fixtures", "validation", "iro_formulas.json"),
		filepath.Join("fixtures", "validation", "iro_formulas.json"),
		filepath.Join("..", "test", "fixtures", "validation", "iro_formulas.json"),
	}

	var formulas ValidationFormulas
	var lastErr error

	for _, path := range possiblePaths {
		if err := LoadJSONFixture(path, &formulas); err == nil {
			return &formulas, nil
		} else {
			lastErr = err
		}
	}

	return nil, fmt.Errorf("could not find validation formulas in any of the expected locations: %w", lastErr)
}

// LoadMockDatabase loads test data into a mock database
func LoadMockDatabase(fixtureType string) (*mocks.MockDatabaseLoader, error) {
	mockDB := mocks.NewMockDatabaseLoader()

	// Set default tables
	mockDB.SetElementTable(mocks.NewDefaultElementTable())
	mockDB.SetSizeTable(mocks.NewDefaultSizeTable())

	switch fixtureType {
	case "minimal":
		// Load minimal fixtures for unit tests
		return loadMinimalFixtures(mockDB)
	case "rathena":
		// Load full rAthena database for integration tests
		return loadRathenaFixtures(mockDB)
	case "empty":
		// Return empty database
		return mockDB, nil
	default:
		return nil, fmt.Errorf("unknown fixture type: %s", fixtureType)
	}
}

// loadMinimalFixtures loads minimal test fixtures
func loadMinimalFixtures(mockDB *mocks.MockDatabaseLoader) (*mocks.MockDatabaseLoader, error) {
	// Load monster fixtures
	var monsterData struct {
		Monsters []struct {
			ID        int    `yaml:"Id"`
			AegisName string `yaml:"AegisName"`
			Name      string `yaml:"Name"`
			Level     int    `yaml:"Level"`
			Hp        int    `yaml:"Hp"`
			BaseExp   int    `yaml:"BaseExp"`
			JobExp    int    `yaml:"JobExp"`
			Attack    []int  `yaml:"Attack"`
			Def       int    `yaml:"Def"`
			Mdef      int    `yaml:"Mdef"`
			Stats     struct {
				Str int `yaml:"Str"`
				Agi int `yaml:"Agi"`
				Vit int `yaml:"Vit"`
				Int int `yaml:"Int"`
				Dex int `yaml:"Dex"`
				Luk int `yaml:"Luk"`
			} `yaml:"Stats"`
			Race         string `yaml:"Race"`
			Element      string `yaml:"Element"`
			ElementLevel int    `yaml:"ElementLevel"`
			Size         string `yaml:"Size"`
			Modes        struct {
				CanMove   bool `yaml:"CanMove"`
				CanAttack bool `yaml:"CanAttack"`
			} `yaml:"Modes"`
		} `yaml:"Body"`
	}

	monsterPath := filepath.Join("test", "fixtures", "minimal", "monster_fixtures.yml")
	if err := LoadYAMLFixture(monsterPath, &monsterData); err != nil {
		return nil, fmt.Errorf("failed to load monster fixtures: %w", err)
	}

	// Convert to mock monsters
	for _, m := range monsterData.Monsters {
		monster := &mocks.Monster{
			ID:           m.ID,
			AegisName:    m.AegisName,
			Name:         m.Name,
			Level:        m.Level,
			HP:           m.Hp,
			BaseExp:      m.BaseExp,
			JobExp:       m.JobExp,
			DEF:          m.Def,
			MDEF:         m.Mdef,
			STR:          m.Stats.Str,
			AGI:          m.Stats.Agi,
			VIT:          m.Stats.Vit,
			INT:          m.Stats.Int,
			DEX:          m.Stats.Dex,
			LUK:          m.Stats.Luk,
			Race:         m.Race,
			Element:      m.Element,
			ElementLevel: m.ElementLevel,
			Size:         m.Size,
		}

		if len(m.Attack) >= 2 {
			monster.ATK1 = m.Attack[0]
			monster.ATK2 = m.Attack[1]
		}

		var modes []string
		if m.Modes.CanMove {
			modes = append(modes, "CanMove")
		}
		if m.Modes.CanAttack {
			modes = append(modes, "CanAttack")
		}
		monster.Modes = modes

		mockDB.AddMonster(monster)
	}

	// Load item fixtures
	var itemData struct {
		Items []struct {
			ID        int    `yaml:"Id"`
			AegisName string `yaml:"AegisName"`
			Name      string `yaml:"Name"`
			Type      string `yaml:"Type"`
			SubType   string `yaml:"SubType,omitempty"`
			Buy       int    `yaml:"Buy"`
			Sell      int    `yaml:"Sell,omitempty"`
			Weight    int    `yaml:"Weight"`
			Attack    int    `yaml:"Attack,omitempty"`
			Defense   int    `yaml:"Defense,omitempty"`
			Range     int    `yaml:"Range,omitempty"`
			Slots     int    `yaml:"Slots,omitempty"`
			Jobs      struct {
				All bool `yaml:"All,omitempty"`
			} `yaml:"Jobs,omitempty"`
			Locations map[string]bool `yaml:"Locations,omitempty"`
			Script    string          `yaml:"Script,omitempty"`
		} `yaml:"Body"`
	}

	itemPath := filepath.Join("test", "fixtures", "minimal", "item_fixtures.yml")
	if err := LoadYAMLFixture(itemPath, &itemData); err != nil {
		return nil, fmt.Errorf("failed to load item fixtures: %w", err)
	}

	// Convert to mock items
	for _, i := range itemData.Items {
		item := &mocks.Item{
			ID:        i.ID,
			AegisName: i.AegisName,
			Name:      i.Name,
			Type:      i.Type,
			SubType:   i.SubType,
			Buy:       i.Buy,
			Sell:      i.Sell,
			Weight:    i.Weight,
			Attack:    i.Attack,
			Defense:   i.Defense,
			Range:     i.Range,
			Slots:     i.Slots,
			Script:    i.Script,
			Jobs:      make(map[string]bool),
			Locations: i.Locations,
		}

		if i.Jobs.All {
			item.Jobs["All"] = true
		}

		mockDB.AddItem(item)
	}

	return mockDB, nil
}

// loadRathenaFixtures loads full rAthena database fixtures
func loadRathenaFixtures(mockDB *mocks.MockDatabaseLoader) (*mocks.MockDatabaseLoader, error) {
	// TODO: Implement full rAthena database loading
	// This would parse the full rAthena YAML files in test/fixtures/re/
	// For now, fall back to minimal fixtures
	return loadMinimalFixtures(mockDB)
}

// GetFixturePath returns the absolute path to a fixture file
func GetFixturePath(relativePath string) string {
	return filepath.Join("test", "fixtures", relativePath)
}
