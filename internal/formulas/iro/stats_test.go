package iro_test

import (
	"fmt"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// US-2.3: DEF/MDEF Calculation Tests
// ============================================================================

func TestCalculateDEF_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		level        int
		vit          int
		equipmentDEF int
		expectedHard int
		expectedSoft int
	}{
		{
			name:         "VIT 1, Equipment 0 (minimum)",
			level:        1,
			vit:          1,
			equipmentDEF: 0,
			expectedHard: 0,
			expectedSoft: 1, // 1 + (1/2) = 1 + 0 = 1
		},
		{
			name:         "VIT 10, Equipment 5",
			level:        10,
			vit:          10,
			equipmentDEF: 5,
			expectedHard: 5,
			expectedSoft: 15, // 10 + (10/2) = 10 + 5 = 15
		},
		{
			name:         "VIT 50, Equipment 10",
			level:        50,
			vit:          50,
			equipmentDEF: 10,
			expectedHard: 10,
			expectedSoft: 75, // 50 + (50/2) = 50 + 25 = 75
		},
		{
			name:         "VIT 99, Equipment 30",
			level:        99,
			vit:          99,
			equipmentDEF: 30,
			expectedHard: 30,
			expectedSoft: 148, // 99 + (99/2) = 99 + 49 = 148
		},
		{
			name:         "VIT 100, Equipment 50",
			level:        99,
			vit:          100,
			equipmentDEF: 50,
			expectedHard: 50,
			expectedSoft: 150, // 100 + (100/2) = 100 + 50 = 150
		},
		{
			name:         "VIT 999, Equipment 99 (maximum)",
			level:        200,
			vit:          999,
			equipmentDEF: 99,
			expectedHard: 99,
			expectedSoft: 1498, // 999 + (999/2) = 999 + 499 = 1498
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateDEF(tt.level, tt.vit, tt.equipmentDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard DEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft DEF mismatch")
		})
	}
}

func TestCalculateDEF_IntegerDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify integer division works correctly for odd/even values
	tests := []struct {
		vit          int
		expectedSoft int
	}{
		{1, 1},    // 1 + 0 = 1
		{2, 3},    // 2 + 1 = 3
		{3, 4},    // 3 + 1 = 4
		{5, 7},    // 5 + 2 = 7
		{11, 16},  // 11 + 5 = 16
		{51, 76},  // 51 + 25 = 76
		{99, 148}, // 99 + 49 = 148
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("VIT %d", tt.vit), func(t *testing.T) {
			_, soft := provider.CalculateDEF(50, tt.vit, 0)
			assert.Equal(t, tt.expectedSoft, soft,
				"Soft DEF calculation incorrect for VIT %d", tt.vit)
		})
	}
}

func TestCalculateDEF_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative VIT (should clamp to 1)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(10, 0, 10)
		assert.Equal(t, 10, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft DEF should be 1 with VIT clamped to 1")

		hard, soft = provider.CalculateDEF(10, -5, 10)
		assert.Equal(t, 10, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft DEF should be 1 with negative VIT clamped to 1")
	})

	t.Run("Zero equipment DEF", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(50, 50, 0)
		assert.Equal(t, 0, hard, "Hard DEF should be 0")
		assert.Equal(t, 75, soft, "Soft DEF should still calculate from VIT")
	})

	t.Run("Negative equipment DEF (should clamp to 0)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(50, 50, -10)
		assert.Equal(t, 0, hard, "Hard DEF should clamp to 0")
		assert.Equal(t, 75, soft, "Soft DEF should calculate normally")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		hard, soft := provider.CalculateDEF(200, 999, 99)
		assert.Equal(t, 99, hard, "Hard DEF should equal equipment")
		assert.Equal(t, 1498, soft, "Soft DEF should be 999 + 499")
		assert.Greater(t, soft, 0, "Should not overflow")
	})
}

