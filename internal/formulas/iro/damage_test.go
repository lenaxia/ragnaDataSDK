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
			// Renewal: 15 × (4000 + 15) / (4000 + 2 × 10) = 15 × 4015 / 4020 ≈ 14.98
			minDmg: 14, // 14.98 * 0.95 = 14.23 → 14
			maxDmg: 15, // 14.98 * 1.05 = 15.73 → 15
			avgMin: 14.5,
			avgMax: 14.5,
		},
		{
			name:      "Swordman vs Poring (95 ATK, 2 DEF)",
			atk:       95,
			def:       2,
			modifiers: nil,
			// Renewal: 95 × (4000 + 95) / (4000 + 2 × 10) = 95 × 4095 / 4020 ≈ 96.77
			minDmg: 91,  // 96.77 * 0.95 = 91.93 → 91
			maxDmg: 101, // 96.77 * 1.05 = 101.61 → 101
			avgMin: 96.0,
			avgMax: 96.0,
		},
		{
			name:      "Swordman vs Orc Warrior (95 ATK, 30 DEF)",
			atk:       95,
			def:       30,
			modifiers: nil,
			// Renewal: 95 × (4000 + 95) / (4000 + 30 × 10) = 95 × 4095 / 4300 ≈ 90.47
			minDmg: 85, // 90.47 * 0.95 = 85.95 → 85
			maxDmg: 94, // 90.47 * 1.05 = 94.99 → 94
			avgMin: 89.5,
			avgMax: 89.5,
		},
		{
			name:      "Fire weapon vs Earth monster (80 ATK, 20 DEF, 1.5x element)",
			atk:       80,
			def:       20,
			modifiers: []float64{1.5}, // Fire vs Earth Lv1
			// Renewal: 80 × (4000 + 80) / (4000 + 20 × 10) = 80 × 4080 / 4200 ≈ 77.71
			minDmg: 110, // 77.71 * 0.95 * 1.5 = 110.74 → 110
			maxDmg: 122, // 77.71 * 1.05 * 1.5 = 122.56 → 122
			avgMin: 116.0,
			avgMax: 116.0,
		},
		{
			name:      "Multiple modifiers combined (100 ATK, 10 DEF, element + size + race)",
			atk:       100,
			def:       10,
			modifiers: []float64{1.5, 0.75, 1.2}, // Element 1.5x, Size 0.75x, Race 1.2x = 1.35 total
			// Renewal: 100 × (4000 + 100) / (4000 + 10 × 10) = 100 × 4100 / 4100 = 100
			minDmg: 128, // 100 * 0.95 * 1.35 = 128.25 → 128
			maxDmg: 141, // 100 * 1.05 * 1.35 = 141.75 → 141
			avgMin: 134.5,
			avgMax: 134.5,
		},
		{
			name:      "High damage scenario (500 ATK, 50 DEF)",
			atk:       500,
			def:       50,
			modifiers: nil,
			// Renewal: 500 × (4000 + 500) / (4000 + 50 × 10) = 500 × 4500 / 4500 = 500
			minDmg: 475, // 500 * 0.95 = 475
			maxDmg: 525, // 500 * 1.05 = 525
			avgMin: 500.0,
			avgMax: 500.0,
		},
		{
			name:      "Low damage scenario (10 ATK, 5 DEF)",
			atk:       10,
			def:       5,
			modifiers: nil,
			// Renewal: 10 × (4000 + 10) / (4000 + 5 × 10) = 10 × 4010 / 4050 ≈ 9.90
			minDmg: 9,  // 9.90 * 0.95 = 9.41 → 9
			maxDmg: 10, // 9.90 * 1.05 = 10.40 → 10
			avgMin: 9.5,
			avgMax: 9.5,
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

		// Renewal: 100 × (4000 + 100) / (4000 + 0 × 10) = 100 × 4100 / 4000 = 102.5
		// Base damage = 102.5
		// Min = 102.5 * 0.95 = 97.375 → 97
		// Max = 102.5 * 1.05 = 107.625 → 107
		assert.Equal(t, 97, result.Min, "Min should be 95% of base")
		assert.Equal(t, 107, result.Max, "Max should be 105% of base")
		assert.InDelta(t, 102.0, result.Average, 0.5, "Average should be ~102")
	})

	t.Run("Variance applies before modifiers", func(t *testing.T) {
		atk := 100
		def := 0
		modifier := 2.0
		result := provider.CalculatePhysicalDamage(atk, def, modifier)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Base damage = 102.5
		// With variance: 97.375 to 107.625
		// With 2.0x modifier: 194.75 to 215.25 → 194 to 215
		assert.Equal(t, 194, result.Min, "Min should be 97 * 2.0")
		assert.Equal(t, 215, result.Max, "Max should be 107 * 2.0")
		assert.InDelta(t, 204.5, result.Average, 0.5, "Average should be ~204.5")
	})

	t.Run("Variance with multiple modifiers", func(t *testing.T) {
		atk := 50
		def := 10
		result := provider.CalculatePhysicalDamage(atk, def, 1.5, 0.8)

		// Renewal: 50 × (4000 + 50) / (4000 + 10 × 10) = 50 × 4050 / 4100 ≈ 49.39
		// Base damage = 49.39
		// Variance: 46.92 to 51.86
		// With modifiers (1.5 * 0.8 = 1.2): 56.30 to 62.23
		assert.Equal(t, 56, result.Min, "Min should be 56")
		assert.Equal(t, 62, result.Max, "Max should be 62")
	})
}

