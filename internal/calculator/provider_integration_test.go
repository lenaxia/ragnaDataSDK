package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
)

// TestCalculatorWithBothModes verifies Calculator works with both Renewal and Classic modes
func TestCalculatorWithBothModes(t *testing.T) {
	calc := calculator.NewCalculator()
	assert.NotNil(t, calc, "Calculator should be created successfully")

	// Test with Renewal mode
	charInput := calculator.CharacterInput{
		BaseLevel: 99, JobLevel: 50, JobClass: "Swordman",
		STR: 99, AGI: 50, VIT: 50, INT: 10, DEX: 50, LUK: 50,
		MaxHP: 5000,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Excalibur", ATK: 150},
		},
	}

	renewalStats, err := calc.CalculatePlayerStats(charInput, calculator.FormulaModeRenewal)
	assert.NoError(t, err)
	assert.Greater(t, renewalStats.ATK, 0)

	classicStats, err := calc.CalculatePlayerStats(charInput, calculator.FormulaModeClassic)
	assert.NoError(t, err)
	assert.Greater(t, classicStats.ATK, 0)
}

// TestFormulaModeDifferences verifies that Renewal and Classic formulas produce different results
func TestFormulaModeDifferences(t *testing.T) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 99, JobLevel: 50, JobClass: "Mage",
		STR: 10, AGI: 50, VIT: 50, INT: 99, DEX: 50, LUK: 50,
		MaxHP: 5000,
	}

	// Calculate MATK in both modes
	renewalStats, _ := calc.CalculatePlayerStats(charInput, calculator.FormulaModeRenewal)
	classicStats, _ := calc.CalculatePlayerStats(charInput, calculator.FormulaModeClassic)

	// Renewal MATK should be higher (includes INT/2 and DEX/5 bonus)
	assert.Greater(t, renewalStats.MATK, classicStats.MATK,
		"Renewal MATK should be higher than Classic due to formula differences")
}

// TestProviderInterfaceCompliance verifies both providers implement the full interface
func TestProviderInterfaceCompliance(t *testing.T) {
	renewalProvider := iro.NewProvider()
	classicProvider := classic.NewProvider()

	// Test ATK calculation
	renewalATK := renewalProvider.CalculateATK(99, 99, 0, 150)
	classicATK := classicProvider.CalculateATK(99, 99, 0, 150)
	assert.Greater(t, renewalATK, 0, "Renewal ATK should be positive")
	assert.Greater(t, classicATK, 0, "Classic ATK should be positive")

	// Test MATK calculation
	renewalMATK := renewalProvider.CalculateMATK(99, 99, 50)
	classicMATK := classicProvider.CalculateMATK(99, 99, 50)
	assert.Greater(t, renewalMATK, 0, "Renewal MATK should be positive")
	assert.Greater(t, classicMATK, 0, "Classic MATK should be positive")
	// Classic MATK should be lower (no INT/2 or DEX bonus)
	assert.Less(t, classicMATK, renewalMATK, "Classic MATK should be lower than Renewal")

	// Test DEF calculation
	renewalHard, renewalSoft := renewalProvider.CalculateDEF(99, 50, 30)
	classicHard, classicSoft := classicProvider.CalculateDEF(99, 50, 30)
	assert.Equal(t, renewalHard, classicHard, "Hard DEF should be same (from equipment)")
	// Classic Soft DEF should be lower (VIT/5 vs VIT/2)
	assert.Less(t, classicSoft, renewalSoft, "Classic Soft DEF should be lower than Renewal")

	// Test Physical Damage
	renewalDmg := renewalProvider.CalculatePhysicalDamage(100, 20)
	classicDmg := classicProvider.CalculatePhysicalDamage(100, 20)
	assert.Greater(t, renewalDmg.Average, 0.0, "Renewal damage should be positive")
	assert.Greater(t, classicDmg.Average, 0.0, "Classic damage should be positive")

	// Test Element Modifier (should be same)
	renewalElem := renewalProvider.GetElementModifier("Fire", "Earth", 1)
	classicElem := classicProvider.GetElementModifier("Fire", "Earth", 1)
	assert.Equal(t, renewalElem, classicElem, "Element modifiers should be same")
	assert.Equal(t, 1.5, renewalElem, "Fire vs Earth should be 1.5x")

	// Test Size Modifier (should be same)
	renewalSize := renewalProvider.GetSizeModifier("Dagger", "Small")
	classicSize := classicProvider.GetSizeModifier("Dagger", "Small")
	assert.Equal(t, renewalSize, classicSize, "Size modifiers should be same")
	assert.Equal(t, 1.0, renewalSize, "Dagger vs Small should be 1.0x")

	// Test HIT/FLEE/CRIT (should be same)
	renewalHIT := renewalProvider.CalculateHIT(99, 99, 50, 0)
	classicHIT := classicProvider.CalculateHIT(99, 99, 50, 0)
	assert.Equal(t, renewalHIT, classicHIT, "HIT should be same")

	renewalFLEE := renewalProvider.CalculateFLEE(99, 99, 50, 0)
	classicFLEE := classicProvider.CalculateFLEE(99, 99, 50, 0)
	assert.Equal(t, renewalFLEE, classicFLEE, "FLEE should be same")

	renewalCRIT := renewalProvider.CalculateCRIT(50, 0)
	classicCRIT := classicProvider.CalculateCRIT(50, 0)
	assert.Equal(t, renewalCRIT, classicCRIT, "CRIT should be same")

	// Test Hit Rate (should be same)
	renewalHitRate := renewalProvider.CalculateHitRate(100, 80)
	classicHitRate := classicProvider.CalculateHitRate(100, 80)
	assert.Equal(t, renewalHitRate, classicHitRate, "Hit rate should be same")
}

// TestProviderMetadata verifies provider metadata is correct
func TestProviderMetadata(t *testing.T) {
	tests := []struct {
		name         string
		providerFunc func() interface {
			Region() string
			Mode() string
		}
		expectedRegion string
		expectedMode   string
	}{
		{
			name: "Renewal Provider",
			providerFunc: func() interface {
				Region() string
				Mode() string
			} {
				return iro.NewProvider()
			},
			expectedRegion: "iro",
			expectedMode:   "renewal",
		},
		{
			name: "Classic Provider",
			providerFunc: func() interface {
				Region() string
				Mode() string
			} {
				return classic.NewProvider()
			},
			expectedRegion: "classic",
			expectedMode:   "pre-renewal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := tt.providerFunc()
			assert.Equal(t, tt.expectedRegion, provider.Region())
			assert.Equal(t, tt.expectedMode, provider.Mode())
		})
	}
}

// TestInvalidFormulaMode verifies that invalid formula modes return errors
func TestInvalidFormulaMode(t *testing.T) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 99, JobLevel: 50, JobClass: "Swordman",
		STR: 99, AGI: 50, VIT: 50, INT: 10, DEX: 50, LUK: 50,
		MaxHP: 5000,
	}

	// Try with an invalid mode
	_, err := calc.CalculatePlayerStats(charInput, calculator.FormulaMode("invalid"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported formula mode")
}