func TestCalculateMDEF_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name          string
		level         int
		intelligence  int
		equipmentMDEF int
		expectedHard  int
		expectedSoft  int
	}{
		{
			name:          "INT 1, Equipment 0 (minimum)",
			level:         1,
			intelligence:  1,
			equipmentMDEF: 0,
			expectedHard:  0,
			expectedSoft:  1, // 1 + (1/2) = 1 + 0 = 1
		},
		{
			name:          "INT 10, Equipment 5",
			level:         10,
			intelligence:  10,
			equipmentMDEF: 5,
			expectedHard:  5,
			expectedSoft:  15, // 10 + (10/2) = 10 + 5 = 15
		},
		{
			name:          "INT 50, Equipment 10",
			level:         50,
			intelligence:  50,
			equipmentMDEF: 10,
			expectedHard:  10,
			expectedSoft:  75, // 50 + (50/2) = 50 + 25 = 75
		},
		{
			name:          "INT 99, Equipment 30",
			level:         99,
			intelligence:  99,
			equipmentMDEF: 30,
			expectedHard:  30,
			expectedSoft:  148, // 99 + (99/2) = 99 + 49 = 148
		},
		{
			name:          "INT 100, Equipment 50",
			level:         99,
			intelligence:  100,
			equipmentMDEF: 50,
			expectedHard:  50,
			expectedSoft:  150, // 100 + (100/2) = 100 + 50 = 150
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := provider.CalculateMDEF(tt.level, tt.intelligence, tt.equipmentMDEF)
			assert.Equal(t, tt.expectedHard, hard, "Hard MDEF mismatch")
			assert.Equal(t, tt.expectedSoft, soft, "Soft MDEF mismatch")
		})
	}
}

func TestCalculateMDEF_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative INT (should clamp to 1)", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(10, 0, 10)
		assert.Equal(t, 10, hard, "Hard MDEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft MDEF should be 1 with INT clamped to 1")

		hard, soft = provider.CalculateMDEF(10, -5, 10)
		assert.Equal(t, 10, hard, "Hard MDEF should equal equipment")
		assert.Equal(t, 1, soft, "Soft MDEF should be 1 with negative INT clamped to 1")
	})

	t.Run("Zero equipment MDEF", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(50, 50, 0)
		assert.Equal(t, 0, hard, "Hard MDEF should be 0")
		assert.Equal(t, 75, soft, "Soft MDEF should still calculate from INT")
	})

	t.Run("Negative equipment MDEF (should clamp to 0)", func(t *testing.T) {
		hard, soft := provider.CalculateMDEF(50, 50, -10)
		assert.Equal(t, 0, hard, "Hard MDEF should clamp to 0")
		assert.Equal(t, 75, soft, "Soft MDEF should calculate normally")
	})
}

func TestDEF_MDEF_Symmetry(t *testing.T) {
	provider := iro.NewProvider()

	// DEF and MDEF should work identically with same inputs
	tests := []struct {
		stat      int
		equipment int
	}{
		{1, 0},
		{50, 10},
		{100, 50},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Stat %d, Equipment %d", tt.stat, tt.equipment), func(t *testing.T) {
			defHard, defSoft := provider.CalculateDEF(50, tt.stat, tt.equipment)
			mdefHard, mdefSoft := provider.CalculateMDEF(50, tt.stat, tt.equipment)

			assert.Equal(t, defHard, mdefHard, "Hard values should match")
			assert.Equal(t, defSoft, mdefSoft, "Soft values should match with same stat")
		})
	}
}

// ============================================================================
// US-2.4: HIT/FLEE Calculation Tests
// ============================================================================

func TestCalculateHIT_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		level    int
		dex      int
		luk      int
		bonus    int
		expected int
	}{
		{
			name:     "Level 1, DEX 1, LUK 0 (minimum)",
			level:    1,
			dex:      1,
			luk:      0,
			bonus:    0,
			expected: 2, // 1 + 1 + 0 + 0 = 2
		},
		{
			name:     "Level 10, DEX 10, LUK 15",
			level:    10,
			dex:      10,
			luk:      15,
			bonus:    0,
			expected: 25, // 10 + 10 + (15/3) + 0 = 10 + 10 + 5 + 0 = 25
		},
		{
			name:     "Level 50, DEX 50, LUK 30, Bonus 10",
			level:    50,
			dex:      50,
			luk:      30,
			bonus:    10,
			expected: 120, // 50 + 50 + (30/3) + 10 = 50 + 50 + 10 + 10 = 120
		},
		{
			name:     "Level 99, DEX 99, LUK 50, Bonus 20",
			level:    99,
			dex:      99,
			luk:      50,
			bonus:    20,
			expected: 234, // 99 + 99 + (50/3) + 20 = 99 + 99 + 16 + 20 = 234
		},
		{
			name:     "Level 150, DEX 120, LUK 99, Bonus 30",
			level:    150,
			dex:      120,
			luk:      99,
			bonus:    30,
			expected: 333, // 150 + 120 + (99/3) + 30 = 150 + 120 + 33 + 30 = 333
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hit := provider.CalculateHIT(tt.level, tt.dex, tt.luk, tt.bonus)
			assert.Equal(t, tt.expected, hit, "HIT calculation mismatch")
		})
	}
}

