package ragnarokSDK

import (
	"testing"
)

// =============================================================================
// US-6.08: Find Suitable Monsters - Comprehensive Test Suite (TDD)
// =============================================================================

// TestFindSuitableMonsters_Success tests successful finding of suitable monsters
func TestFindSuitableMonsters_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MinSuccessRate: 0.70,
		MaxTimeToKill:  30.0,
		MaxResults:     10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	if len(results) > criteria.MaxResults {
		t.Errorf("Expected at most %d results, got %d", criteria.MaxResults, len(results))
	}

	// Verify all results meet criteria
	for i, result := range results {
		if result.Matchup.SuccessRate < criteria.MinSuccessRate {
			t.Errorf("Result %d has success rate %.2f below min %.2f",
				i, result.Matchup.SuccessRate, criteria.MinSuccessRate)
		}

		if result.Matchup.TimeToKill > criteria.MaxTimeToKill {
			t.Errorf("Result %d has TTK %.2f above max %.2f",
				i, result.Matchup.TimeToKill, criteria.MaxTimeToKill)
		}

		if result.Efficiency <= 0 {
			t.Errorf("Result %d has non-positive efficiency", i)
		}

		if result.ExpPerSecond <= 0 {
			t.Errorf("Result %d has non-positive exp per second", i)
		}
	}
}

// TestFindSuitableMonsters_SortedByEfficiency tests default sorting by efficiency
func TestFindSuitableMonsters_SortedByEfficiency(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MaxResults: 10,
		SortBy:     "efficiency",
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify sorted by efficiency descending
	for i := 1; i < len(results); i++ {
		if results[i-1].Efficiency < results[i].Efficiency {
			t.Errorf("Results not sorted by efficiency: result[%d]=%.2f < result[%d]=%.2f",
				i-1, results[i-1].Efficiency, i, results[i].Efficiency)
		}
	}
}

// TestFindSuitableMonsters_DefaultCriteria tests that defaults are applied correctly
func TestFindSuitableMonsters_DefaultCriteria(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{} // Empty, use defaults

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify defaults applied (MinSuccessRate: 0.70, MaxTimeToKill: 60.0, MaxResults: 10)
	for i, result := range results {
		if result.Matchup.SuccessRate < 0.70 {
			t.Errorf("Result %d has success rate %.2f below default min 0.70",
				i, result.Matchup.SuccessRate)
		}

		if result.Matchup.TimeToKill > 60.0 {
			t.Errorf("Result %d has TTK %.2f above default max 60.0",
				i, result.Matchup.TimeToKill)
		}
	}

	if len(results) > 10 {
		t.Errorf("Expected at most 10 results (default), got %d", len(results))
	}
}

// TestFindSuitableMonsters_InvalidCriteria tests validation of criteria
func TestFindSuitableMonsters_InvalidCriteria(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	tests := []struct {
		name     string
		criteria SuitabilityCriteria
		errMsg   string
	}{
		{
			name: "negative success rate",
			criteria: SuitabilityCriteria{
				MinSuccessRate: -0.1,
				MaxResults:     10,
			},
			errMsg: "MinSuccessRate must be 0.0-1.0",
		},
		{
			name: "success rate over 1.0",
			criteria: SuitabilityCriteria{
				MinSuccessRate: 1.5,
				MaxResults:     10,
			},
			errMsg: "MinSuccessRate must be 0.0-1.0",
		},
		{
			name: "negative max time",
			criteria: SuitabilityCriteria{
				MaxTimeToKill: -10.0,
				MaxResults:    10,
			},
			errMsg: "MaxTimeToKill must be positive",
		},
		{
			name: "negative max results",
			criteria: SuitabilityCriteria{
				MaxResults: -1,
			},
			errMsg: "MaxResults must be positive",
		},
		{
			name: "too many results",
			criteria: SuitabilityCriteria{
				MaxResults: 100,
			},
			errMsg: "MaxResults too large",
		},
		{
			name: "invalid sort by",
			criteria: SuitabilityCriteria{
				SortBy:     "invalid_field",
				MaxResults: 10,
			},
			errMsg: "invalid SortBy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.FindSuitableMonsters(char, tt.criteria, FormulaModeRenewal)

			if err == nil {
				t.Error("Expected error for invalid criteria")
				return
			}

			if tt.errMsg != "" && !containsString(err.Error(), tt.errMsg) {
				t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
			}
		})
	}
}

// TestFindSuitableMonsters_LevelFiltering tests level range filtering
func TestFindSuitableMonsters_LevelFiltering(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		LevelMin:   20,
		LevelMax:   30,
		MaxResults: 20,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify all monsters within level range
	for i, result := range results {
		if result.Monster.Level < criteria.LevelMin {
			t.Errorf("Result %d has level %d below min %d",
				i, result.Monster.Level, criteria.LevelMin)
		}
		if result.Monster.Level > criteria.LevelMax {
			t.Errorf("Result %d has level %d above max %d",
				i, result.Monster.Level, criteria.LevelMax)
		}
	}
}

