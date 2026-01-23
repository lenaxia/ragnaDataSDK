package iro

import (
	"math"
	"testing"
)

func TestCalculateHitRate(t *testing.T) {
	provider := NewProvider()

	tests := []struct {
		name         string
		attackerHIT  int
		defenderFLEE int
		expected     float64
		description  string
	}{
		// Base cases - even stats
		{
			name:         "Equal HIT and FLEE",
			attackerHIT:  50,
			defenderFLEE: 50,
			expected:     0.80,
			description:  "Base 80% hit rate when HIT equals FLEE",
		},
		{
			name:         "Equal high stats",
			attackerHIT:  200,
			defenderFLEE: 200,
			expected:     0.80,
			description:  "Base 80% even with high equal stats",
		},
		{
			name:         "Equal low stats",
			attackerHIT:  10,
			defenderFLEE: 10,
			expected:     0.80,
			description:  "Base 80% even with low equal stats",
		},

		// Attacker advantage cases
		{
			name:         "Attacker slight advantage",
			attackerHIT:  60,
			defenderFLEE: 50,
			expected:     0.90,
			description:  "80% + (60-50)/100 = 90%",
		},
		{
			name:         "Attacker moderate advantage",
			attackerHIT:  100,
			defenderFLEE: 50,
			expected:     0.95,
			description:  "Capped at 95% maximum",
		},
		{
			name:         "Attacker large advantage",
			attackerHIT:  200,
			defenderFLEE: 50,
			expected:     0.95,
			description:  "Capped at 95% even with huge HIT advantage",
		},
		{
			name:         "Attacker extreme advantage",
			attackerHIT:  500,
			defenderFLEE: 10,
			expected:     0.95,
			description:  "Capped at 95% even with extreme HIT advantage",
		},

		// Defender advantage cases
		{
			name:         "Defender slight advantage",
			attackerHIT:  50,
			defenderFLEE: 60,
			expected:     0.70,
			description:  "80% + (50-60)/100 = 70%",
		},
		{
			name:         "Defender moderate advantage",
			attackerHIT:  50,
			defenderFLEE: 100,
			expected:     0.30,
			description:  "80% + (50-100)/100 = 30%",
		},
		{
			name:         "Defender large advantage",
			attackerHIT:  50,
			defenderFLEE: 150,
			expected:     0.05,
			description:  "Floored at 5% minimum",
		},
		{
			name:         "Defender extreme advantage",
			attackerHIT:  10,
			defenderFLEE: 500,
			expected:     0.05,
			description:  "Floored at 5% even with extreme FLEE advantage",
		},

		// Boundary cases - testing floor
		{
			name:         "Just above floor",
			attackerHIT:  10,
			defenderFLEE: 76,
			expected:     0.14,
			description:  "80% + (10-76)/100 = 14%, above floor",
		},
		{
			name:         "At floor threshold",
			attackerHIT:  10,
			defenderFLEE: 85,
			expected:     0.05,
			description:  "80% + (10-85)/100 = 5%, at floor",
		},
		{
			name:         "Just below floor",
			attackerHIT:  10,
			defenderFLEE: 86,
			expected:     0.05,
			description:  "Would be 4%, floored to 5%",
		},

		// Boundary cases - testing cap
		{
			name:         "Just below cap",
			attackerHIT:  100,
			defenderFLEE: 86,
			expected:     0.94,
			description:  "80% + (100-86)/100 = 94%, below cap",
		},
		{
			name:         "At cap threshold",
			attackerHIT:  100,
			defenderFLEE: 85,
			expected:     0.95,
			description:  "80% + (100-85)/100 = 95%, at cap",
		},
		{
			name:         "Just above cap",
			attackerHIT:  100,
			defenderFLEE: 84,
			expected:     0.95,
			description:  "Would be 96%, capped to 95%",
		},

		// Real world scenarios
		{
			name:         "Low level attacker vs low level defender",
			attackerHIT:  30,
			defenderFLEE: 25,
			expected:     0.85,
			description:  "80% + (30-25)/100 = 85%",
		},
		{
			name:         "Mid level balanced",
			attackerHIT:  120,
			defenderFLEE: 115,
			expected:     0.85,
			description:  "80% + (120-115)/100 = 85%",
		},
		{
			name:         "High level attacker vs high level defender",
			attackerHIT:  250,
			defenderFLEE: 240,
			expected:     0.90,
			description:  "80% + (250-240)/100 = 90%",
		},
		{
			name:         "Tanky defender",
			attackerHIT:  150,
			defenderFLEE: 200,
			expected:     0.30,
			description:  "80% + (150-200)/100 = 30%",
		},
		{
			name:         "Glass cannon attacker",
			attackerHIT:  300,
			defenderFLEE: 100,
			expected:     0.95,
			description:  "Capped at 95%",
		},

		// Edge cases - zero stats
		{
			name:         "Zero HIT",
			attackerHIT:  0,
			defenderFLEE: 50,
			expected:     0.30,
			description:  "80% + (0-50)/100 = 30%",
		},
		{
			name:         "Zero FLEE",
			attackerHIT:  50,
			defenderFLEE: 0,
			expected:     0.95,
			description:  "Would be 130%, capped at 95%",
		},
		{
			name:         "Both zero",
			attackerHIT:  0,
			defenderFLEE: 0,
			expected:     0.80,
			description:  "Base 80% hit rate",
		},

		// Edge cases - negative stats (validation)
		{
			name:         "Negative HIT",
			attackerHIT:  -50,
			defenderFLEE: 50,
			expected:     0.05,
			description:  "80% + (-50-50)/100 = -20%, floored to 5%",
		},
		{
			name:         "Negative FLEE",
			attackerHIT:  50,
			defenderFLEE: -50,
			expected:     0.95,
			description:  "80% + (50-(-50))/100 = 180%, capped at 95%",
		},
		{
			name:         "Both negative",
			attackerHIT:  -10,
			defenderFLEE: -10,
			expected:     0.80,
			description:  "Base 80% hit rate even with negative stats",
		},

		// Precision cases
		{
			name:         "Small positive difference",
			attackerHIT:  51,
			defenderFLEE: 50,
			expected:     0.81,
			description:  "80% + 1/100 = 81%",
		},
		{
			name:         "Small negative difference",
			attackerHIT:  50,
			defenderFLEE: 51,
			expected:     0.79,
			description:  "80% + (-1)/100 = 79%",
		},
		{
			name:         "Exact 5% result",
			attackerHIT:  5,
			defenderFLEE: 80,
			expected:     0.05,
			description:  "80% + (5-80)/100 = 5%, exactly at floor",
		},
		{
			name:         "Exact 95% result",
			attackerHIT:  110,
			defenderFLEE: 95,
			expected:     0.95,
			description:  "80% + (110-95)/100 = 95%, exactly at cap",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculateHitRate(tt.attackerHIT, tt.defenderFLEE)

			// Check if result is within acceptable floating point error (0.0001)
			epsilon := 0.0001
			if math.Abs(result-tt.expected) > epsilon {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, expected %.4f (%s)",
					tt.attackerHIT, tt.defenderFLEE, result, tt.expected, tt.description)
			}

			// Verify result is within valid range
			if result < 0.0 || result > 1.0 {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, outside valid range [0.0, 1.0]",
					tt.attackerHIT, tt.defenderFLEE, result)
			}

			// Verify floor is respected
			if result < 0.05 {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, below minimum floor of 0.05",
					tt.attackerHIT, tt.defenderFLEE, result)
			}

			// Verify cap is respected
			if result > 0.95 {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, above maximum cap of 0.95",
					tt.attackerHIT, tt.defenderFLEE, result)
			}
		})
	}
}

