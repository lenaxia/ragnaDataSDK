package formulas

// FormulaProvider defines the interface for regional formula implementations.
// Different RO regions (iRO, kRO, jRO) have different formulas for stats and damage.
// This interface allows the SDK to support multiple regions.
type FormulaProvider interface {
	// Region returns the region identifier (e.g., "iro", "kro", "jro")
	Region() string

	// Mode returns the mode identifier (e.g., "renewal", "pre-renewal")
	Mode() string

	// --- Stat Calculations ---

	// CalculateATK calculates total Attack (physical damage stat)
	CalculateATK(baseLevel int, str int, dex int, weaponATK int) int

	// CalculateMATK calculates total Magic Attack
	CalculateMATK(baseLevel int, intelligence int, dex int) int

	// CalculateDEF calculates Defense (damage reduction)
	// Returns both hard DEF (from equipment) and soft DEF (from VIT)
	CalculateDEF(baseLevel int, vit int, equipmentDEF int) (hard int, soft int)

	// CalculateMDEF calculates Magic Defense
	// Returns both hard MDEF (from equipment) and soft MDEF (from INT)
	CalculateMDEF(baseLevel int, intelligence int, equipmentMDEF int) (hard int, soft int)

	// CalculateHIT calculates accuracy (hit chance modifier)
	CalculateHIT(baseLevel int, dex int, luk int, bonus int) int

	// CalculateFLEE calculates evasion (dodge chance modifier)
	CalculateFLEE(baseLevel int, agi int, luk int, bonus int) int

	// CalculateCRIT calculates critical rate
	CalculateCRIT(luk int, bonus int) float64

	// CalculateASPD calculates attack speed (attacks per second)
	CalculateASPD(baseASPD float64, agi int, dex int, jobClass string) float64

	// --- Damage Calculations ---

	// CalculatePhysicalDamage calculates physical damage range
	CalculatePhysicalDamage(atk int, def int, modifiers ...float64) DamageRange

	// CalculateMagicalDamage calculates magical damage range
	CalculateMagicalDamage(matk int, mdef int, modifiers ...float64) DamageRange

	// --- Modifier Lookups ---

	// GetElementModifier returns damage multiplier for element matchup
	GetElementModifier(attackElement string, defenseElement string, defenseLv int) float64

	// GetSizeModifier returns damage multiplier for weapon vs target size
	GetSizeModifier(weaponType string, targetSize string) float64

	// GetRaceModifier returns damage multiplier for race matchup
	// raceBonuses: Map of race to bonus percentage (e.g., {"DemiHuman": 0.20} for +20%)
	// defenderRace: The race of the target being attacked
	GetRaceModifier(raceBonuses map[string]float64, defenderRace string) float64

	// --- Combat Rates ---

	// CalculateHitRate calculates hit chance
	CalculateHitRate(attackerHIT int, defenderFLEE int) float64

	// CalculateCritRate calculates critical hit chance
	CalculateCritRate(attackerCRIT float64, defenderLUK int) float64
}
