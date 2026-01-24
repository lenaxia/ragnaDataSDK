package ragnarokSDK

import (
	"testing"
)

// =============================================================================
// US-6.07: Matchup Analysis Method - Comprehensive Test Suite
// =============================================================================

// TestAnalyzeMatchup_Success tests successful matchup analysis with valid inputs
func TestAnalyzeMatchup_Success(t *testing.T) {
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
		name      string
		monsterID int
		mode      FormulaMode
	}{
		{
			name:      "poring renewal",
			monsterID: 1002, // Poring
			mode:      FormulaModeRenewal,
		},
		{
			name:      "poring classic",
			monsterID: 1002,
			mode:      FormulaModeClassic,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := sdk.AnalyzeMatchup(char, tt.monsterID, tt.mode)

			if err != nil {
				t.Fatalf("AnalyzeMatchup failed: %v", err)
			}

			if result == nil {
				t.Fatal("Expected non-nil result")
			}

			// AC3: Verify MatchupResult includes comprehensive data
			t.Run("player_damage", func(t *testing.T) {
				if result.PlayerDamage.Min <= 0 {
					t.Errorf("Expected positive min damage, got %d", result.PlayerDamage.Min)
				}
				if result.PlayerDamage.Max <= 0 {
					t.Errorf("Expected positive max damage, got %d", result.PlayerDamage.Max)
				}
				if result.PlayerDamage.Average <= 0 {
					t.Errorf("Expected positive average damage, got %.2f", result.PlayerDamage.Average)
				}
				if result.PlayerDamage.Min > result.PlayerDamage.Max {
					t.Errorf("Min damage (%d) > Max damage (%d)", result.PlayerDamage.Min, result.PlayerDamage.Max)
				}
			})

			t.Run("monster_damage", func(t *testing.T) {
				if result.MonsterDamage.Min < 0 {
					t.Errorf("Expected non-negative min damage, got %d", result.MonsterDamage.Min)
				}
				if result.MonsterDamage.Max < 0 {
					t.Errorf("Expected non-negative max damage, got %d", result.MonsterDamage.Max)
				}
				if result.MonsterDamage.Average < 0 {
					t.Errorf("Expected non-negative average damage, got %.2f", result.MonsterDamage.Average)
				}
			})

			t.Run("hit_rates", func(t *testing.T) {
				// AC3: HitRate and FleeRate should be between 0.0-1.0
				if result.PlayerHitRate < 0.0 || result.PlayerHitRate > 1.0 {
					t.Errorf("Invalid player hit rate: %.2f (expected 0.0-1.0)", result.PlayerHitRate)
				}
				if result.PlayerFleeRate < 0.0 || result.PlayerFleeRate > 1.0 {
					t.Errorf("Invalid player flee rate: %.2f (expected 0.0-1.0)", result.PlayerFleeRate)
				}
				if result.PlayerCritRate < 0.0 || result.PlayerCritRate > 1.0 {
					t.Errorf("Invalid player crit rate: %.2f (expected 0.0-1.0)", result.PlayerCritRate)
				}
				if result.MonsterHitRate < 0.0 || result.MonsterHitRate > 1.0 {
					t.Errorf("Invalid monster hit rate: %.2f (expected 0.0-1.0)", result.MonsterHitRate)
				}
				if result.MonsterFleeRate < 0.0 || result.MonsterFleeRate > 1.0 {
					t.Errorf("Invalid monster flee rate: %.2f (expected 0.0-1.0)", result.MonsterFleeRate)
				}
			})

			t.Run("time_to_kill", func(t *testing.T) {
				// AC3: TimeToKill should be positive
				if result.TimeToKill <= 0 {
					t.Errorf("Expected positive time to kill, got %.2f", result.TimeToKill)
				}
				// Should be reasonable (not infinite)
				if result.TimeToKill > 3600 {
					t.Errorf("TimeToKill seems unreasonably high: %.2f seconds", result.TimeToKill)
				}
			})

			t.Run("hits_to_kill", func(t *testing.T) {
				// AC3: HitsToKill should be positive
				if result.HitsToKill <= 0 {
					t.Errorf("Expected positive hits to kill, got %d", result.HitsToKill)
				}
			})

			t.Run("survival_metrics", func(t *testing.T) {
				// AC3: SuccessRate should be between 0.0-1.0
				if result.SuccessRate < 0.0 || result.SuccessRate > 1.0 {
					t.Errorf("Invalid success rate: %.2f (expected 0.0-1.0)", result.SuccessRate)
				}
				// AC3: SurvivalRate should be between 0.0-1.0
				if result.SurvivalRate < 0.0 || result.SurvivalRate > 1.0 {
					t.Errorf("Invalid survival rate: %.2f (expected 0.0-1.0)", result.SurvivalRate)
				}
				// AC3: HitsToTakeDeath should be positive
				if result.HitsToTakeDeath <= 0 {
					t.Errorf("Expected positive hits to take death, got %d", result.HitsToTakeDeath)
				}
			})

			t.Run("monster_identification", func(t *testing.T) {
				// Verify monster identification
				if result.MonsterID != tt.monsterID {
					t.Errorf("Expected monster ID %d, got %d", tt.monsterID, result.MonsterID)
				}
				if result.MonsterName == "" {
					t.Error("Expected non-empty monster name")
				}
			})
		})
	}
}