// TestFindSuitableMonsters_EfficiencyCalculation tests efficiency calculation
func TestFindSuitableMonsters_EfficiencyCalculation(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MaxResults: 5,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	if len(results) == 0 {
		t.Skip("No suitable monsters found")
	}

	// Verify efficiency calculation: (BaseExp / TimeToKill) × SuccessRate
	for i, result := range results {
		expectedExpPerSec := float64(result.Monster.BaseExp) / result.Matchup.TimeToKill
		expectedEfficiency := expectedExpPerSec * result.Matchup.SuccessRate

		if !floatEquals(expectedExpPerSec, result.ExpPerSecond, 0.01) {
			t.Errorf("Result %d: ExpPerSecond mismatch: expected %.2f, got %.2f",
				i, expectedExpPerSec, result.ExpPerSecond)
		}

		if !floatEquals(expectedEfficiency, result.Efficiency, 0.01) {
			t.Errorf("Result %d: Efficiency mismatch: expected %.2f, got %.2f",
				i, expectedEfficiency, result.Efficiency)
		}
	}
}

// TestFindSuitableMonsters_SortByExp tests sorting by base exp
func TestFindSuitableMonsters_SortByExp(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		SortBy:     "exp",
		MaxResults: 10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify sorted by exp descending
	for i := 1; i < len(results); i++ {
		if results[i-1].Monster.BaseExp < results[i].Monster.BaseExp {
			t.Errorf("Results not sorted by exp: result[%d]=%d < result[%d]=%d",
				i-1, results[i-1].Monster.BaseExp, i, results[i].Monster.BaseExp)
		}
	}
}

// TestFindSuitableMonsters_SortBySuccessRate tests sorting by success rate
func TestFindSuitableMonsters_SortBySuccessRate(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		SortBy:     "success_rate",
		MaxResults: 10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify sorted by success rate descending
	for i := 1; i < len(results); i++ {
		if results[i-1].Matchup.SuccessRate < results[i].Matchup.SuccessRate {
			t.Errorf("Results not sorted by success rate: result[%d]=%.2f < result[%d]=%.2f",
				i-1, results[i-1].Matchup.SuccessRate, i, results[i].Matchup.SuccessRate)
		}
	}
}

// TestFindSuitableMonsters_SortByTimeToKill tests sorting by time to kill
func TestFindSuitableMonsters_SortByTimeToKill(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		SortBy:     "time_to_kill",
		MaxResults: 10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify sorted by time to kill ascending (fastest first)
	for i := 1; i < len(results); i++ {
		if results[i-1].Matchup.TimeToKill > results[i].Matchup.TimeToKill {
			t.Errorf("Results not sorted by TTK: result[%d]=%.2f > result[%d]=%.2f",
				i-1, results[i-1].Matchup.TimeToKill, i, results[i].Matchup.TimeToKill)
		}
	}
}

// TestFindSuitableMonsters_InvalidCharacter tests error handling for invalid character
func TestFindSuitableMonsters_InvalidCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name   string
		char   CharacterInput
		errMsg string
	}{
		{
			name: "zero base level",
			char: CharacterInput{
				BaseLevel: 0,
				JobLevel:  5,
				STR:       10,
				AGI:       10,
				VIT:       10,
				INT:       10,
				DEX:       10,
				LUK:       10,
				MaxHP:     100,
			},
			errMsg: "base level",
		},
		{
			name: "negative job level",
			char: CharacterInput{
				BaseLevel: 10,
				JobLevel:  -1,
				STR:       10,
				AGI:       10,
				VIT:       10,
				INT:       10,
				DEX:       10,
				LUK:       10,
				MaxHP:     100,
			},
			errMsg: "job level",
		},
	}

	criteria := SuitabilityCriteria{
		MaxResults: 10,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.FindSuitableMonsters(tt.char, criteria, FormulaModeRenewal)

			if err == nil {
				t.Error("Expected error for invalid character")
				return
			}

			if !containsString(err.Error(), tt.errMsg) {
				t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
			}
		})
	}
}

// TestFindSuitableMonsters_DefaultLevelRange tests default level range (char level ±5)
func TestFindSuitableMonsters_DefaultLevelRange(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		// LevelMin and LevelMax not specified - should default to 20-30
		MaxResults: 20,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify default level range applied (char level ±5)
	expectedMin := char.BaseLevel - 5
	expectedMax := char.BaseLevel + 5

	for i, result := range results {
		if result.Monster.Level < expectedMin {
			t.Errorf("Result %d has level %d below expected min %d",
				i, result.Monster.Level, expectedMin)
		}
		if result.Monster.Level > expectedMax {
			t.Errorf("Result %d has level %d above expected max %d",
				i, result.Monster.Level, expectedMax)
		}
	}
}

