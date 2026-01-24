package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

func BenchmarkAnalyzeMatchup_Easy(b *testing.B) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}

	poring := createPoringMonster()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.AnalyzeMatchup(charInput, poring, calculator.FormulaModeRenewal)
	}
}

func BenchmarkAnalyzeMatchup_Moderate(b *testing.B) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}

	orcWarrior := createOrcWarriorMonster()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.AnalyzeMatchup(charInput, orcWarrior, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculatePlayerStats(b *testing.B) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculatePlayerStats(charInput, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculateMonsterStats(b *testing.B) {
	calc := calculator.NewCalculator()

	monster := createPoringMonster()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculatePlayerDamage(b *testing.B) {
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		ATK:              100,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}

	monsterStats := &calculator.MonsterStats{
		HP:           100,
		DEF:          10,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculatePlayerDamage(playerStats, monsterStats, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculateHitRates(b *testing.B) {
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{
		HIT:  100,
		FLEE: 80,
	}

	monsterStats := &calculator.MonsterStats{
		HIT:  90,
		FLEE: 70,
		HP:   100,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateHitRates(playerStats, monsterStats, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculateTimeToKill(b *testing.B) {
	calc := calculator.NewCalculator()

	playerStats := &calculator.CombatStats{ASPD: 2.5}
	monsterStats := &calculator.MonsterStats{HP: 1000}
	normalDamage := &calculator.DamageRange{Min: 50, Max: 60, Average: 55.0}
	critDamage := &calculator.DamageRange{Min: 70, Max: 84, Average: 77.0}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateTimeToKill(playerStats, monsterStats, normalDamage, critDamage, 0.90, 0.05, calculator.FormulaModeRenewal)
	}
}

func BenchmarkCalculateSurvivalRate(b *testing.B) {
	calc := calculator.NewCalculator()

	monsterDamage := &calculator.DamageRange{Min: 50, Max: 70, Average: 60.0}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateSurvivalRate(500, monsterDamage, 0.80, 10.0, 1.5)
	}
}

func BenchmarkCalculateSuccessRate(b *testing.B) {
	calc := calculator.NewCalculator()

	playerDamage := &calculator.DamageRange{Average: 100.0}
	hitRates := &calculator.HitRates{
		PlayerHitRate:  0.80,
		PlayerFleeRate: 0.50,
	}
	survival := &calculator.SurvivalResult{SurvivalRate: 0.80}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateSuccessRate(playerDamage, 1000, 2.0, hitRates, survival)
	}
}

// Benchmark batch analysis (multiple monsters)
func BenchmarkBatchAnalysis(b *testing.B) {
	calc := calculator.NewCalculator()

	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}

	monsters := []*database.Monster{
		createPoringMonster(),
		createOrcWarriorMonster(),
		{
			ID: 1001, Name: "Scorpion", Level: 24, HP: 400,
			Attack: 35, Attack2: 50, Defense: 20, MagicDefense: 10,
			Str: 20, Agi: 15, Vit: 15, Int: 10, Dex: 20, Luk: 20,
			Element: "Fire", ElementLevel: 1, Size: "Medium", Race: "Insect",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, monster := range monsters {
			_, _ = calc.AnalyzeMatchup(charInput, monster, calculator.FormulaModeRenewal)
		}
	}
}