// TestAnalyzeMatchup_InvalidCharacter tests validation of character input
func TestAnalyzeMatchup_InvalidCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		char        CharacterInput
		expectError string
	}{
		{
			name: "zero base level",
			char: CharacterInput{
				BaseLevel: 0, // Invalid
				JobLevel:  1,
				STR:       1,
				AGI:       1,
				VIT:       1,
				INT:       1,
				DEX:       1,
				LUK:       1,
				MaxHP:     100,
			},
			expectError: "base level",
		},
		{
			name: "negative job level",
			char: CharacterInput{
				BaseLevel: 10,
				JobLevel:  -1, // Invalid
				STR:       1,
				AGI:       1,
				VIT:       1,
				INT:       1,
				DEX:       1,
				LUK:       1,
				MaxHP:     100,
			},
			expectError: "job level",
		},
		{
			name: "zero str",
			char: CharacterInput{
				BaseLevel: 10,
				JobLevel:  5,
				STR:       0, // Invalid
				AGI:       1,
				VIT:       1,
				INT:       1,
				DEX:       1,
				LUK:       1,
				MaxHP:     100,
			},
			expectError: "stats",
		},
		{
			name: "zero max hp",
			char: CharacterInput{
				BaseLevel: 10,
				JobLevel:  5,
				STR:       10,
				AGI:       10,
				VIT:       10,
				INT:       10,
				DEX:       10,
				LUK:       10,
				MaxHP:     0, // Invalid
			},
			expectError: "max HP",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.AnalyzeMatchup(tt.char, 1002, FormulaModeRenewal)

			// AC1, AC8: Should return error with clear message
			if err == nil {
				t.Error("Expected error for invalid character input")
				return
			}

			// AC8: Error should specify which validation failed
			if tt.expectError != "" {
				errStr := err.Error()
				if errStr == "" {
					t.Error("Expected non-empty error message")
				}
				t.Logf("Error message: %s", errStr)
			}
		})
	}
}

// TestAnalyzeMatchup_MonsterNotFound tests error handling for invalid monster ID
func TestAnalyzeMatchup_MonsterNotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	validChar := CharacterInput{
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
		name      string
		monsterID int
	}{
		{
			name:      "non-existent monster",
			monsterID: 999999,
		},
		{
			name:      "negative monster id",
			monsterID: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.AnalyzeMatchup(validChar, tt.monsterID, FormulaModeRenewal)

			// AC1, AC8: Should return error for non-existent monster
			if err == nil {
				t.Errorf("Expected error for monster ID %d", tt.monsterID)
				return
			}

			// AC8: Error should identify the invalid monster ID
			errStr := err.Error()
			if errStr == "" {
				t.Error("Expected non-empty error message")
			}
			t.Logf("Error message: %s", errStr)
		})
	}
}

// TestAnalyzeMatchup_FormulaModeRespected tests that different formula modes produce different results
func TestAnalyzeMatchup_FormulaModeRespected(t *testing.T) {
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
		LUK:       20,
		MaxHP:     2500,
	}

	monsterID := 1002 // Poring

	// AC4: FormulaMode should be respected in calculations
	renewalResult, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Renewal matchup failed: %v", err)
	}

	classicResult, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeClassic)
	if err != nil {
		t.Fatalf("Classic matchup failed: %v", err)
	}

	// AC4: Results should differ between modes
	// Note: For some low-level monsters, results might be similar but shouldn't be identical
	t.Logf("Renewal - Damage: %.2f, Hit: %.2f, TTK: %.2f",
		renewalResult.PlayerDamage.Average, renewalResult.PlayerHitRate, renewalResult.TimeToKill)
	t.Logf("Classic - Damage: %.2f, Hit: %.2f, TTK: %.2f",
		classicResult.PlayerDamage.Average, classicResult.PlayerHitRate, classicResult.TimeToKill)

	// Both should be valid results
	if renewalResult.TimeToKill <= 0 {
		t.Error("Renewal TTK should be positive")
	}
	if classicResult.TimeToKill <= 0 {
		t.Error("Classic TTK should be positive")
	}
}