func TestCalculateHIT_LUKDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify LUK/3 integer division
	tests := []struct {
		luk           int
		expectedBonus int
	}{
		{0, 0},   // 0/3 = 0
		{1, 0},   // 1/3 = 0
		{2, 0},   // 2/3 = 0
		{3, 1},   // 3/3 = 1
		{5, 1},   // 5/3 = 1
		{9, 3},   // 9/3 = 3
		{15, 5},  // 15/3 = 5
		{30, 10}, // 30/3 = 10
		{50, 16}, // 50/3 = 16
		{99, 33}, // 99/3 = 33
	}

	baseLevel := 50
	dex := 50
	bonus := 0

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			hit := provider.CalculateHIT(baseLevel, dex, tt.luk, bonus)
			expected := baseLevel + dex + tt.expectedBonus + bonus
			assert.Equal(t, expected, hit,
				"HIT calculation incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateHIT_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		hit := provider.CalculateHIT(0, 10, 10, 0)
		assert.GreaterOrEqual(t, hit, 1, "HIT should include level 1 minimum")

		hit = provider.CalculateHIT(-5, 10, 10, 0)
		assert.GreaterOrEqual(t, hit, 1, "HIT should include level 1 minimum")
	})

	t.Run("Zero/negative DEX (clamp to 1)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 0, 10, 0)
		assert.GreaterOrEqual(t, hit, 50+1, "DEX should clamp to 1")

		hit = provider.CalculateHIT(50, -5, 10, 0)
		assert.GreaterOrEqual(t, hit, 50+1, "DEX should clamp to 1")
	})

	t.Run("Negative LUK (clamp to 0)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 50, -10, 0)
		expected := 50 + 50 + 0 + 0
		assert.Equal(t, expected, hit, "Negative LUK should clamp to 0")
	})

	t.Run("Negative bonus (clamp to 0)", func(t *testing.T) {
		hit := provider.CalculateHIT(50, 50, 10, -20)
		expected := 50 + 50 + (10 / 3) + 0
		assert.Equal(t, expected, hit, "Negative bonus should clamp to 0")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		hit := provider.CalculateHIT(200, 999, 999, 100)
		assert.Greater(t, hit, 0, "Should not overflow")
		assert.Less(t, hit, 100000, "Result should be reasonable")
	})
}

func TestCalculateFLEE_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		level    int
		agi      int
		luk      int
		bonus    int
		expected int
	}{
		{
			name:     "Level 1, AGI 1, LUK 0 (minimum)",
			level:    1,
			agi:      1,
			luk:      0,
			bonus:    0,
			expected: 2, // 1 + 1 + 0 + 0 = 2
		},
		{
			name:     "Level 10, AGI 10, LUK 25",
			level:    10,
			agi:      10,
			luk:      25,
			bonus:    0,
			expected: 25, // 10 + 10 + (25/5) + 0 = 10 + 10 + 5 + 0 = 25
		},
		{
			name:     "Level 50, AGI 50, LUK 30, Bonus 10",
			level:    50,
			agi:      50,
			luk:      30,
			bonus:    10,
			expected: 116, // 50 + 50 + (30/5) + 10 = 50 + 50 + 6 + 10 = 116
		},
		{
			name:     "Level 99, AGI 99, LUK 50, Bonus 20",
			level:    99,
			agi:      99,
			luk:      50,
			bonus:    20,
			expected: 228, // 99 + 99 + (50/5) + 20 = 99 + 99 + 10 + 20 = 228
		},
		{
			name:     "Level 150, AGI 120, LUK 99, Bonus 30",
			level:    150,
			agi:      120,
			luk:      99,
			bonus:    30,
			expected: 319, // 150 + 120 + (99/5) + 30 = 150 + 120 + 19 + 30 = 319
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flee := provider.CalculateFLEE(tt.level, tt.agi, tt.luk, tt.bonus)
			assert.Equal(t, tt.expected, flee, "FLEE calculation mismatch")
		})
	}
}

