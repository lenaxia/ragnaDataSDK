package iro

// CalculateDEF calculates Defense for iRO Renewal
//
// Defense in Renewal has two components:
//   - Hard DEF (equipment): Applied via diminishing returns formula
//   - Soft DEF (VIT stat): Flat reduction applied after Hard DEF
//
// Returns (hardDEF, softDEF):
//   - hardDEF: From equipment (used in diminishing returns formula)
//   - softDEF: From VIT stat (flat reduction)
//
// Formula: SoftDEF = VIT + (VIT / 2)
//
// Damage reduction flow (see CalculatePhysicalDamage):
//  1. BaseDamage = ATK × (4000 + ATK) / (4000 + HardDEF × 10)
//  2. FinalDamage = BaseDamage - SoftDEF (if using full formula)
//
// NOTE: The current damage formula treats all DEF as Hard DEF for simplicity.
// A full implementation would split DEF into Hard and Soft components.
//
// Parameters:
//   - baseLevel: Character base level (unused, for future compatibility)
//   - vit: VIT stat (1-999)
//   - equipmentDEF: Total DEF from equipment
//
// Returns: (hardDEF, softDEF)
//
// Examples:
//
//	VIT 1, Equipment 0   → (0, 1)
//	VIT 50, Equipment 10 → (10, 75)
//	VIT 100, Equipment 50 → (50, 150)
//
// Reference: https://irowiki.org/wiki/Defense#Renewal
// Reference: https://ragnarok-online-encyclopedia.fandom.com/wiki/DEF
func (p *Provider) CalculateDEF(baseLevel, vit, equipmentDEF int) (hardDEF, softDEF int) {
	// Validate inputs
	if vit < 1 {
		vit = 1
	}
	if equipmentDEF < 0 {
		equipmentDEF = 0
	}

	// Hard DEF comes directly from equipment
	hardDEF = equipmentDEF

	// Soft DEF calculated from VIT stat
	// Formula: VIT + (VIT / 2)
	// Use integer division: 50 VIT → 50 + 25 = 75
	softDEF = vit + (vit / 2)

	return hardDEF, softDEF
}

// CalculateMDEF calculates Magic Defense for iRO Renewal
//
// MDEF works identically to DEF but for magical damage:
//   - Hard MDEF (equipment): Applied via diminishing returns formula
//   - Soft MDEF (INT stat): Flat reduction applied after Hard MDEF
//
// Returns (hardMDEF, softMDEF):
//   - hardMDEF: From equipment (used in diminishing returns formula)
//   - softMDEF: From INT stat (flat reduction)
//
// Formula: SoftMDEF = INT + (INT / 2)
//
// Damage reduction flow (see CalculateMagicalDamage):
//  1. BaseDamage = MATK × (4000 + MATK) / (4000 + HardMDEF × 10)
//  2. FinalDamage = BaseDamage - SoftMDEF (if using full formula)
//
// NOTE: The current damage formula treats all MDEF as Hard MDEF for simplicity.
// A full implementation would split MDEF into Hard and Soft components.
//
// Parameters:
//   - baseLevel: Character base level (unused, for future compatibility)
//   - intelligence: INT stat (1-999)
//   - equipmentMDEF: Total MDEF from equipment
//
// Returns: (hardMDEF, softMDEF)
//
// Examples:
//
//	INT 1, Equipment 0   → (0, 1)
//	INT 50, Equipment 10 → (10, 75)
//	INT 100, Equipment 50 → (50, 150)
//
// Reference: https://irowiki.org/wiki/Magic_Defense
func (p *Provider) CalculateMDEF(baseLevel, intelligence, equipmentMDEF int) (hardMDEF, softMDEF int) {
	// Validate inputs
	if intelligence < 1 {
		intelligence = 1
	}
	if equipmentMDEF < 0 {
		equipmentMDEF = 0
	}

	// Hard MDEF comes directly from equipment
	hardMDEF = equipmentMDEF

	// Soft MDEF calculated from INT stat
	// Formula: INT + (INT / 2)
	// Use integer division: 50 INT → 50 + 25 = 75
	softMDEF = intelligence + (intelligence / 2)

	return hardMDEF, softMDEF
}