func TestCalculatePhysicalDamage_MinimumDamage(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("DEF higher than ATK (Renewal still does damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(10, 50)

		// Renewal: 10 × (4000 + 10) / (4000 + 50 × 10) = 10 × 4010 / 4500 ≈ 8.91
		// Min = 8.91 * 0.95 = 8.46 → 8
		// Max = 8.91 * 1.05 = 9.36 → 9
		// This is correct - Renewal formula doesn't clamp to 1 unless truly minimal
		assert.Equal(t, 8, result.Min, "Min damage based on Renewal formula")
		assert.Equal(t, 9, result.Max, "Max damage based on Renewal formula")
		assert.InDelta(t, 8.5, result.Average, 0.1, "Average should be ~8.5")
	})

	t.Run("ATK equals DEF (Renewal does significant damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(50, 50)

		// Renewal: 50 × (4000 + 50) / (4000 + 50 × 10) = 50 × 4050 / 4500 = 45
		// Min = 45 * 0.95 = 42.75 → 42
		// Max = 45 * 1.05 = 47.25 → 47
		// This is correct - Renewal gives diminishing returns on DEF
		assert.Equal(t, 42, result.Min, "Min damage based on Renewal formula")
		assert.Equal(t, 47, result.Max, "Max damage based on Renewal formula")
		assert.InDelta(t, 44.5, result.Average, 0.1, "Average should be ~44.5")
	})

	t.Run("Very low damage with disadvantage modifier (approaches minimum)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(10, 8, 0.25) // Fire vs Water Lv2

		// Renewal: 10 × (4000 + 10) / (4000 + 8 × 10) = 10 × 4010 / 4080 ≈ 9.83
		// Variance: 9.34 to 10.32
		// With 0.25x: 2.33 to 2.58 → 2 to 2
		assert.Equal(t, 2, result.Min, "Min damage with disadvantage")
		assert.Equal(t, 2, result.Max, "Max damage with disadvantage")
		assert.InDelta(t, 2.0, result.Average, 0.1, "Average should be ~2.0")
	})

	t.Run("Very low ATK (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(5, 10, 1.5)

		// Renewal: 5 × (4000 + 5) / (4000 + 10 × 10) = 5 × 4005 / 4100 ≈ 4.88
		// Variance: 4.64 to 5.12
		// With 1.5x: 6.96 to 7.68 → 6 to 7
		assert.Equal(t, 6, result.Min, "Min damage based on Renewal formula")
		assert.Equal(t, 7, result.Max, "Max damage based on Renewal formula")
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

	t.Run("Zero DEF (ATK gets bonus damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0)

		// Renewal: 100 × (4000 + 100) / 4000 = 100 × 4100 / 4000 = 102.5
		// Min = 102.5 * 0.95 = 97.375 → 97
		// Max = 102.5 * 1.05 = 107.625 → 107
		assert.Equal(t, 97, result.Min, "Zero DEF gives bonus damage in Renewal")
		assert.Equal(t, 107, result.Max, "Zero DEF gives bonus damage in Renewal")
		assert.InDelta(t, 102.0, result.Average, 0.5)
	})

	t.Run("Negative ATK (treated as zero, minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(-10, 5)

		assert.Equal(t, 1, result.Min, "Negative ATK should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Negative ATK should produce minimum 1 damage")
	})

	t.Run("Negative DEF (clamped to zero)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, -20)

		// Negative DEF is clamped to 0 for safety
		// Renewal: 100 × (4000 + 100) / 4000 = 100 × 4100 / 4000 = 102.5
		// Min = 102.5 * 0.95 = 97.375 → 97
		// Max = 102.5 * 1.05 = 107.625 → 107
		assert.Equal(t, 97, result.Min, "Negative DEF clamped to 0")
		assert.Equal(t, 107, result.Max, "Negative DEF clamped to 0")
		assert.InDelta(t, 102.0, result.Average, 0.5)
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

		// Renewal: 100 × (4000 + 100) / (4000 + 10 × 10) = 100 × 4100 / 4100 = 100
		// Base = 100
		// Min = 100 * 0.95 * 5.0 = 475
		// Max = 100 * 1.05 * 5.0 = 525
		assert.Equal(t, 475, result.Min)
		assert.Equal(t, 525, result.Max)
	})

	t.Run("Multiple modifiers with 0.0 (immunity)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 10, 1.5, 0.0, 1.2)

		// Any modifier being 0.0 makes total 0.0
		assert.Equal(t, 1, result.Min, "Zero modifier should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Zero modifier should produce minimum 1 damage")
	})

	t.Run("Large numbers (overflow protection)", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(9999, 100, 2.0, 2.0)

		// Renewal: 9999 × (4000 + 9999) / (4000 + 100 × 10) = 9999 × 13999 / 5000 ≈ 27997.2
		// Base ≈ 27997.2
		// Variance: 26597.34 to 29397.06
		// With modifiers (4.0): 106389.36 to 117588.24
		assert.Greater(t, result.Min, 106300, "Should handle large numbers")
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

		// Renewal: 5 × (4000 + 5) / (4000 + 10 × 10) = 5 × 4005 / 4100 ≈ 4.88
		// Min = 4, Max = 5
		// Average should be (4 + 5) / 2 = 4.5
		assert.InDelta(t, 4.5, result.Average, 0.01,
			"Average should be 4.5")
	})
}

