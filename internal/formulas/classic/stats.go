package classic

// CalculateDEF calculates Defense for Pre-Renewal
//
// Defense in Pre-Renewal has TWO distinct components that work differently than Renewal:
//   - Hard DEF (equipment): Reduces damage by percentage (% reduction)
//   - Soft DEF (VIT stat): Direct flat subtraction from damage
//
// Returns (hardDEF, softDEF):
//   - hardDEF: From equipment (percentage reduction)
//   - softDEF: From VIT stat (flat reduction)
//
// Formula:
//
//	Hard DEF = Equipment DEF (reduces damage by %)
//	Soft DEF = VIT + (VIT / 5)  (Note: different from Renewal's VIT/2)
//
// Damage reduction flow (see CalculatePhysicalDamage):
//  1. Apply Hard DEF: Damage = Damage × (1 - HardDEF%)
//  2. Apply Soft DEF: FinalDamage = Damage - SoftDEF
//
// KEY DIFFERENCE from Renewal:
//   - Renewal: Hard DEF uses diminishing returns formula (4000 + ATK) / (4000 + DEF × 10)
//   - Pre-Renewal: Hard DEF is direct percentage reduction, Soft DEF is direct subtraction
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
//	VIT 1, Equipment 0   → (0, 1)    // 1 + (1/5) = 1 + 0 = 1
//	VIT 50, Equipment 10 → (10, 60)  // 50 + (50/5) = 50 + 10 = 60
//	VIT 100, Equipment 50 → (50, 120) // 100 + (100/5) = 100 + 20 = 120
//
// Reference: https://irowiki.org/classic/Defense
func (p *Provider) CalculateDEF(baseLevel, vit, equipmentDEF int) (hardDEF int, softDEF int) {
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
	// Pre-Renewal Formula: VIT + (VIT / 5)
	// Use integer division: 50 VIT → 50 + 10 = 60
	// Note: This is DIFFERENT from Renewal which uses VIT + (VIT / 2)
	softDEF = vit + (vit / 5)

	// baseLevel parameter unused but included for interface compatibility
	_ = baseLevel

	return hardDEF, softDEF
}

// CalculateMDEF calculates Magic Defense for Pre-Renewal
//
// MDEF works similarly to DEF in Pre-Renewal:
//   - Hard MDEF (equipment): Reduces magic damage by percentage
//   - Soft MDEF (INT stat): Direct flat subtraction from magic damage
//
// Returns (hardMDEF, softMDEF):
//   - hardMDEF: From equipment (percentage reduction)
//   - softMDEF: From INT stat (flat reduction)
//
// Formula:
//
//	Hard MDEF = Equipment MDEF (reduces damage by %)
//	Soft MDEF = INT + (INT / 5)
//
// Damage reduction flow (see CalculateMagicalDamage):
//  1. Apply Hard MDEF: Damage = Damage × (1 - HardMDEF%)
//  2. Apply Soft MDEF: FinalDamage = Damage - SoftMDEF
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
//	INT 1, Equipment 0   → (0, 1)    // 1 + (1/5) = 1 + 0 = 1
//	INT 50, Equipment 10 → (10, 60)  // 50 + (50/5) = 50 + 10 = 60
//	INT 100, Equipment 50 → (50, 120) // 100 + (100/5) = 100 + 20 = 120
//
// Reference: https://irowiki.org/classic/Magic_Defense
func (p *Provider) CalculateMDEF(baseLevel, intelligence, equipmentMDEF int) (hardMDEF int, softMDEF int) {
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
	// Pre-Renewal Formula: INT + (INT / 5)
	// Use integer division: 50 INT → 50 + 10 = 60
	softMDEF = intelligence + (intelligence / 5)

	// baseLevel parameter unused but included for interface compatibility
	_ = baseLevel

	return hardMDEF, softMDEF
}

// CalculateHIT calculates accuracy (hit chance stat) for Pre-Renewal
//
// HIT determines the chance to land physical attacks. The Pre-Renewal formula
// is the same as Renewal.
//
// Formula: HIT = BaseLevel + DEX + (LUK / 3) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-99 for classic)
//   - dex: DEX stat (1-999) - primary accuracy stat
//   - luk: LUK stat (0-999) - minor accuracy bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total HIT value
//
// Hit Rate Formula (see CalculateHitRate):
//
//	HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//
//	Level 50, DEX 50, LUK 30, Bonus 10 → HIT 120
//	Level 99, DEX 99, LUK 50, Bonus 20 → HIT 234
//
// Reference: https://irowiki.org/classic/HIT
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

// CalculateFLEE calculates evasion (dodge chance stat) for Pre-Renewal
//
// FLEE determines the chance to dodge physical attacks. The Pre-Renewal formula
// is the same as Renewal.
//
// Formula: FLEE = BaseLevel + AGI + (LUK / 5) + Bonuses
//
// Parameters:
//   - baseLevel: Character base level (1-99 for classic)
//   - agi: AGI stat (1-999) - primary evasion stat
//   - luk: LUK stat (0-999) - minor evasion bonus
//   - bonus: Equipment/buff bonuses
//
// Returns: Total FLEE value
//
// Note: This is regular FLEE. Perfect Dodge (LUK-based) is calculated
// separately and gives a flat % chance to dodge regardless of HIT.
//
// Hit Rate Formula (see CalculateHitRate):
//
//	HitRate = 80% + (AttackerHIT - DefenderFLEE)
//
// Examples:
//
//	Level 50, AGI 50, LUK 30, Bonus 10 → FLEE 116
//	Level 99, AGI 99, LUK 50, Bonus 20 → FLEE 228
//
// Reference: https://irowiki.org/classic/FLEE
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

// CalculateCRIT calculates critical rate for Pre-Renewal
//
// CRIT determines the base chance to land a critical hit. Critical hits:
//   - Ignore target's DEF (both hard and soft)
//   - Deal increased damage (typically 1.4x)
//   - Cannot miss (always hit)
//   - Are affected by target's LUK (reduces crit chance)
//
// Formula: CRIT = (LUK × 0.3 + Bonus) / 100
//
// Note: Pre-Renewal crit formula is the same as Renewal for the base CRIT stat.
// The difference is in how it's applied vs target LUK (see CalculateCritRate).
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
// Final Crit Rate (vs target, see CalculateCritRate):
//
//	FinalCritRate = (AttackerCRIT - DefenderLUK × 0.2) / 10
//
// Examples:
//
//	LUK 50, Bonus 10  → 0.25 (25% crit)
//	LUK 100, Bonus 20 → 0.50 (50% crit)
//	LUK 120, Bonus 30 → 0.66 (66% crit)
//
// Reference: https://irowiki.org/classic/Critical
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
