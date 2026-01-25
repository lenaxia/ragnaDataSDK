package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// AssertDamageInRange checks if damage is within expected range with tolerance
func AssertDamageInRange(t *testing.T, actual, expected, tolerance int, msgAndArgs ...interface{}) {
	t.Helper()

	minVal := expected - tolerance
	maxVal := expected + tolerance

	if !assert.GreaterOrEqual(t, actual, minVal, msgAndArgs...) {
		t.Logf("Damage %d below minimum %d (expected %d ±%d)", actual, minVal, expected, tolerance)
	}
	if !assert.LessOrEqual(t, actual, maxVal, msgAndArgs...) {
		t.Logf("Damage %d above maximum %d (expected %d ±%d)", actual, maxVal, expected, tolerance)
	}
}

// AssertSuccessRateClose checks if success rate is within tolerance
func AssertSuccessRateClose(t *testing.T, actual, expected, tolerance float64, msgAndArgs ...interface{}) {
	t.Helper()

	assert.InDelta(t, expected, actual, tolerance, msgAndArgs...)
}

// AssertTimeToKillClose checks if time to kill is within percentage tolerance
func AssertTimeToKillClose(t *testing.T, actual, expected float64, percentTolerance float64, msgAndArgs ...interface{}) {
	t.Helper()

	tolerance := expected * (percentTolerance / 100.0)
	assert.InDelta(t, expected, actual, tolerance, msgAndArgs...)
}

// ExpectedMatchup represents expected matchup results for assertions
type ExpectedMatchup struct {
	// Damage
	PlayerDamageMin  int
	PlayerDamageMax  int
	MonsterDamageMin int
	MonsterDamageMax int
	DamageTolerance  int

	// Success
	SuccessRate          float64
	SuccessRateTolerance float64

	// Time
	TimeToKill          float64
	TimeToKillTolerance float64 // percentage (e.g., 10 = ±10%)

	// Hit rates
	HitRate           float64
	FleeRate          float64
	HitRateTolerance  float64
	FleeRateTolerance float64
}

// AssertMatchupResultClose validates a complete matchup result
// This uses map[string]interface{} to avoid circular dependency with actual MatchupResult type
func AssertMatchupResultClose(t *testing.T, result map[string]interface{}, expected *ExpectedMatchup) {
	t.Helper()

	// Extract damage stats
	playerDamage, ok := result["player_damage"].(map[string]interface{})
	if assert.True(t, ok, "player_damage should be present") {
		if expected.PlayerDamageMin > 0 {
			minDmg := int(playerDamage["min"].(float64))
			AssertDamageInRange(t, minDmg, expected.PlayerDamageMin, expected.DamageTolerance,
				"Player min damage out of range")
		}
		if expected.PlayerDamageMax > 0 {
			maxDmg := int(playerDamage["max"].(float64))
			AssertDamageInRange(t, maxDmg, expected.PlayerDamageMax, expected.DamageTolerance,
				"Player max damage out of range")
		}
	}

	monsterDamage, ok := result["monster_damage"].(map[string]interface{})
	if assert.True(t, ok, "monster_damage should be present") {
		if expected.MonsterDamageMin > 0 {
			minDmg := int(monsterDamage["min"].(float64))
			AssertDamageInRange(t, minDmg, expected.MonsterDamageMin, expected.DamageTolerance,
				"Monster min damage out of range")
		}
		if expected.MonsterDamageMax > 0 {
			maxDmg := int(monsterDamage["max"].(float64))
			AssertDamageInRange(t, maxDmg, expected.MonsterDamageMax, expected.DamageTolerance,
				"Monster max damage out of range")
		}
	}

	// Success rate
	if expected.SuccessRate > 0 {
		successRate := result["success_rate"].(float64)
		tolerance := expected.SuccessRateTolerance
		if tolerance == 0 {
			tolerance = 0.05 // Default ±5%
		}
		AssertSuccessRateClose(t, successRate, expected.SuccessRate, tolerance,
			"Success rate outside tolerance")
	}

	// Time to kill
	if expected.TimeToKill > 0 {
		timeToKill := result["time_to_kill"].(float64)
		percentTolerance := expected.TimeToKillTolerance
		if percentTolerance == 0 {
			percentTolerance = 10.0 // Default ±10%
		}
		AssertTimeToKillClose(t, timeToKill, expected.TimeToKill, percentTolerance,
			"Time to kill outside tolerance")
	}

	// Hit rates
	if expected.HitRate > 0 {
		hitRate := result["hit_rate"].(float64)
		tolerance := expected.HitRateTolerance
		if tolerance == 0 {
			tolerance = 0.05
		}
		AssertSuccessRateClose(t, hitRate, expected.HitRate, tolerance,
			"Hit rate outside tolerance")
	}

	if expected.FleeRate > 0 {
		fleeRate := result["flee_rate"].(float64)
		tolerance := expected.FleeRateTolerance
		if tolerance == 0 {
			tolerance = 0.05
		}
		AssertSuccessRateClose(t, fleeRate, expected.FleeRate, tolerance,
			"Flee rate outside tolerance")
	}
}