func TestCalculatePhysicalDamage_RealWorldScenarios(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Archer vs Small monster with bow", func(t *testing.T) {
		// Archer with 120 ATK, vs Small monster (5 DEF)
		// Bow vs Small = 1.0x
		result := provider.CalculatePhysicalDamage(120, 5, 1.0)

		// Renewal: 120 × (4000 + 120) / (4000 + 5 × 10) = 120 × 4120 / 4050 ≈ 122.07
		// Base = 122.07
		// Min = 115, Max = 128
		assert.Equal(t, 115, result.Min)
		assert.Equal(t, 128, result.Max)
	})

	t.Run("Swordman vs Large monster with disadvantage", func(t *testing.T) {
		// Swordman with 150 ATK, vs Large monster (40 DEF)
		// Sword vs Large = 0.75x
		result := provider.CalculatePhysicalDamage(150, 40, 0.75)

		// Renewal: 150 × (4000 + 150) / (4000 + 40 × 10) = 150 × 4150 / 4400 ≈ 141.48
		// Variance: 134.41 to 148.55
		// With 0.75x: 100.81 to 111.41 → 100 to 111
		assert.Equal(t, 100, result.Min)
		assert.Equal(t, 111, result.Max)
	})

	t.Run("Mage physical attack (low damage)", func(t *testing.T) {
		// Mage with 30 ATK, vs monster (15 DEF)
		// No size modifier
		result := provider.CalculatePhysicalDamage(30, 15)

		// Renewal: 30 × (4000 + 30) / (4000 + 15 × 10) = 30 × 4030 / 4150 ≈ 29.13
		// Base = 29.13
		// Min = 27, Max = 30
		assert.Equal(t, 27, result.Min)
		assert.Equal(t, 30, result.Max)
	})

	t.Run("Critical hit with elemental advantage", func(t *testing.T) {
		// High ATK (200), low DEF (10)
		// Fire vs Earth (1.5x)
		result := provider.CalculatePhysicalDamage(200, 10, 1.5)

		// Renewal: 200 × (4000 + 200) / (4000 + 10 × 10) = 200 × 4200 / 4100 ≈ 204.88
		// Variance: 194.64 to 215.12
		// With 1.5x: 291.96 to 322.68 → 291 to 322
		assert.Equal(t, 291, result.Min)
		assert.Equal(t, 322, result.Max)
	})

	t.Run("Boss with high DEF", func(t *testing.T) {
		// Player with 300 ATK, Boss with 200 DEF
		result := provider.CalculatePhysicalDamage(300, 200)

		// Renewal: 300 × (4000 + 300) / (4000 + 200 × 10) = 300 × 4300 / 6000 = 215
		// Base = 215
		// Min = 204, Max = 225
		assert.Equal(t, 204, result.Min)
		assert.Equal(t, 225, result.Max)
	})
}

