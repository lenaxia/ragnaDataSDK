package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateHitRates_BasicScenario(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		HIT:  100,
		FLEE: 80,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  90,
		FLEE: 70,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, rates)

	// All rates should be between 0 and 1
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.0)
	assert.LessOrEqual(t, rates.PlayerHitRate, 1.0)
	assert.GreaterOrEqual(t, rates.MonsterHitRate, 0.0)
	assert.LessOrEqual(t, rates.MonsterHitRate, 1.0)

	// Flee rates should be inverse of hit rates
	assert.InDelta(t, 1.0-rates.MonsterHitRate, rates.PlayerFleeRate, 0.001)
	assert.InDelta(t, 1.0-rates.PlayerHitRate, rates.MonsterFleeRate, 0.001)
}

func TestCalculateHitRates_EqualStats(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		HIT:  100,
		FLEE: 100,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  100,
		FLEE: 100,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// With equal HIT and FLEE, hit rate should be 80% (base rate)
	assert.InDelta(t, 0.80, rates.PlayerHitRate, 0.01, "Equal stats should give 80% hit rate")
	assert.InDelta(t, 0.80, rates.MonsterHitRate, 0.01, "Equal stats should give 80% hit rate")

	// Flee rates should be 20%
	assert.InDelta(t, 0.20, rates.PlayerFleeRate, 0.01)
	assert.InDelta(t, 0.20, rates.MonsterFleeRate, 0.01)
}

