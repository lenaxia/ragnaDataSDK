package calculator

import (
	"fmt"
	"math"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas"
)

// CalculatePlayerDamage calculates damage dealt by player to monster.
// It applies base damage calculation from the formula provider, then applies
// element, size, and race modifiers. Returns a DamageRange with min, max, and average values.
// Minimum damage is always at least 1, even against very high DEF monsters.
func (c *Calculator) CalculatePlayerDamage(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) (*formulas.DamageRange, error) {
	if err := c.validateDamageInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	provider := c.getProvider(mode)

	// Get base damage from formula (ATK vs DEF)
	baseDamage := provider.CalculatePhysicalDamage(playerStats.ATK, monsterStats.DEF)

	// Apply all modifiers (element, size, race)
	finalDamage := c.applyAllModifiers(&baseDamage, playerStats, monsterStats, mode)

	return finalDamage, nil
}

// CalculatePlayerCriticalDamage calculates critical hit damage.
// Critical hits ignore monster DEF and apply a 1.4x multiplier to base damage.
// All other modifiers (element, size, race) are still applied.
func (c *Calculator) CalculatePlayerCriticalDamage(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) (*formulas.DamageRange, error) {
	if err := c.validateDamageInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	provider := c.getProvider(mode)

	// Critical hits ignore DEF
	baseDamage := provider.CalculatePhysicalDamage(playerStats.ATK, 0)

	// Apply 1.4x critical multiplier
	criticalDamage := formulas.DamageRange{
		Min:     int(math.Round(float64(baseDamage.Min) * 1.4)),
		Max:     int(math.Round(float64(baseDamage.Max) * 1.4)),
		Average: baseDamage.Average * 1.4,
	}

	// Apply all other modifiers
	finalDamage := c.applyAllModifiers(&criticalDamage, playerStats, monsterStats, mode)

	return finalDamage, nil
}

// applyAllModifiers applies element, size, and race modifiers to damage.
// Modifiers are multiplicative. Equipment bonuses are added to base modifiers.
// Ensures minimum damage of 1 even if modifiers would reduce it to 0.
func (c *Calculator) applyAllModifiers(baseDamage *formulas.DamageRange, playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) *formulas.DamageRange {
	// Get element modifier
	elementMod := c.getElementModifier(playerStats, monsterStats, mode)

	// Get size modifier
	sizeMod := c.getSizeModifier(playerStats, monsterStats, mode)

	// Get race modifier
	raceMod := c.getRaceModifier(playerStats, monsterStats)

	// Total modifier (all multiplicative)
	totalMod := elementMod * sizeMod * raceMod

	// Apply to damage range
	minDmg := int(math.Round(float64(baseDamage.Min) * totalMod))
	maxDmg := int(math.Round(float64(baseDamage.Max) * totalMod))
	avg := baseDamage.Average * totalMod

	// Ensure minimum damage of 1
	if minDmg < 1 {
		minDmg = 1
	}
	if maxDmg < 1 {
		maxDmg = 1
	}
	if avg < 1.0 {
		avg = 1.0
	}

	return &formulas.DamageRange{
		Min:     minDmg,
		Max:     maxDmg,
		Average: avg,
	}
}

// getElementModifier calculates total element modifier.
// It combines the base element modifier from the formula provider with
// any equipment-specific element bonuses. Equipment bonuses are additive
// with the base: (1.0 + equipmentBonus) * baseMod.
func (c *Calculator) getElementModifier(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) float64 {
	provider := c.getProvider(mode)

	// Base element modifier from table
	baseMod := provider.GetElementModifier(
		playerStats.Element,
		monsterStats.Element,
		monsterStats.ElementLevel,
	)

	// Add equipment bonuses (e.g., +20% vs Fire)
	equipmentMod := 0.0
	if playerStats.ElementModifiers != nil {
		if bonus, ok := playerStats.ElementModifiers[monsterStats.Element]; ok {
			equipmentMod = bonus
		}
	}

	// Total modifier: (1.0 + equipment bonus) * base
	totalMod := (1.0 + equipmentMod) * baseMod

	return totalMod
}

// getSizeModifier calculates total size modifier.
// It combines the base size modifier (weapon type vs monster size) with
// any equipment-specific size bonuses. Formula: baseMod * (1.0 + equipmentBonus).
func (c *Calculator) getSizeModifier(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) float64 {
	provider := c.getProvider(mode)

	// Determine weapon type from equipment
	weaponType := c.getWeaponType(playerStats)

	// Base size modifier from table
	baseMod := provider.GetSizeModifier(weaponType, monsterStats.Size)

	// Add equipment bonuses (e.g., +15% vs Large)
	equipmentMod := 0.0
	if playerStats.SizeModifiers != nil {
		if bonus, ok := playerStats.SizeModifiers[monsterStats.Size]; ok {
			equipmentMod = bonus
		}
	}

	// Total modifier
	totalMod := baseMod * (1.0 + equipmentMod)

	return totalMod
}