func TestCalculatePhysicalDamage_ModifierChaining(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Single modifier", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Base = 102.5, with 2.0x: 194.75 to 215.25 → 194 to 215
		assert.Equal(t, 194, result.Min)
		assert.Equal(t, 215, result.Max)
	})

	t.Run("Two modifiers multiply together", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0, 1.5)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Base = 102.5, with 3.0x total: 292.125 to 322.875 → 292 to 322
		assert.Equal(t, 292, result.Min)
		assert.Equal(t, 322, result.Max)
	})

	t.Run("Three modifiers multiply together", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 2.0, 1.5, 0.5)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Base = 102.5, with 1.5x total: 146.0625 to 161.4375 → 146 to 161
		assert.Equal(t, 146, result.Min)
		assert.Equal(t, 161, result.Max)
	})

	t.Run("Many modifiers", func(t *testing.T) {
		result := provider.CalculatePhysicalDamage(100, 0, 1.1, 1.2, 0.9, 1.05, 0.95)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Total modifier = 1.1 * 1.2 * 0.9 * 1.05 * 0.95 ≈ 1.18503
		// Base = 102.5, with ~1.185x: ~115.5 to ~127.5
		assert.Greater(t, result.Min, 113)
		assert.Less(t, result.Min, 118)
		assert.Greater(t, result.Max, 125)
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

// ============================================================================
// US-2.9: Magical Damage Calculation Tests
// ============================================================================

func TestCalculateMagicalDamage_ValidScenarios(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name      string
		matk      int
		mdef      int
		modifiers []float64
		minDmg    int
		maxDmg    int
		avgMin    float64
		avgMax    float64
	}{
		{
			name:      "Novice Mage vs Poring (20 MATK, 5 MDEF)",
			matk:      20,
			mdef:      5,
			modifiers: nil,
			// Renewal: 20 × (4000 + 20) / (4000 + 5 × 10) = 20 × 4020 / 4050 ≈ 19.85
			minDmg: 18, // 19.85 * 0.95 = 18.86 → 18
			maxDmg: 20, // 19.85 * 1.05 = 20.84 → 20
			avgMin: 19.0,
			avgMax: 19.0,
		},
		{
			name:      "Mage vs Poring (80 MATK, 5 MDEF)",
			matk:      80,
			mdef:      5,
			modifiers: nil,
			// Renewal: 80 × (4000 + 80) / (4000 + 5 × 10) = 80 × 4080 / 4050 ≈ 80.59
			minDmg: 76, // 80.59 * 0.95 = 76.56 → 76
			maxDmg: 84, // 80.59 * 1.05 = 84.62 → 84
			avgMin: 80.0,
			avgMax: 80.0,
		},
		{
			name:      "Mage vs High MDEF monster (100 MATK, 40 MDEF)",
			matk:      100,
			mdef:      40,
			modifiers: nil,
			// Renewal: 100 × (4000 + 100) / (4000 + 40 × 10) = 100 × 4100 / 4400 ≈ 93.18
			minDmg: 88, // 93.18 * 0.95 = 88.52 → 88
			maxDmg: 97, // 93.18 * 1.05 = 97.84 → 97
			avgMin: 92.5,
			avgMax: 92.5,
		},
		{
			name:      "Fire spell vs Water monster (90 MATK, 10 MDEF, 1.5x element)",
			matk:      90,
			mdef:      10,
			modifiers: []float64{1.5},
			// Renewal: 90 × (4000 + 90) / (4000 + 10 × 10) = 90 × 4090 / 4100 ≈ 89.78
			minDmg: 127, // 89.78 * 0.95 * 1.5 = 127.89 → 127
			maxDmg: 141, // 89.78 * 1.05 * 1.5 = 141.45 → 141
			avgMin: 134.0,
			avgMax: 134.0,
		},
		{
			name:      "Multiple modifiers (120 MATK, 15 MDEF, element + race)",
			matk:      120,
			mdef:      15,
			modifiers: []float64{1.5, 1.25},
			// Renewal: 120 × (4000 + 120) / (4000 + 15 × 10) = 120 × 4120 / 4150 ≈ 119.28
			// Total modifier: 1.5 * 1.25 = 1.875
			minDmg: 212, // 119.28 * 0.95 * 1.875 = 212.34 → 212
			maxDmg: 234, // 119.28 * 1.05 * 1.875 = 234.86 → 234
			avgMin: 223.0,
			avgMax: 223.0,
		},
		{
			name:      "High magic damage scenario (400 MATK, 60 MDEF)",
			matk:      400,
			mdef:      60,
			modifiers: nil,
			// Renewal: 400 × (4000 + 400) / (4000 + 60 × 10) = 400 × 4400 / 4600 ≈ 382.61
			minDmg: 363, // 382.61 * 0.95 = 363.48 → 363
			maxDmg: 401, // 382.61 * 1.05 = 401.74 → 401
			avgMin: 382.0,
			avgMax: 382.0,
		},
		{
			name:      "Low MATK scenario (15 MATK, 8 MDEF)",
			matk:      15,
			mdef:      8,
			modifiers: nil,
			// Renewal: 15 × (4000 + 15) / (4000 + 8 × 10) = 15 × 4015 / 4080 ≈ 14.76
			minDmg: 14, // 14.76 * 0.95 = 14.02 → 14
			maxDmg: 15, // 14.76 * 1.05 = 15.50 → 15
			avgMin: 14.5,
			avgMax: 14.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculateMagicalDamage(tt.matk, tt.mdef, tt.modifiers...)

			assert.Equal(t, tt.minDmg, result.Min,
				"Min damage mismatch for %s", tt.name)
			assert.Equal(t, tt.maxDmg, result.Max,
				"Max damage mismatch for %s", tt.name)
			assert.InDelta(t, tt.avgMin, result.Average, 0.1,
				"Average damage mismatch for %s", tt.name)
		})
	}
}