// AssertElementModifier checks element modifier matches expected value
func AssertElementModifier(t *testing.T, actual, expected float64, msgAndArgs ...interface{}) {
	t.Helper()

	assert.InDelta(t, expected, actual, 0.01, msgAndArgs...)
}

// AssertSizeModifier checks size modifier matches expected value
func AssertSizeModifier(t *testing.T, actual, expected float64, msgAndArgs ...interface{}) {
	t.Helper()

	assert.InDelta(t, expected, actual, 0.01, msgAndArgs...)
}

// AssertMonsterHasProperty checks if monster has expected property value
func AssertMonsterHasProperty(t *testing.T, monster map[string]interface{}, property string, expected interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	actual, exists := monster[property]
	if !assert.True(t, exists, "Property %s should exist", property) {
		return
	}

	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertItemHasProperty checks if item has expected property value
func AssertItemHasProperty(t *testing.T, item map[string]interface{}, property string, expected interface{}, msgAndArgs ...interface{}) {
	t.Helper()

	actual, exists := item[property]
	if !assert.True(t, exists, "Property %s should exist", property) {
		return
	}

	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertSearchResultsInRange checks if search results count is in expected range
func AssertSearchResultsInRange(t *testing.T, actualCount, minExpected, maxExpected int, msgAndArgs ...interface{}) {
	t.Helper()

	assert.GreaterOrEqual(t, actualCount, minExpected, msgAndArgs...)
	assert.LessOrEqual(t, actualCount, maxExpected, msgAndArgs...)
}

// AssertAllMonstersMatchFilter checks if all monsters match the filter criteria
func AssertAllMonstersMatchFilter(t *testing.T, monsters []map[string]interface{}, filterFunc func(map[string]interface{}) bool, msgAndArgs ...interface{}) {
	t.Helper()

	for i, monster := range monsters {
		if !assert.True(t, filterFunc(monster), "Monster %d (%s) should match filter",
			i, monster["name"]) {
			t.Logf("Monster details: %+v", monster)
		}
	}
}

// Common filter functions for assertions

// MonsterHasElement returns filter function for element matching
func MonsterHasElement(element string) func(map[string]interface{}) bool {
	return func(m map[string]interface{}) bool {
		return m["element"] == element
	}
}

// MonsterInLevelRange returns filter function for level range
func MonsterInLevelRange(minLevel, maxLevel int) func(map[string]interface{}) bool {
	return func(m map[string]interface{}) bool {
		level := int(m["level"].(float64))
		return level >= minLevel && level <= maxLevel
	}
}

// MonsterIsAggressive returns filter function for aggressive monsters
func MonsterIsAggressive(aggressive bool) func(map[string]interface{}) bool {
	return func(m map[string]interface{}) bool {
		return m["is_aggressive"] == aggressive
	}
}
