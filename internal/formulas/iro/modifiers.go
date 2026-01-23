package iro

// elementTable contains the complete element modifier table for iRO Renewal
// Format: elementTable[attackElement][defenseElement][defenseLv-1] = modifier
//
// Element levels 1-4 represent increasing element affinity:
//   - Higher levels increase advantages and disadvantages
//   - Level 1: Base modifiers
//   - Level 4: Maximum effect (often 0% or 200%)
//
// Modifier values:
//   - 0.0 = Immune (no damage)
//   - 0.25-0.5 = Strong disadvantage (reduced damage)
//   - 1.0 = Neutral (normal damage)
//   - 1.25-1.5 = Advantage (increased damage)
//   - 1.75-2.0 = Strong advantage (high damage)
//
// Reference: https://irowiki.org/wiki/Element
var elementTable = map[string]map[string][]float64{
	"Neutral": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.0, 1.0, 1.0, 1.0},
		"Earth":   {1.0, 1.0, 1.0, 1.0},
		"Fire":    {1.0, 1.0, 1.0, 1.0},
		"Wind":    {1.0, 1.0, 1.0, 1.0},
		"Poison":  {1.0, 1.0, 1.0, 1.0},
		"Holy":    {1.0, 1.0, 1.0, 1.0},
		"Dark":    {1.0, 1.0, 1.0, 1.0},
		"Ghost":   {0.0, 0.0, 0.0, 0.0}, // Immune
		"Undead":  {1.0, 1.0, 1.0, 1.0},
	},
	"Water": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {0.25, 0.0, 0.0, 0.0},  // Same element (disadvantage)
		"Earth":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Fire":    {1.5, 1.75, 2.0, 2.0},  // Strong advantage
		"Wind":    {0.5, 0.25, 0.0, 0.0},  // Disadvantage
		"Poison":  {1.0, 0.75, 0.5, 0.25}, // Slight advantage at high level
		"Holy":    {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Dark":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Ghost":   {0.5, 0.25, 0.0, 0.0},  // Disadvantage
		"Undead":  {1.0, 0.75, 0.5, 0.25}, // Slight advantage at high level
	},
	"Earth": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Earth":   {0.25, 0.0, 0.0, 0.0},   // Same element (disadvantage)
		"Fire":    {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Wind":    {1.5, 1.75, 2.0, 2.0},   // Strong advantage
		"Poison":  {1.25, 1.25, 1.25, 1.0}, // Advantage
		"Holy":    {0.75, 0.5, 0.25, 0.0},  // Disadvantage
		"Dark":    {1.0, 1.0, 1.0, 1.0},    // Neutral
		"Ghost":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Undead":  {1.0, 0.75, 0.5, 0.25},  // Slight advantage at high level
	},
	"Fire": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Earth":   {1.5, 1.75, 2.0, 2.0},   // Strong advantage
		"Fire":    {0.25, 0.0, 0.0, 0.0},   // Same element (disadvantage)
		"Wind":    {1.0, 1.0, 1.0, 1.0},    // Neutral
		"Poison":  {1.25, 1.25, 1.25, 1.0}, // Advantage
		"Holy":    {0.75, 0.5, 0.25, 0.0},  // Disadvantage
		"Dark":    {1.0, 1.0, 1.0, 1.0},    // Neutral
		"Ghost":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Undead":  {1.0, 0.75, 0.5, 0.25},  // Slight advantage at high level
	},
	"Wind": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.5, 1.75, 2.0, 2.0},   // Strong advantage
		"Earth":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Fire":    {1.0, 1.0, 1.0, 1.0},    // Neutral
		"Wind":    {0.25, 0.0, 0.0, 0.0},   // Same element (disadvantage)
		"Poison":  {1.25, 1.25, 1.25, 1.0}, // Advantage
		"Holy":    {0.75, 0.5, 0.25, 0.0},  // Disadvantage
		"Dark":    {1.0, 1.0, 1.0, 1.0},    // Neutral
		"Ghost":   {0.5, 0.25, 0.0, 0.0},   // Disadvantage
		"Undead":  {1.0, 0.75, 0.5, 0.25},  // Slight advantage at high level
	},
	"Poison": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Earth":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Fire":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Wind":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Poison":  {0.0, 0.0, 0.0, 0.0},   // Immune (same element)
		"Holy":    {1.25, 1.5, 1.75, 2.0}, // Strong advantage
		"Dark":    {0.25, 0.0, 0.0, 0.0},  // Disadvantage
		"Ghost":   {0.5, 0.25, 0.0, 0.0},  // Disadvantage
		"Undead":  {0.5, 0.25, 0.0, 0.0},  // Disadvantage
	},
	"Holy": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Earth":   {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Fire":    {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Wind":    {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Poison":  {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Holy":    {0.0, 0.0, 0.0, 0.0},   // Immune (same element)
		"Dark":    {1.25, 1.5, 1.75, 2.0}, // Strong advantage
		"Ghost":   {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Undead":  {1.5, 1.75, 2.0, 2.0},  // Strong advantage
	},
	"Dark": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Earth":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Fire":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Wind":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Poison":  {0.25, 0.0, 0.0, 0.0},  // Disadvantage
		"Holy":    {1.25, 1.5, 1.75, 2.0}, // Strong advantage
		"Dark":    {0.0, 0.0, 0.0, 0.0},   // Immune (same element)
		"Ghost":   {0.5, 0.25, 0.0, 0.0},  // Disadvantage
		"Undead":  {0.0, 0.0, 0.0, 0.0},   // Immune
	},
	"Ghost": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Earth":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Fire":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Wind":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Poison":  {0.5, 0.25, 0.0, 0.0},  // Disadvantage
		"Holy":    {0.75, 0.5, 0.25, 0.0}, // Disadvantage
		"Dark":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Ghost":   {1.25, 1.5, 1.75, 2.0}, // Advantage
		"Undead":  {1.0, 1.0, 1.0, 1.0},   // Neutral
	},
	"Undead": {
		"Neutral": {1.0, 1.0, 1.0, 1.0},
		"Water":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Earth":   {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Fire":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Wind":    {1.0, 1.0, 1.0, 1.0},   // Neutral
		"Poison":  {0.0, 0.0, 0.0, 0.0},   // Immune
		"Holy":    {0.0, 0.0, 0.0, 0.0},   // Immune
		"Dark":    {0.0, 0.0, 0.0, 0.0},   // Immune
		"Ghost":   {1.0, 1.25, 1.5, 1.75}, // Advantage (scales with level)
		"Undead":  {0.0, 0.0, 0.0, 0.0},   // Immune (same element)
	},
}

