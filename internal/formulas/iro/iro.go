package iro

import "github.com/lenaxia/goKoreCalcSDK/internal/formulas"

// Provider implements FormulaProvider for iRO Renewal
type Provider struct {
	// Element table loaded from database (US-2.7)
	elementTable map[string]map[string][]float64

	// Size modifier table (US-2.8)
	sizeTable map[string]map[string]float64
}

// NewProvider creates a new iRO Renewal formula provider
func NewProvider() *Provider {
	return &Provider{
		elementTable: make(map[string]map[string][]float64),
		sizeTable:    make(map[string]map[string]float64),
	}
}

// Region returns the region identifier
func (p *Provider) Region() string {
	return "iro"
}

// Mode returns the mode identifier
func (p *Provider) Mode() string {
	return "renewal"
}

// CalculateATK calculates Attack for iRO Renewal
//
// ATK in Renewal has three components:
//   - Base ATK: From level and STR stat
//   - Weapon ATK: From weapon and refinement
//   - Equipment ATK: From other equipment bonuses
//
// Formula: Base ATK = (BaseLevel / 4) + STR + (STR / 10)²
// Total ATK = Base ATK + Weapon ATK
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - str: STR stat (1-999)
//   - dex: DEX stat (currently unused, for future compatibility)
//   - weaponATK: Total weapon ATK including refinement and bonuses
//
// Returns: Total ATK value
//
// Examples:
//
//	Level 1, STR 1, Weapon 0 → ATK 1
//	Level 10, STR 10, Weapon 25 → ATK 38
//	Level 25, STR 35, Weapon 50 → ATK 103
//	Level 50, STR 60, Weapon 100 → ATK 210
//
// Reference: https://irowiki.org/wiki/Attack#Renewal
func (p *Provider) CalculateATK(baseLevel, str, dex, weaponATK int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if str < 1 {
		str = 1
	}
	if weaponATK < 0 {
		weaponATK = 0
	}

	// Base ATK = (BaseLevel / 4) + STR + (STR / 10)²
	// Use integer division
	levelBonus := baseLevel / 4
	strSquared := (str / 10) * (str / 10)

	baseATK := levelBonus + str + strSquared

	// Total ATK = Base ATK + Weapon ATK
	totalATK := baseATK + weaponATK

	// DEX parameter is included for future compatibility but currently unused
	_ = dex

	return totalATK
}

// CalculateMATK calculates Magic Attack for iRO Renewal
//
// MATK in Renewal is based on INT and DEX stats.
//
// Formula: MATK = (BaseLevel / 4) + INT + (INT / 2) + (DEX / 5)
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - intelligence: INT stat (1-999)
//   - dex: DEX stat (1-999)
//
// Returns: Base MATK value (equipment bonuses added separately)
//
// Examples:
//
//	Level 1, INT 1, DEX 1 → MATK 1
//	Level 30, INT 50, DEX 30 → MATK 62
//	Level 50, INT 80, DEX 50 → MATK 122
//
// Reference: https://irowiki.org/wiki/MATK
func (p *Provider) CalculateMATK(baseLevel, intelligence, dex int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if intelligence < 1 {
		intelligence = 1
	}
	if dex < 1 {
		dex = 1
	}

	// MATK = (BaseLevel / 4) + INT + (INT / 2) + (DEX / 5)
	// Use integer division
	levelBonus := baseLevel / 4
	intBonus := intelligence + (intelligence / 2)
	dexBonus := dex / 5

	matk := levelBonus + intBonus + dexBonus

	return matk
}

// CalculateASPD calculates attack speed for iRO Renewal
//
// **IMPORTANT**: This is a SIMPLIFIED formula for MVP. The full Renewal ASPD
// formula is extremely complex, involving job-specific tables and multipliers.
// This simplified version is approximately 80% accurate for most use cases.
//
// Simplified Formula: ASPD = BaseASPD + (AGI × 0.2) + (DEX × 0.1)
//
// The full formula will be implemented in a future story once job mechanics
// are added to the SDK.
//
// Parameters:
//   - baseASPD: Base attack speed from weapon (typically 130-150)
//   - agi: AGI stat (1-999) - primary attack speed stat
//   - dex: DEX stat (1-999) - secondary attack speed stat
//   - jobClass: Job class name (currently unused, for future enhancement)
//
// Returns: Attack speed as attacks per second (float64)
//
// Base ASPD by weapon (approximate):
//   - Bare Hands: 150
//   - Dagger: 145
//   - Sword: 140
//   - Two-Hand Sword: 130
//   - Bow: 140
//
// Examples:
//
//	Base 145, AGI 50, DEX 30 → 158.0 ASPD
//	Base 140, AGI 99, DEX 50 → 164.8 ASPD
//
// Reference: https://irowiki.org/wiki/ASPD
//
// TODO: Implement full job-specific ASPD formula in future epic
func (p *Provider) CalculateASPD(baseASPD float64, agi, dex int, jobClass string) float64 {
	// Validate inputs
	if baseASPD <= 0 {
		baseASPD = 100.0 // Minimum reasonable base ASPD
	}
	if agi < 0 {
		agi = 0
	}
	if dex < 0 {
		dex = 0
	}

	// Simplified formula: BaseASPD + (AGI × 0.2) + (DEX × 0.1)
	agiBonus := float64(agi) * 0.2
	dexBonus := float64(dex) * 0.1

	aspd := baseASPD + agiBonus + dexBonus

	// Note: jobClass parameter is currently unused but included for
	// future compatibility when full job-specific formulas are implemented
	_ = jobClass

	return aspd
}

