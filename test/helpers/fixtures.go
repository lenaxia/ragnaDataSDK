// Package helpers provides test utilities for goKoreCalcSDK
//
// This package contains:
// - Test data builders (fluent API for creating test objects)
// - Custom assertions (domain-specific test assertions)
// - Fixture loaders (helpers to load test data)
// - Mock setup helpers (convenience functions for mocks)
package helpers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// GetTestFixturePath returns the absolute path to test fixtures directory
func GetTestFixturePath() string {
	_, filename, _, _ := runtime.Caller(0)
	helpersDir := filepath.Dir(filename)
	return filepath.Join(helpersDir, "..", "fixtures")
}

// GetRathenaDBPath returns path to test rAthena database
func GetRathenaDBPath(mode string) string {
	return filepath.Join(GetTestFixturePath(), mode)
}

// ValidationData represents formula validation test data
type ValidationData struct {
	Meta struct {
		Region      string `json:"region"`
		Mode        string `json:"mode"`
		Source      string `json:"source"`
		Date        string `json:"date"`
		Description string `json:"description"`
	} `json:"meta"`

	StatCalculations    []StatTest     `json:"stat_calculations"`
	DamageCalculations  []DamageTest   `json:"damage_calculations"`
	ElementModifiers    []ElementTest  `json:"element_modifiers"`
	SizeModifiers       []SizeTest     `json:"size_modifiers"`
	HitRateCalculations []HitRateTest  `json:"hit_rate_calculations"`
	CompleteScenarios   []ScenarioTest `json:"complete_scenarios"`
}

// StatTest represents a stat calculation test case
type StatTest struct {
	TestName  string                 `json:"test_name"`
	Character map[string]interface{} `json:"character"`
	Equipment map[string]interface{} `json:"equipment"`
	Expected  map[string]interface{} `json:"expected"`
}

// DamageTest represents a damage calculation test case
type DamageTest struct {
	TestName string                 `json:"test_name"`
	Attacker map[string]interface{} `json:"attacker"`
	Defender map[string]interface{} `json:"defender"`
	Expected map[string]interface{} `json:"expected"`
}

// ElementTest represents element modifier test case
type ElementTest struct {
	AttackElement    string  `json:"attack_element"`
	DefenseElement   string  `json:"defense_element"`
	DefenseLevel     int     `json:"defense_level"`
	ExpectedModifier float64 `json:"expected_modifier"`
	Comment          string  `json:"comment"`
}

// SizeTest represents size modifier test case
type SizeTest struct {
	WeaponType       string  `json:"weapon_type"`
	TargetSize       string  `json:"target_size"`
	ExpectedModifier float64 `json:"expected_modifier"`
	Comment          string  `json:"comment"`
}

// HitRateTest represents hit rate calculation test case
type HitRateTest struct {
	TestName     string  `json:"test_name"`
	AttackerHit  int     `json:"attacker_hit"`
	DefenderFlee int     `json:"defender_flee"`
	ExpectedRate float64 `json:"expected_rate"`
	Comment      string  `json:"comment"`
}

// ScenarioTest represents complete combat scenario test case
type ScenarioTest struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	Character      map[string]interface{} `json:"character"`
	Monster        string                 `json:"monster"`
	ExpectedResult map[string]interface{} `json:"expected_result"`
}

// LoadValidationData loads formula validation data from JSON file
func LoadValidationData(t *testing.T, filename string) *ValidationData {
	t.Helper()

	path := filepath.Join(GetTestFixturePath(), "validation", filename)
	data, err := os.ReadFile(path)
	require.NoError(t, err, "Failed to read validation file: %s", path)

	var validation ValidationData
	err = json.Unmarshal(data, &validation)
	require.NoError(t, err, "Failed to parse validation JSON: %s", path)

	return &validation
}

// GetValidationTestNames returns list of all test names in validation data
func (v *ValidationData) GetValidationTestNames() []string {
	var names []string

	for _, test := range v.StatCalculations {
		names = append(names, "stat/"+test.TestName)
	}

	for _, test := range v.DamageCalculations {
		names = append(names, "damage/"+test.TestName)
	}

	for _, test := range v.CompleteScenarios {
		names = append(names, "scenario/"+test.Name)
	}

	return names
}
