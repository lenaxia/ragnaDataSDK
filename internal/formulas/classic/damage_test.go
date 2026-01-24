package classic_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// Pre-Renewal Physical Damage Tests
// ============================================================================

func TestCalculatePhysicalDamage_BasicCases(t *testing.T) {
	provider := classic.NewProvider()

	tests := []struct {
		name        string
		atk         int
		def         int
		expectedMin int
		expectedMax int
	}{
		{
			name:        "ATK 100, DEF 20",
			atk:         100,
			def:         20,
			expectedMin: 76, // (100 - 20) * 0.95 = 76
			expectedMax: 84, // (100 - 20) * 1.05 = 84
		},
		{
			name:        "ATK 200, DEF 50",
			atk:         200,
			def:         50,
			expectedMin: 142, // (200 - 50) * 0.95 = 142.5 → 142
			expectedMax: 157, // (200 - 50) * 1.05 = 157.5 → 157
		},
		{
			name:        "ATK 50, DEF 10",
			atk:         50,
			def:         10,
			expectedMin: 38, // (50 - 10) * 0.95 = 38
			expectedMax: 42, // (50 - 10) * 1.05 = 42
		},
		{
			name:        "Zero ATK (minimum damage)",
			atk:         0,
			def:         10,
			expectedMin: 1, // Minimum damage is 1
			expectedMax: 1,
		},
		{
			name:        "ATK equals DEF",
			atk:         50,
			def:         50,
			expectedMin: 1, // Minimum damage is 1
			expectedMax: 1,
		},
		{
			name:        "DEF exceeds ATK (minimum damage)",
			atk:         30,
			def:         100,
			expectedMin: 1, // Minimum damage is 1
			expectedMax: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculatePhysicalDamage(tt.atk, tt.def)

			assert.Equal(t, tt.expectedMin, result.Min, "Min damage mismatch")
			assert.Equal(t, tt.expectedMax, result.Max, "Max damage mismatch")

			// Average should be between min and max
			assert.GreaterOrEqual(t, result.Average, float64(result.Min))
			assert.LessOrEqual(t, result.Average, float64(result.Max))
		})
	}
}

func TestCalculatePhysicalDamage_WithModifiers(t *testing.T) {
	provider := classic.NewProvider()

	tests := []struct {
		name        string
		atk         int
		def         int
		modifiers   []float64
		expectedMin int
		expectedMax int
	}{
		{
			name:        "ATK 100, DEF 20, 1.5x element advantage",
			atk:         100,
			def:         20,
			modifiers:   []float64{1.5},
			expectedMin: 114, // (100 - 20) * 0.95 * 1.5 = 114
			expectedMax: 126, // (100 - 20) * 1.05 * 1.5 = 126
		},
		{
			name:        "ATK 100, DEF 20, 0.5x element disadvantage",
			atk:         100,
			def:         20,
			modifiers:   []float64{0.5},
			expectedMin: 38, // (100 - 20) * 0.95 * 0.5 = 38
			expectedMax: 42, // (100 - 20) * 1.05 * 0.5 = 42
		},
		{
			name:        "ATK 200, DEF 50, multiple modifiers",
			atk:         200,
			def:         50,
			modifiers:   []float64{1.5, 0.75, 1.2}, // 1.5 * 0.75 * 1.2 = 1.35
			expectedMin: 192,                       // (200 - 50) * 0.95 * 1.35 = 192.375 → 192
			expectedMax: 212,                       // (200 - 50) * 1.05 * 1.35 = 212.625 → 212
		},
		{
			name:        "ATK 100, DEF 20, 2.0x critical/element",
			atk:         100,
			def:         20,
			modifiers:   []float64{2.0},
			expectedMin: 152, // (100 - 20) * 0.95 * 2.0 = 152
			expectedMax: 168, // (100 - 20) * 1.05 * 2.0 = 168
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculatePhysicalDamage(tt.atk, tt.def, tt.modifiers...)

			assert.Equal(t, tt.expectedMin, result.Min, "Min damage mismatch")
			assert.Equal(t, tt.expectedMax, result.Max, "Max damage mismatch")
		})
	}
}

func TestCalculatePhysicalDamage_PreRenewalVsRenewalComparison(t *testing.T) {
	provider := classic.NewProvider()

	// Test case: ATK 100, DEF 20
	// Pre-Renewal: BaseDamage = 100 - 20 = 80
	// Renewal: BaseDamage = 100 × (4000 + 100) ÷ (4000 + 20 × 10) = 100 × 4100 ÷ 4200 ≈ 97.6

	result := provider.CalculatePhysicalDamage(100, 20)

	// Pre-Renewal should give lower damage due to direct subtraction
	assert.Equal(t, 76, result.Min) // 80 * 0.95
	assert.Equal(t, 84, result.Max) // 80 * 1.05
	assert.InDelta(t, 80.0, result.Average, 0.1)

	// This demonstrates the key difference:
	// Pre-Renewal: Simple subtraction (ATK - DEF)
	// Renewal: Diminishing returns formula (more complex)
}

func TestCalculatePhysicalDamage_HighDEFScenario(t *testing.T) {
	provider := classic.NewProvider()

	// In Pre-Renewal, high DEF is very effective (direct subtraction)
	// ATK 150, DEF 100 → Base = 50
	result := provider.CalculatePhysicalDamage(150, 100)

	assert.Equal(t, 47, result.Min) // 50 * 0.95 = 47.5 → 47
	assert.Equal(t, 52, result.Max) // 50 * 1.05 = 52.5 → 52

	// This shows Pre-Renewal's characteristic: DEF is VERY powerful
	// A DEF of 100 reduces 150 ATK by 66% (to 50 damage)
	// In Renewal, this would be less severe due to diminishing returns
}

func TestCalculatePhysicalDamage_EdgeCases(t *testing.T) {
	provider := classic.NewProvider()

	tests := []struct {
		name        string
		atk         int
		def         int
		description string
	}{
		{
			name:        "Negative ATK (should be treated as 0)",
			atk:         -50,
			def:         10,
			description: "Negative ATK should be clamped to 0",
		},
		{
			name:        "Negative DEF (should be treated as 0)",
			atk:         100,
			def:         -20,
			description: "Negative DEF should be clamped to 0",
		},
		{
			name:        "Both negative",
			atk:         -100,
			def:         -50,
			description: "Both negative should be clamped to 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.CalculatePhysicalDamage(tt.atk, tt.def)

			// Should always return valid damage range
			assert.GreaterOrEqual(t, result.Min, 1, "Min damage should be at least 1")
			assert.GreaterOrEqual(t, result.Max, result.Min, "Max should be >= Min")
			assert.GreaterOrEqual(t, result.Average, float64(result.Min))
			assert.LessOrEqual(t, result.Average, float64(result.Max))
		})
	}
}