func TestCalculateHitRates_HighHitVsLowFlee(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Player has very high HIT
	playerStats := &calculator.CombatStats{
		HIT:  200,
		FLEE: 50,
	}

	// Monster has very low FLEE
	monsterStats := &calculator.MonsterStats{
		HIT:  50,
		FLEE: 50,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Player should have high hit rate (approaching 95% cap)
	assert.Greater(t, rates.PlayerHitRate, 0.90, "High HIT vs low FLEE should give high hit rate")
	assert.LessOrEqual(t, rates.PlayerHitRate, 0.95, "Hit rate should be capped at 95%")

	// Player should have high flee rate (monster has low HIT)
	assert.GreaterOrEqual(t, rates.PlayerFleeRate, 0.19, "Low HIT vs moderate FLEE should give low hit rate")
}

func TestCalculateHitRates_LowHitVsHighFlee(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Player has low HIT
	playerStats := &calculator.CombatStats{
		HIT:  50,
		FLEE: 200,
	}

	// Monster has high FLEE
	monsterStats := &calculator.MonsterStats{
		HIT:  50,
		FLEE: 200,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Player should have low hit rate (approaching 5% minimum)
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.05, "Hit rate should be at least 5%")
	assert.Less(t, rates.PlayerHitRate, 0.50, "Low HIT vs high FLEE should give low hit rate")

	// Player should have very high flee rate (very high FLEE vs low HIT)
	assert.Greater(t, rates.PlayerFleeRate, 0.70, "High FLEE vs low HIT should give high flee rate")
	assert.LessOrEqual(t, rates.PlayerFleeRate, 0.95, "Flee rate should be capped at 95%")
}

func TestCalculateHitRates_MinimumCap(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Extreme scenario: very low HIT vs very high FLEE
	playerStats := &calculator.CombatStats{
		HIT:  1,
		FLEE: 1,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  1,
		FLEE: 999,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Hit rate should never go below 5%
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.05, "Hit rate should have 5% minimum")
}

func TestCalculateHitRates_MaximumCap(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Extreme scenario: very high HIT vs very low FLEE
	playerStats := &calculator.CombatStats{
		HIT:  999,
		FLEE: 999,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  999,
		FLEE: 1,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Hit rate should never exceed 95%
	assert.LessOrEqual(t, rates.PlayerHitRate, 0.95, "Hit rate should have 95% maximum")
}

func TestCalculateHitRates_RealScenarioLowLevel(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Level 25 Swordman with moderate DEX/AGI
	playerStats := &calculator.CombatStats{
		HIT:  65, // Level 25 + DEX 15 + LUK 10 + some bonus
		FLEE: 55, // Level 25 + AGI 20 + LUK 10
	}

	// Poring (Level 1, low stats)
	poringStats := &calculator.MonsterStats{
		HIT:  7, // Level 1 + DEX 6
		FLEE: 2, // Level 1 + AGI 1
	}

	rates, err := calc.CalculateHitRates(playerStats, poringStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Player should almost always hit Poring
	assert.Greater(t, rates.PlayerHitRate, 0.90, "Should have very high hit rate vs Poring")

	// Player should easily dodge Poring attacks (HIT 7 vs FLEE 55 = low monster hit rate)
	assert.Greater(t, rates.PlayerFleeRate, 0.60, "Should easily dodge Poring attacks")
}

func TestCalculateHitRates_RealScenarioEvenMatch(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Level 25 Swordman
	playerStats := &calculator.CombatStats{
		HIT:  65,
		FLEE: 55,
	}

	// Orc Warrior (Level 44, decent stats)
	orcStats := &calculator.MonsterStats{
		HIT:  80, // Level 44 + DEX 36
		FLEE: 68, // Level 44 + AGI 24
	}

	rates, err := calc.CalculateHitRates(playerStats, orcStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Player has lower HIT vs higher FLEE
	assert.Less(t, rates.PlayerHitRate, 0.80, "Should have reduced hit rate vs high FLEE")
	assert.Greater(t, rates.PlayerHitRate, 0.60, "Should still hit reasonably often")

	// Monster has higher HIT vs lower FLEE
	assert.Greater(t, rates.MonsterHitRate, 0.80, "Monster should hit often")
	assert.LessOrEqual(t, rates.MonsterHitRate, 0.95, "Hit rate should be capped at 95%")

	// Player flee should be lower
	assert.Less(t, rates.PlayerFleeRate, 0.40, "Should dodge less often")
}

func TestCalculateHitRates_FleeRateConsistency(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		HIT:  75,
		FLEE: 85,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  70,
		FLEE: 65,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Verify flee rates are exactly inverse of hit rates
	assert.Equal(t, 1.0-rates.MonsterHitRate, rates.PlayerFleeRate,
		"PlayerFleeRate should equal 1.0 - MonsterHitRate")
	assert.Equal(t, 1.0-rates.PlayerHitRate, rates.MonsterFleeRate,
		"MonsterFleeRate should equal 1.0 - PlayerHitRate")

	// Sum of hit and flee should be 1.0 for each side
	assert.InDelta(t, 1.0, rates.PlayerHitRate+rates.MonsterFleeRate, 0.001)
	assert.InDelta(t, 1.0, rates.MonsterHitRate+rates.PlayerFleeRate, 0.001)
}

func TestCalculateHitRates_InvalidInputs(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validPlayer := &calculator.CombatStats{HIT: 100, FLEE: 80}
	validMonster := &calculator.MonsterStats{HIT: 90, FLEE: 70, HP: 100}

	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{"Nil player", nil, validMonster},
		{"Nil monster", validPlayer, nil},
		{
			"Negative player HIT",
			&calculator.CombatStats{HIT: -10, FLEE: 80},
			validMonster,
		},
		{
			"Negative player FLEE",
			&calculator.CombatStats{HIT: 100, FLEE: -10},
			validMonster,
		},
		{
			"Negative monster HIT",
			validPlayer,
			&calculator.MonsterStats{HIT: -10, FLEE: 70, HP: 100},
		},
		{
			"Negative monster FLEE",
			validPlayer,
			&calculator.MonsterStats{HIT: 90, FLEE: -10, HP: 100},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateHitRates(tt.player, tt.monster, calculator.FormulaModeRenewal)
			assert.Error(t, err)
		})
	}
}

func TestCalculateHitRates_ZeroStats(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Both have zero HIT/FLEE (edge case)
	playerStats := &calculator.CombatStats{
		HIT:  0,
		FLEE: 0,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  0,
		FLEE: 0,
		HP:   100,
	}

	rates, err := calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Should still calculate (formula provider should handle this)
	assert.GreaterOrEqual(t, rates.PlayerHitRate, 0.0)
	assert.LessOrEqual(t, rates.PlayerHitRate, 1.0)
}

// ============================================================================
// US-3.6: Critical Hit Rate Tests
// ============================================================================

func TestCalculateCritRate_BasicScenario(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		CRIT: 40,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	assert.GreaterOrEqual(t, critRate, 0.01, "Crit rate should be at least 1%")
	assert.LessOrEqual(t, critRate, 1.0, "Crit rate should be at most 100%")
}

func TestCalculateCritRate_LowCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Low CRIT character
	playerStats := &calculator.CombatStats{
		CRIT: 20,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Low CRIT should result in low crit rate
	// (20 - 10) * 0.1% = 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "Low CRIT should give ~1% crit rate")
	assert.GreaterOrEqual(t, critRate, 0.01, "Should be at least 1%")
}

func TestCalculateCritRate_MediumCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Medium CRIT character (common with LUK builds)
	playerStats := &calculator.CombatStats{
		CRIT: 80,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 20,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (80 - 20) * 0.1% = 6%
	assert.InDelta(t, 0.06, critRate, 0.03, "Medium CRIT should give ~6% crit rate")
	assert.Greater(t, critRate, 0.03, "Should be noticeably above minimum")
}

func TestCalculateCritRate_HighCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// High CRIT character (assassin/critical build)
	playerStats := &calculator.CombatStats{
		CRIT: 200,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (200 - 10) * 0.1% = 19%
	assert.InDelta(t, 0.19, critRate, 0.05, "High CRIT should give ~19% crit rate")
	assert.Greater(t, critRate, 0.10, "Should be significantly above minimum")
}

func TestCalculateCritRate_VeryHighCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Very high CRIT (endgame critical build)
	playerStats := &calculator.CombatStats{
		CRIT: 500,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (500 - 10) * 0.1% = 49%
	assert.Greater(t, critRate, 0.30, "Very high CRIT should give high crit rate")
	assert.LessOrEqual(t, critRate, 1.0, "Should not exceed 100%")
}

func TestCalculateCritRate_PerfectCrit(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Perfect crit build (theoretical maximum)
	playerStats := &calculator.CombatStats{
		CRIT: 1010, // Enough to reach 100% vs LUK 10
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Should be capped at 100%
	assert.LessOrEqual(t, critRate, 1.0, "Crit rate should be capped at 100%")
	assert.Greater(t, critRate, 0.90, "Should be close to or at 100%")
}

func TestCalculateCritRate_HighMonsterLUK(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		CRIT: 80,
	}

	// Monster with high LUK
	monsterStats := &calculator.MonsterStats{
		LUK: 70,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (80 - 70) * 0.1% = 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "High monster LUK should reduce crit rate")
	assert.GreaterOrEqual(t, critRate, 0.01, "Should still have minimum 1% crit rate")
}

func TestCalculateCritRate_MonsterLUKExceedsCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		CRIT: 30,
	}

	// Monster LUK exceeds player CRIT
	monsterStats := &calculator.MonsterStats{
		LUK: 100,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Even if CRIT < LUK, should have minimum 1% crit rate
	assert.GreaterOrEqual(t, critRate, 0.01, "Should have minimum 1% crit rate")
	assert.Less(t, critRate, 0.05, "Should be very low crit rate")
}

func TestCalculateCritRate_ZeroCRIT(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Character with no CRIT (no LUK, no crit equipment)
	playerStats := &calculator.CombatStats{
		CRIT: 0,
	}

	monsterStats := &calculator.MonsterStats{
		LUK: 10,
		HP:  100,
	}

	critRate, err := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// Should still have minimum 1% crit rate
	assert.GreaterOrEqual(t, critRate, 0.01, "Should have minimum 1% crit rate even with 0 CRIT")
}

func TestCalculateCritRate_RealScenarioSwordman(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Level 25 Swordman (moderate LUK)
	// CRIT from LUK 10 * 0.3 + bonuses = ~30-40
	playerStats := &calculator.CombatStats{
		CRIT: 35,
	}

	// Poring (low LUK)
	poringStats := &calculator.MonsterStats{
		LUK: 30,
		HP:  50,
	}

	critRate, err := calc.CalculateCritRate(playerStats, poringStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (35 - 30) * 0.1% = 0.5%, capped at 1%
	assert.InDelta(t, 0.01, critRate, 0.02, "Low crit build vs Poring should have ~1% crit rate")
}

func TestCalculateCritRate_RealScenarioAssassin(t *testing.T) {
	
	calc := calculator.NewCalculator()

	// Assassin (high LUK build, crit gear)
	// CRIT from LUK 80 * 0.3 + bonuses = ~120+
	playerStats := &calculator.CombatStats{
		CRIT: 150,
	}

	// Orc Warrior (moderate LUK)
	orcStats := &calculator.MonsterStats{
		LUK: 35,
		HP:  1434,
	}

	critRate, err := calc.CalculateCritRate(playerStats, orcStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	// (150 - 35) * 0.1% = 11.5%
	assert.InDelta(t, 0.115, critRate, 0.05, "Crit build vs Orc Warrior should have ~11.5% crit rate")
	assert.Greater(t, critRate, 0.08, "Should be noticeably high")
}

func TestCalculateCritRate_InvalidInputs(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validPlayer := &calculator.CombatStats{CRIT: 50}
	validMonster := &calculator.MonsterStats{LUK: 10, HP: 100}

	tests := []struct {
		name    string
		player  *calculator.CombatStats
		monster *calculator.MonsterStats
	}{
		{"Nil player", nil, validMonster},
		{"Nil monster", validPlayer, nil},
		{
			"Negative CRIT",
			&calculator.CombatStats{CRIT: -10},
			validMonster,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateCritRate(tt.player, tt.monster, calculator.FormulaModeRenewal)
			assert.Error(t, err)
		})
	}
}

func TestCalculateCritRate_ImpactOnDamage(t *testing.T) {
	
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		CRIT:             150,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		DEF:          50,
		HP:           1000,
		LUK:          20,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	normalDamage, _ := calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	critDamage, _ := calc.CalculatePlayerCriticalDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	critRate, _ := calc.CalculateCritRate(playerStats, monsterStats, calculator.FormulaModeRenewal)

	// Verify crit damage is higher (from US-3.3)
	assert.Greater(t, critDamage.Average, normalDamage.Average)

	// Calculate expected average damage with crits
	expectedAvgDamage := (normalDamage.Average * (1.0 - critRate)) + (critDamage.Average * critRate)

	// With ~13% crit rate, average damage should be higher than pure normal damage
	assert.Greater(t, expectedAvgDamage, normalDamage.Average,
		"Expected average damage with crits should be higher than normal damage")

	t.Logf("Normal: %.1f, Crit: %.1f, Crit Rate: %.1f%%, Avg with crits: %.1f",
		normalDamage.Average, critDamage.Average, critRate*100, expectedAvgDamage)
}