// getRaceModifier calculates total race modifier.
// Base race modifier is 1.0 (no inherent advantage). Equipment race bonuses
// are applied multiplicatively: baseMod * (1.0 + equipmentBonus).
func (c *Calculator) getRaceModifier(playerStats *CombatStats, monsterStats *MonsterStats) float64 {
	// Base race modifier is 1.0 (no inherent advantage)
	baseMod := 1.0

	// Add equipment bonuses (e.g., +30% vs Demon)
	equipmentMod := 0.0
	if playerStats.RaceModifiers != nil {
		if bonus, ok := playerStats.RaceModifiers[monsterStats.Race]; ok {
			equipmentMod = bonus
		}
	}

	// Total modifier
	totalMod := baseMod * (1.0 + equipmentMod)

	return totalMod
}

// getWeaponType determines weapon type for size modifier lookup.
// Currently defaults to "Sword" as weapon type extraction from equipment
// will be implemented in a future user story.
func (c *Calculator) getWeaponType(playerStats *CombatStats) string {
	// Default to Sword (1.0x Medium, 0.75x Small, 0.75x Large)
	// TODO: Extract from equipment in future user story
	return "Sword"
}

// CalculateMonsterDamage calculates damage dealt by monster to player.
// Uses monster's ATK1 and ATK2 for min/max damage range. Applies player DEF reduction
// and element modifiers. Monster attacks with their element vs player armor element.
func (c *Calculator) CalculateMonsterDamage(monsterStats *MonsterStats, playerStats *CombatStats, mode FormulaMode) (*formulas.DamageRange, error) {
	if err := c.validateMonsterDamageInputs(monsterStats, playerStats); err != nil {
		return nil, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	// Calculate damage using ATK1 (min attack)
	minDamage := c.calculateSingleMonsterHit(monsterStats.ATK1, monsterStats, playerStats, mode)

	// Calculate damage using ATK2 (max attack)
	maxDamage := c.calculateSingleMonsterHit(monsterStats.ATK2, monsterStats, playerStats, mode)

	// Calculate average
	avgDamage := (float64(minDamage) + float64(maxDamage)) / 2.0

	// Handle element immunity (allow 0 damage)
	elementMod := c.getMonsterElementModifier(monsterStats, playerStats, mode)
	if elementMod == 0.0 {
		return &formulas.DamageRange{
			Min:     0,
			Max:     0,
			Average: 0.0,
		}, nil
	}

	// Ensure minimum damage of 1 (except for immunity)
	if minDamage < 1 {
		minDamage = 1
	}
	if maxDamage < 1 {
		maxDamage = 1
	}
	if avgDamage < 1.0 {
		avgDamage = 1.0
	}

	return &formulas.DamageRange{
		Min:     minDamage,
		Max:     maxDamage,
		Average: avgDamage,
	}, nil
}

// calculateSingleMonsterHit calculates damage for a single monster attack value
func (c *Calculator) calculateSingleMonsterHit(atk int, monsterStats *MonsterStats, playerStats *CombatStats, mode FormulaMode) int {
	// For monsters, we don't use variance - ATK1 and ATK2 define the range
	// So we calculate damage directly without the formula's variance
	// Use simple ATK - DEF formula: Damage = ATK * (1 - DEF/(DEF+4000))
	baseDamage := float64(atk) * (1.0 - float64(playerStats.DEF)/(float64(playerStats.DEF)+4000.0))

	// Apply element modifier
	elementMod := c.getMonsterElementModifier(monsterStats, playerStats, mode)

	// Calculate final damage
	finalDamage := int(math.Round(baseDamage * elementMod))

	return finalDamage
}

// getMonsterElementModifier calculates element modifier for monster attacking player
func (c *Calculator) getMonsterElementModifier(monsterStats *MonsterStats, playerStats *CombatStats, mode FormulaMode) float64 {
	provider := c.getProvider(mode)

	// Monster attacks with their element
	attackElement := monsterStats.Element
	attackLevel := monsterStats.ElementLevel

	// Player defends with their armor element (usually Neutral)
	defenseElement := playerStats.Element

	// Lookup modifier
	modifier := provider.GetElementModifier(attackElement, defenseElement, attackLevel)

	return modifier
}

// validateMonsterDamageInputs validates monster damage calculation inputs
func (c *Calculator) validateMonsterDamageInputs(monsterStats *MonsterStats, playerStats *CombatStats) error {
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats.ATK1 < 0 || monsterStats.ATK2 < 0 {
		return fmt.Errorf("monster ATK cannot be negative")
	}
	if playerStats.DEF < 0 {
		return fmt.Errorf("player DEF cannot be negative")
	}

	return nil
}

// validateDamageInputs validates damage calculation inputs.
// Returns an error if inputs are nil or have invalid values.
func (c *Calculator) validateDamageInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.ATK <= 0 {
		return fmt.Errorf("player ATK must be > 0, got %d", playerStats.ATK)
	}
	if monsterStats.HP <= 0 {
		return fmt.Errorf("monster HP must be > 0, got %d", monsterStats.HP)
	}

	return nil
}