// GetElementModifier returns the damage modifier for element interactions
//
// Element modifiers determine how much damage is dealt when an attack of one
// element hits a target with a specific element. This is a core mechanic in
// Ragnarok Online Renewal that significantly affects combat strategy.
//
// Defense level (1-4) represents the target's element level:
//   - Level 1: Base element (e.g., Fire Lv1 armor)
//   - Level 2-3: Increasing element affinity
//   - Level 4: Maximum element affinity (strongest effects)
//
// Formula: FinalDamage = BaseDamage × GetElementModifier(attackElem, defenseElem, defenseLv)
//
// Parameters:
//   - attackElement: The element of the attack (e.g., "Fire", "Water")
//   - defenseElement: The element of the defender (e.g., "Earth", "Wind")
//   - defenseLv: The defense element level (1-4, values outside are clamped)
//
// Returns: Damage multiplier (0.0 to 2.0)
//   - 0.0 = Immune (no damage)
//   - 0.25-0.5 = Disadvantage (reduced damage)
//   - 1.0 = Neutral (normal damage)
//   - 1.5-2.0 = Advantage (increased damage)
//
// Examples:
//
//	Fire vs Earth Lv1 → 1.5 (Fire is strong against Earth)
//	Fire vs Water Lv1 → 0.5 (Fire is weak against Water)
//	Fire vs Fire Lv1  → 0.25 (Fire resists Fire)
//	Neutral vs Ghost  → 0.0 (Neutral cannot hit Ghost)
//	Holy vs Undead Lv3 → 2.0 (Holy is very strong vs Undead)
//
// Reference: https://irowiki.org/wiki/Element
func (p *Provider) GetElementModifier(attackElement, defenseElement string, defenseLv int) float64 {
	// Validate and clamp defense level (1-4)
	if defenseLv < 1 {
		defenseLv = 1
	}
	if defenseLv > 4 {
		defenseLv = 4
	}

	// Lookup modifier in element table
	if attackTable, ok := elementTable[attackElement]; ok {
		if defenseModifiers, ok := attackTable[defenseElement]; ok {
			return defenseModifiers[defenseLv-1]
		}
	}

	// Default: neutral (unknown element combinations)
	return 1.0
}

