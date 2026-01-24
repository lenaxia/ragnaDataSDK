package classic

import "github.com/lenaxia/goKoreCalcSDK/internal/formulas"

// CalculatePhysicalDamage calculates physical damage using Pre-Renewal formula.
//
// Pre-Renewal (Classic) Formula:
//
//	BaseDamage = ATK - DEF
//	Where:
//	  ATK = Attacker's total ATK
//	  DEF = Defender's Soft DEF (Hard DEF applied separately as %)
//	Variance = BaseDamage × (0.95 to 1.05) // ±5% variance
//	FinalDamage = Variance × ElementMod × SizeMod × RaceMod × CardMods
//
// This is MUCH SIMPLER than Renewal's complex diminishing returns formula.
//
// KEY DIFFERENCES from Renewal:
//   - Renewal: ATK × (4000 + ATK) ÷ (4000 + DEF × 10)  [Diminishing returns]
//   - Pre-Renewal: ATK - DEF  [Direct subtraction]
//
// Pre-Renewal DEF System:
//   - Hard DEF (from equipment): Reduces damage by percentage BEFORE variance
//     Formula: Damage = Damage × (100 - HardDEF) / 100
//     Example: 10 Hard DEF = 10% damage reduction
//   - Soft DEF (from VIT): Direct subtraction AFTER Hard DEF
//     Formula: Damage = Damage - SoftDEF
//     Example: 60 Soft DEF = 60 damage reduced
//
// Full Damage Formula:
//  1. Base = ATK - Soft DEF
//  2. After Hard DEF = Base × (100 - Hard DEF) / 100
//  3. Apply Variance = After Hard DEF × (0.95 to 1.05)
//  4. Apply Modifiers = Variance × ElementMod × SizeMod × ...
//
// NOTE: This simplified implementation uses the def parameter as Soft DEF for simplicity.
// A full implementation would accept both Hard DEF and Soft DEF separately.
//
// Reference: https://irowiki.org/classic/Attack
// Reference: https://irowiki.org/classic/Defense
//
// Parameters:
//   - atk: Total ATK of attacker
//   - def: Soft DEF of defender (Hard DEF should be applied separately)
//   - modifiers: Variable number of damage modifiers (element, size, race, cards, etc.)
//     All modifiers are multiplied together.
//
// Returns:
//
//	DamageRange with Min (95% variance), Max (105% variance), and Average
//
// Example:
//
//	// Basic attack (ATK 100, Soft DEF 20)
//	dmg := provider.CalculatePhysicalDamage(100, 20)
//	// Result: Base = 80, Min = 76, Max = 84, Avg = 80
//
//	// With element advantage
//	dmg := provider.CalculatePhysicalDamage(100, 20, 1.5)
//	// Result: Base = 80 × 1.5 = 120, Min = 114, Max = 126
//
//	// With multiple modifiers
//	dmg := provider.CalculatePhysicalDamage(100, 20, 1.5, 0.75, 1.2)
//	// Result: Total mod = 1.35, Final = 108
func (p *Provider) CalculatePhysicalDamage(atk, def int, modifiers ...float64) formulas.DamageRange {
	// Pre-Renewal Formula: BaseDamage = ATK - DEF
	// This is MUCH simpler than Renewal's diminishing returns formula

	// Handle edge cases
	if atk < 0 {
		atk = 0
	}
	if def < 0 {
		def = 0
	}

	// Calculate base damage using Pre-Renewal formula
	// base = ATK - DEF (direct subtraction)
	baseDamage := float64(atk - def)

	// Ensure minimum base damage of 1
	// Even if DEF > ATK, minimum damage is 1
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