func TestCalculateFLEE_LUKDivision(t *testing.T) {
	provider := iro.NewProvider()

	// Verify LUK/5 integer division
	tests := []struct {
		luk           int
		expectedBonus int
	}{
		{0, 0},   // 0/5 = 0
		{4, 0},   // 4/5 = 0
		{5, 1},   // 5/5 = 1
		{9, 1},   // 9/5 = 1
		{10, 2},  // 10/5 = 2
		{25, 5},  // 25/5 = 5
		{30, 6},  // 30/5 = 6
		{50, 10}, // 50/5 = 10
		{99, 19}, // 99/5 = 19
	}

	baseLevel := 50
	agi := 50
	bonus := 0

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			flee := provider.CalculateFLEE(baseLevel, agi, tt.luk, bonus)
			expected := baseLevel + agi + tt.expectedBonus + bonus
			assert.Equal(t, expected, flee,
				"FLEE calculation incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateFLEE_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative level (clamp to 1)", func(t *testing.T) {
		flee := provider.CalculateFLEE(0, 10, 10, 0)
		assert.GreaterOrEqual(t, flee, 1, "FLEE should include level 1 minimum")

		flee = provider.CalculateFLEE(-5, 10, 10, 0)
		assert.GreaterOrEqual(t, flee, 1, "FLEE should include level 1 minimum")
	})

	t.Run("Zero/negative AGI (clamp to 1)", func(t *testing.T) {
		flee := provider.CalculateFLEE(50, 0, 10, 0)
		assert.GreaterOrEqual(t, flee, 50+1, "AGI should clamp to 1")

		flee = provider.CalculateFLEE(50, -5, 10, 0)
		assert.GreaterOrEqual(t, flee, 50+1, "AGI should clamp to 1")
	})

	t.Run("Negative LUK (clamp to 0)", func(t *testing.T) {
		flee := provider.CalculateFLEE(50, 50, -10, 0)
		expected := 50 + 50 + 0 + 0
		assert.Equal(t, expected, flee, "Negative LUK should clamp to 0")
	})

	t.Run("Negative bonus (clamp to 0)", func(t *testing.T) {
		flee := provider.CalculateFLEE(50, 50, 10, -20)
		expected := 50 + 50 + (10 / 5) + 0
		assert.Equal(t, expected, flee, "Negative bonus should clamp to 0")
	})

	t.Run("High LUK values", func(t *testing.T) {
		// Test various high LUK values and their bonuses
		tests := []struct {
			luk           int
			expectedBonus int
		}{
			{100, 20},  // 100/5 = 20
			{150, 30},  // 150/5 = 30
			{200, 40},  // 200/5 = 40
			{500, 100}, // 500/5 = 100
		}

		for _, tt := range tests {
			flee := provider.CalculateFLEE(50, 50, tt.luk, 0)
			expected := 50 + 50 + tt.expectedBonus
			assert.Equal(t, expected, flee,
				"High LUK %d should give correct bonus", tt.luk)
		}
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		flee := provider.CalculateFLEE(200, 999, 999, 100)
		assert.Greater(t, flee, 0, "Should not overflow")
		assert.Less(t, flee, 100000, "Result should be reasonable")
	})
}

func TestHIT_FLEE_LUKDifference(t *testing.T) {
	provider := iro.NewProvider()

	// Verify that LUK contributes differently to HIT vs FLEE
	level := 50
	stat := 50
	luk := 30
	bonus := 0

	hit := provider.CalculateHIT(level, stat, luk, bonus)
	flee := provider.CalculateFLEE(level, stat, luk, bonus)

	// With LUK 30:
	// HIT gets 30/3 = 10 bonus
	// FLEE gets 30/5 = 6 bonus
	// So HIT should be 4 higher than FLEE
	assert.Equal(t, hit-4, flee,
		"HIT should be 4 higher than FLEE with same stats and LUK 30")
}