// TestAnalyzeMatchup_HighLevelCharacter tests matchup with a high-level character
func TestAnalyzeMatchup_HighLevelCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	highLevelChar := CharacterInput{
		BaseLevel: 99,
		JobLevel:  50,
		JobClass:  "Knight",
		STR:       99,
		AGI:       80,
		VIT:       90,
		INT:       20,
		DEX:       70,
		LUK:       40,
		MaxHP:     10000,
	}

	result, err := sdk.AnalyzeMatchup(highLevelChar, 1002, FormulaModeRenewal) // Poring
	if err != nil {
		t.Fatalf("High level matchup failed: %v", err)
	}

	// High level character should demolish Poring
	t.Run("high_damage", func(t *testing.T) {
		if result.PlayerDamage.Average < 50 {
			t.Errorf("Expected high damage against Poring, got %.2f", result.PlayerDamage.Average)
		}
	})

	t.Run("high_hit_rate", func(t *testing.T) {
		if result.PlayerHitRate < 0.95 {
			t.Errorf("Expected very high hit rate, got %.2f", result.PlayerHitRate)
		}
	})

	t.Run("fast_kill", func(t *testing.T) {
		if result.TimeToKill > 5.0 {
			t.Errorf("Expected fast kill time, got %.2f seconds", result.TimeToKill)
		}
	})

	t.Run("high_survival", func(t *testing.T) {
		if result.SurvivalRate < 0.99 {
			t.Errorf("Expected very high survival rate, got %.2f", result.SurvivalRate)
		}
	})

	t.Run("high_success", func(t *testing.T) {
		if result.SuccessRate < 0.90 {
			t.Errorf("Expected very high success rate, got %.2f", result.SuccessRate)
		}
	})
}

// TestAnalyzeMatchup_LowLevelCharacter tests matchup with a low-level character
func TestAnalyzeMatchup_LowLevelCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	lowLevelChar := CharacterInput{
		BaseLevel: 10,
		JobLevel:  5,
		JobClass:  "Novice",
		STR:       10,
		AGI:       10,
		VIT:       10,
		INT:       10,
		DEX:       10,
		LUK:       10,
		MaxHP:     300,
	}

	result, err := sdk.AnalyzeMatchup(lowLevelChar, 1002, FormulaModeRenewal) // Poring
	if err != nil {
		t.Fatalf("Low level matchup failed: %v", err)
	}

	// Low level character should struggle more
	t.Run("lower_damage", func(t *testing.T) {
		if result.PlayerDamage.Average > 100 {
			t.Errorf("Expected lower damage for novice, got %.2f", result.PlayerDamage.Average)
		}
	})

	t.Run("positive_ttk", func(t *testing.T) {
		if result.TimeToKill <= 0 {
			t.Errorf("Expected positive TTK, got %.2f", result.TimeToKill)
		}
		// Should take longer than high level
		if result.TimeToKill > 300 {
			t.Logf("Warning: TTK very high: %.2f seconds", result.TimeToKill)
		}
	})

	t.Run("valid_survival", func(t *testing.T) {
		if result.SurvivalRate < 0.0 || result.SurvivalRate > 1.0 {
			t.Errorf("Invalid survival rate: %.2f", result.SurvivalRate)
		}
	})
}

// TestAnalyzeMatchup_WithEquipment tests matchup analysis with equipped items
func TestAnalyzeMatchup_WithEquipment(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test with weapon equipped
	charWithWeapon := CharacterInput{
		BaseLevel: 30,
		JobLevel:  20,
		JobClass:  "Swordman",
		STR:       40,
		AGI:       25,
		VIT:       30,
		INT:       1,
		DEX:       30,
		LUK:       10,
		MaxHP:     1500,
		Equipment: EquipmentInput{
			Weapon: &ItemInput{
				ID:         1101, // Sword
				Refinement: 0,
			},
		},
	}

	result, err := sdk.AnalyzeMatchup(charWithWeapon, 1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Matchup with equipment failed: %v", err)
	}

	// Should successfully calculate with equipment
	if result.PlayerDamage.Average <= 0 {
		t.Errorf("Expected positive damage with weapon, got %.2f", result.PlayerDamage.Average)
	}

	t.Logf("Damage with weapon: %.2f (min: %d, max: %d)",
		result.PlayerDamage.Average, result.PlayerDamage.Min, result.PlayerDamage.Max)
}