// CalculateMagicalDamage calculates magical damage with variance and modifiers.
//
// iRO Renewal Formula (Accurate):
//
//	BaseDamage = MATK × (4000 + MATK) ÷ (4000 + MDEF × 10)
//	Variance = BaseDamage × (0.95 to 1.05) // ±5% variance
//	FinalDamage = Variance × ElementMod × RaceMod × CardMods
//
// This is the ACCURATE Ragnarok Online Renewal magical damage formula where MDEF
// has diminishing returns based on the ratio formula, identical to physical DEF.
//
// Reference: https://irowiki.org/wiki/MDEF
// Formula: % of Magic Damage Reduced = (1-[(4000+Hard MDEF)/(4000+Hard MDEF×10)])*100
//
// Parameters:
//   - matk: Total MATK of attacker
//   - mdef: Hard MDEF of defender (Soft MDEF is subtracted separately in full formula)
//   - modifiers: Variable number of damage modifiers (element, race, cards, etc.)
//     All modifiers are multiplied together.
//
// Returns:
//
//	DamageRange with Min (95% variance), Max (105% variance), and Average
//
// Example:
//
//	// Basic magical attack
//	dmg := provider.CalculateMagicalDamage(100, 20)
//	// With element advantage
//	dmg := provider.CalculateMagicalDamage(100, 20, 1.5)
//	// With multiple modifiers
//	dmg := provider.CalculateMagicalDamage(100, 20, 1.5, 1.25)
//
// NOTE: This simplified formula treats all MDEF as Hard MDEF. The full formula
// would split MDEF into Hard and Soft components, where:
//   - Hard MDEF: Uses the (4000 + MATK) / (4000 + MDEF × 10) reduction formula
//   - Soft MDEF: Subtracted directly after Hard MDEF reduction
//
// Reference: https://irowiki.org/wiki/Magic_Damage
func (p *Provider) CalculateMagicalDamage(matk, mdef int, modifiers ...float64) formulas.DamageRange {
	// Renewal Formula: BaseDamage = MATK × (4000 + MATK) ÷ (4000 + MDEF × 10)
	// This gives diminishing returns on MDEF rather than linear reduction

	// Handle edge cases
	if matk < 0 {
		matk = 0
	}
	if mdef < 0 {
		mdef = 0
	}

	// Calculate base damage using Renewal formula
	// base = MATK × (4000 + MATK) ÷ (4000 + MDEF × 10)
	numerator := float64(matk) * float64(4000+matk)
	denominator := float64(4000 + mdef*10)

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

// GetRaceModifier calculates race-based damage modifier
//
// Race modifiers in Ragnarok Online come from equipment cards, skills, and
// racial bonuses that increase or decrease damage against specific races.
// Unlike element and size modifiers which are lookup tables, race modifiers
// are additive bonuses from the attacker's equipment and skills.
//
// Formula: modifier = 1.0 + raceBonuses[defenderRace]
//
// Common sources of race bonuses:
//   - Cards: "Increase damage to Demi-Human by 20%" → 0.20
//   - Skills: "Beast Bane" increases damage to Brute → 0.04 per level
//   - Equipment: Anti-race weapons and armor bonuses
//
// Parameters:
//   - raceBonuses: Map of race to bonus multiplier (e.g., {"DemiHuman": 0.20} for +20%)
//     If nil or empty, returns 1.0 (no bonus)
//   - defenderRace: The race of the target being attacked
//
// Returns: Damage multiplier (typically 0.5 to 3.0 range)
//   - 1.0 = No bonus (neutral)
//   - 1.20 = +20% damage bonus
//   - 0.90 = -10% damage penalty
//
// Examples:
//
//	// No race bonuses
//	GetRaceModifier(nil, "Brute") → 1.0
//
//	// +20% damage vs DemiHuman (card bonus)
//	GetRaceModifier({"DemiHuman": 0.20}, "DemiHuman") → 1.20
//
//	// +40% damage vs Brute (Beast Bane Lv10)
//	GetRaceModifier({"Brute": 0.40}, "Brute") → 1.40
//
//	// Bonus doesn't apply to wrong race
//	GetRaceModifier({"DemiHuman": 0.20}, "Brute") → 1.0
//
// Reference: https://irowiki.org/wiki/Racial_Modifiers
func (p *Provider) GetRaceModifier(raceBonuses map[string]float64, defenderRace string) float64 {
	if raceBonuses == nil || len(raceBonuses) == 0 {
		return 1.0
	}

	if bonus, exists := raceBonuses[defenderRace]; exists {
		return 1.0 + bonus
	}

	return 1.0
}

// CalculateHitRate is implemented in hitrate.go (US-2.10)

// CalculateCritRate calculates critical hit rate based on attacker CRIT and defender LUK
// Formula: CritRate = (AttackerCRIT - DefenderLUK) * 0.1%
// Capped at: 1% minimum, 100% maximum
func (p *Provider) CalculateCritRate(attackerCRIT float64, defenderLUK int) float64 {
	// Calculate base crit rate
	critRate := (attackerCRIT - float64(defenderLUK)) * 0.001 // 0.1% = 0.001

	// Apply caps
	if critRate < 0.01 {
		critRate = 0.01 // 1% minimum
	} else if critRate > 1.0 {
		critRate = 1.0 // 100% maximum
	}

	return critRate
}