func TestCalculateMagicalDamage_ElementModifiers(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Element advantage increases damage", func(t *testing.T) {
		matk := 100
		mdef := 10

		baseDmg := provider.CalculateMagicalDamage(matk, mdef)
		advantageDmg := provider.CalculateMagicalDamage(matk, mdef, 1.5)

		assert.Greater(t, advantageDmg.Min, baseDmg.Min,
			"Element advantage should increase minimum damage")
		assert.Greater(t, advantageDmg.Max, baseDmg.Max,
			"Element advantage should increase maximum damage")
		assert.Greater(t, advantageDmg.Average, baseDmg.Average,
			"Element advantage should increase average damage")
	})

	t.Run("Element disadvantage reduces damage", func(t *testing.T) {
		matk := 100
		mdef := 10

		baseDmg := provider.CalculateMagicalDamage(matk, mdef)
		disadvantageDmg := provider.CalculateMagicalDamage(matk, mdef, 0.5)

		assert.Less(t, disadvantageDmg.Min, baseDmg.Min,
			"Element disadvantage should reduce minimum damage")
		assert.Less(t, disadvantageDmg.Max, baseDmg.Max,
			"Element disadvantage should reduce maximum damage")
		assert.Less(t, disadvantageDmg.Average, baseDmg.Average,
			"Element disadvantage should reduce average damage")
	})

	t.Run("Element immunity (0.0x)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10, 0.0)

		assert.Equal(t, 1, result.Min, "Element immunity should produce minimum 1 damage")
		assert.Equal(t, 1, result.Max, "Element immunity should produce minimum 1 damage")
		assert.InDelta(t, 1.0, result.Average, 0.01)
	})

	t.Run("Very strong element (2.0x)", func(t *testing.T) {
		matk := 100
		mdef := 0
		result := provider.CalculateMagicalDamage(matk, mdef, 2.0)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// With 2.0x: 194.75 to 215.25 → 194 to 215
		assert.Equal(t, 194, result.Min)
		assert.Equal(t, 215, result.Max)
	})
}

