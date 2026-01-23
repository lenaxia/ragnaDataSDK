package iro_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// US-2.9: Physical Damage Calculation Tests
// ============================================================================

func TestCalculatePhysicalDamage_ValidScenarios(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name      string
		atk       int
		def       int
		modifiers []float64
		minDmg    int
		maxDmg    int
		avgMin    float64 // Range for average (to account for floating point)
		avgMax    float64
	}{
		{
			name:      "Novice vs Poring (15 ATK, 2 DEF)",
			atk:       15,
			def:       2,
			modifiers: nil, // No modifiers
			minDmg:    12,  // (15-2) * 0.95 = 12.35 → 12
			maxDmg:    13,  // (15-2) * 1.05 = 13.65 → 13
			avgMin:    12.5,
			avgMax:    12.5,
		},
		{
			name:      "Swordman vs Poring (95 ATK, 2 DEF)",
			atk:       95,
			def:       2,
			modifiers: nil,
			minDmg:    88, // (95-2) * 0.95 = 88.35 → 88
			maxDmg:    97, // (95-2) * 1.05 = 97.65 → 97
			avgMin:    92.5,
			avgMax:    92.5,
		},
		{
			name:      "Swordman vs Orc Warrior (95 ATK, 30 DEF)",
			atk:       95,
			def:       30,
			modifiers: nil,
			minDmg:    61, // (95-30) * 0.95 = 61.75 → 61
			maxDmg:    68, // (95-30) * 1.05 = 68.25 → 68
			avgMin:    64.5,
			avgMax:    64.5,
		},
		{
			name:      "Fire weapon vs Earth monster (80 ATK, 20 DEF, 1.5x element)",
			atk:       80,
			def:       20,
			modifiers: []float64{1.5}, // Fire vs Earth Lv1
			minDmg:    85,             // (80-20) * 0.95 * 1.5 = 85.5 → 85
			maxDmg:    94,             // (80-20) * 1.05 * 1.5 = 94.5 → 94
			avgMin:    89.5,
			avgMax:    89.5,
		},
		{
			name:      "Multiple modifiers combined (100 ATK, 10 DEF, element + size + race)",
			atk:       100,
			def:       10,
			modifiers: []float64{1.5, 0.75, 1.2}, // Element 1.5x, Size 0.75x, Race 1.2x = 1.35 total
			minDmg:    115,                       // (100-10) * 0.95 * 1.35 = 115.425 → 115
			maxDmg:    127,                       // (100-10) * 1.05 * 1.35 = 127.575 → 127
			avgMin:    121.0,
			avgMax:    121.0,
		},
		{
			name:      "High damage scenario (500 ATK, 50 DEF)",
			atk:       500,
			def:       50,
			modifiers: nil,
			minDmg:    427, // (500-50) * 0.95 = 427.5 → 427
			maxDmg:    472, // (500-50) * 1.05 = 472.5 → 472
			avgMin:    449.5,
			avgMax:    449.5,
		},
		{
			name:      "Low damage scenario (10 ATK, 5 DEF)",
			atk:       10,
			def:       5,
			modifiers: nil,
			minDmg:    4, // (10-5) * 0.95 = 4.75 → 4
			maxDmg:    5, // (10-5) * 1.05 = 5.25 → 5
			avgMin:    4.5,
			avgMax:    4.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculatePhysicalDamage(tt.atk, tt.def, tt.modifiers...)

			assert.Equal(t, tt.minDmg, result.Min,
				"Min damage mismatch for %s", tt.name)
			assert.Equal(t, tt.maxDmg, result.Max,
				"Max damage mismatch for %s", tt.name)
			assert.InDelta(t, tt.avgMin, result.Average, 0.1,
				"Average damage mismatch for %s", tt.name)
		})
	}
}