// sizeTable contains the weapon size modifier table for iRO Renewal
// Format: sizeTable[weaponType][targetSize] = modifier
//
// Size modifiers determine how much damage a weapon deals against targets of different sizes.
// This is a core mechanic in Ragnarok Online that adds strategic depth to weapon choice.
//
// Target sizes:
//   - Small: Small monsters (e.g., Poring, Fabre, Drops)
//   - Medium: Medium monsters (e.g., Orc Warrior, Hornet, Smokie)
//   - Large: Large monsters (e.g., Baphomet, Maya, Angeling)
//
// Modifier values:
//   - 0.5 = 50% damage (weak against this size)
//   - 0.75 = 75% damage (moderate penalty)
//   - 1.0 = 100% damage (full damage, ideal match)
//
// Weapon patterns:
//   - Daggers: Best vs Small (100%), weak vs Large (50%)
//   - Swords/Katars/Instruments/Whips: Balanced vs Medium (100%), 75% vs Small/Large
//   - Two-Hand Swords/Axes: Best vs Large (100%), penalties vs Small
//   - Spears/Maces: Good vs Medium/Large (100%), 75% vs Small
//   - Bows/Knuckles: Good vs Small/Medium (100%), 75% vs Large
//   - Staves/Books: Universal 100% (magic weapons ignore size)
//
// Reference: https://irowiki.org/wiki/Size
var sizeTable = map[string]map[string]float64{
	// Dagger: 100% / 75% / 50% (best against small targets)
	"Dagger": {
		"Small":  1.0,
		"Medium": 0.75,
		"Large":  0.5,
	},

	// Sword: 75% / 100% / 75% (balanced, best against medium)
	"Sword": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  0.75,
	},

	// TwoHandSword: 75% / 75% / 100% (best against large targets)
	"TwoHandSword": {
		"Small":  0.75,
		"Medium": 0.75,
		"Large":  1.0,
	},

	// Spear: 75% / 100% / 100% (good against medium and large)
	"Spear": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  1.0,
	},

	// Bow: 100% / 100% / 75% (good against small and medium)
	"Bow": {
		"Small":  1.0,
		"Medium": 1.0,
		"Large":  0.75,
	},

	// Axe: 50% / 75% / 100% (best against large, worst vs small)
	"Axe": {
		"Small":  0.5,
		"Medium": 0.75,
		"Large":  1.0,
	},

	// Mace: 75% / 100% / 100% (good against medium and large)
	"Mace": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  1.0,
	},

	// Staff: 100% / 100% / 100% (magic weapon, no size penalty)
	"Staff": {
		"Small":  1.0,
		"Medium": 1.0,
		"Large":  1.0,
	},

	// Knuckle: 100% / 100% / 75% (good against small and medium)
	"Knuckle": {
		"Small":  1.0,
		"Medium": 1.0,
		"Large":  0.75,
	},

	// Instrument: 75% / 100% / 75% (balanced, best against medium)
	"Instrument": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  0.75,
	},

	// Whip: 75% / 100% / 75% (balanced, best against medium)
	"Whip": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  0.75,
	},

	// Book: 100% / 100% / 100% (magic weapon, no size penalty)
	"Book": {
		"Small":  1.0,
		"Medium": 1.0,
		"Large":  1.0,
	},

	// Katar: 75% / 100% / 75% (balanced, best against medium)
	"Katar": {
		"Small":  0.75,
		"Medium": 1.0,
		"Large":  0.75,
	},
}

// GetSizeModifier returns the damage modifier for weapon size vs target size
//
// Size modifiers determine how effective a weapon is against targets of different sizes.
// This is an important strategic consideration in Ragnarok Online combat, as choosing
// the right weapon for your target's size can significantly impact damage output.
//
// Weapon categories:
//   - Small-focused: Daggers (best vs Small: 100%, worst vs Large: 50%)
//   - Balanced: Swords, Katars, Instruments, Whips (best vs Medium: 100%, 75% vs Small/Large)
//   - Large-focused: Two-Hand Swords, Axes (best vs Large: 100%, penalties vs Small)
//   - Medium/Large: Spears, Maces (100% vs Medium/Large, 75% vs Small)
//   - Small/Medium: Bows, Knuckles (100% vs Small/Medium, 75% vs Large)
//   - Universal: Staves, Books (100% vs all sizes - magic weapons)
//
// Formula: FinalDamage = BaseDamage × GetSizeModifier(weaponType, targetSize)
//
// Parameters:
//   - weaponType: The weapon type (e.g., "Dagger", "Sword", "TwoHandSword")
//   - targetSize: The target's size ("Small", "Medium", or "Large")
//
// Returns: Damage multiplier (0.5 to 1.0)
//   - 1.0 = Full damage (100%)
//   - 0.75 = Reduced damage (75%)
//   - 0.5 = Heavy penalty (50%)
//
// Examples:
//
//	Dagger vs Small → 1.0 (Daggers excel against small targets)
//	Dagger vs Large → 0.5 (Daggers struggle against large targets)
//	Sword vs Medium → 1.0 (Swords are balanced for medium targets)
//	TwoHandSword vs Large → 1.0 (Two-handed swords excel vs large targets)
//	Staff vs any size → 1.0 (Magic weapons ignore size)
//
// Reference: https://irowiki.org/wiki/Size
func (p *Provider) GetSizeModifier(weaponType, targetSize string) float64 {
	// Lookup modifier in size table
	if weaponTable, ok := sizeTable[weaponType]; ok {
		if modifier, ok := weaponTable[targetSize]; ok {
			return modifier
		}
	}

	// Default: neutral (unknown weapon/size combinations)
	return 1.0
}
