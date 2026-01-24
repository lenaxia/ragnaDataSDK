package classic

// CalculateHitRate calculates the chance of an attack hitting based on attacker's HIT and defender's FLEE.
//
// Pre-Renewal uses the same hit rate formula as Renewal:
//
// Formula:
//
//	HitRate = 80% + (AttackerHIT - DefenderFLEE) / 100
//	Minimum: 5% (always small chance to hit)
//	Maximum: 95% (never guaranteed hit)
//
// Parameters:
//
//	attackerHIT: The attacker's total HIT stat
//	defenderFLEE: The defender's total FLEE stat
//
// Returns:
//
//	float64 representing hit rate as a decimal (0.05 to 0.95)
//
// Example:
//
//	HIT 100, FLEE 50  → 0.95 (95%, capped)
//	HIT 50, FLEE 50   → 0.80 (80%, base rate)
//	HIT 30, FLEE 100  → 0.10 (10%)
//	HIT 10, FLEE 200  → 0.05 (5%, floored)
//
// Reference: https://irowiki.org/classic/HIT
func (p *Provider) CalculateHitRate(attackerHIT, defenderFLEE int) float64 {
	// Base 80% hit rate + (HIT - FLEE) difference
	// Formula: 0.80 + (HIT - FLEE) / 100
	rate := 0.80 + float64(attackerHIT-defenderFLEE)/100.0

	// Apply floor: minimum 5% hit rate
	if rate < 0.05 {
		return 0.05
	}

	// Apply cap: maximum 95% hit rate (always 5% miss chance)
	if rate > 0.95 {
		return 0.95
	}

	return rate
}