// ============================================================================
// US-2.5: CRIT Calculation Tests
// ============================================================================

func TestCalculateCRIT_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		luk      int
		bonus    int
		expected float64
	}{
		{
			name:     "LUK 0, Bonus 0 (minimum)",
			luk:      0,
			bonus:    0,
			expected: 0.0, // (0 × 0.3 + 0) / 100 = 0
		},
		{
			name:     "LUK 10, Bonus 0",
			luk:      10,
			bonus:    0,
			expected: 0.03, // (10 × 0.3 + 0) / 100 = 3 / 100 = 0.03
		},
		{
			name:     "LUK 50, Bonus 10",
			luk:      50,
			bonus:    10,
			expected: 0.25, // (50 × 0.3 + 10) / 100 = 25 / 100 = 0.25
		},
		{
			name:     "LUK 100, Bonus 20",
			luk:      100,
			bonus:    20,
			expected: 0.50, // (100 × 0.3 + 20) / 100 = 50 / 100 = 0.50
		},
		{
			name:     "LUK 120, Bonus 30",
			luk:      120,
			bonus:    30,
			expected: 0.66, // (120 × 0.3 + 30) / 100 = 66 / 100 = 0.66
		},
		{
			name:     "LUK 150, Bonus 50",
			luk:      150,
			bonus:    50,
			expected: 0.95, // (150 × 0.3 + 50) / 100 = 95 / 100 = 0.95
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			crit := provider.CalculateCRIT(tt.luk, tt.bonus)
			assert.InDelta(t, tt.expected, crit, 0.001,
				"CRIT calculation mismatch")
		})
	}
}

func TestCalculateCRIT_FloatingPointPrecision(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		luk      int
		bonus    int
		expected float64
	}{
		{1, 0, 0.003},  // 0.3 / 100
		{5, 0, 0.015},  // 1.5 / 100
		{33, 0, 0.099}, // 9.9 / 100
		{67, 0, 0.201}, // 20.1 / 100
		{99, 0, 0.297}, // 29.7 / 100
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("LUK %d", tt.luk), func(t *testing.T) {
			crit := provider.CalculateCRIT(tt.luk, tt.bonus)
			assert.InDelta(t, tt.expected, crit, 0.001,
				"CRIT precision incorrect for LUK %d", tt.luk)
		})
	}
}

func TestCalculateCRIT_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Negative LUK (clamp to 0)", func(t *testing.T) {
		crit := provider.CalculateCRIT(-10, 0)
		assert.Equal(t, 0.0, crit, "Negative LUK should result in 0 crit")
	})

	t.Run("Negative bonus (clamp to 0)", func(t *testing.T) {
		crit := provider.CalculateCRIT(50, -20)
		expected := 50 * 0.3 / 100.0 // Only LUK contribution
		assert.InDelta(t, expected, crit, 0.001,
			"Negative bonus should clamp to 0")
	})

	t.Run("Zero LUK with bonus", func(t *testing.T) {
		crit := provider.CalculateCRIT(0, 30)
		expected := 0.30 // Only bonus: 30 / 100 = 0.30
		assert.Equal(t, expected, crit,
			"Zero LUK with bonus should give bonus crit")
	})

	t.Run("High values (over 100%)", func(t *testing.T) {
		crit := provider.CalculateCRIT(200, 100)
		// (200 × 0.3 + 100) / 100 = 160 / 100 = 1.6 (160%)
		assert.Greater(t, crit, 1.0,
			"Should allow crit rate over 100% (rare but possible)")
		assert.InDelta(t, 1.6, crit, 0.001, "High crit calculation incorrect")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		crit := provider.CalculateCRIT(999, 100)
		assert.Greater(t, crit, 0.0, "Should not overflow")
		assert.Less(t, crit, 10.0, "Result should be reasonable")
	})
}

func TestCalculateCRIT_BonusImpact(t *testing.T) {
	provider := iro.NewProvider()

	baseLuk := 50
	baseBonus := 0

	// Test bonus scaling
	crit0 := provider.CalculateCRIT(baseLuk, baseBonus)
	crit10 := provider.CalculateCRIT(baseLuk, baseBonus+10)
	crit20 := provider.CalculateCRIT(baseLuk, baseBonus+20)

	// Each +10 bonus should add 0.10 (10%) to crit rate
	assert.InDelta(t, 0.10, crit10-crit0, 0.001,
		"+10 bonus should add 10% crit")
	assert.InDelta(t, 0.20, crit20-crit0, 0.001,
		"+20 bonus should add 20% crit")
}

