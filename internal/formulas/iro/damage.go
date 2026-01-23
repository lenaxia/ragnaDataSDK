package iro

import "github.com/lenaxia/goKoreCalcSDK/internal/formulas"

// CalculatePhysicalDamage calculates physical damage with variance and modifiers.
//
// iRO Renewal Formula:
//
//	BaseDamage = ATK - DEF (minimum 1)
//	Variance = BaseDamage × (0.95 to 1.05) // ±5% variance
//	FinalDamage = Variance × ElementMod × SizeMod × RaceMod × CardMods
//
// Parameters:
//   - atk: Total ATK of attacker
//   - def: DEF of defender
//   - modifiers: Variable number of damage modifiers (element, size, race, cards, etc.)
//     All modifiers are multiplied together.
//
// Returns:
//
//	DamageRange with Min (95% variance), Max (105% variance), and Average
//
// Example:
//
//	// Basic attack
//	dmg := provider.CalculatePhysicalDamage(100, 20)
//	// With element advantage
//	dmg := provider.CalculatePhysicalDamage(100, 20, 1.5)
//	// With multiple modifiers
//	dmg := provider.CalculatePhysicalDamage(100, 20, 1.5, 0.75, 1.2)
//
// Validation scenarios:
//   - Novice vs Poring (15 ATK, 2 DEF) → 12-13 damage
//   - Swordman vs Poring (95 ATK, 2 DEF) → 88-97 damage
//   - Swordman vs Orc Warrior (95 ATK, 30 DEF) → 61-68 damage
//   - Fire weapon vs Earth monster (80 ATK, 20 DEF, 1.5x) → 85-94 damage
func (p *Provider) CalculatePhysicalDamage(atk, def int, modifiers ...float64) formulas.DamageRange {
	// Calculate base damage (ATK - DEF)
	base := atk - def

	// Ensure minimum base damage of 1
	if base < 1 {
		base = 1
	}

	// Calculate total modifier by multiplying all modifiers together
	totalMod := 1.0
	for _, mod := range modifiers {
		totalMod *= mod
	}

	// Apply variance (±5%) and modifiers
	// Min damage: base * 0.95 * totalMod
	// Max damage: base * 1.05 * totalMod
	minDmg := int(float64(base) * 0.95 * totalMod)
	maxDmg := int(float64(base) * 1.05 * totalMod)

	// Ensure minimum damage of 1 after all calculations
	if minDmg < 1 {
		minDmg = 1
	}
	if maxDmg < 1 {
		maxDmg = 1
	}

	// Calculate average as (min + max) / 2
	avg := float64(minDmg+maxDmg) / 2.0

	return formulas.DamageRange{
		Min:     minDmg,
		Max:     maxDmg,
		Average: avg,
	}
}
