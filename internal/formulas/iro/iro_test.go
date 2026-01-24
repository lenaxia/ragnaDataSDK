package iro_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// US-2.1: Provider Interface Tests (Region, Mode)
// ============================================================================

func TestProvider_Region(t *testing.T) {
	provider := iro.NewProvider()

	region := provider.Region()
	assert.Equal(t, "iro", region, "Region should return 'iro'")
}

func TestProvider_Mode(t *testing.T) {
	provider := iro.NewProvider()

	mode := provider.Mode()
	assert.Equal(t, "renewal", mode, "Mode should return 'renewal'")
}

// ============================================================================
// US-2.2: ATK Calculation Tests
// ============================================================================

func TestCalculateATK_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name      string
		level     int
		str       int
		dex       int
		weaponATK int
		expected  int
	}{
		{
			name:      "Level 1, STR 1, Weapon 0",
			level:     1,
			str:       1,
			dex:       1,
			weaponATK: 0,
			expected:  1, // (1/4) + 1 + (1/10)² + 0 = 0 + 1 + 0 + 0 = 1
		},
		{
			name:      "Level 10, STR 10, Weapon 25",
			level:     10,
			str:       10,
			dex:       10,
			weaponATK: 25,
			expected:  38, // (10/4) + 10 + (10/10)² + 25 = 2 + 10 + 1 + 25 = 38
		},
		{
			name:      "Level 25, STR 35, Weapon 50",
			level:     25,
			str:       35,
			dex:       20,
			weaponATK: 50,
			expected:  100, // (25/4) + 35 + (35/10)² + 50 = 6 + 35 + 9 + 50 = 100
		},
		{
			name:      "Level 50, STR 60, Weapon 100",
			level:     50,
			str:       60,
			dex:       40,
			weaponATK: 100,
			expected:  208, // (50/4) + 60 + (60/10)² + 100 = 12 + 60 + 36 + 100 = 208
		},
		{
			name:      "Level 99, STR 99, Weapon 150",
			level:     99,
			str:       99,
			dex:       50,
			weaponATK: 150,
			expected:  354, // (99/4) + 99 + (99/10)² + 150 = 24 + 99 + 81 + 150 = 354
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			atk := provider.CalculateATK(tt.level, tt.str, tt.dex, tt.weaponATK)
			assert.Equal(t, tt.expected, atk, "ATK calculation mismatch")
		})
	}
}

func TestCalculateATK_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		atk := provider.CalculateATK(0, 50, 30, 100)
		expected := 0 + 50 + 25 + 100 // Level 1 → 1/4 = 0
		assert.Equal(t, expected, atk, "Level 0 should clamp to 1")

		atk = provider.CalculateATK(-5, 50, 30, 100)
		assert.Equal(t, expected, atk, "Negative level should clamp to 1")
	})

	t.Run("Zero/negative STR (clamp to 1)", func(t *testing.T) {
		atk := provider.CalculateATK(50, 0, 30, 100)
		expected := 12 + 1 + 0 + 100 // STR 1 → 1 + (1/10)² = 1 + 0 = 1
		assert.Equal(t, expected, atk, "STR 0 should clamp to 1")

		atk = provider.CalculateATK(50, -10, 30, 100)
		assert.Equal(t, expected, atk, "Negative STR should clamp to 1")
	})

	t.Run("Negative weapon ATK (clamp to 0)", func(t *testing.T) {
		atk := provider.CalculateATK(50, 50, 30, -50)
		expected := 12 + 50 + 25 + 0 // Weapon ATK clamped to 0
		assert.Equal(t, expected, atk, "Negative weapon ATK should clamp to 0")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		atk := provider.CalculateATK(200, 999, 999, 999)
		assert.Greater(t, atk, 0, "Should not overflow")
		assert.Less(t, atk, 100000, "Result should be reasonable")
	})
}