// ============================================================================
// US-2.6: ASPD Calculation Tests
// ============================================================================

func TestCalculateASPD_ValidInputs(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name     string
		baseASPD float64
		agi      int
		dex      int
		jobClass string
		expected float64
	}{
		{
			name:     "Novice with Knife",
			baseASPD: 145.0,
			agi:      10,
			dex:      10,
			jobClass: "Novice",
			expected: 148.0, // 145 + (10×0.2) + (10×0.1) = 145 + 2 + 1 = 148
		},
		{
			name:     "Swordsman with Sword",
			baseASPD: 140.0,
			agi:      50,
			dex:      30,
			jobClass: "Swordman",
			expected: 153.0, // 140 + (50×0.2) + (30×0.1) = 140 + 10 + 3 = 153
		},
		{
			name:     "Assassin with Katar (High AGI)",
			baseASPD: 145.0,
			agi:      99,
			dex:      50,
			jobClass: "Assassin",
			expected: 169.8, // 145 + (99×0.2) + (50×0.1) = 145 + 19.8 + 5 = 169.8
		},
		{
			name:     "Archer with Bow",
			baseASPD: 140.0,
			agi:      70,
			dex:      60,
			jobClass: "Archer",
			expected: 160.0, // 140 + (70×0.2) + (60×0.1) = 140 + 14 + 6 = 160
		},
		{
			name:     "Knight with Two-Hand Sword (Slow weapon)",
			baseASPD: 130.0,
			agi:      60,
			dex:      40,
			jobClass: "Knight",
			expected: 146.0, // 130 + (60×0.2) + (40×0.1) = 130 + 12 + 4 = 146
		},
		{
			name:     "Priest with Mace",
			baseASPD: 138.0,
			agi:      40,
			dex:      50,
			jobClass: "Priest",
			expected: 151.0, // 138 + (40×0.2) + (50×0.1) = 138 + 8 + 5 = 151
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aspd := provider.CalculateASPD(tt.baseASPD, tt.agi, tt.dex, tt.jobClass)
			assert.InDelta(t, tt.expected, aspd, 0.1,
				"ASPD calculation mismatch")
		})
	}
}

func TestCalculateASPD_StatScaling(t *testing.T) {
	provider := iro.NewProvider()
	baseASPD := 140.0
	jobClass := "TestJob"

	t.Run("AGI scaling", func(t *testing.T) {
		// Test that AGI contributes 0.2 per point
		aspd0 := provider.CalculateASPD(baseASPD, 0, 0, jobClass)
		aspd10 := provider.CalculateASPD(baseASPD, 10, 0, jobClass)
		aspd50 := provider.CalculateASPD(baseASPD, 50, 0, jobClass)

		assert.InDelta(t, 2.0, aspd10-aspd0, 0.01,
			"10 AGI should add 2.0 ASPD")
		assert.InDelta(t, 10.0, aspd50-aspd0, 0.01,
			"50 AGI should add 10.0 ASPD")
	})

	t.Run("DEX scaling", func(t *testing.T) {
		// Test that DEX contributes 0.1 per point
		aspd0 := provider.CalculateASPD(baseASPD, 0, 0, jobClass)
		aspd10 := provider.CalculateASPD(baseASPD, 0, 10, jobClass)
		aspd50 := provider.CalculateASPD(baseASPD, 0, 50, jobClass)

		assert.InDelta(t, 1.0, aspd10-aspd0, 0.01,
			"10 DEX should add 1.0 ASPD")
		assert.InDelta(t, 5.0, aspd50-aspd0, 0.01,
			"50 DEX should add 5.0 ASPD")
	})

	t.Run("Combined AGI and DEX", func(t *testing.T) {
		aspd := provider.CalculateASPD(baseASPD, 50, 50, jobClass)
		// 140 + 10 + 5 = 155
		assert.InDelta(t, 155.0, aspd, 0.01,
			"Combined AGI and DEX should add correctly")
	})
}

