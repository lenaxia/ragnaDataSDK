package main

import (
	"fmt"
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

func main() {
	// Create a single calculator instance
	calc := calculator.NewCalculator()

	// Define a test character
	charInput := calculator.CharacterInput{
		BaseLevel: 99,
		JobLevel:  50,
		JobClass:  "Swordman",
		STR:       99,
		AGI:       50,
		VIT:       70,
		INT:       10,
		DEX:       50,
		LUK:       30,
		MaxHP:     8000,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name: "Excalibur",
				ATK:  150,
			},
		},
	}

	// Define a test monster
	monster := &database.Monster{
		ID:           1002,
		Name:         "Poring",
		Level:        1,
		HP:           50,
		Attack:       7,
		Attack2:      10,
		Defense:      2,
		MagicDefense: 5,
		Str:          1,
		Agi:          1,
		Vit:          1,
		Int:          1,
		Dex:          6,
		Luk:          30,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	fmt.Println("=== Formula Mode Comparison ===")

	// Calculate with Renewal formulas
	fmt.Println("--- RENEWAL MODE ---")
	renewalStats, _ := calc.CalculatePlayerStats(charInput, calculator.FormulaModeRenewal)
	fmt.Printf("Player ATK: %d\n", renewalStats.ATK)
	fmt.Printf("Player MATK: %d\n", renewalStats.MATK)
	fmt.Printf("Player DEF: %d\n", renewalStats.DEF)
	fmt.Printf("Player HIT: %d\n", renewalStats.HIT)

	renewalMonsterStats, _ := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)
	renewalDamage, _ := calc.CalculatePlayerDamage(renewalStats, renewalMonsterStats, calculator.FormulaModeRenewal)
	fmt.Printf("Damage to Poring: %d - %d (avg: %.2f)\n\n", renewalDamage.Min, renewalDamage.Max, renewalDamage.Average)

	// Calculate with Classic formulas
	fmt.Println("--- CLASSIC MODE ---")
	classicStats, _ := calc.CalculatePlayerStats(charInput, calculator.FormulaModeClassic)
	fmt.Printf("Player ATK: %d\n", classicStats.ATK)
	fmt.Printf("Player MATK: %d\n", classicStats.MATK)
	fmt.Printf("Player DEF: %d\n", classicStats.DEF)
	fmt.Printf("Player HIT: %d\n", classicStats.HIT)

	classicMonsterStats, _ := calc.CalculateMonsterStats(monster, calculator.FormulaModeClassic)
	classicDamage, _ := calc.CalculatePlayerDamage(classicStats, classicMonsterStats, calculator.FormulaModeClassic)
	fmt.Printf("Damage to Poring: %d - %d (avg: %.2f)\n\n", classicDamage.Min, classicDamage.Max, classicDamage.Average)

	// Compare the differences
	fmt.Println("--- DIFFERENCES ---")
	fmt.Printf("ATK Difference: %d (Renewal is %s)\n",
		abs(renewalStats.ATK-classicStats.ATK),
		ternary(renewalStats.ATK > classicStats.ATK, "higher", "lower"))
	fmt.Printf("MATK Difference: %d (Renewal is %s)\n",
		abs(renewalStats.MATK-classicStats.MATK),
		ternary(renewalStats.MATK > classicStats.MATK, "higher", "lower"))
	fmt.Printf("DEF Difference: %d (Renewal is %s)\n",
		abs(renewalStats.DEF-classicStats.DEF),
		ternary(renewalStats.DEF > classicStats.DEF, "higher", "lower"))

	fmt.Println("")
	fmt.Println("=== Full Matchup Analysis ===")

	// Run full matchup analysis with both modes
	renewalMatchup, _ := calc.AnalyzeMatchup(charInput, monster, calculator.FormulaModeRenewal)
	classicMatchup, _ := calc.AnalyzeMatchup(charInput, monster, calculator.FormulaModeClassic)

	fmt.Println("--- RENEWAL MATCHUP ---")
	fmt.Printf("Time to Kill: %.2f seconds\n", renewalMatchup.TimeToKill)
	fmt.Printf("Player Hit Rate: %.1f%%\n", renewalMatchup.PlayerHitRate*100)
	fmt.Printf("Survival Rate: %.1f%%\n", renewalMatchup.SurvivalRate*100)
	fmt.Printf("Success Rate: %.1f%%\n\n", renewalMatchup.SuccessRate*100)

	fmt.Println("--- CLASSIC MATCHUP ---")
	fmt.Printf("Time to Kill: %.2f seconds\n", classicMatchup.TimeToKill)
	fmt.Printf("Player Hit Rate: %.1f%%\n", classicMatchup.PlayerHitRate*100)
	fmt.Printf("Survival Rate: %.1f%%\n", classicMatchup.SurvivalRate*100)
	fmt.Printf("Success Rate: %.1f%%\n", classicMatchup.SuccessRate*100)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func ternary(condition bool, trueVal, falseVal string) string {
	if condition {
		return trueVal
	}
	return falseVal
}