func TestCalculatePhysicalDamage_VarianceCalculation(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Variance is ±5% of base damage", func(t *testing.T) {
		atk := 100
		def := 0
		result := provider.CalculatePhysicalDamage(atk, def)

		// Base damage = 100
		// Min = 100 * 0.95 = 95
		// Max = 100 * 1.05 = 105
		assert.Equal(t, 95, result.Min, "Min should be 95% of base")
		assert.Equal(t, 105, result.Max, "Max should be 105% of base")
		assert.InDelta(t, 100.0, result.Average, 0.1, "Average should be ~100")
	})

	t.Run("Variance applies before modifiers", func(t *testing.T) {
		atk := 100
		def := 0
		modifier := 2.0
		result := provider.CalculatePhysicalDamage(atk, def, modifier)

		// Base damage = 100
		// With variance: 95 to 105
		// With 2.0x modifier: 190 to 210
		assert.Equal(t, 190, result.Min, "Min should be 95 * 2.0")
		assert.Equal(t, 210, result.Max, "Max should be 105 * 2.0")
		assert.InDelta(t, 200.0, result.Average, 0.1, "Average should be ~200")
	})

	t.Run("Variance with multiple modifiers", func(t *testing.T) {
		atk := 50
		def := 10
		result := provider.CalculatePhysicalDamage(atk, def, 1.5, 0.8)

		// Base damage = 40
		// Variance: 38 to 42
		// With modifiers (1.5 * 0.8 = 1.2): 45.6 to 50.4
		assert.Equal(t, 45, result.Min, "Min should be 38 * 1.2")
		assert.Equal(t, 50, result.Max, "Max should be 42 * 1.2")
	})
}

func TestCalculatePhysicalDamage_MinimumDamage(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("DEF higher than ATK (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(10, 50)

		assert.Equal(t, 1, result.Min, "Min damage should be at least 1")
		assert.Equal(t, 1, result.Max, "Max damage should be at least 1")
		assert.InDelta(t, 1.0, result.Average, 0.01, "Average should be 1.0")
	})

	t.Run("ATK equals DEF (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(50, 50)

		assert.Equal(t, 1, result.Min, "Min damage should be at least 1")
		assert.Equal(t, 1, result.Max, "Max damage should be at least 1")
		assert.InDelta(t, 1.0, result.Average, 0.01, "Average should be 1.0")
	})

	t.Run("Very low damage with disadvantage modifier (minimum 1)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(10, 8, 0.25) // Fire vs Water Lv2

		// Base = 2, Variance: 1.9 to 2.1, With 0.25x: 0.475 to 0.525
		// Should clamp to minimum 1
		assert.Equal(t, 1, result.Min, "Min damage should clamp to 1")
		assert.Equal(t, 1, result.Max, "Max damage should clamp to 1")
		assert.InDelta(t, 1.0, result.Average, 0.01, "Average should be 1.0")
	})

	t.Run("Zero base damage after ATK-DEF (minimum 1)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(5, 10, 1.5)

		// Base would be negative, clamped to 1
		// Even with 1.5x modifier, min/max are 1
		assert.Equal(t, 1, result.Min, "Min damage should be 1")
		assert.Equal(t, 1, result.Max, "Max damage should be 1")
	})
}