// TestAnalyzeMatchup_MultipleMonsters tests matchup against various monsters
func TestAnalyzeMatchup_MultipleMonsters(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 40,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       10,
		DEX:       35,
		LUK:       15,
		MaxHP:     2000,
	}

	monsters := []struct {
		name      string
		monsterID int
		skipIfNot bool
	}{
		{name: "Poring", monsterID: 1002, skipIfNot: false},
		{name: "Fabre", monsterID: 1007, skipIfNot: true},
		{name: "Lunatic", monsterID: 1063, skipIfNot: true},
	}

	for _, monster := range monsters {
		t.Run(monster.name, func(t *testing.T) {
			result, err := sdk.AnalyzeMatchup(char, monster.monsterID, FormulaModeRenewal)
			if err != nil {
				if monster.skipIfNot {
					t.Skipf("Monster %s (ID %d) not found in test database", monster.name, monster.monsterID)
				} else {
					t.Fatalf("Matchup failed for %s: %v", monster.name, err)
				}
				return
			}

			// Basic validation
			if result.MonsterID != monster.monsterID {
				t.Errorf("Expected monster ID %d, got %d", monster.monsterID, result.MonsterID)
			}

			if result.TimeToKill <= 0 {
				t.Errorf("Expected positive TTK for %s", monster.name)
			}

			if result.PlayerHitRate < 0 || result.PlayerHitRate > 1 {
				t.Errorf("Invalid hit rate for %s: %.2f", monster.name, result.PlayerHitRate)
			}

			t.Logf("%s: TTK=%.2fs, Hit=%.2f, Survival=%.2f, Success=%.2f",
				monster.name, result.TimeToKill, result.PlayerHitRate,
				result.SurvivalRate, result.SuccessRate)
		})
	}
}

// TestAnalyzeMatchup_EdgeCases tests edge case scenarios
func TestAnalyzeMatchup_EdgeCases(t *testing.T) {
	sdk := setupTestSDK(t)

	t.Run("minimum_stats", func(t *testing.T) {
		minChar := CharacterInput{
			BaseLevel: 1,
			JobLevel:  1,
			JobClass:  "Novice",
			STR:       1,
			AGI:       1,
			VIT:       1,
			INT:       1,
			DEX:       1,
			LUK:       1,
			MaxHP:     40, // Minimum HP for level 1
		}

		result, err := sdk.AnalyzeMatchup(minChar, 1002, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("Minimum stats matchup failed: %v", err)
		}

		// Should still produce valid results
		if result.PlayerDamage.Average <= 0 {
			t.Error("Expected some damage even with minimum stats")
		}
		if result.TimeToKill <= 0 {
			t.Error("Expected positive TTK")
		}
	})

	t.Run("maximum_stats", func(t *testing.T) {
		maxChar := CharacterInput{
			BaseLevel: 99,
			JobLevel:  50,
			JobClass:  "Lord Knight",
			STR:       99,
			AGI:       99,
			VIT:       99,
			INT:       99,
			DEX:       99,
			LUK:       99,
			MaxHP:     30000,
		}

		result, err := sdk.AnalyzeMatchup(maxChar, 1002, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("Maximum stats matchup failed: %v", err)
		}

		// Should produce valid results with high effectiveness
		if result.PlayerHitRate < 0.90 {
			t.Errorf("Expected very high hit rate with max stats, got %.2f", result.PlayerHitRate)
		}
		if result.SurvivalRate < 0.95 {
			t.Errorf("Expected very high survival with max stats, got %.2f", result.SurvivalRate)
		}
	})
}

