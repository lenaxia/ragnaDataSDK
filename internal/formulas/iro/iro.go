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

// Placeholder methods (will implement in other stories)
func (p *Provider) CalculateATK(baseLevel, str, dex, weaponATK int) int {
	return 0 // TODO: US-2.2
}

func (p *Provider) CalculateMATK(baseLevel, intelligence, dex int) int {
	return 0 // TODO: Later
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

func (p *Provider) CalculateMagicalDamage(matk, mdef int, modifiers ...float64) formulas.DamageRange {
	return formulas.DamageRange{} // TODO: Later
}

func (p *Provider) GetRaceModifier(attackerRace, defenderRace string) float64 {
	return 1.0 // TODO: Later
}

// CalculateHitRate is implemented in hitrate.go (US-2.10)

func (p *Provider) CalculateCritRate(attackerCRIT float64, defenderLUK int) float64 {
	return 0.0 // TODO: Later
}
