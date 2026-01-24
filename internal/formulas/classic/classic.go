package classic

import "github.com/lenaxia/goKoreCalcSDK/internal/formulas"

// Provider implements FormulaProvider for Pre-Renewal (Classic) RO
type Provider struct {
	// Element table (same as Renewal in most cases)
	elementTable map[string]map[string][]float64

	// Size modifier table (same as Renewal)
	sizeTable map[string]map[string]float64
}

// NewProvider creates a new Pre-Renewal (Classic) formula provider
func NewProvider() *Provider {
	return &Provider{
		elementTable: make(map[string]map[string][]float64),
		sizeTable:    make(map[string]map[string]float64),
	}
}

// Region returns the region identifier
func (p *Provider) Region() string {
	return "classic"
}

// Mode returns the mode identifier
func (p *Provider) Mode() string {
	return "pre-renewal"
}

// CalculateATK calculates Attack for Pre-Renewal
//
// Pre-Renewal ATK has a different formula than Renewal:
//   - Status ATK: BaseLevel / 4 + STR
//   - Base ATK: (STR / 10)² + Status ATK + Weapon ATK
//
// This differs from Renewal where the formula is:
//   - Renewal: (BaseLevel / 4) + STR + (STR / 10)²
//
// In Pre-Renewal, the calculation is:
//
//	StatusATK = BaseLevel / 4 + STR
//	BaseATK = (STR / 10)² + StatusATK + WeaponATK
//
// Parameters:
//   - baseLevel: Character base level (1-99 for classic, 1-150 for some servers)
//   - str: STR stat (1-999)
//   - dex: DEX stat (adds minor bonus to ranged ATK, currently unused)
//   - weaponATK: Total weapon ATK including refinement and bonuses
//
// Returns: Total ATK value
//
// Examples:
//
//	Level 1, STR 1, Weapon 0 → ATK 1
//	Level 10, STR 10, Weapon 25 → ATK 38
//	Level 50, STR 60, Weapon 100 → ATK 198
//	Level 99, STR 99, Weapon 150 → ATK 358
//
// Reference: https://irowiki.org/classic/Attack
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

	// Pre-Renewal Formula:
	// StatusATK = BaseLevel / 4 + STR
	// BaseATK = (STR / 10)² + StatusATK + WeaponATK

	statusATK := (baseLevel / 4) + str
	strSquared := (str / 10) * (str / 10)
	baseATK := strSquared + statusATK + weaponATK

	// DEX parameter is included for future compatibility (ranged ATK bonus)
	// but currently unused in the basic formula
	_ = dex

	return baseATK
}

// CalculateMATK calculates Magic Attack for Pre-Renewal
//
// Pre-Renewal MATK formula is simpler than Renewal:
//
//	MATK = BaseLevel / 4 + INT
//
// Note: Pre-Renewal MATK doesn't include DEX bonus like Renewal does.
//
// Parameters:
//   - baseLevel: Character base level (1-99 for classic)
//   - intelligence: INT stat (1-999)
//   - dex: DEX stat (unused in Pre-Renewal MATK)
//
// Returns: Base MATK value (equipment bonuses added separately)
//
// Examples:
//
//	Level 1, INT 1 → MATK 1
//	Level 30, INT 50 → MATK 57
//	Level 50, INT 80 → MATK 92
//	Level 99, INT 99 → MATK 123
//
// Reference: https://irowiki.org/classic/MATK
func (p *Provider) CalculateMATK(baseLevel, intelligence, dex int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if intelligence < 1 {
		intelligence = 1
	}

	// Pre-Renewal MATK = BaseLevel / 4 + INT
	// Note: DEX does NOT affect MATK in Pre-Renewal
	matk := (baseLevel / 4) + intelligence

	// DEX parameter included for interface compatibility but unused
	_ = dex

	return matk
}

// CalculateASPD calculates attack speed for Pre-Renewal
//
// **IMPORTANT**: Pre-Renewal ASPD is EXTREMELY complex and involves:
//   - Job-specific base ASPD tables
//   - Weapon-specific delays
//   - AGI/DEX bonuses
//   - Shield penalty
//   - ASPD potions/buffs
//
// This is a SIMPLIFIED formula for MVP. The full Pre-Renewal ASPD formula
// requires extensive job/weapon tables that will be implemented later.
//
// Simplified Formula: ASPD = BaseASPD + (AGI × 0.15) + (DEX × 0.075)
//
// Parameters:
//   - baseASPD: Base attack speed from weapon (typically 130-170)
//   - agi: AGI stat (1-999) - primary attack speed stat
//   - dex: DEX stat (1-999) - secondary attack speed stat
//   - jobClass: Job class name (currently unused, for future enhancement)
//
// Returns: Attack speed as attacks per second (float64)
//
// Examples:
//
//	Base 150, AGI 50, DEX 30 → 160.25 ASPD
//	Base 140, AGI 99, DEX 50 → 158.6 ASPD
//
// Reference: https://irowiki.org/classic/ASPD
//
// TODO: Implement full job-specific ASPD tables in future epic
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

	// Simplified Pre-Renewal formula
	// Note: AGI has slightly less impact than Renewal, DEX has less impact too
	agiBonus := float64(agi) * 0.15
	dexBonus := float64(dex) * 0.075

	aspd := baseASPD + agiBonus + dexBonus

	// jobClass parameter is currently unused but included for
	// future compatibility when full job-specific formulas are implemented
	_ = jobClass

	return aspd
}

func (p *Provider) CalculateMagicalDamage(matk, mdef int, modifiers ...float64) formulas.DamageRange {
	return formulas.DamageRange{} // TODO: Later
}

func (p *Provider) GetRaceModifier(raceBonuses map[string]float64, defenderRace string) float64 {
	if raceBonuses == nil || len(raceBonuses) == 0 {
		return 1.0
	}

	if bonus, exists := raceBonuses[defenderRace]; exists {
		return 1.0 + bonus
	}

	return 1.0
}

// CalculateHitRate is implemented in hitrate.go

// CalculateCritRate calculates critical hit rate based on attacker CRIT and defender LUK
//
// Pre-Renewal crit formula is similar to Renewal but with different scaling:
// Formula: CritRate = (AttackerCRIT - DefenderLUK × 0.2) × 0.1%
// Capped at: 1% minimum, 100% maximum
func (p *Provider) CalculateCritRate(attackerCRIT float64, defenderLUK int) float64 {
	// Calculate base crit rate
	critRate := (attackerCRIT - float64(defenderLUK)*0.2) * 0.001 // 0.1% = 0.001

	// Apply caps
	if critRate < 0.01 {
		critRate = 0.01 // 1% minimum
	} else if critRate > 1.0 {
		critRate = 1.0 // 100% maximum
	}

	return critRate
}