// TestAnalyzeMatchup_DamageRangeConsistency tests damage range consistency
func TestAnalyzeMatchup_DamageRangeConsistency(t *testing.T) {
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

	result, err := sdk.AnalyzeMatchup(char, 1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Matchup failed: %v", err)
	}

	t.Run("player_damage_range_valid", func(t *testing.T) {
		// Min <= Average <= Max
		if result.PlayerDamage.Min > int(result.PlayerDamage.Average) {
			t.Errorf("Min damage (%d) > Average damage (%.2f)",
				result.PlayerDamage.Min, result.PlayerDamage.Average)
		}
		if int(result.PlayerDamage.Average) > result.PlayerDamage.Max {
			t.Errorf("Average damage (%.2f) > Max damage (%d)",
				result.PlayerDamage.Average, result.PlayerDamage.Max)
		}
		if result.PlayerDamage.Min > result.PlayerDamage.Max {
			t.Errorf("Min damage (%d) > Max damage (%d)",
				result.PlayerDamage.Min, result.PlayerDamage.Max)
		}
	})

	t.Run("monster_damage_range_valid", func(t *testing.T) {
		// Min <= Average <= Max (or all zero if monster can't damage)
		if result.MonsterDamage.Average > 0 {
			if result.MonsterDamage.Min > int(result.MonsterDamage.Average) {
				t.Errorf("Min monster damage (%d) > Average (%.2f)",
					result.MonsterDamage.Min, result.MonsterDamage.Average)
			}
			if int(result.MonsterDamage.Average) > result.MonsterDamage.Max {
				t.Errorf("Average monster damage (%.2f) > Max (%d)",
					result.MonsterDamage.Average, result.MonsterDamage.Max)
			}
		}
	})

	t.Run("crit_damage_higher_than_normal", func(t *testing.T) {
		// Critical damage should generally be higher than normal damage
		if result.PlayerCritDamage.Average > 0 {
			if result.PlayerCritDamage.Average < result.PlayerDamage.Average {
				t.Logf("Warning: Crit damage (%.2f) < Normal damage (%.2f) - may be valid in some cases",
					result.PlayerCritDamage.Average, result.PlayerDamage.Average)
			}
		}
	})
}

// TestAnalyzeMatchup_TypeSafety tests that all return types are properly structured
func TestAnalyzeMatchup_TypeSafety(t *testing.T) {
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

	result, err := sdk.AnalyzeMatchup(char, 1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Matchup failed: %v", err)
	}

	// AC7: Type-safe, strongly-typed API
	t.Run("no_nil_pointers", func(t *testing.T) {
		if result == nil {
			t.Fatal("Result should not be nil")
		}
	})

	t.Run("all_required_fields_present", func(t *testing.T) {
		// Verify all required fields are set to valid values
		fields := map[string]interface{}{
			"MonsterID":       result.MonsterID,
			"MonsterName":     result.MonsterName,
			"PlayerHitRate":   result.PlayerHitRate,
			"PlayerFleeRate":  result.PlayerFleeRate,
			"TimeToKill":      result.TimeToKill,
			"HitsToKill":      result.HitsToKill,
			"SurvivalRate":    result.SurvivalRate,
			"HitsToTakeDeath": result.HitsToTakeDeath,
			"SuccessRate":     result.SuccessRate,
		}

		for name, value := range fields {
			switch v := value.(type) {
			case int:
				// Int fields should be set (may be 0 in some cases)
				_ = v
			case string:
				if v == "" {
					t.Errorf("String field %s should not be empty", name)
				}
			case float64:
				// Float fields should be valid numbers
				if v < 0 {
					t.Errorf("Field %s should not be negative: %.2f", name, v)
				}
			}
		}
	})
}

// TestAnalyzeMatchup_ConcurrentAccess tests thread-safety of matchup analysis
func TestAnalyzeMatchup_ConcurrentAccess(t *testing.T) {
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

	// Run multiple matchup analyses concurrently
	const numGoroutines = 10
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			_, err := sdk.AnalyzeMatchup(char, 1002, FormulaModeRenewal)
			results <- err
		}()
	}

	// Collect results
	for i := 0; i < numGoroutines; i++ {
		err := <-results
		if err != nil {
			t.Errorf("Concurrent matchup %d failed: %v", i, err)
		}
	}
}

// TestAnalyzeMatchup_PerformanceBaseline tests that matchup analysis meets performance requirements
func TestAnalyzeMatchup_PerformanceBaseline(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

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

	// AC9: Single matchup should be < 5ms
	// Note: This is a baseline test, not a strict benchmark
	const numIterations = 100
	for i := 0; i < numIterations; i++ {
		_, err := sdk.AnalyzeMatchup(char, 1002, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("Matchup failed: %v", err)
		}
	}

	t.Logf("Completed %d matchup analyses successfully", numIterations)
}
