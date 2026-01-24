package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculatePlayerDamage_BasicScenario(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, damage)

	assert.Greater(t, damage.Min, 0, "Min damage should be positive")
	assert.Greater(t, damage.Max, damage.Min, "Max should be > Min")
	assert.Greater(t, damage.Average, float64(damage.Min), "Average should be >= Min")
	assert.LessOrEqual(t, damage.Average, float64(damage.Max), "Average should be <= Max")
}

func TestCalculatePlayerDamage_Validation_Poring(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Level 25 Swordman vs Poring (from validation data)
	playerStats := &calculator.CombatStats{
		ATK:              103,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	poringStats := &calculator.MonsterStats{
		DEF:          0,
		HP:           50,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, poringStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Expected: 77-85 damage (accounting for size penalty)
	// Allow ±10% tolerance for formula differences
	assert.InDelta(t, 81, damage.Average, 8, "Average damage should match validation data")
	assert.InDelta(t, 77, damage.Min, 8, "Min damage should match validation data")
	assert.InDelta(t, 85, damage.Max, 9, "Max damage should match validation data")
}

func TestCalculatePlayerDamage_Validation_OrcWarrior(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Level 25 Swordman vs Orc Warrior
	playerStats := &calculator.CombatStats{
		ATK:              103,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	orcWarriorStats := &calculator.MonsterStats{
		DEF:          52,
		HP:           1434,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Demi-Human",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, orcWarriorStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Renewal formula: 103 × (4000 + 103) / (4000 + 52 × 10) = 103 × 4103 / 4520 ≈ 93.57
	// With variance: 88.89 to 98.25
	// Expected: 88-98 damage
	// Allow ±10 tolerance
	assert.InDelta(t, 93, damage.Average, 10, "Average damage should match validation data")
	assert.Greater(t, damage.Min, 0, "Should still deal damage despite high DEF")
}

func TestCalculatePlayerDamage_HighDEF(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          80,
		HP:           1000,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// With high DEF, damage should be significantly reduced but still > 0
	assert.Greater(t, damage.Min, 0, "Should still deal damage despite high DEF")
	assert.Greater(t, damage.Average, 0.0, "Average damage should be positive")
}

func TestCalculatePlayerDamage_ElementAdvantage(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Fire weapon vs Earth monster (should be advantageous)
	firePlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Fire",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	neutralPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	neutralDamage, err := calc.CalculatePlayerDamage(neutralPlayerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	fireDamage, err := calc.CalculatePlayerDamage(firePlayerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Fire vs Earth should deal more damage
	assert.Greater(t, fireDamage.Average, neutralDamage.Average,
		"Fire should deal more damage vs Earth")
}

func TestCalculatePlayerDamage_ElementDisadvantage(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Fire weapon vs Water monster (should be disadvantageous - 0.5x)
	firePlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Fire",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	neutralPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	neutralDamage, err := calc.CalculatePlayerDamage(neutralPlayerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	fireDamage, err := calc.CalculatePlayerDamage(firePlayerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Fire vs Water should deal less damage (disadvantage - 0.5x)
	assert.Less(t, fireDamage.Average, neutralDamage.Average,
		"Fire should deal less damage vs Water")
}

func TestCalculatePlayerDamage_RaceBonus(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// With +30% vs Demon card
	bonusPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    map[string]float64{"Demon": 0.30},
		SizeModifiers:    make(map[string]float64),
	}

	noBonusPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	demonStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Demon",
	}

	noBonusDamage, err := calc.CalculatePlayerDamage(noBonusPlayerStats, demonStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	bonusDamage, err := calc.CalculatePlayerDamage(bonusPlayerStats, demonStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Should deal ~30% more damage
	expectedIncrease := noBonusDamage.Average * 0.30
	assert.InDelta(t, expectedIncrease, bonusDamage.Average-noBonusDamage.Average, 5,
		"Race bonus should increase damage by ~30%")
}

func TestCalculatePlayerDamage_SizeModifier_Small(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	mediumMonster := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	smallMonster := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Plant",
	}

	mediumDamage, err := calc.CalculatePlayerDamage(playerStats, mediumMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	smallDamage, err := calc.CalculatePlayerDamage(playerStats, smallMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Sword vs Small should deal less damage than vs Medium
	assert.Less(t, smallDamage.Average, mediumDamage.Average,
		"Sword should deal less damage to Small monsters")
}

func TestCalculatePlayerDamage_SizeModifier_Large(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	mediumMonster := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	largeMonster := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Large",
		Race:         "Plant",
	}

	mediumDamage, err := calc.CalculatePlayerDamage(playerStats, mediumMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	largeDamage, err := calc.CalculatePlayerDamage(playerStats, largeMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Sword vs Large should deal less damage than vs Medium
	assert.Less(t, largeDamage.Average, mediumDamage.Average,
		"Sword should deal less damage to Large monsters")
}

func TestCalculatePlayerDamage_EquipmentElementBonus(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Player with +20% damage vs Fire from equipment
	bonusPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: map[string]float64{"Fire": 0.20},
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	noBonusPlayerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	fireMonster := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Fire",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	noBonusDamage, err := calc.CalculatePlayerDamage(noBonusPlayerStats, fireMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	bonusDamage, err := calc.CalculatePlayerDamage(bonusPlayerStats, fireMonster, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Should deal more damage with equipment bonus
	assert.Greater(t, bonusDamage.Average, noBonusDamage.Average,
		"Equipment element bonus should increase damage")
}

func TestCalculatePlayerCriticalDamage(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          50, // High DEF
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	normalDamage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	critDamage, err := calc.CalculatePlayerCriticalDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Critical should ignore DEF and deal 1.4x damage
	assert.Greater(t, critDamage.Average, normalDamage.Average,
		"Critical should deal more damage (ignores DEF + 1.4x)")
}

func TestCalculatePlayerCriticalDamage_VerifyMultiplier(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          0, // No DEF to isolate critical multiplier
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	normalDamage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	critDamage, err := calc.CalculatePlayerCriticalDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	require.NoError(t, err)

	// Critical should be approximately 1.4x normal damage when DEF=0
	expectedCritAvg := normalDamage.Average * 1.4
	assert.InDelta(t, expectedCritAvg, critDamage.Average, 1.0,
		"Critical damage should be ~1.4x normal damage")
}

func TestCalculatePlayerDamage_MinimumDamage(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Very low ATK vs very high DEF
	playerStats := &calculator.CombatStats{
		ATK:              10,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          999,
		HP:           1000,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Should still deal at least 1 damage
	assert.GreaterOrEqual(t, damage.Min, 1, "Minimum damage should be 1")
	assert.GreaterOrEqual(t, damage.Max, 1, "Max damage should be at least 1")
	assert.GreaterOrEqual(t, damage.Average, 1.0, "Average damage should be at least 1.0")
}

func TestCalculatePlayerDamage_InvalidInputs(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validPlayer := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	validMonster := &calculator.MonsterStats{
		HP:           100,
		DEF:          10,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{
			name:    "Nil player",
			player:  nil,
			monster: validMonster,
		},
		{
			name:    "Nil monster",
			player:  validPlayer,
			monster: nil,
		},
		{
			name: "Zero ATK",
			player: &calculator.CombatStats{
				ATK:              0,
				Element:          "Neutral",
				ElementModifiers: make(map[string]float64),
				RaceModifiers:    make(map[string]float64),
				SizeModifiers:    make(map[string]float64),
			},
			monster: validMonster,
		},
		{
			name: "Negative ATK",
			player: &calculator.CombatStats{
				ATK:              -10,
				Element:          "Neutral",
				ElementModifiers: make(map[string]float64),
				RaceModifiers:    make(map[string]float64),
				SizeModifiers:    make(map[string]float64),
			},
			monster: validMonster,
		},
		{
			name:   "Zero HP",
			player: validPlayer,
			monster: &calculator.MonsterStats{
				HP:           0,
				DEF:          10,
				Element:      "Neutral",
				ElementLevel: 1,
				Size:         "Medium",
				Race:         "Plant",
			},
		},
		{
			name:   "Negative HP",
			player: validPlayer,
			monster: &calculator.MonsterStats{
				HP:           -100,
				DEF:          10,
				Element:      "Neutral",
				ElementLevel: 1,
				Size:         "Medium",
				Race:         "Plant",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculatePlayerDamage(tt.player, tt.monster, calculator.FormulaModeRenewal)
			assert.Error(t, err, "Should return error for invalid input")
		})
	}
}

func TestCalculatePlayerCriticalDamage_InvalidInputs(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validPlayer := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	validMonster := &calculator.MonsterStats{
		HP:           100,
		DEF:          10,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	// Test nil inputs
	_, err := calc.CalculatePlayerCriticalDamage(nil, validMonster, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for nil player")

	_, err = calc.CalculatePlayerCriticalDamage(validPlayer, nil, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for nil monster")
}

func TestCalculatePlayerDamage_DamageRangeVariance(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          20,
		HP:           100,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Verify that Min is approximately 95% of Average
	expectedMin := damage.Average * 0.95
	assert.InDelta(t, expectedMin, float64(damage.Min), 1.0,
		"Min should be ~95% of average")

	// Verify that Max is approximately 105% of Average
	expectedMax := damage.Average * 1.05
	assert.InDelta(t, expectedMax, float64(damage.Max), 1.0,
		"Max should be ~105% of average")
}

func TestCalculatePlayerDamage_AllModifiersCombined(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Player with multiple modifiers
	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Fire",
		ElementModifiers: map[string]float64{"Earth": 0.20},
		RaceModifiers:    map[string]float64{"Plant": 0.25},
		SizeModifiers:    map[string]float64{"Small": 0.15},
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          10,
		HP:           100,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Plant",
	}

	damage, err := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// With all modifiers, damage should be significantly higher
	assert.Greater(t, damage.Average, 80.0,
		"Combined modifiers should significantly increase damage")
}
