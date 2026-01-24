package calculator

import (
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas"
)

// CharacterInput represents the complete character configuration for combat stat calculations.
// It includes base attributes (levels and job class), primary stats (STR, AGI, VIT, INT, DEX, LUK),
// and equipped items. All primary stats must be >= 1, BaseLevel must be >= 1, and JobLevel must be >= 0.
// MaxHP represents the player's maximum HP for survival calculations.
type CharacterInput struct {
	BaseLevel int
	JobLevel  int
	JobClass  string

	STR int
	AGI int
	VIT int
	INT int
	DEX int
	LUK int

	MaxHP int

	Equipment EquipmentSet
}

// GetHP returns the player's maximum HP
func (ci *CharacterInput) GetHP() int {
	return ci.MaxHP
}

// EquipmentSet represents all equipment slots available to a character.
// Each slot can hold a single Item, or nil if the slot is empty. The weapon slot affects ATK,
// while armor slots provide DEF/MDEF. Accessories provide various bonuses and card effects.
type EquipmentSet struct {
	Weapon     *Item
	Shield     *Item
	Helm       *Item
	Armor      *Item
	Garment    *Item
	Boots      *Item
	Accessory1 *Item
	Accessory2 *Item
}

// Item represents a single equipment item with its base stats, refinement level, and enhancements.
// ATK and MATK represent offensive power, DEF and MDEF represent defensive power.
// Refinement adds bonus stats (weapon: +2 ATK per level, armor: +1 DEF per level).
// Bonuses provide additional stat modifications, and CardEffects apply special modifiers.
type Item struct {
	ID          int
	Name        string
	ATK         int
	MATK        int
	DEF         int
	MDEF        int
	Refinement  int
	Element     string
	Bonuses     map[string]int
	CardEffects []CardEffect
}

// CardEffect represents a special modifier applied by cards slotted into items.
// Type indicates the modifier category (e.g., "element_mod", "race_mod", "size_mod").
// Target specifies what the modifier affects (e.g., element/race/size name).
// Value is the modifier strength, typically represented as a decimal (e.g., 0.25 for 25% increase).
type CardEffect struct {
	Type   string
	Target string
	Value  float64
}

// CombatStats represents the final calculated combat statistics for a character.
// ATK and MATK are total offensive power (physical and magical). DEF and MDEF are total defense.
// HIT affects accuracy, FLEE affects evasion, CRIT is critical hit rate (0-100 scale).
// ASPD is attacks per second (derived from base ASPD and AGI/DEX modifiers).
// Element/Race/Size indicate player attributes, and their corresponding modifier maps apply to damage calculations.
type CombatStats struct {
	ATK  int
	MATK int
	DEF  int
	MDEF int
	HIT  int
	FLEE int
	CRIT int
	ASPD float64

	Element string
	Race    string
	Size    string

	ElementModifiers map[string]float64
	RaceModifiers    map[string]float64
	SizeModifiers    map[string]float64
}

// MonsterStats represents combat-relevant statistics extracted from monster data.
// ATK1/ATK2 define the monster's attack range. DEF/MDEF represent defensive stats.
// HIT is calculated as Level + DEX, FLEE is calculated as Level + AGI.
// Element and ElementLevel define the monster's elemental attribute (1-4).
// Size is normalized to Small/Medium/Large. Race is required for damage calculations.
// LUK affects critical hit calculations (reduces player crit chance).
type MonsterStats struct {
	ATK1         int
	ATK2         int
	DEF          int
	MDEF         int
	HIT          int
	FLEE         int
	HP           int
	LUK          int
	Element      string
	ElementLevel int
	Size         string
	Race         string
}

// DamageRange is an alias for formulas.DamageRange for convenience
type DamageRange = formulas.DamageRange

// HitRates represents hit and flee rates for both player and monster
type HitRates struct {
	PlayerHitRate   float64
	PlayerFleeRate  float64
	MonsterHitRate  float64
	MonsterFleeRate float64
}

// TimeToKillResult represents time-to-kill calculation results
type TimeToKillResult struct {
	TimeToKill      float64
	HitsNeeded      int
	ActualHits      float64
	EffectiveDamage float64
}

// SurvivalResult represents player survival analysis
type SurvivalResult struct {
	SurvivalRate      float64
	HitsPlayerCanTake int
	ExpectedHitsTaken float64
	TimeUntilDeath    float64
	IsSafe            bool
}

// MatchupResult represents complete matchup analysis
type MatchupResult struct {
	PlayerDamage     DamageRange
	PlayerCritDamage DamageRange
	MonsterDamage    DamageRange

	PlayerHitRate   float64
	PlayerFleeRate  float64
	PlayerCritRate  float64
	MonsterHitRate  float64
	MonsterFleeRate float64

	TimeToKill      float64
	HitsToKill      int
	ActualHits      float64
	EffectiveDamage float64

	SurvivalRate      float64
	TimeUntilDeath    float64
	HitsToTakeDeath   int
	ExpectedHitsTaken float64

	SuccessRate float64

	PlayerStats  CombatStats
	MonsterStats MonsterStats

	MonsterName string
	MonsterID   int
}