func TestCalculateATK_STRSquaredScaling(t *testing.T) {
	provider := iro.NewProvider()

	// Test that STR² bonus uses integer division correctly
	tests := []struct {
		str           int
		expectedBonus int
	}{
		{1, 0},     // (1/10)² = 0² = 0
		{9, 0},     // (9/10)² = 0² = 0
		{10, 1},    // (10/10)² = 1² = 1
		{19, 1},    // (19/10)² = 1² = 1
		{20, 4},    // (20/10)² = 2² = 4
		{30, 9},    // (30/10)² = 3² = 9
		{50, 25},   // (50/10)² = 5² = 25
		{99, 81},   // (99/10)² = 9² = 81
		{100, 100}, // (100/10)² = 10² = 100
	}

	for _, tt := range tests {
		t.Run("STR scaling test", func(t *testing.T) {
			atk := provider.CalculateATK(1, tt.str, 1, 0)
			// ATK = 0 (level/4) + STR + STR²bonus + 0 (weapon)
			expected := tt.str + tt.expectedBonus
			assert.Equal(t, expected, atk,
				"STR %d should give %d bonus, total %d", tt.str, tt.expectedBonus, expected)
		})
	}
}

// ============================================================================
// US-2.2: MATK Calculation Tests
// ============================================================================

func TestCalculateMATK_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		level        int
		intelligence int
		dex          int
		expected     int
	}{
		{
			name:         "Level 1, INT 1, DEX 1",
			level:        1,
			intelligence: 1,
			dex:          1,
			expected:     1, // (1/4) + 1 + (1/2) + (1/5) = 0 + 1 + 0 + 0 = 1
		},
		{
			name:         "Level 30, INT 50, DEX 30",
			level:        30,
			intelligence: 50,
			dex:          30,
			expected:     88, // (30/4) + 50 + (50/2) + (30/5) = 7 + 50 + 25 + 6 = 88
		},
		{
			name:         "Level 50, INT 80, DEX 50",
			level:        50,
			intelligence: 80,
			dex:          50,
			expected:     142, // (50/4) + 80 + (80/2) + (50/5) = 12 + 80 + 40 + 10 = 142
		},
		{
			name:         "Level 99, INT 99, DEX 99",
			level:        99,
			intelligence: 99,
			dex:          99,
			expected:     191, // (99/4) + 99 + (99/2) + (99/5) = 24 + 99 + 49 + 19 = 191
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matk := provider.CalculateMATK(tt.level, tt.intelligence, tt.dex)
			assert.Equal(t, tt.expected, matk, "MATK calculation mismatch")
		})
	}
}

func TestCalculateMATK_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		matk := provider.CalculateMATK(0, 50, 30)
		// (1/4) + 50 + (50/2) + (30/5) = 0 + 50 + 25 + 6 = 81
		expected := 0 + 50 + 25 + 6
		assert.Equal(t, expected, matk, "Level 0 should clamp to 1")

		matk = provider.CalculateMATK(-5, 50, 30)
		assert.Equal(t, expected, matk, "Negative level should clamp to 1")
	})

	t.Run("Zero/negative INT (clamp to 1)", func(t *testing.T) {
		matk := provider.CalculateMATK(50, 0, 30)
		// (50/4) + 1 + (1/2) + (30/5) = 12 + 1 + 0 + 6 = 19
		expected := 12 + 1 + 0 + 6
		assert.Equal(t, expected, matk, "INT 0 should clamp to 1")

		matk = provider.CalculateMATK(50, -10, 30)
		assert.Equal(t, expected, matk, "Negative INT should clamp to 1")
	})

	t.Run("Zero/negative DEX (clamp to 1)", func(t *testing.T) {
		matk := provider.CalculateMATK(50, 50, 0)
		// (50/4) + 50 + (50/2) + (1/5) = 12 + 50 + 25 + 0 = 87
		expected := 12 + 50 + 25 + 0
		assert.Equal(t, expected, matk, "DEX 0 should clamp to 1")

		matk = provider.CalculateMATK(50, 50, -10)
		assert.Equal(t, expected, matk, "Negative DEX should clamp to 1")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		matk := provider.CalculateMATK(200, 999, 999)
		assert.Greater(t, matk, 0, "Should not overflow")
		assert.Less(t, matk, 100000, "Result should be reasonable")
	})
}

