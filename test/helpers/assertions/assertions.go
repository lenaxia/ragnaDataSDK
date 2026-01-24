package assertions

import (
	"fmt"
	"math"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/test/mocks"
)

// DamageAssertion provides custom assertions for damage calculations
type DamageAssertion struct {
	t *testing.T
}

// NewDamageAssertion creates a new damage assertion helper
func NewDamageAssertion(t *testing.T) *DamageAssertion {
	return &DamageAssertion{t: t}
}

// InRange asserts that damage is within expected range
func (a *DamageAssertion) InRange(actual, minVal, maxVal int, msgAndArgs ...interface{}) bool {
	if actual >= minVal && actual <= maxVal {
		return true
	}

	msg := fmt.Sprintf("Damage %d not in expected range [%d, %d]", actual, minVal, maxVal)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// WithinTolerance asserts damage is within tolerance percentage
func (a *DamageAssertion) WithinTolerance(actual, expected int, tolerancePercent float64, msgAndArgs ...interface{}) bool {
	tolerance := float64(expected) * (tolerancePercent / 100.0)
	minVal := int(float64(expected) - tolerance)
	maxVal := int(float64(expected) + tolerance)

	if actual >= minVal && actual <= maxVal {
		return true
	}

	msg := fmt.Sprintf("Damage %d not within %.1f%% of expected %d (range: [%d, %d])",
		actual, tolerancePercent, expected, minVal, maxVal)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// RangeEquals asserts damage range matches expected values
func (a *DamageAssertion) RangeEquals(actual mocks.DamageRange, expectedMin, expectedMax int, msgAndArgs ...interface{}) bool {
	if actual.Min == expectedMin && actual.Max == expectedMax {
		return true
	}

	msg := fmt.Sprintf("Damage range [%d, %d] does not match expected [%d, %d]",
		actual.Min, actual.Max, expectedMin, expectedMax)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// AverageWithinTolerance asserts average damage is within tolerance
func (a *DamageAssertion) AverageWithinTolerance(actual mocks.DamageRange, expectedAvg, tolerancePercent float64, msgAndArgs ...interface{}) bool {
	tolerance := expectedAvg * (tolerancePercent / 100.0)
	minVal := expectedAvg - tolerance
	maxVal := expectedAvg + tolerance

	if actual.Average >= minVal && actual.Average <= maxVal {
		return true
	}

	msg := fmt.Sprintf("Average damage %.2f not within %.1f%% of expected %.2f (range: [%.2f, %.2f])",
		actual.Average, tolerancePercent, expectedAvg, minVal, maxVal)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// StatAssertion provides custom assertions for stat calculations
type StatAssertion struct {
	t *testing.T
}

// NewStatAssertion creates a new stat assertion helper
func NewStatAssertion(t *testing.T) *StatAssertion {
	return &StatAssertion{t: t}
}

// Equals asserts a stat equals expected value
func (a *StatAssertion) Equals(actual, expected int, statName string, msgAndArgs ...interface{}) bool {
	if actual == expected {
		return true
	}

	msg := fmt.Sprintf("%s: expected %d, got %d", statName, expected, actual)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// WithinRange asserts a stat is within expected range
func (a *StatAssertion) WithinRange(actual, minVal, maxVal int, statName string, msgAndArgs ...interface{}) bool {
	if actual >= minVal && actual <= maxVal {
		return true
	}

	msg := fmt.Sprintf("%s: %d not in expected range [%d, %d]", statName, actual, minVal, maxVal)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// GreaterThan asserts a stat is greater than a value
func (a *StatAssertion) GreaterThan(actual, threshold int, statName string, msgAndArgs ...interface{}) bool {
	if actual > threshold {
		return true
	}

	msg := fmt.Sprintf("%s: %d not greater than %d", statName, actual, threshold)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// LessThan asserts a stat is less than a value
func (a *StatAssertion) LessThan(actual, threshold int, statName string, msgAndArgs ...interface{}) bool {
	if actual < threshold {
		return true
	}

	msg := fmt.Sprintf("%s: %d not less than %d", statName, actual, threshold)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// RateAssertion provides custom assertions for rates (hit, crit, flee, etc.)
type RateAssertion struct {
	t *testing.T
}

// NewRateAssertion creates a new rate assertion helper
func NewRateAssertion(t *testing.T) *RateAssertion {
	return &RateAssertion{t: t}
}

// InRange asserts rate is within expected range (0.0 to 1.0)
func (a *RateAssertion) InRange(actual, minVal, maxVal float64, rateName string, msgAndArgs ...interface{}) bool {
	if actual >= minVal && actual <= maxVal {
		return true
	}

	msg := fmt.Sprintf("%s rate %.4f not in expected range [%.4f, %.4f] (%.1f%% to %.1f%%)",
		rateName, actual, minVal, maxVal, minVal*100, maxVal*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// Approximately asserts rate is approximately equal (within small epsilon)
func (a *RateAssertion) Approximately(actual, expected float64, rateName string, msgAndArgs ...interface{}) bool {
	epsilon := 0.01 // 1% tolerance
	if math.Abs(actual-expected) <= epsilon {
		return true
	}

	msg := fmt.Sprintf("%s rate %.4f not approximately %.4f (difference: %.4f, %.1f%%)",
		rateName, actual, expected, math.Abs(actual-expected), math.Abs(actual-expected)*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// GreaterThan asserts rate is greater than threshold
func (a *RateAssertion) GreaterThan(actual, threshold float64, rateName string, msgAndArgs ...interface{}) bool {
	if actual > threshold {
		return true
	}

	msg := fmt.Sprintf("%s rate %.4f (%.1f%%) not greater than %.4f (%.1f%%)",
		rateName, actual, actual*100, threshold, threshold*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// LessThan asserts rate is less than threshold
func (a *RateAssertion) LessThan(actual, threshold float64, rateName string, msgAndArgs ...interface{}) bool {
	if actual < threshold {
		return true
	}

	msg := fmt.Sprintf("%s rate %.4f (%.1f%%) not less than %.4f (%.1f%%)",
		rateName, actual, actual*100, threshold, threshold*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// MatchupAssertion provides assertions for matchup results
type MatchupAssertion struct {
	t *testing.T
}

// NewMatchupAssertion creates a new matchup assertion helper
func NewMatchupAssertion(t *testing.T) *MatchupAssertion {
	return &MatchupAssertion{t: t}
}

// Favorable asserts matchup is favorable (success rate > 0.7)
func (a *MatchupAssertion) Favorable(result *mocks.MatchupResult, msgAndArgs ...interface{}) bool {
	if result.SuccessRate > 0.7 {
		return true
	}

	msg := fmt.Sprintf("Matchup not favorable: success rate %.2f%% <= 70%%", result.SuccessRate*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// Unfavorable asserts matchup is unfavorable (success rate < 0.3)
func (a *MatchupAssertion) Unfavorable(result *mocks.MatchupResult, msgAndArgs ...interface{}) bool {
	if result.SuccessRate < 0.3 {
		return true
	}

	msg := fmt.Sprintf("Matchup not unfavorable: success rate %.2f%% >= 30%%", result.SuccessRate*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// SuccessRateInRange asserts success rate is within expected range
func (a *MatchupAssertion) SuccessRateInRange(result *mocks.MatchupResult, minVal, maxVal float64, msgAndArgs ...interface{}) bool {
	if result.SuccessRate >= minVal && result.SuccessRate <= maxVal {
		return true
	}

	msg := fmt.Sprintf("Success rate %.2f%% not in expected range [%.2f%%, %.2f%%]",
		result.SuccessRate*100, minVal*100, maxVal*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// TimeToKillLessThan asserts time to kill is less than threshold
func (a *MatchupAssertion) TimeToKillLessThan(result *mocks.MatchupResult, threshold float64, msgAndArgs ...interface{}) bool {
	if result.TimeToKill < threshold {
		return true
	}

	msg := fmt.Sprintf("Time to kill %.2fs not less than %.2fs", result.TimeToKill, threshold)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// HitsToKillEquals asserts hits to kill equals expected value
func (a *MatchupAssertion) HitsToKillEquals(result *mocks.MatchupResult, expected int, msgAndArgs ...interface{}) bool {
	if result.HitsToKill == expected {
		return true
	}

	msg := fmt.Sprintf("Hits to kill %d does not equal expected %d", result.HitsToKill, expected)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// ModifierAssertion provides assertions for combat modifiers
type ModifierAssertion struct {
	t *testing.T
}

// NewModifierAssertion creates a new modifier assertion helper
func NewModifierAssertion(t *testing.T) *ModifierAssertion {
	return &ModifierAssertion{t: t}
}

// Equals asserts modifier equals expected value
func (a *ModifierAssertion) Equals(actual, expected float64, modifierName string, msgAndArgs ...interface{}) bool {
	epsilon := 0.001
	if math.Abs(actual-expected) < epsilon {
		return true
	}

	msg := fmt.Sprintf("%s modifier %.3f does not equal expected %.3f (%.1f%% vs %.1f%%)",
		modifierName, actual, expected, actual*100, expected*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// GreaterThanOne asserts modifier provides advantage (> 1.0)
func (a *ModifierAssertion) GreaterThanOne(actual float64, modifierName string, msgAndArgs ...interface{}) bool {
	if actual > 1.0 {
		return true
	}

	msg := fmt.Sprintf("%s modifier %.3f does not provide advantage (not > 1.0, %.1f%%)",
		modifierName, actual, actual*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// LessThanOne asserts modifier provides disadvantage (< 1.0)
func (a *ModifierAssertion) LessThanOne(actual float64, modifierName string, msgAndArgs ...interface{}) bool {
	if actual < 1.0 {
		return true
	}

	msg := fmt.Sprintf("%s modifier %.3f does not provide disadvantage (not < 1.0, %.1f%%)",
		modifierName, actual, actual*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}

// Neutral asserts modifier is neutral (== 1.0)
func (a *ModifierAssertion) Neutral(actual float64, modifierName string, msgAndArgs ...interface{}) bool {
	epsilon := 0.001
	if math.Abs(actual-1.0) < epsilon {
		return true
	}

	msg := fmt.Sprintf("%s modifier %.3f is not neutral (expected 1.0, %.1f%%)",
		modifierName, actual, actual*100)
	if len(msgAndArgs) > 0 {
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...) + ": " + msg
	}
	a.t.Error(msg)
	return false
}