func TestCalculateMagicalDamage_MDEFReduction(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("MDEF reduces damage (diminishing returns)", func(t *testing.T) {
		matk := 200

		lowMDEF := provider.CalculateMagicalDamage(matk, 10)
		medMDEF := provider.CalculateMagicalDamage(matk, 50)
		highMDEF := provider.CalculateMagicalDamage(matk, 100)

		assert.Greater(t, lowMDEF.Average, medMDEF.Average,
			"Higher MDEF should reduce damage")
		assert.Greater(t, medMDEF.Average, highMDEF.Average,
			"Even higher MDEF should reduce damage further")
	})

	t.Run("MDEF diminishing returns (not linear)", func(t *testing.T) {
		matk := 300

		// Calculate damage reduction between MDEF values
		mdef0 := provider.CalculateMagicalDamage(matk, 0)
		mdef50 := provider.CalculateMagicalDamage(matk, 50)
		mdef100 := provider.CalculateMagicalDamage(matk, 100)

		// First 50 MDEF reduction
		reduction1 := mdef0.Average - mdef50.Average
		// Second 50 MDEF reduction
		reduction2 := mdef50.Average - mdef100.Average

		// Diminishing returns: second 50 MDEF should reduce less than first 50
		assert.Less(t, reduction2, reduction1,
			"MDEF should have diminishing returns (second 50 MDEF reduces less than first 50)")
	})

	t.Run("Very high MDEF still allows damage", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 200)

		// Renewal formula ensures damage is never fully negated
		assert.Greater(t, result.Min, 0, "Even high MDEF should allow damage")
		assert.Greater(t, result.Max, result.Min, "Should still have damage range")
	})

	t.Run("MDEF equals MATK (Renewal does significant damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 100)

		// Renewal: 100 × (4000 + 100) / (4000 + 100 × 10) = 100 × 4100 / 5000 = 82
		// Min = 82 * 0.95 = 77.9 → 77
		// Max = 82 * 1.05 = 86.1 → 86
		assert.Equal(t, 77, result.Min, "Equal MATK/MDEF should still do damage")
		assert.Equal(t, 86, result.Max, "Equal MATK/MDEF should still do damage")
	})
}