func TestCalculateASPD_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Zero/negative baseASPD (clamp to 100)", func(t *testing.T) {
		aspd := provider.CalculateASPD(0, 50, 30, "Test")
		// 100 (clamped) + (50×0.2) + (30×0.1) = 100 + 10 + 3 = 113
		assert.GreaterOrEqual(t, aspd, 113.0,
			"Zero baseASPD should clamp to 100, then add bonuses")

		aspd = provider.CalculateASPD(-50, 50, 30, "Test")
		// Same result
		assert.GreaterOrEqual(t, aspd, 113.0,
			"Negative baseASPD should clamp to 100, then add bonuses")
	})

	t.Run("Zero/negative AGI", func(t *testing.T) {
		aspd0 := provider.CalculateASPD(140.0, 0, 30, "Test")
		aspdNeg := provider.CalculateASPD(140.0, -10, 30, "Test")

		// Both should give same result (AGI treated as 0)
		assert.Equal(t, aspd0, aspdNeg,
			"Negative AGI should be treated as 0")
	})

	t.Run("Zero/negative DEX", func(t *testing.T) {
		aspd0 := provider.CalculateASPD(140.0, 50, 0, "Test")
		aspdNeg := provider.CalculateASPD(140.0, 50, -10, "Test")

		// Both should give same result (DEX treated as 0)
		assert.Equal(t, aspd0, aspdNeg,
			"Negative DEX should be treated as 0")
	})

	t.Run("Maximum values (no overflow)", func(t *testing.T) {
		aspd := provider.CalculateASPD(150.0, 999, 999, "Test")
		assert.Greater(t, aspd, 0.0, "Should not overflow")
		assert.Less(t, aspd, 10000.0, "Result should be reasonable")
	})

	t.Run("Very high ASPD (no artificial cap)", func(t *testing.T) {
		// Extreme build
		aspd := provider.CalculateASPD(150.0, 200, 200, "Test")
		// 150 + 40 + 20 = 210
		assert.InDelta(t, 210.0, aspd, 0.01,
			"Should calculate high ASPD without capping")
	})
}

func TestCalculateASPD_JobClassParameter(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Job class currently ignored", func(t *testing.T) {
		// Verify that different job classes give same result
		// (since job-specific formulas are not yet implemented)
		aspd1 := provider.CalculateASPD(140.0, 50, 30, "Swordman")
		aspd2 := provider.CalculateASPD(140.0, 50, 30, "Assassin")
		aspd3 := provider.CalculateASPD(140.0, 50, 30, "Archer")
		aspd4 := provider.CalculateASPD(140.0, 50, 30, "")

		assert.Equal(t, aspd1, aspd2, "Job class should not affect simplified formula")
		assert.Equal(t, aspd1, aspd3, "Job class should not affect simplified formula")
		assert.Equal(t, aspd1, aspd4, "Empty job class should work")
	})
}

func TestCalculateASPD_WeaponTypeComparison(t *testing.T) {
	provider := iro.NewProvider()
	agi := 60
	dex := 40
	jobClass := "Swordman"

	tests := []struct {
		weapon   string
		baseASPD float64
	}{
		{"Bare Hands", 150.0},
		{"Dagger", 145.0},
		{"Sword", 140.0},
		{"Spear", 135.0},
		{"Two-Hand Sword", 130.0},
	}

	var previousASPD float64
	for i, tt := range tests {
		t.Run(tt.weapon, func(t *testing.T) {
			aspd := provider.CalculateASPD(tt.baseASPD, agi, dex, jobClass)

			// Verify calculation
			expected := tt.baseASPD + (float64(agi) * 0.2) + (float64(dex) * 0.1)
			assert.InDelta(t, expected, aspd, 0.01,
				"ASPD calculation incorrect for %s", tt.weapon)

			// Verify faster weapons have higher ASPD (decreasing base ASPD)
			if i > 0 {
				assert.Less(t, aspd, previousASPD,
					"%s should be slower than previous weapon", tt.weapon)
			}
		})

		// Calculate aspd outside t.Run for comparison
		aspd := provider.CalculateASPD(tt.baseASPD, agi, dex, jobClass)
		previousASPD = aspd
	}
}