// TestHitRateFormula verifies the base formula is correct
func TestHitRateFormula(t *testing.T) {
	provider := NewProvider()

	tests := []struct {
		hitDiff  int
		expected float64
	}{
		{-75, 0.05}, // 80% - 75% = 5% (floor)
		{-50, 0.30}, // 80% - 50% = 30%
		{-25, 0.55}, // 80% - 25% = 55%
		{-10, 0.70}, // 80% - 10% = 70%
		{-5, 0.75},  // 80% - 5% = 75%
		{0, 0.80},   // 80% + 0% = 80% (base)
		{5, 0.85},   // 80% + 5% = 85%
		{10, 0.90},  // 80% + 10% = 90%
		{15, 0.95},  // 80% + 15% = 95% (cap)
		{25, 0.95},  // 80% + 25% = 105% → 95% (capped)
		{50, 0.95},  // 80% + 50% = 130% → 95% (capped)
	}

	for _, tt := range tests {
		attackerHIT := 100
		defenderFLEE := 100 - tt.hitDiff

		t.Run(t.Name(), func(t *testing.T) {
			result := provider.CalculateHitRate(attackerHIT, defenderFLEE)

			epsilon := 0.0001
			if math.Abs(result-tt.expected) > epsilon {
				t.Errorf("HIT diff %d: got %.4f, expected %.4f",
					tt.hitDiff, result, tt.expected)
			}
		})
	}
}