func TestCalculateMagicalDamage_Variance(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Variance is ±5% of base damage", func(t *testing.T) {
		matk := 150
		mdef := 0
		result := provider.CalculateMagicalDamage(matk, mdef)

		// Renewal: 150 × (4000 + 150) / 4000 = 150 × 4150 / 4000 = 155.625
		// Min = 155.625 * 0.95 = 147.84 → 147
		// Max = 155.625 * 1.05 = 163.41 → 163
		assert.Equal(t, 147, result.Min, "Min should be 95% of base")
		assert.Equal(t, 163, result.Max, "Max should be 105% of base")
		assert.InDelta(t, 155.0, result.Average, 1.0, "Average should be ~155")
	})

	t.Run("Variance applies before modifiers", func(t *testing.T) {
		matk := 100
		mdef := 0
		modifier := 2.0
		result := provider.CalculateMagicalDamage(matk, mdef, modifier)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// With variance: 97.375 to 107.625
		// With 2.0x modifier: 194.75 to 215.25 → 194 to 215
		assert.Equal(t, 194, result.Min)
		assert.Equal(t, 215, result.Max)
		assert.InDelta(t, 204.5, result.Average, 0.5)
	})

	t.Run("Variance with multiple modifiers", func(t *testing.T) {
		matk := 80
		mdef := 20
		result := provider.CalculateMagicalDamage(matk, mdef, 1.5, 0.8)

		// Renewal: 80 × (4000 + 80) / (4000 + 20 × 10) = 80 × 4080 / 4200 ≈ 77.71
		// Variance: 73.82 to 81.60
		// With modifiers (1.5 * 0.8 = 1.2): 88.58 to 97.92 → 88 to 97
		assert.Equal(t, 88, result.Min)
		assert.Equal(t, 97, result.Max)
	})
}

func TestCalculateMagicalDamage_MinimumDamage(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("MDEF higher than MATK (Renewal still does damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(20, 80)

		// Renewal: 20 × (4000 + 20) / (4000 + 80 × 10) = 20 × 4020 / 4800 ≈ 16.75
		// Min = 16.75 * 0.95 = 15.91 → 15
		// Max = 16.75 * 1.05 = 17.59 → 17
		assert.Equal(t, 15, result.Min)
		assert.Equal(t, 17, result.Max)
		assert.InDelta(t, 16.0, result.Average, 0.5)
	})

	t.Run("Very low damage with disadvantage modifier", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(15, 10, 0.25)

		// Renewal: 15 × (4000 + 15) / (4000 + 10 × 10) = 15 × 4015 / 4100 ≈ 14.69
		// Variance: 13.95 to 15.42
		// With 0.25x: 3.49 to 3.86 → 3 to 3
		assert.Equal(t, 3, result.Min)
		assert.Equal(t, 3, result.Max)
	})

	t.Run("Very low MATK (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(8, 12, 1.2)

		// Should still produce at least minimum damage
		assert.GreaterOrEqual(t, result.Min, 1, "Should have minimum 1 damage")
		assert.GreaterOrEqual(t, result.Max, result.Min, "Max >= Min")
	})
}

func TestCalculateMagicalDamage_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero MATK (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(0, 10)

		assert.Equal(t, 1, result.Min)
		assert.Equal(t, 1, result.Max)
		assert.InDelta(t, 1.0, result.Average, 0.01)
	})

	t.Run("Zero MDEF (MATK gets bonus damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 0)

		// Renewal: 100 × (4000 + 100) / 4000 = 102.5
		// Min = 97, Max = 107
		assert.Equal(t, 97, result.Min)
		assert.Equal(t, 107, result.Max)
		assert.InDelta(t, 102.0, result.Average, 0.5)
	})

	t.Run("Negative MATK (treated as zero)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(-10, 5)

		assert.Equal(t, 1, result.Min)
		assert.Equal(t, 1, result.Max)
	})

	t.Run("Negative MDEF (clamped to zero)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, -20)

		// Should be same as MDEF = 0
		expected := provider.CalculateMagicalDamage(100, 0)
		assert.Equal(t, expected.Min, result.Min)
		assert.Equal(t, expected.Max, result.Max)
	})

	t.Run("No modifiers vs 1.0 modifier", func(t *testing.T) {
		result1 := provider.CalculateMagicalDamage(100, 10)
		result2 := provider.CalculateMagicalDamage(100, 10, 1.0)

		assert.Equal(t, result2.Min, result1.Min)
		assert.Equal(t, result2.Max, result1.Max)
	})

	t.Run("Modifier of 0.0 (minimum 1 damage)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10, 0.0)

		assert.Equal(t, 1, result.Min)
		assert.Equal(t, 1, result.Max)
	})

	t.Run("Very high modifier", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10, 5.0)

		// Renewal: 100 × (4000 + 100) / (4000 + 10 × 10) = 100
		// With 5.0x: 475 to 525
		assert.Equal(t, 475, result.Min)
		assert.Equal(t, 525, result.Max)
	})

	t.Run("Multiple modifiers with 0.0", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10, 1.5, 0.0, 1.2)

		assert.Equal(t, 1, result.Min)
		assert.Equal(t, 1, result.Max)
	})

	t.Run("Large numbers (overflow protection)", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(9999, 100, 2.0, 2.0)

		assert.Greater(t, result.Min, 106300)
		assert.Greater(t, result.Max, result.Min)
		assert.Greater(t, result.Average, 0.0)
	})
}

