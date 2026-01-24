package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateMonsterDamage_BasicScenario(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monsterStats := &calculator.MonsterStats{
		ATK1:         10,
		ATK2:         20,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}

	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, damage)

	assert.Greater(t, damage.Min, 0, "Min damage should be positive")
	assert.Greater(t, damage.Max, damage.Min, "Max should be > Min")
	assert.InDelta(t, (float64(damage.Min)+float64(damage.Max))/2.0, damage.Average, 0.1,
		"Average should be midpoint of min and max")
}

func TestCalculateMonsterDamage_PoringVsSwordman(t *testing.T) {
	
	calc := calculator.NewCalculator()

	poringStats := &calculator.MonsterStats{
		ATK1:         7,
		ATK2:         10,
		Element:      "Water",
		ElementLevel: 1,
		HP:           50,
		DEF:          0,
	}

	playerStats := &calculator.CombatStats{
		DEF:     45,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(poringStats, playerStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	assert.InDelta(t, 6, damage.Min, 2, "Min damage should be ~6")
	assert.InDelta(t, 9, damage.Max, 2, "Max damage should be ~9")
	assert.Less(t, damage.Average, 15.0, "Average should be low due to DEF")
}

func TestCalculateMonsterDamage_OrcWarriorVsSwordman(t *testing.T) {
	
	calc := calculator.NewCalculator()

	orcStats := &calculator.MonsterStats{
		ATK1:         71,
		ATK2:         104,
		Element:      "Earth",
		ElementLevel: 1,
		HP:           1434,
		DEF:          52,
	}

	playerStats := &calculator.CombatStats{
		DEF:     45,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(orcStats, playerStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	assert.InDelta(t, 61, damage.Min, 10, "Min damage should be ~61")
	assert.InDelta(t, 90, damage.Max, 15, "Max damage should be ~90")
	assert.Greater(t, damage.Average, 50.0, "Average should be substantial")
}

func TestCalculateMonsterDamage_ElementalArmor(t *testing.T) {
	
	calc := calculator.NewCalculator()

	waterMonster := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50,
		Element:      "Water",
		ElementLevel: 2,
		HP:           100,
		DEF:          0,
	}

	neutralPlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}

	waterPlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Water",
	}

	firePlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Fire",
	}

	neutralDamage, _ := calc.CalculateMonsterDamage(waterMonster, neutralPlayer, calculator.FormulaModeRenewal)
	waterDamage, _ := calc.CalculateMonsterDamage(waterMonster, waterPlayer, calculator.FormulaModeRenewal)
	fireDamage, _ := calc.CalculateMonsterDamage(waterMonster, firePlayer, calculator.FormulaModeRenewal)

	assert.Less(t, waterDamage.Average, neutralDamage.Average,
		"Water armor should reduce water damage")

	assert.Greater(t, fireDamage.Average, neutralDamage.Average,
		"Fire armor should increase water damage taken")
}

func TestCalculateMonsterDamage_HighDEF(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weakMonster := &calculator.MonsterStats{
		ATK1:         10,
		ATK2:         15,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           50,
		DEF:          0,
	}

	tankPlayer := &calculator.CombatStats{
		DEF:     200,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(weakMonster, tankPlayer, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	assert.GreaterOrEqual(t, damage.Min, 1, "Should deal at least 1 damage")
	assert.Less(t, damage.Average, 15.0, "Damage should be very low due to high DEF")
}

func TestCalculateMonsterDamage_SameATK(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monsterStats := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}

	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	assert.InDelta(t, damage.Min, damage.Max, 1,
		"Min and Max should be equal when ATK1 == ATK2")
	assert.InDelta(t, float64(damage.Min), damage.Average, 0.5,
		"Average should equal min/max")
}

func TestCalculateMonsterDamage_ZeroATK(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monsterStats := &calculator.MonsterStats{
		ATK1:         0,
		ATK2:         0,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}

	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}

	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats, calculator.FormulaModeRenewal)

	require.NoError(t, err)

	assert.GreaterOrEqual(t, damage.Min, 1, "Should deal at least 1 damage")
}

func TestCalculateMonsterDamage_InvalidInputs(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validMonster := &calculator.MonsterStats{
		ATK1: 10, ATK2: 20, HP: 100, DEF: 10,
		Element: "Neutral", ElementLevel: 1,
	}
	validPlayer := &calculator.CombatStats{DEF: 20, Element: "Neutral"}

	tests := []struct {
		name    string
		monster *calculator.MonsterStats
		player  *calculator.CombatStats
	}{
		{"Nil monster", nil, validPlayer},
		{"Nil player", validMonster, nil},
		{
			"Negative ATK",
			&calculator.MonsterStats{
				ATK1: -10, ATK2: 20, HP: 100, DEF: 0,
				Element: "Neutral", ElementLevel: 1,
			},
			validPlayer,
		},
		{
			"Negative DEF",
			validMonster,
			&calculator.CombatStats{DEF: -10, Element: "Neutral"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateMonsterDamage(tt.monster, tt.player, calculator.FormulaModeRenewal)
			assert.Error(t, err)
		})
	}
}