func TestCalculatePhysicalDamage_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero ATK (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(0, 10)

		assert.Equal(t, 1, result.Min, "Zero ATK should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Zero ATK should produce minimum 1 damage")
		assert.InDelta(t, 1.0, result.Average, 0.01)
	})

	t.Run("Zero DEF (full ATK damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0)

		assert.Equal(t, 95, result.Min, "Zero DEF should allow full ATK damage")
		assert.Equal(t, 105, result.Max, "Zero DEF should allow full ATK damage")
		assert.InDelta(t, 100.0, result.Average, 0.1)
	})

	t.Run("Negative ATK (treated as zero, minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(-10, 5)

		assert.Equal(t, 1, result.Min, "Negative ATK should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Negative ATK should produce minimum 1 damage")
	})

	t.Run("Negative DEF (increases damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, -20)

		// Base = 100 - (-20) = 120
		// Min = 120 * 0.95 = 114
		// Max = 120 * 1.05 = 126
		assert.Equal(t, 114, result.Min, "Negative DEF should increase damage")
		assert.Equal(t, 126, result.Max, "Negative DEF should increase damage")
		assert.InDelta(t, 120.0, result.Average, 0.1)
	})

	t.Run("No modifiers (default to 1.0)", func(t *testing.T) {
		result1 := provider.CalculatePhysicalDamage(100, 10)
		result2 := provider.CalculatePhysicalDamage(100, 10, 1.0)

		assert.Equal(t, result2.Min, result1.Min, "No modifiers should equal 1.0 modifier")
		assert.Equal(t, result2.Max, result1.Max, "No modifiers should equal 1.0 modifier")
	})

	t.Run("Modifier of 0.0 (immune, minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10, 0.0)

		// Element immunity (0.0) should still produce minimum 1 damage
		assert.Equal(t, 1, result.Min, "0.0 modifier should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "0.0 modifier should produce minimum 1 damage")
	})

	t.Run("Very high modifier (damage scaling)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10, 5.0)

		// Base = 90
		// Min = 90 * 0.95 * 5.0 = 427.5 → 427
		// Max = 90 * 1.05 * 5.0 = 472.5 → 472
		assert.Equal(t, 427, result.Min)
		assert.Equal(t, 472, result.Max)
	})

	t.Run("Multiple modifiers with 0.0 (immunity)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10, 1.5, 0.0, 1.2)

		// Any modifier being 0.0 makes total 0.0
		assert.Equal(t, 1, result.Min, "Zero modifier should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Zero modifier should produce minimum 1 damage")
	})

	t.Run("Large numbers (overflow protection)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(9999, 100, 2.0, 2.0)

		// Base = 9899
		// Variance: 9404.05 to 10393.95
		// With modifiers (4.0): 37616.2 to 41575.8
		assert.Greater(t, result.Min, 0, "Should handle large numbers")
		assert.Greater(t, result.Max, result.Min, "Max should be greater than Min")
		assert.Greater(t, result.Average, 0.0, "Average should be positive")
	})
}

func TestCalculatePhysicalDamage_AverageCalculation(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Average is (Min + Max) / 2", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 20)

		expectedAvg := float64(result.Min+result.Max) / 2.0
		assert.InDelta(t, expectedAvg, result.Average, 0.01,
			"Average should be exactly (Min + Max) / 2")
	})

	t.Run("Average with modifiers", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(150, 30, 1.5, 0.8)

		expectedAvg := float64(result.Min+result.Max) / 2.0
		assert.InDelta(t, expectedAvg, result.Average, 0.01,
			"Average should be exactly (Min + Max) / 2")
	})

	t.Run("Average for minimum damage case", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(5, 10)

		// Both min and max are 1, so average should be 1.0
		assert.InDelta(t, 1.0, result.Average, 0.01,
			"Average should be 1.0 when min and max are both 1")
	})
}