func TestCalculateMagicalDamage_AverageCalculation(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Average is (Min + Max) / 2", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(120, 25)

		expectedAvg := float64(result.Min+result.Max) / 2.0
		assert.InDelta(t, expectedAvg, result.Average, 0.01)
	})

	t.Run("Average with modifiers", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(180, 40, 1.5, 0.8)

		expectedAvg := float64(result.Min+result.Max) / 2.0
		assert.InDelta(t, expectedAvg, result.Average, 0.01)
	})
}

func TestCalculateMagicalDamage_RealWorldScenarios(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Wizard vs Low MDEF monster", func(t *testing.T) {
		// Wizard with 250 MATK vs monster (20 MDEF)
		result := provider.CalculateMagicalDamage(250, 20)

		// Renewal: 250 × (4000 + 250) / (4000 + 20 × 10) = 250 × 4250 / 4200 ≈ 252.98
		// Min = 240, Max = 265
		assert.Equal(t, 240, result.Min)
		assert.Equal(t, 265, result.Max)
	})

	t.Run("Fire Bolt vs Water monster", func(t *testing.T) {
		// Fire spell (150 MATK) vs Water element Lv2 (1.75x)
		result := provider.CalculateMagicalDamage(150, 15, 1.75)

		// Should have significant damage increase
		assert.Greater(t, result.Min, 240)
		assert.Greater(t, result.Max, 265)
	})

	t.Run("Acolyte weak magical attack", func(t *testing.T) {
		// Acolyte with 50 MATK vs monster (12 MDEF)
		result := provider.CalculateMagicalDamage(50, 12)

		// Renewal: 50 × (4000 + 50) / (4000 + 12 × 10) = 50 × 4050 / 4120 ≈ 49.15
		// Min = 46, Max = 51
		assert.Equal(t, 46, result.Min)
		assert.Equal(t, 51, result.Max)
	})

	t.Run("Boss with high MDEF", func(t *testing.T) {
		// High level mage (400 MATK) vs Boss (150 MDEF)
		result := provider.CalculateMagicalDamage(400, 150)

		// Renewal: 400 × (4000 + 400) / (4000 + 150 × 10) = 400 × 4400 / 5500 ≈ 320
		// Min = 304, Max = 336
		assert.Equal(t, 304, result.Min)
		assert.Equal(t, 336, result.Max)
	})
}

func TestCalculateMagicalDamage_DamageRangeStruct(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("DamageRange has all fields", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10)

		assert.IsType(t, 0, result.Min)
		assert.IsType(t, 0, result.Max)
		assert.IsType(t, 0.0, result.Average)
	})

	t.Run("Min is always <= Max", func(t *testing.T) {
		tests := []struct {
			matk      int
			mdef      int
			modifiers []float64
		}{
			{100, 10, nil},
			{50, 50, nil},
			{200, 150, []float64{1.5}},
			{10, 100, []float64{0.5}},
		}

		for _, tt := range tests {
			result := provider.CalculateMagicalDamage(tt.matk, tt.mdef, tt.modifiers...)
			assert.LessOrEqual(t, result.Min, result.Max,
				"Min should always be <= Max (MATK=%d, MDEF=%d)", tt.matk, tt.mdef)
		}
	})

	t.Run("Average is always between Min and Max", func(t *testing.T) {
		result := provider.CalculateMagicalDamage(100, 10, 1.5)

		assert.GreaterOrEqual(t, result.Average, float64(result.Min))
		assert.LessOrEqual(t, result.Average, float64(result.Max))
	})
}