// CalculateHIT calculates accuracy (hit chance stat) for iRO Renewal
//
// HIT determines the chance to land physical attacks. Higher HIT increases
// hit rate against targets with FLEE.
//
// Formula: HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - dex: DEX stat (1-999) - primary accuracy stat
//   - luk: LUK stat (0-999) - minor accuracy bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total HIT value
//
// Hit Rate Formula (see US-2.10):
//
//	HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//
//	Level 50, DEX 50, LUK 30, Bonus 10 → HIT 120
//	Level 99, DEX 99, LUK 50, Bonus 20 → HIT 234
//
// Reference: https://irowiki.org/wiki/HIT
func (p *Provider) CalculateHIT(baseLevel, dex, luk, bonus int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if dex < 1 {
		dex = 1
	}
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
	// Use integer division for LUK bonus
	lukBonus := luk / 3

	hit := baseLevel + dex + lukBonus + bonus

	return hit
}

// CalculateFLEE calculates evasion (dodge chance stat) for iRO Renewal
//
// FLEE determines the chance to dodge physical attacks. Higher FLEE reduces
// enemy hit rate.
//
// Formula: FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-200)
//   - agi: AGI stat (1-999) - primary evasion stat
//   - luk: LUK stat (0-999) - minor evasion bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total FLEE value
//
// Note: This is regular FLEE. Perfect Dodge (LUK-based) is calculated
// separately and gives a flat % chance to dodge regardless of HIT.
//
// Hit Rate Formula (see US-2.10):
//
//	HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//
//	Level 50, AGI 50, LUK 30, Bonus 10 → FLEE 116
//	Level 99, AGI 99, LUK 50, Bonus 20 → FLEE 228
//
// Reference: https://irowiki.org/wiki/FLEE
func (p *Provider) CalculateFLEE(baseLevel, agi, luk, bonus int) int {
	// Validate inputs
	if baseLevel < 1 {
		baseLevel = 1
	}
	if agi < 1 {
		agi = 1
	}
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
	// Use integer division for LUK bonus
	lukBonus := luk / 5

	flee := baseLevel + agi + lukBonus + bonus

	return flee
}

// CalculateCRIT calculates critical rate for iRO Renewal
//
// CRIT determines the base chance to land a critical hit. Critical hits:
//   - Ignore target's DEF (both hard and soft)
//   - Deal increased damage (typically 1.4x)
//   - Cannot miss (always hit)
//   - Are affected by target's LUK (reduces crit chance)
//
// Formula: CRIT = (LUK × 0.3 + Bonus) / 100
//
// Parameters:
//   - luk: LUK stat (0-999) - primary crit stat
//   - bonus: Equipment/skill crit bonuses
//
// Returns: Critical rate as percentage (0.0-1.0)
//
//	0.0 = 0% crit chance
//	0.25 = 25% crit chance
//	1.0 = 100% crit chance
//
// Final Crit Rate (vs target, see US-2.10):
//
//	FinalCritRate = (AttackerCRIT - DefenderLUK × 0.2) / 10
//
// Examples:
//
//	LUK 50, Bonus 10  → 0.25 (25% crit)
//	LUK 100, Bonus 20 → 0.50 (50% crit)
//	LUK 120, Bonus 30 → 0.66 (66% crit)
//
// Reference: https://irowiki.org/wiki/Critical
func (p *Provider) CalculateCRIT(luk, bonus int) float64 {
	// Validate inputs
	if luk < 0 {
		luk = 0
	}
	if bonus < 0 {
		bonus = 0
	}

	// CRIT = (LUK × 0.3) + Bonus
	crit := float64(luk)*0.3 + float64(bonus)

	// Convert to percentage (0.0-1.0)
	// Divide by 100 to convert CRIT value to rate
	critRate := crit / 100.0

	return critRate
}