// TestHitRateSymmetry verifies formula is symmetric for HIT-FLEE difference
func TestHitRateSymmetry(t *testing.T) {
	provider := NewProvider()

	// Same HIT-FLEE difference should give same result regardless of absolute values
	pairs := []struct {
		hit1, flee1 int
		hit2, flee2 int
		diff        int
	}{
		{100, 90, 200, 190, 10},
		{50, 40, 150, 140, 10},
		{100, 110, 200, 210, -10},
		{50, 60, 150, 160, -10},
	}

	for _, pair := range pairs {
		t.Run(t.Name(), func(t *testing.T) {
			result1 := provider.CalculateHitRate(pair.hit1, pair.flee1)
			result2 := provider.CalculateHitRate(pair.hit2, pair.flee2)

			epsilon := 0.0001
			if math.Abs(result1-result2) > epsilon {
				t.Errorf("Symmetry violated for diff %d: (%d,%d)=%.4f vs (%d,%d)=%.4f",
					pair.diff, pair.hit1, pair.flee1, result1, pair.hit2, pair.flee2, result2)
			}
		})
	}
}

// TestHitRateMonotonicity verifies increasing HIT increases hit rate (until cap)
func TestHitRateMonotonicity(t *testing.T) {
	provider := NewProvider()

	defenderFLEE := 100
	prevRate := 0.0

	for attackerHIT := 0; attackerHIT <= 200; attackerHIT += 10 {
		rate := provider.CalculateHitRate(attackerHIT, defenderFLEE)

		// Rate should be monotonically increasing (or stay at cap)
		if rate < prevRate {
			t.Errorf("Monotonicity violated at HIT=%d: %.4f < %.4f",
				attackerHIT, rate, prevRate)
		}

		prevRate = rate
	}
}

// TestHitRateBoundaries verifies all results stay within [0.05, 0.95]
func TestHitRateBoundaries(t *testing.T) {
	provider := NewProvider()

	// Test extreme ranges
	for attackerHIT := -100; attackerHIT <= 500; attackerHIT += 20 {
		for defenderFLEE := -100; defenderFLEE <= 500; defenderFLEE += 20 {
			rate := provider.CalculateHitRate(attackerHIT, defenderFLEE)

			if rate < 0.05 {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, below floor 0.05",
					attackerHIT, defenderFLEE, rate)
			}

			if rate > 0.95 {
				t.Errorf("CalculateHitRate(%d, %d) = %.4f, above cap 0.95",
					attackerHIT, defenderFLEE, rate)
			}
		}
	}
}