// TestFindSuitableMonsters_LowLevelCharacter tests level 1 character (LevelMin clamped to 1)
func TestFindSuitableMonsters_LowLevelCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 1,
		JobLevel:  1,
		JobClass:  "Novice",
		STR:       1,
		AGI:       1,
		VIT:       1,
		INT:       1,
		DEX:       1,
		LUK:       1,
		MaxHP:     40,
	}

	criteria := SuitabilityCriteria{
		// LevelMin should be clamped to 1 (not -4)
		MaxResults: 10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify no monsters with level < 1
	for i, result := range results {
		if result.Monster.Level < 1 {
			t.Errorf("Result %d has level %d < 1", i, result.Monster.Level)
		}
	}
}

// TestFindSuitableMonsters_NoBosses tests that boss monsters are filtered out
func TestFindSuitableMonsters_NoBosses(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       10,
		DEX:       35,
		LUK:       15,
		MaxHP:     3000,
	}

	criteria := SuitabilityCriteria{
		LevelMin:   1,
		LevelMax:   99,
		MaxResults: 20,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Verify no boss monsters in results
	for i, result := range results {
		if result.Monster.IsBoss {
			t.Errorf("Result %d is a boss monster: %s (ID %d)",
				i, result.Monster.Name, result.Monster.ID)
		}
	}
}

// TestFindSuitableMonsters_FormulaMode tests different formula modes
func TestFindSuitableMonsters_FormulaMode(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 30,
		JobLevel:  20,
		JobClass:  "Swordman",
		STR:       40,
		AGI:       25,
		VIT:       30,
		INT:       10,
		DEX:       30,
		LUK:       15,
		MaxHP:     1500,
	}

	criteria := SuitabilityCriteria{
		MaxResults: 5,
	}

	renewalResults, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Renewal mode failed: %v", err)
	}

	classicResults, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeClassic)
	if err != nil {
		t.Fatalf("Classic mode failed: %v", err)
	}

	// Both should return valid results
	if len(renewalResults) == 0 {
		t.Error("Expected some renewal results")
	}
	if len(classicResults) == 0 {
		t.Error("Expected some classic results")
	}

	t.Logf("Renewal: %d results, Classic: %d results", len(renewalResults), len(classicResults))
}

// TestFindSuitableMonsters_EmptyResults tests criteria that yields no results
func TestFindSuitableMonsters_EmptyResults(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 1,
		JobLevel:  1,
		JobClass:  "Novice",
		STR:       1,
		AGI:       1,
		VIT:       1,
		INT:       1,
		DEX:       1,
		LUK:       1,
		MaxHP:     40,
	}

	criteria := SuitabilityCriteria{
		MinSuccessRate: 0.99, // Very high success rate
		MaxTimeToKill:  1.0,  // Very fast kill
		MaxResults:     10,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	// Empty results should be valid (not an error)
	if results == nil {
		t.Error("Expected non-nil results slice (can be empty)")
	}
}

// TestFindSuitableMonsters_TypeSafety tests that return types are properly structured
func TestFindSuitableMonsters_TypeSafety(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MaxResults: 5,
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("FindSuitableMonsters failed: %v", err)
	}

	if len(results) == 0 {
		t.Skip("No results to validate")
	}

	// Verify each result has all required fields
	for i, result := range results {
		if result.Monster.ID == 0 {
			t.Errorf("Result %d: Monster.ID is zero", i)
		}
		if result.Monster.Name == "" {
			t.Errorf("Result %d: Monster.Name is empty", i)
		}
		if result.Matchup.MonsterID == 0 {
			t.Errorf("Result %d: Matchup.MonsterID is zero", i)
		}
		if result.Efficiency < 0 {
			t.Errorf("Result %d: Efficiency is negative", i)
		}
		if result.ExpPerSecond < 0 {
			t.Errorf("Result %d: ExpPerSecond is negative", i)
		}
	}
}

// TestFindSuitableMonsters_Deterministic tests that results are deterministic
func TestFindSuitableMonsters_Deterministic(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MaxResults: 5,
	}

	// Run twice and verify identical results
	results1, err1 := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)
	if err1 != nil {
		t.Fatalf("First call failed: %v", err1)
	}

	results2, err2 := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)
	if err2 != nil {
		t.Fatalf("Second call failed: %v", err2)
	}

	if len(results1) != len(results2) {
		t.Errorf("Result count differs: %d vs %d", len(results1), len(results2))
	}

	// Verify same order and values
	for i := 0; i < len(results1) && i < len(results2); i++ {
		if results1[i].Monster.ID != results2[i].Monster.ID {
			t.Errorf("Result %d differs: %d vs %d", i, results1[i].Monster.ID, results2[i].Monster.ID)
		}
	}
}

// =============================================================================
// Helper functions
// =============================================================================

func floatEquals(a, b, epsilon float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < epsilon
}