func TestCalculateMATK_IntegerDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Test INT/2 and DEX/5 division
	tests := []struct {
		intelligence int
		dex          int
		intBonus     int
		dexBonus     int
	}{
		{1, 1, 0, 0},     // 1/2=0, 1/5=0
		{2, 4, 1, 0},     // 2/2=1, 4/5=0
		{10, 10, 5, 2},   // 10/2=5, 10/5=2
		{50, 50, 25, 10}, // 50/2=25, 50/5=10
		{99, 99, 49, 19}, // 99/2=49, 99/5=19
	}

	for _, tt := range tests {
		t.Run("Integer division test", func(t *testing.T) {
			matk := provider.CalculateMATK(1, tt.intelligence, tt.dex)
			// MATK = 0 (level/4) + INT + INT/2 + DEX/5
			expected := tt.intelligence + tt.intBonus + tt.dexBonus
			assert.Equal(t, expected, matk,
				"INT %d, DEX %d should give MATK %d", tt.intelligence, tt.dex, expected)
		})
	}
}

// ============================================================================
// US-2.10: Critical Rate Calculation Tests
// ============================================================================

func TestCalculateCritRate_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		attackerCRIT float64
		defenderLUK  int
		expected     float64
	}{
		{
			name:         "Equal CRIT and LUK",
			attackerCRIT: 50.0,
			defenderLUK:  50,
			expected:     0.01, // Min cap
		},
		{
			name:         "High CRIT, Low LUK",
			attackerCRIT: 100.0,
			defenderLUK:  20,
			expected:     0.08, // (100-20)*0.001 = 0.08
		},
		{
			name:         "Very high CRIT",
			attackerCRIT: 200.0,
			defenderLUK:  50,
			expected:     0.15, // (200-50)*0.001 = 0.15
		},
		{
			name:         "Max crit rate (100%)",
			attackerCRIT: 1500.0,
			defenderLUK:  50,
			expected:     1.0, // Max cap
		},
		{
			name:         "Low CRIT, High LUK (min cap)",
			attackerCRIT: 20.0,
			defenderLUK:  100,
			expected:     0.01, // Min cap
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			critRate := provider.CalculateCritRate(tt.attackerCRIT, tt.defenderLUK)
			assert.InDelta(t, tt.expected, critRate, 0.001, "Crit rate calculation mismatch")
		})
	}
}

func TestCalculateCritRate_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Negative CRIT (min cap)", func(t *testing.T) {
		critRate := provider.CalculateCritRate(-50.0, 20)
		assert.Equal(t, 0.01, critRate, "Negative CRIT should hit min cap")
	})

	t.Run("Negative defender LUK", func(t *testing.T) {
		critRate := provider.CalculateCritRate(50.0, -20)
		// (50 - (-20)) * 0.001 = 70 * 0.001 = 0.07
		assert.InDelta(t, 0.07, critRate, 0.001, "Negative LUK should work")
	})

	t.Run("Zero values", func(t *testing.T) {
		critRate := provider.CalculateCritRate(0.0, 0)
		assert.Equal(t, 0.01, critRate, "Zero values should hit min cap")
	})

	t.Run("Exactly at min threshold", func(t *testing.T) {
		// 10 = 1%, so anything below should be min
		critRate := provider.CalculateCritRate(10.0, 0)
		assert.Equal(t, 0.01, critRate, "Should be exactly at min cap")
	})

	t.Run("Exactly at max threshold", func(t *testing.T) {
		// 1000 difference = 100%
		critRate := provider.CalculateCritRate(1000.0, 0)
		assert.Equal(t, 1.0, critRate, "Should be exactly at max cap")
	})

	t.Run("Beyond max threshold", func(t *testing.T) {
		critRate := provider.CalculateCritRate(5000.0, 0)
		assert.Equal(t, 1.0, critRate, "Should cap at 100%")
	})
}
