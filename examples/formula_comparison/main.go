package main

import (
	"fmt"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/classic"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
)

func main() {
	fmt.Println("=== Ragnarok Online Formula Comparison ===")
	fmt.Println("Comparing Renewal vs Classic (Pre-Renewal) formulas")
	fmt.Println()

	// Create both providers to demonstrate direct formula differences
	renewalProvider := iro.NewProvider()
	classicProvider := classic.NewProvider()

	// Test character stats
	level := 99
	str := 99
	agi := 80
	vit := 60
	intelligence := 85
	dex := 70
	luk := 50
	weaponATK := 150
	equipmentDEF := 30

	fmt.Println("Test Character:")
	fmt.Printf("  Level: %d, STR: %d, AGI: %d, VIT: %d, INT: %d, DEX: %d, LUK: %d\n",
		level, str, agi, vit, intelligence, dex, luk)
	fmt.Printf("  Weapon ATK: %d, Equipment DEF: %d\n\n", weaponATK, equipmentDEF)

	// 1. Compare ATK
	fmt.Println("1. ATK Calculation:")
	renewalATK := renewalProvider.CalculateATK(level, str, dex, weaponATK)
	classicATK := classicProvider.CalculateATK(level, str, dex, weaponATK)
	fmt.Printf("  Renewal:     %d ATK\n", renewalATK)
	fmt.Printf("  Classic:     %d ATK\n", classicATK)
	fmt.Printf("  Difference:  %d (%.1f%%)\n\n",
		renewalATK-classicATK,
		float64(renewalATK-classicATK)/float64(classicATK)*100)

	// 2. Compare MATK
	fmt.Println("2. MATK Calculation:")
	renewalMATK := renewalProvider.CalculateMATK(level, intelligence, dex)
	classicMATK := classicProvider.CalculateMATK(level, intelligence, dex)
	fmt.Printf("  Renewal:     %d MATK\n", renewalMATK)
	fmt.Printf("  Classic:     %d MATK\n", classicMATK)
	fmt.Printf("  Difference:  %d (%.1f%%)\n\n",
		renewalMATK-classicMATK,
		float64(renewalMATK-classicMATK)/float64(classicMATK)*100)

	// 3. Compare DEF
	fmt.Println("3. DEF Calculation:")
	renewalHardDEF, renewalSoftDEF := renewalProvider.CalculateDEF(level, vit, equipmentDEF)
	classicHardDEF, classicSoftDEF := classicProvider.CalculateDEF(level, vit, equipmentDEF)
	fmt.Printf("  Renewal:     Hard DEF: %d, Soft DEF: %d (Total: %d)\n",
		renewalHardDEF, renewalSoftDEF, renewalHardDEF+renewalSoftDEF)
	fmt.Printf("  Classic:     Hard DEF: %d, Soft DEF: %d (Total: %d)\n",
		classicHardDEF, classicSoftDEF, classicHardDEF+classicSoftDEF)
	fmt.Printf("  Note: Hard DEF works differently (Renewal: diminishing returns, Classic: %% reduction)\n\n")

	// 4. Compare Physical Damage
	fmt.Println("4. Physical Damage (vs DEF 50):")
	targetDEF := 50
	renewalDmg := renewalProvider.CalculatePhysicalDamage(renewalATK, targetDEF)
	classicDmg := classicProvider.CalculatePhysicalDamage(classicATK, targetDEF)
	fmt.Printf("  Renewal:     %d-%d (avg: %.1f)\n",
		renewalDmg.Min, renewalDmg.Max, renewalDmg.Average)
	fmt.Printf("  Classic:     %d-%d (avg: %.1f)\n",
		classicDmg.Min, classicDmg.Max, classicDmg.Average)
	fmt.Printf("  Difference:  %.1f avg damage (%.1f%%)\n\n",
		renewalDmg.Average-classicDmg.Average,
		(renewalDmg.Average-classicDmg.Average)/classicDmg.Average*100)

	// 5. Compare with Element Advantage
	fmt.Println("5. Physical Damage with Element Advantage (Fire vs Earth Lv1):")
	elementMod := renewalProvider.GetElementModifier("Fire", "Earth", 1) // 1.5x
	renewalDmgElem := renewalProvider.CalculatePhysicalDamage(renewalATK, targetDEF, elementMod)
	classicDmgElem := classicProvider.CalculatePhysicalDamage(classicATK, targetDEF, elementMod)
	fmt.Printf("  Element Modifier: %.1fx\n", elementMod)
	fmt.Printf("  Renewal:     %d-%d (avg: %.1f)\n",
		renewalDmgElem.Min, renewalDmgElem.Max, renewalDmgElem.Average)
	fmt.Printf("  Classic:     %d-%d (avg: %.1f)\n\n",
		classicDmgElem.Min, classicDmgElem.Max, classicDmgElem.Average)

	// 6. Compare HIT/FLEE/CRIT (should be same)
	fmt.Println("6. Accuracy/Evasion/Crit (Same in both systems):")
	hit := renewalProvider.CalculateHIT(level, dex, luk, 0)
	flee := renewalProvider.CalculateFLEE(level, agi, luk, 0)
	crit := renewalProvider.CalculateCRIT(luk, 0)
	fmt.Printf("  HIT:         %d\n", hit)
	fmt.Printf("  FLEE:        %d\n", flee)
	fmt.Printf("  CRIT:        %.1f%%\n\n", crit*100)

	// 7. Demonstrate Calculator with both providers
	fmt.Println("7. Using Calculator with built-in dual-mode support:")

	// NewCalculator() now creates a calculator with both providers built-in
	calc := calculator.NewCalculator()

	fmt.Println("  ✓ Calculator created with both Renewal and Classic providers")
	fmt.Println("  ✓ Use FormulaMode parameter to select the mode at runtime")
	fmt.Println("  Example: calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)")
	fmt.Println("  Example: calc.CalculatePlayerStats(input, calculator.FormulaModeClassic)")

	// Demonstrate that the calculator works
	_ = calc // Calculator is used with mode parameter in real apps
	fmt.Println()

	// Summary
	fmt.Println("=== Key Takeaways ===")
	fmt.Println("1. Damage: Renewal has diminishing returns on DEF, Classic uses direct subtraction")
	fmt.Println("2. MATK: Classic MATK is significantly lower (no INT/2 or DEX/5 bonuses)")
	fmt.Println("3. DEF: Classic Soft DEF is lower (VIT/5 vs VIT/2)")
	fmt.Println("4. Both systems use the same Element/Size/HIT/FLEE/CRIT formulas")
	fmt.Println("5. Calculator works with both providers through the FormulaProvider interface")
}