func TestCalculatePhysicalDamage_RealWorldScenarios(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Archer vs Small monster with bow", func(t *testing.T) {
		// Archer with 120 ATK, vs Small monster (5 DEF)
		// Bow vs Small = 1.0x
		result := provider.CalculatePhysicalDamage(120, 5, 1.0)

		// Base = 115
		// Min = 109, Max = 120
		assert.Equal(t, 109, result.Min)
		assert.Equal(t, 120, result.Max)
	})

	t.Run("Swordman vs Large monster with disadvantage", func(t *testing.T) {
		// Swordman with 150 ATK, vs Large monster (40 DEF)
		// Sword vs Large = 0.75x
		result := provider.CalculatePhysicalDamage(150, 40, 0.75)

		// Base = 110
		// Variance: 104.5 to 115.5
		// With 0.75x: 78.375 to 86.625 → 78 to 86
		assert.Equal(t, 78, result.Min)
		assert.Equal(t, 86, result.Max)
	})

	t.Run("Mage physical attack (low damage)", func(t *testing.T) {
		// Mage with 30 ATK, vs monster (15 DEF)
		// No size modifier
		result := provider.CalculatePhysicalDamage(30, 15)

		// Base = 15
		// Min = 14, Max = 15
		assert.Equal(t, 14, result.Min)
		assert.Equal(t, 15, result.Max)
	})

	t.Run("Critical hit with elemental advantage", func(t *testing.T) {
		// High ATK (200), low DEF (10)
		// Fire vs Earth (1.5x)
		result := provider.CalculatePhysicalDamage(200, 10, 1.5)

		// Base = 190
		// Variance: 180.5 to 199.5
		// With 1.5x: 270.75 to 299.25 → 270 to 299
		assert.Equal(t, 270, result.Min)
		assert.Equal(t, 299, result.Max)
	})

	t.Run("Boss with high DEF", func(t *testing.T) {
		// Player with 300 ATK, Boss with 200 DEF
		result := provider.CalculatePhysicalDamage(300, 200)

		// Base = 100
		// Min = 95, Max = 105
		assert.Equal(t, 95, result.Min)
		assert.Equal(t, 105, result.Max)
	})
}

func TestCalculatePhysicalDamage_ModifierChaining(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Single modifier", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0)

		// Base = 100, with 2.0x: 190 to 210
		assert.Equal(t, 190, result.Min)
		assert.Equal(t, 210, result.Max)
	})

	t.Run("Two modifiers multiply together", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0, 1.5)

		// Base = 100, with 3.0x total: 285 to 315
		assert.Equal(t, 285, result.Min)
		assert.Equal(t, 315, result.Max)
	})

	t.Run("Three modifiers multiply together", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0, 1.5, 0.5)

		// Base = 100, with 1.5x total: 142.5 to 157.5 → 142 to 157
		assert.Equal(t, 142, result.Min)
		assert.Equal(t, 157, result.Max)
	})

	t.Run("Many modifiers", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 1.1, 1.2, 0.9, 1.05, 0.95)

		// Total modifier = 1.1 * 1.2 * 0.9 * 1.05 * 0.95 ≈ 1.18503
		// Base = 100, with ~1.185x: ~112.5 to ~124.5
		assert.Greater(t, result.Min, 110)
		assert.Less(t, result.Min, 115)
		assert.Greater(t, result.Max, 120)
		assert.Less(t, result.Max, 130)
	})
}

func TestCalculatePhysicalDamage_DamageRangeStruct(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("DamageRange has all fields", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10)

		// Verify struct has expected fields
		assert.IsType(t, 0, result.Min, "Min should be int")
		assert.IsType(t, 0, result.Max, "Max should be int")
		assert.IsType(t, 0.0, result.Average, "Average should be float64")
	})

	t.Run("Min is always <= Max", func(t *testing.T) {
		tests := []struct {
			atk       int
			def       int
			modifiers []float64
		}{
			{100, 10, nil},
			{50, 50, nil},
			{200, 150, []float64{1.5}},
			{10, 100, []float64{0.5}},
		}

		for _, tt := range tests {
			result := provider.CalculatePhysicalDamage(tt.atk, tt.def, tt.modifiers...)
			assert.LessOrEqual(t, result.Min, result.Max,
				"Min should always be <= Max (ATK=%d, DEF=%d)", tt.atk, tt.def)
		}
	})

	t.Run("Average is always between Min and Max", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10, 1.5)

		assert.GreaterOrEqual(t, result.Average, float64(result.Min),
			"Average should be >= Min")
		assert.LessOrEqual(t, result.Average, float64(result.Max),
			"Average should be <= Max")
	})
}
