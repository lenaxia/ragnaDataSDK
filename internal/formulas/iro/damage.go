package iro

import "github.com/lenaxia/goKoreCalcSDK/internal/formulas"

// CalculatePhysicalDamage calculates physical damage with variance and modifiers.
//
// iRO Renewal Formula (Accurate):
//
//	BaseDamage = ATK × (4000 + ATK) ÷ (4000 + DEF × 10)
//	Variance = BaseDamage × (0.95 to 1.05) // ±5% variance
//	FinalDamage = Variance × ElementMod × SizeMod × RaceMod × CardMods
//
// This is the ACCURATE Ragnarok Online Renewal damage formula where DEF has
// diminishing returns based on the ratio formula, not simple subtraction.
//
// Reference: https://ragnarok-online-encyclopedia.fandom.com/wiki/DEF
// Formula: % of Damage Reduced = (1-[(4000+Hard DEF)/(4000+Hard DEF×10)])*100
//
// Parameters:
//   - atk: Total ATK of attacker
//   - def: Hard DEF of defender (Soft DEF is subtracted separately in full formula)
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
// NOTE: This simplified formula treats all DEF as Hard DEF. The full formula
// would split DEF into Hard and Soft components, where:
//   - Hard DEF: Uses the (4000 + ATK) / (4000 + DEF × 10) reduction formula
//   - Soft DEF: Subtracted directly after Hard DEF reduction
//
// Reference: https://irowiki.org/wiki/Attacks
func (p *Provider) CalculatePhysicalDamage(atk, def int, modifiers ...float64) formulas.DamageRange {
	// Renewal Formula: BaseDamage = ATK × (4000 + ATK) ÷ (4000 + DEF × 10)
	// This gives diminishing returns on DEF rather than linear reduction

	// Handle edge cases
	if atk < 0 {
		atk = 0
	}
	if def < 0 {
		def = 0
	}

	// Calculate base damage using Renewal formula
	// base = ATK × (4000 + ATK) ÷ (4000 + DEF × 10)
	numerator := float64(atk) * float64(4000+atk)
	denominator := float64(4000 + def*10)

	baseDamage := numerator / denominator

	// Ensure minimum base damage of 1
	if baseDamage < 1.0 {
		baseDamage = 1.0
	}

	// Calculate total modifier by multiplying all modifiers together
	totalMod := 1.0
	for _, mod := range modifiers {
		totalMod *= mod
	}

	// Apply variance (±5%) and modifiers
	// Min damage: base × 0.95 × totalMod
	// Max damage: base × 1.05 × totalMod
	minDmg := int(baseDamage * 0.95 * totalMod)
	maxDmg := int(baseDamage * 1.05 * totalMod)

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
