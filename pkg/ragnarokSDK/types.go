// Package ragnarokSDK provides public data types for Ragnarok Online game data and combat calculations.
//
// This file contains all public data types exposed by the SDK API.
// Types are organized into logical groups:
//   - Configuration Types
//   - Monster Types
//   - Item Types
//   - Character Types
//   - Combat Analysis Types
//   - Search Query Types
package ragnarokSDK

import "time"

// =============================================================================
// Configuration Types
// =============================================================================

// FormulaMode represents the formula calculation mode (Renewal vs Classic).
//
// Ragnarok Online has two major formula systems:
//   - Renewal: Post-Episode 13.1 mechanics with updated damage formulas
//   - Classic: Pre-Renewal mechanics with legacy formulas
//
// The formula mode affects monster stats, item stats, and combat calculations.
type FormulaMode string

const (
	// FormulaModeRenewal represents Renewal (Re:Start) formulas.
	// Use this for Renewal servers (post-Episode 13.1).
	FormulaModeRenewal FormulaMode = "re"

	// FormulaModeClassic represents Pre-Renewal (Classic) formulas.
	// Use this for Classic servers (pre-Episode 13.1).
	FormulaModeClassic FormulaMode = "pre-re"
)

// Config holds SDK initialization configuration.
//
// All fields are JSON-serializable for easy configuration management.
// Use DefaultConfig() to get sensible defaults, then customize as needed.
//
// Example:
//
//	config := ragnarokSDK.Config{
//		RathenaDBPath: "/path/to/rathena/db",
//		Mode:          ragnarokSDK.FormulaModeRenewal,
//		Region:        "iro",
//		Cache: ragnarokSDK.CacheConfig{
//			Enabled: true,
//			MaxSize: 1000,
//		},
//	}
type Config struct {
	// RathenaDBPath is the path to the rAthena database directory.
	// This directory must contain re/ and pre-re/ subdirectories with mob_db.yml and item_db*.yml files.
	// Example: "/home/user/rathena/db"
	RathenaDBPath string `json:"rathena_db_path"`

	// Mode specifies the formula mode (Renewal or Classic).
	// Affects monster stats, item stats, and combat calculations.
	// Valid values: "re" (Renewal), "pre-re" (Classic)
	// Default: FormulaModeRenewal ("re")
	Mode FormulaMode `json:"mode"`

	// Region specifies the regional formula variant.
	// Different regions may have slight formula variations.
	// Valid values: "iro" (International), "kro" (Korean), "jro" (Japanese)
	// Default: "iro"
	Region string `json:"region"`

	// Cache configuration for performance optimization.
	// Enables caching of frequently accessed data.
	Cache CacheConfig `json:"cache"`

	// DamageVariance specifies the damage calculation variance (0.0-1.0).
	// Represents the random variance in damage calculations.
	// 0.05 = ±5% variance
	// Default: 0.05
	DamageVariance float64 `json:"damage_variance,omitempty"`
}

// CacheConfig specifies cache behavior for the SDK.
//
// Caching improves performance by storing frequently accessed data in memory.
// Disable caching if memory usage is a concern.
type CacheConfig struct {
	// Enabled determines if caching is enabled.
	// When false, all lookups hit the database directly.
	// Default: true (recommended for production)
	Enabled bool `json:"enabled"`

	// MaxSize is the maximum number of cached entries.
	// When the cache is full, least recently used entries are evicted.
	// Minimum: 0 (disabled), Recommended: 1000
	// Default: 1000
	MaxSize int `json:"max_size"`

	// DefaultTTL is the default time-to-live for cache entries.
	// After this duration, cache entries are considered stale.
	// Use 0 for no expiration (entries only removed by LRU eviction).
	// Default: 5 minutes
	DefaultTTL time.Duration `json:"default_ttl"`
}

// DefaultConfig returns a Config with sensible defaults.
//
// Use this as a starting point and customize as needed:
//
//	config := ragnarokSDK.DefaultConfig("/path/to/rathena/db")
//	config.Mode = ragnarokSDK.FormulaModeClassic // Override mode
func DefaultConfig(rathenaDBPath string) Config {
	return Config{
		RathenaDBPath: rathenaDBPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled:    true,
			MaxSize:    1000,
			DefaultTTL: 5 * time.Minute,
		},
		DamageVariance: 0.05,
	}
}

// =============================================================================
// Monster Types
// =============================================================================

// MonsterInfo represents complete monster/mob information from the game database.
//
// All stats are directly from rAthena's mob_db.yml files and reflect the specified FormulaMode.
// Stats may differ between Renewal and Classic modes.
//
// All fields are JSON-serializable for easy data exchange.
// Drop rates are normalized to 0.0-1.0 range (0.45 = 45% drop rate).
//
// Example JSON:
//
//	{
//	  "id": 1002,
//	  "aegis_name": "PORING",
//	  "name": "Poring",
//	  "level": 1,
//	  "hp": 50,
//	  "element": "Water",
//	  "drops": [
//	    {"item_id": 909, "item_name": "Jellopy", "rate": 0.70, "amount": 1}
//	  ]
//	}
type MonsterInfo struct {
	// ===== Basic Identification =====

	// ID is the unique monster identifier from mob_db.yml.
	// Example: 1002 (Poring)
	ID int `json:"id"`

	// AegisName is the scripting name used in game code (usually uppercase).
	// Example: "PORING"
	AegisName string `json:"aegis_name"`

	// Name is the display name shown to players.
	// Example: "Poring"
	Name string `json:"name"`

	// ===== Level and Experience =====

	// Level is the monster level (1-99 for most, up to 150 for bosses).
	// Affects experience gain and combat calculations.
	Level int `json:"level"`

	// HP is the monster's hit points (health).
	// When HP reaches 0, the monster is defeated.
	HP int `json:"hp"`

	// SP is the monster's skill points (rarely used, mostly 0).
	SP int `json:"sp"`

	// BaseExp is the base experience points awarded on defeat.
	// Shared among party members based on contribution.
	BaseExp int `json:"base_exp"`

	// JobExp is the job experience points awarded on defeat.
	// Shared among party members based on contribution.
	JobExp int `json:"job_exp"`

	// MvpExp is the bonus experience for the MVP (Most Valuable Player).
	// Only awarded to the player who dealt the most damage.
	// Zero for non-boss monsters.
	MvpExp int `json:"mvp_exp,omitempty"`

	// ===== Combat Stats =====

	// ATK is the minimum physical attack value.
	// Actual damage dealt = ATK to ATK2 range.
	ATK int `json:"atk"`

	// ATK2 is the maximum physical attack value.
	// Actual damage dealt = ATK to ATK2 range.
	ATK2 int `json:"atk2"`

	// DEF is the physical defense value.
	// Reduces physical damage taken.
	// Formula varies by mode (Renewal vs Classic).
	DEF int `json:"def"`

	// MDEF is the magical defense value.
	// Reduces magical damage taken.
	MDEF int `json:"mdef"`

	// Resistance is the Renewal-mode physical resistance (soft defense).
	// Only used in Renewal mode. Zero in Classic mode.
	Resistance int `json:"resistance,omitempty"`

	// MagicResistance is the Renewal-mode magical resistance (soft magic defense).
	// Only used in Renewal mode. Zero in Classic mode.
	MagicResistance int `json:"magic_resistance,omitempty"`

	// ===== Base Stats =====

	// STR is the Strength stat (1-99).
	// Affects physical attack and weight capacity.
	STR int `json:"str"`

	// AGI is the Agility stat (1-99).
	// Affects attack speed and flee rate.
	AGI int `json:"agi"`

	// VIT is the Vitality stat (1-99).
	// Affects HP and physical defense.
	VIT int `json:"vit"`

	// INT is the Intelligence stat (1-99).
	// Affects magic attack and SP.
	INT int `json:"int"`

	// DEX is the Dexterity stat (1-99).
	// Affects hit rate and attack speed.
	DEX int `json:"dex"`

	// LUK is the Luck stat (1-99).
	// Affects critical rate and flee.
	LUK int `json:"luk"`

	// ===== Ranges =====

	// AttackRange is the physical attack range in cells (typically 1-10).
	// 1 = melee, 2+ = ranged
	AttackRange int `json:"attack_range"`

	// SkillRange is the skill casting range in cells.
	// Determines how far the monster can cast skills.
	SkillRange int `json:"skill_range"`

	// ChaseRange is the aggro/detection range in cells.
	// How far the monster will chase players.
	ChaseRange int `json:"chase_range"`

	// ===== Monster Properties =====

	// Size is the monster size class.
	// Valid values: "Small", "Medium", "Large"
	// Affects weapon size penalties.
	Size string `json:"size"`

	// Race is the monster race type.
	// Examples: "Demon", "Undead", "Dragon", "Brute", "Plant", "Fish"
	// Affects elemental modifiers and race-based cards.
	Race string `json:"race"`

	// RaceGroups contains additional race classifications.
	// Some monsters belong to multiple race groups.
	// Example: {"Demon": true, "DemiHuman": true}
	RaceGroups map[string]bool `json:"race_groups,omitempty"`

	// Element is the monster's element type.
	// Valid values: "Neutral", "Fire", "Water", "Earth", "Wind", "Poison", "Holy", "Dark", "Ghost", "Undead"
	Element string `json:"element"`

	// ElementLevel is the element strength level (1-4).
	// Higher level = stronger element affinity.
	// Affects elemental damage modifiers.
	ElementLevel int `json:"element_level"`

	// AI is the AI behavior type identifier.
	// Determines attack patterns and behavior.
	AI string `json:"ai"`

	// Class is the monster classification.
	// Valid values: "Normal", "Boss"
	// Boss monsters have special properties and rewards.
	Class string `json:"class,omitempty"`

	// Modes contains behavioral mode flags.
	// Examples: {"CanMove": true, "Aggressive": true, "Assist": true}
	Modes map[string]bool `json:"modes,omitempty"`

	// ===== Behavior Flags =====

	// IsAggressive indicates if the monster attacks players on sight.
	// true = attacks without provocation, false = passive unless attacked
	IsAggressive bool `json:"is_aggressive"`

	// CanAssist indicates if the monster helps nearby allies when they're attacked.
	// true = will join fights to help other monsters
	CanAssist bool `json:"can_assist"`

	// IsBoss indicates if this is a boss/MVP monster.
	// Boss monsters have special mechanics and MVP rewards.
	IsBoss bool `json:"is_boss"`

	// IsPlant indicates if this is a plant-type monster.
	// Plant monsters are immobile and have special mechanics.
	IsPlant bool `json:"is_plant"`

	// ===== Movement and Timing =====

	// WalkSpeed is the movement speed (milliseconds per cell).
	// Lower values = faster movement.
	// Typical range: 100-400
	WalkSpeed int `json:"walk_speed"`

	// AttackDelay is the time between attacks (milliseconds).
	// Lower values = attacks more frequently.
	// Typical range: 500-2000
	AttackDelay int `json:"attack_delay"`

	// AttackMotion is the attack animation duration (milliseconds).
	// Time spent in attack animation before damage is dealt.
	AttackMotion int `json:"attack_motion"`

	// DamageMotion is the hit reaction duration (milliseconds).
	// Time the monster is stunned after taking damage.
	DamageMotion int `json:"damage_motion"`

	// ===== Drops =====

	// Drops is the list of regular item drops.
	// Sorted by drop rate (highest first).
	// Rate is 0.0-1.0 (0.45 = 45% drop rate).
	Drops []ItemDrop `json:"drops,omitempty"`

	// MvpDrops is the list of MVP-only drops (boss monsters only).
	// Only awarded to the player who dealt the most damage.
	// Empty for non-boss monsters.
	MvpDrops []ItemDrop `json:"mvp_drops,omitempty"`

	// ===== Spawn Locations =====

	// SpawnLocations is the list of maps where this monster spawns.
	// Includes spawn counts, coordinates, and respawn times.
	// Empty if no spawn data is available or loaded.
	SpawnLocations []SpawnInfo `json:"spawn_locations,omitempty"`

	// TotalSpawnCount is the total number of this monster across all maps.
	// Sum of Amount from all spawn locations.
	// Zero if no spawn data is available.
	TotalSpawnCount int `json:"total_spawn_count,omitempty"`

	// SpawnMapCount is the number of unique maps where this monster spawns.
	// Useful for filtering monsters by availability/accessibility.
	// Zero if no spawn data is available.
	SpawnMapCount int `json:"spawn_map_count,omitempty"`
}

// ItemDrop represents an item drop from a monster.
//
// Drop rates are normalized to 0.0-1.0 range (where 1.0 = 100%).
// Example: Rate of 0.45 means 45% chance to drop.
type ItemDrop struct {
	// ItemID is the item identifier from item_db.yml.
	// Use SDK methods to get full item information.
	ItemID int `json:"item_id"`

	// ItemName is the display name of the dropped item.
	// Example: "Jellopy"
	ItemName string `json:"item_name"`

	// Rate is the drop rate as a decimal (0.0-1.0).
	// 0.01 = 1%, 0.45 = 45%, 1.0 = 100%
	Rate float64 `json:"rate"`

	// Amount is the stack size dropped.
	// Most items drop 1 at a time. Some items (arrows, etc.) drop in stacks.
	Amount int `json:"amount"`

	// StealProtected indicates if the item cannot be stolen.
	// true = cannot be stolen by Thief skills
	StealProtected bool `json:"steal_protected,omitempty"`
}

// MonsterDrop is an alias for ItemDrop for backward compatibility.
// Use ItemDrop in new code.
type MonsterDrop = ItemDrop

// MonsterDropInfo represents a monster that drops a specific item with complete details.
//
// This type includes the full MonsterInfo struct for comprehensive drop source information.
// Used by GetMonstersDropping and GetMonstersDroppingByName methods.
type MonsterDropInfo struct {
	// Monster contains complete monster information.
	// All fields from MonsterInfo are available.
	Monster MonsterInfo `json:"monster"`

	// DropRate is the drop rate as a decimal (0.0-1.0).
	// 0.01 = 1%, 0.45 = 45%, 1.0 = 100%
	DropRate float64 `json:"drop_rate"`

	// DropAmount is the stack size dropped.
	// Most items drop 1 at a time.
	DropAmount int `json:"drop_amount"`

	// DropRank is the ranking within the monster's drop table (1 = best drop).
	// Indicates how valuable this drop is relative to other drops from this monster.
	// 1 = highest drop rate, 2 = second highest, etc.
	DropRank int `json:"drop_rank"`
}

// =============================================================================
// Item Types
// =============================================================================

// ItemInfo represents complete item information from the game database.
//
// All fields are directly from rAthena's item_db*.yml files.
// Type-specific fields are populated based on item type:
//   - Weapons: ATK, Range, WeaponLevel, SubType
//   - Armor: DEF
//   - Cards: Script, Locations
//
// All fields are JSON-serializable for easy data exchange.
type ItemInfo struct {
	// ===== Basic Identification =====

	// ID is the unique item identifier from item_db.yml.
	// Example: 909 (Jellopy), 1201 (Knife)
	ID int `json:"id"`

	// AegisName is the scripting name used in game code.
	// Example: "Jellopy", "Knife"
	AegisName string `json:"aegis_name"`

	// Name is the display name shown to players.
	// Example: "Jellopy", "Knife"
	Name string `json:"name"`

	// Type is the item type category.
	// Valid values: "Weapon", "Armor", "Card", "Consumable", "Etc", "Ammo"
	Type string `json:"type"`

	// SubType is the item sub-type within the category.
	// Examples:
	//   - Weapons: "Dagger", "Sword", "Bow", "Staff"
	//   - Armor: "Headgear", "Armor", "Shield", "Garment", "Shoes", "Accessory"
	SubType string `json:"sub_type,omitempty"`

	// ===== Economy =====

	// Buy is the NPC purchase price in Zeny (game currency).
	// 0 = cannot be purchased from NPCs.
	Buy int `json:"buy,omitempty"`

	// Sell is the NPC sell price in Zeny.
	// Typically 50% of buy price.
	// 0 = cannot be sold to NPCs.
	Sell int `json:"sell,omitempty"`

	// Weight is the item weight in units (100 units = 10.0 weight).
	// Affects character weight capacity.
	Weight int `json:"weight,omitempty"`

	// ===== Combat Stats =====

	// ATK is the physical attack power for weapons.
	// 0 for non-weapon items.
	ATK int `json:"atk,omitempty"`

	// MATK is the magical attack power for weapons (Renewal only).
	// 0 for non-weapon items or in Classic mode.
	MATK int `json:"matk,omitempty"`

	// DEF is the defense value for armor.
	// 0 for non-armor items.
	DEF int `json:"def,omitempty"`

	// Range is the attack range for weapons (in cells).
	// 1 = melee, 2+ = ranged
	Range int `json:"range,omitempty"`

	// ===== Equipment Properties =====

	// Slots is the number of card slots.
	// 0-4 slots for equipment.
	// Slotted equipment can be enhanced with cards.
	Slots int `json:"slots,omitempty"`

	// Jobs specifies job restrictions as a map.
	// Example: {"Swordman": true, "Knight": true}
	// Empty map = all jobs can use.
	Jobs map[string]bool `json:"jobs,omitempty"`

	// Classes specifies class restrictions as a map.
	// Example: {"Normal": true, "Upper": true}
	// Empty map = all classes can use.
	Classes map[string]bool `json:"classes,omitempty"`

	// Gender specifies gender restriction.
	// Valid values: "Male", "Female", "" (both genders)
	Gender string `json:"gender,omitempty"`

	// Locations specifies equipment slot locations.
	// Example: {"Head_Top": true, "Head_Mid": true}
	// Indicates which equipment slots this item occupies.
	Locations map[string]bool `json:"locations,omitempty"`

	// WeaponLevel is the weapon level (1-4 for weapons).
	// Higher level weapons have better refinement bonuses.
	// 0 for non-weapons.
	WeaponLevel int `json:"weapon_level,omitempty"`

	// EquipLevelMin is the minimum character level to equip.
	// 0 = no level requirement.
	EquipLevelMin int `json:"equip_level_min,omitempty"`

	// EquipLevelMax is the maximum character level to equip.
	// 0 = no maximum level restriction.
	EquipLevelMax int `json:"equip_level_max,omitempty"`

	// Refineable indicates if the item can be upgraded through refining.
	// true = can be refined at +1, +2, +3, etc.
	Refineable bool `json:"refineable,omitempty"`

	// ===== Scripts =====

	// Script is the item effect script (raw rAthena script code).
	// Applied when using the item (consumables) or continuously (equipment).
	Script string `json:"script,omitempty"`

	// EquipScript is the script applied when equipping the item.
	// Only for equipment items.
	EquipScript string `json:"equip_script,omitempty"`

	// UnequipScript is the script applied when unequipping the item.
	// Only for equipment items.
	UnequipScript string `json:"unequip_script,omitempty"`
}

// =============================================================================
// Character Types
// =============================================================================

// CharacterInput represents character configuration for combat calculations.
//
// All stat fields are required unless marked omitempty.
// Equipment fields are optional but improve calculation accuracy.
//
// Example:
//
//	char := ragnarokSDK.CharacterInput{
//		BaseLevel: 25,
//		JobLevel:  15,
//		JobClass:  "Swordman",
//		STR: 35, AGI: 20, VIT: 25,
//		INT: 1,  DEX: 25, LUK: 1,
//		MaxHP: 1200,
//		Equipment: ragnarokSDK.EquipmentInput{
//			Weapon: &ragnarokSDK.ItemInput{ID: 1104}, // Falchion
//		},
//	}
type CharacterInput struct {
	// ===== Levels =====

	// BaseLevel is the character's base level (1-99 in Classic, 1-175 in Renewal).
	// Affects HP, SP, and stat calculations.
	// Required, must be >= 1.
	BaseLevel int `json:"base_level"`

	// JobLevel is the character's job level (1-50 in Classic, 1-70 in Renewal).
	// Affects skill points and job-specific bonuses.
	// Required, must be >= 1.
	JobLevel int `json:"job_level"`

	// JobClass is the job class name.
	// Examples: "Novice", "Swordman", "Knight", "Mage", "Wizard"
	// Required for accurate combat calculations.
	JobClass string `json:"job_class"`

	// ===== Base Stats =====

	// STR is the Strength stat (1-99).
	// Affects physical attack and weight capacity.
	// Required, must be >= 1.
	STR int `json:"str"`

	// AGI is the Agility stat (1-99).
	// Affects attack speed and flee rate.
	// Required, must be >= 1.
	AGI int `json:"agi"`

	// VIT is the Vitality stat (1-99).
	// Affects HP and physical defense.
	// Required, must be >= 1.
	VIT int `json:"vit"`

	// INT is the Intelligence stat (1-99).
	// Affects magic attack and SP.
	// Required, must be >= 1.
	INT int `json:"int"`

	// DEX is the Dexterity stat (1-99).
	// Affects hit rate and attack speed.
	// Required, must be >= 1.
	DEX int `json:"dex"`

	// LUK is the Luck stat (1-99).
	// Affects critical rate and flee.
	// Required, must be >= 1.
	LUK int `json:"luk"`

	// ===== Health =====

	// MaxHP is the maximum hit points for survival calculations.
	// Determines how many hits the character can survive.
	// Required, must be >= 1.
	MaxHP int `json:"max_hp"`

	// ===== Equipment =====

	// Equipment contains all equipped items.
	// Optional but improves calculation accuracy.
	Equipment EquipmentInput `json:"equipment,omitempty"`
}

// EquipmentInput represents equipped items for combat calculations.
//
// All fields are optional. Unequipped slots are nil.
// Refinement levels and cards can be specified for each item.
type EquipmentInput struct {
	// Weapon is the equipped weapon (right hand).
	Weapon *ItemInput `json:"weapon,omitempty"`

	// Shield is the equipped shield (left hand).
	Shield *ItemInput `json:"shield,omitempty"`

	// Helm is the equipped headgear (upper).
	Helm *ItemInput `json:"helm,omitempty"`

	// Armor is the equipped body armor.
	Armor *ItemInput `json:"armor,omitempty"`

	// Garment is the equipped garment/robe.
	Garment *ItemInput `json:"garment,omitempty"`

	// Boots is the equipped footgear.
	Boots *ItemInput `json:"boots,omitempty"`

	// Accessory1 is the first equipped accessory.
	Accessory1 *ItemInput `json:"accessory1,omitempty"`

	// Accessory2 is the second equipped accessory.
	Accessory2 *ItemInput `json:"accessory2,omitempty"`
}

// ItemInput represents an equipped item with refinement.
//
// Only ID is required. Name and Refinement are optional.
type ItemInput struct {
	// ID is the item ID from item_db.yml.
	// Required to identify the item.
	ID int `json:"id"`

	// Name is the item name (for readability in JSON).
	// Optional, not used for calculations.
	Name string `json:"name,omitempty"`

	// Refinement is the refinement level (+0 to +10).
	// 0 = no refinement (default)
	// 10 = maximum refinement
	Refinement int `json:"refinement,omitempty"`
}

// =============================================================================
// Combat Analysis Types
// =============================================================================

// MatchupResult represents the complete result of a combat matchup analysis.
//
// Includes damage calculations, hit rates, time-to-kill, and survival metrics.
// All rates are 0.0-1.0 (0.85 = 85%).
// Time values are in seconds.
//
// Example usage:
//
//	result, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal)
//	fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
//	fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
type MatchupResult struct {
	// ===== Monster Identification =====

	// MonsterID is the monster's ID.
	MonsterID int `json:"monster_id"`

	// MonsterName is the monster's display name.
	MonsterName string `json:"monster_name"`

	// ===== Damage Ranges =====

	// PlayerDamage is the normal attack damage range.
	// Min/Max represent damage roll range before critical.
	PlayerDamage DamageRange `json:"player_damage"`

	// PlayerCritDamage is the critical attack damage range.
	// Critical hits deal 1.4x normal damage by default.
	PlayerCritDamage DamageRange `json:"player_crit_damage"`

	// MonsterDamage is the monster's attack damage range against the player.
	MonsterDamage DamageRange `json:"monster_damage"`

	// ===== Hit and Flee Rates =====

	// PlayerHitRate is the chance to hit the monster (0.0-1.0).
	// 0.95 = 95% chance to hit.
	PlayerHitRate float64 `json:"player_hit_rate"`

	// PlayerFleeRate is the chance to dodge monster attacks (0.0-1.0).
	// 0.80 = 80% chance to dodge.
	PlayerFleeRate float64 `json:"player_flee_rate"`

	// PlayerCritRate is the critical hit rate (0.0-1.0).
	// 0.10 = 10% chance to land a critical hit.
	PlayerCritRate float64 `json:"player_crit_rate"`

	// MonsterHitRate is the monster's chance to hit the player (0.0-1.0).
	// 0.70 = 70% chance to hit.
	MonsterHitRate float64 `json:"monster_hit_rate"`

	// MonsterFleeRate is the monster's chance to dodge player attacks (0.0-1.0).
	// Usually very low for most monsters.
	MonsterFleeRate float64 `json:"monster_flee_rate"`

	// ===== Time-to-Kill Metrics =====

	// TimeToKill is the expected time to kill the monster (seconds).
	// Accounts for attack speed, hit rate, and damage.
	// Example: 12.5 = 12.5 seconds to kill
	TimeToKill float64 `json:"time_to_kill"`

	// HitsToKill is the number of hits needed with perfect accuracy.
	// Theoretical minimum (doesn't account for misses).
	HitsToKill int `json:"hits_to_kill"`

	// ActualHits is the expected hits accounting for misses.
	// Higher than HitsToKill due to miss rate.
	ActualHits float64 `json:"actual_hits"`

	// EffectiveDamage is the average damage per hit.
	// Accounts for critical hits and variance.
	EffectiveDamage float64 `json:"effective_damage"`

	// ===== Survival Metrics =====

	// SurvivalRate is the probability of surviving the fight (0.0-1.0).
	// 0.90 = 90% chance to survive.
	// Accounts for damage taken and HP.
	SurvivalRate float64 `json:"survival_rate"`

	// TimeUntilDeath is the expected time until player death (seconds).
	// Based on monster attack speed and damage.
	TimeUntilDeath float64 `json:"time_until_death"`

	// HitsToTakeDeath is the number of hits the player can survive.
	// MaxHP / average monster damage.
	HitsToTakeDeath int `json:"hits_to_take_death"`

	// ExpectedHitsTaken is the expected hits taken during the fight.
	// Based on fight duration and monster hit rate.
	ExpectedHitsTaken float64 `json:"expected_hits_taken"`

	// ===== Overall Success Rate =====

	// SuccessRate is the combined metric of kill speed and survival (0.0-1.0).
	// Factors in both killing efficiency and safety.
	// Higher is better. 0.80+ is excellent.
	SuccessRate float64 `json:"success_rate"`
}

// DamageRange represents a damage distribution with min, max, and average values.
//
// Used for both player and monster damage calculations.
type DamageRange struct {
	// Min is the minimum damage (lowest roll).
	Min int `json:"min"`

	// Max is the maximum damage (highest roll).
	Max int `json:"max"`

	// Average is the expected average damage.
	// Typically (Min + Max) / 2, but may account for variance.
	Average float64 `json:"average"`
}

// SuitableMonster represents a monster suitable for farming.
//
// Includes matchup analysis and efficiency metrics.
// Used by FindSuitableMonsters method.
type SuitableMonster struct {
	// Monster contains complete monster information.
	Monster MonsterInfo `json:"monster"`

	// Matchup contains the combat analysis results.
	Matchup MatchupResult `json:"matchup"`

	// Efficiency is the farming efficiency metric.
	// Calculated as: (BaseExp / TimeToKill) × SuccessRate
	// Higher values indicate better farming efficiency.
	Efficiency float64 `json:"efficiency"`

	// ExpPerSecond is the base experience per second.
	// Calculated as: BaseExp / TimeToKill
	// Does not account for success rate.
	ExpPerSecond float64 `json:"exp_per_second"`
}

// =============================================================================
// Search Query Types
// =============================================================================

// MonsterSearchQuery defines search criteria for finding monsters.
//
// All filters use AND logic (all must match).
// Unspecified filters are ignored (zero values).
//
// Example:
//
//	query := ragnarokSDK.MonsterSearchQuery{
//		MinLevel: 10,
//		MaxLevel: 30,
//		Elements: []string{"Fire"},
//		SortBy:   "base_exp",
//		Limit:    20,
//	}
type MonsterSearchQuery struct {
	// ===== Name Filtering =====

	// NameContains filters by name substring (case-insensitive).
	// Example: "por" matches "Poring", "Poporing"
	NameContains string `json:"name_contains,omitempty"`

	// ===== Level Filtering =====

	// MinLevel is the minimum monster level (inclusive).
	// 0 = no minimum.
	MinLevel int `json:"min_level,omitempty"`

	// MaxLevel is the maximum monster level (inclusive).
	// 0 = no maximum.
	MaxLevel int `json:"max_level,omitempty"`

	// ===== Property Filtering =====

	// Elements is the list of element types to match (OR logic).
	// Example: []string{"Fire", "Water"}
	// Empty = all elements.
	Elements []string `json:"elements,omitempty"`

	// Races is the list of race types to match (OR logic).
	// Example: []string{"Demon", "Undead"}
	// Empty = all races.
	Races []string `json:"races,omitempty"`

	// Sizes is the list of size types to match (OR logic).
	// Example: []string{"Small", "Medium"}
	// Empty = all sizes.
	Sizes []string `json:"sizes,omitempty"`

	// ===== Experience Filtering =====

	// MinBaseExp is the minimum base experience (inclusive).
	// 0 = no minimum.
	MinBaseExp int `json:"min_base_exp,omitempty"`

	// MaxBaseExp is the maximum base experience (inclusive).
	// 0 = no maximum.
	MaxBaseExp int `json:"max_base_exp,omitempty"`

	// ===== Behavior Filtering =====

	// IsAggressive filters by aggressive behavior.
	// nil = ignore, true = only aggressive, false = only passive
	IsAggressive *bool `json:"is_aggressive,omitempty"`

	// CanAssist filters by assist behavior.
	// nil = ignore, true = only monsters that assist, false = only non-assist
	CanAssist *bool `json:"can_assist,omitempty"`

	// IsBoss filters by boss status.
	// nil = ignore, true = only bosses, false = only non-bosses
	IsBoss *bool `json:"is_boss,omitempty"`

	// IsPlant filters by plant type.
	// nil = ignore, true = only plants, false = only non-plants
	IsPlant *bool `json:"is_plant,omitempty"`

	// ===== Spawn Location Filtering =====

	// MinSpawnCount is the minimum total spawn count across all maps (inclusive).
	// 0 = no minimum.
	// Useful for finding common monsters with many spawns.
	MinSpawnCount int `json:"min_spawn_count,omitempty"`

	// MinMapCount is the minimum number of unique maps where the monster spawns (inclusive).
	// 0 = no minimum.
	// Useful for finding widely available monsters.
	MinMapCount int `json:"min_map_count,omitempty"`

	// SpawnMap filters to monsters that spawn on a specific map.
	// Empty = no map filtering.
	// Example: "prt_fild08"
	SpawnMap string `json:"spawn_map,omitempty"`

	// ===== Pagination =====

	// Limit is the maximum number of results (0 = no limit).
	// Recommended: Set to reasonable value (e.g., 50) to avoid performance issues.
	Limit int `json:"limit,omitempty"`

	// Offset is the number of results to skip (0-based).
	// Use with Limit for pagination.
	// Example: Offset=20, Limit=10 returns results 21-30.
	Offset int `json:"offset,omitempty"`

	// ===== Sorting =====

	// SortBy specifies the sort field.
	// Valid values: "level", "hp", "base_exp", "job_exp", "name"
	// Empty = default order (by ID).
	SortBy string `json:"sort_by,omitempty"`

	// SortOrder specifies the sort direction.
	// Valid values: "asc" (ascending), "desc" (descending)
	// Default: "asc"
	SortOrder string `json:"sort_order,omitempty"`
}

// ItemSearchQuery defines search criteria for finding items.
//
// All filters use AND logic (all must match).
// Unspecified filters are ignored (zero values).
type ItemSearchQuery struct {
	// ===== Name Filtering =====

	// NameContains filters by name substring (case-insensitive).
	// Example: "knife" matches "Knife", "Combat Knife"
	NameContains string `json:"name_contains,omitempty"`

	// ===== Type Filtering =====

	// Type filters by item type (exact match).
	// Valid values: "Weapon", "Armor", "Card", "Consumable", "Etc", "Ammo"
	Type string `json:"type,omitempty"`

	// SubType filters by item sub-type (exact match).
	// Examples: "Dagger", "Sword", "Headgear", "Armor"
	SubType string `json:"sub_type,omitempty"`

	// ===== Stat Filtering =====

	// MinAttack is the minimum attack value (inclusive).
	MinAttack int `json:"min_attack,omitempty"`

	// MaxAttack is the maximum attack value (inclusive).
	MaxAttack int `json:"max_attack,omitempty"`

	// MinDefense is the minimum defense value (inclusive).
	MinDefense int `json:"min_defense,omitempty"`

	// MaxDefense is the maximum defense value (inclusive).
	MaxDefense int `json:"max_defense,omitempty"`

	// MinMATK is the minimum magic attack value (inclusive).
	MinMATK int `json:"min_matk,omitempty"`

	// MaxMATK is the maximum magic attack value (inclusive).
	MaxMATK int `json:"max_matk,omitempty"`

	// MaxWeight is the maximum weight (inclusive).
	MaxWeight int `json:"max_weight,omitempty"`

	// ===== Level Filtering =====

	// MaxRequiredLevel is the maximum equip level requirement.
	// Filters to items the character can equip.
	MaxRequiredLevel int `json:"max_required_level,omitempty"`

	// ===== Job Filtering =====

	// Jobs filters by job restrictions (OR logic).
	// Item must allow at least one of the specified jobs.
	// Example: []string{"Swordman", "Knight"}
	Jobs []string `json:"jobs,omitempty"`

	// ===== Property Filtering =====

	// MinSlots is the minimum number of card slots.
	MinSlots int `json:"min_slots,omitempty"`

	// MustBeRefineable filters to only refineable items.
	MustBeRefineable bool `json:"must_be_refineable,omitempty"`

	// MustBeTradeable filters to only tradeable items.
	MustBeTradeable bool `json:"must_be_tradeable,omitempty"`

	// ===== Pagination =====

	// Limit is the maximum number of results (0 = unlimited).
	Limit int `json:"limit,omitempty"`

	// Offset is the number of results to skip (for pagination).
	Offset int `json:"offset,omitempty"`

	// ===== Sorting =====

	// SortBy specifies the sort field.
	// Valid values: "attack", "defense", "matk", "weight", "required_level", "name"
	SortBy string `json:"sort_by,omitempty"`

	// SortOrder specifies the sort direction.
	// Valid values: "asc", "desc"
	SortOrder string `json:"sort_order,omitempty"`
}

// MonsterDropSource represents a monster that drops a specific item (legacy - simple format).
//
// Deprecated: Use MonsterDropInfo for more complete information.
// This type is kept for backward compatibility.
type MonsterDropSource struct {
	// MonsterID is the monster's ID.
	MonsterID int `json:"monster_id"`

	// MonsterName is the monster's display name.
	MonsterName string `json:"monster_name"`

	// DropRate is the drop rate as a decimal (0.0-1.0).
	DropRate float64 `json:"drop_rate"`

	// ItemName is the item's display name.
	ItemName string `json:"item_name"`
}

// SuitabilityCriteria specifies filtering for suitable monsters.
//
// Default values are applied if fields are zero.
// All numeric values are validated before use.
//
// Example:
//
//	criteria := ragnarokSDK.SuitabilityCriteria{
//		MinSuccessRate: 0.80,
//		MaxTimeToKill:  20.0,
//		MaxResults:     10,
//		SortBy:         "efficiency",
//	}
type SuitabilityCriteria struct {
	// ===== Success Filtering =====

	// MinSuccessRate is the minimum success rate (0.0-1.0).
	// 0.70 = 70% success rate minimum.
	// Default: 0.70
	MinSuccessRate float64 `json:"min_success_rate,omitempty"`

	// MaxTimeToKill is the maximum time to kill (seconds).
	// Filters out slow kills.
	// Default: 60.0 seconds
	MaxTimeToKill float64 `json:"max_time_to_kill,omitempty"`

	// ===== Level Filtering =====

	// LevelMin is the minimum monster level.
	// Default: character level - 5
	LevelMin int `json:"level_min,omitempty"`

	// LevelMax is the maximum monster level.
	// Default: character level + 5
	LevelMax int `json:"level_max,omitempty"`

	// ===== Result Limiting =====

	// MaxResults is the maximum number of results.
	// Default: 10, Maximum: 50
	MaxResults int `json:"max_results,omitempty"`

	// ===== Sorting =====

	// SortBy specifies the sort field.
	// Valid values: "efficiency", "exp", "success_rate", "time_to_kill"
	// Default: "efficiency"
	SortBy string `json:"sort_by,omitempty"`
}

// =============================================================================
// NPC Types
// =============================================================================

// NPCInfo represents an NPC (Non-Player Character) from the game world.
//
// NPCs are loaded from rAthena script files and include merchants, quest givers,
// kafras, and other interactive characters. Warp NPCs are excluded.
//
// All fields are JSON-serializable for easy data exchange.
//
// Example JSON:
//
//	{
//	  "unique_name": "prontera_152_326",
//	  "name": "Kafra Employee",
//	  "map": "prontera",
//	  "x": 152,
//	  "y": 326,
//	  "category": "kafras",
//	  "type": "script"
//	}
type NPCInfo struct {
	// ===== Identification =====

	// UniqueName is a combination of map + coordinates ensuring uniqueness.
	// Format: "map_name_x_y" (e.g., "prontera_152_326")
	UniqueName string `json:"unique_name"`

	// Name is the display name of the NPC as shown in-game.
	// Example: "Kafra Employee", "Guild Dealer"
	Name string `json:"name"`

	// ===== Location =====

	// Map is the map name where the NPC is located.
	// Example: "prontera", "geffen", "aldebaran"
	Map string `json:"map"`

	// X is the X coordinate on the map (1-based).
	X int `json:"x"`

	// Y is the Y coordinate on the map (1-based).
	Y int `json:"y"`

	// Direction is the facing direction (0-7).
	// 0=North, 1=NW, 2=West, 3=SW, 4=South, 5=SE, 6=East, 7=NE
	Direction int `json:"direction"`

	// ===== Appearance and Type =====

	// SpriteID is the sprite/job ID used for the NPC's appearance.
	// Can be numeric (e.g., "113") or constant name (e.g., "4_F_KAFRA1")
	SpriteID string `json:"sprite_id"`

	// Type indicates the NPC type based on script keyword.
	// Common values: "script", "shop", "cashshop"
	Type string `json:"type"`

	// Category is inferred from the directory structure.
	// Examples: "merchants", "kafras", "cities", "quests"
	Category string `json:"category"`

	// ===== Source Information =====

	// ScriptFile is the relative path to the source script file.
	// Example: "npc/kafras/kafras.txt"
	ScriptFile string `json:"script_file"`
}

// SpawnInfo represents a monster spawn location and configuration.
//
// This data comes from NPC mob spawn scripts (*.txt files in npc/mobs/ directories).
// Each spawn entry defines where a monster appears, how many spawn, and respawn timing.
//
// Example spawn line from prontera.txt:
//
//	prt_fild08,0,0	monster	Poring	1002,20,5000
//
// This spawns 20 Porings anywhere on prt_fild08 with 5 second respawn time.
//
// JSON Example:
//
//	{
//	  "monster_id": 1002,
//	  "monster_name": "Poring",
//	  "map": "prt_fild08",
//	  "x": 0,
//	  "y": 0,
//	  "width": 0,
//	  "height": 0,
//	  "amount": 20,
//	  "respawn_time": 5000,
//	  "respawn_variance": 0
//	}
type SpawnInfo struct {
	// ===== Monster Identification =====

	// MonsterID is the mob ID from mob_db.yml.
	// Example: 1002 (Poring), 1053 (Thief Bug Female)
	MonsterID int `json:"monster_id"`

	// MonsterName is the display name of the monster.
	// Example: "Poring", "Thief Bug Female"
	MonsterName string `json:"monster_name"`

	// ===== Location =====

	// Map is the map name where the monster spawns.
	// Example: "prt_fild08", "gef_dun00", "prontera"
	Map string `json:"map"`

	// X is the X coordinate on the map.
	// If 0, the monster can spawn anywhere on the map (within Width/Height if specified).
	X int `json:"x"`

	// Y is the Y coordinate on the map.
	// If 0, the monster can spawn anywhere on the map (within Width/Height if specified).
	Y int `json:"y"`

	// Width defines the spawn area width centered on X.
	// If 0 and X is 0, spawns anywhere on the map.
	// Example: Width=10 means spawns within X±10 cells.
	Width int `json:"width"`

	// Height defines the spawn area height centered on Y.
	// If 0 and Y is 0, spawns anywhere on the map.
	// Example: Height=10 means spawns within Y±10 cells.
	Height int `json:"height"`

	// ===== Spawn Configuration =====

	// Amount is the number of monsters that spawn at this location.
	// Example: 20 (20 Porings spawn on the map)
	Amount int `json:"amount"`

	// RespawnTime is the base respawn delay in milliseconds.
	// Example: 5000 (5 seconds), 1800000 (30 minutes for MVPs)
	RespawnTime int `json:"respawn_time"`

	// RespawnVariance is the random variance in respawn time (milliseconds).
	// Actual respawn = RespawnTime ± (0 to RespawnVariance).
	// Example: RespawnVariance=1000 means ±1 second randomness.
	RespawnVariance int `json:"respawn_variance"`

	// ===== Source Information =====

	// SourceFile is the script file this spawn entry came from.
	// Example: "npc/re/mobs/fields/prontera.txt"
	SourceFile string `json:"source_file"`
}

// MapSpawnSummary summarizes all monster spawns on a specific map.
//
// This aggregates spawn data to show which monsters appear on a map
// and how many of each spawn.
//
// JSON Example:
//
//	{
//	  "map": "prt_fild08",
//	  "monsters": [
//	    {
//	      "monster_id": 1002,
//	      "monster_name": "Poring",
//	      "total_count": 27,
//	      "spawn_locations": 3
//	    }
//	  ]
//	}
type MapSpawnSummary struct {
	// Map is the map name.
	// Example: "prt_fild08", "gef_dun00"
	Map string `json:"map"`

	// Monsters is a list of all monsters that spawn on this map.
	Monsters []MonsterSpawnSummary `json:"monsters"`
}

// MonsterSpawnSummary summarizes a monster's presence on a map.
type MonsterSpawnSummary struct {
	// MonsterID is the mob ID.
	MonsterID int `json:"monster_id"`

	// MonsterName is the display name.
	MonsterName string `json:"monster_name"`

	// TotalCount is the total number of this monster on the map
	// (sum of Amount across all spawn points).
	TotalCount int `json:"total_count"`

	// SpawnLocations is the number of distinct spawn points.
	// Example: 1 = spawns in one location, 3 = three spawn points
	SpawnLocations int `json:"spawn_locations"`
}

// MonsterLocationInfo provides all spawn locations for a specific monster.
//
// Used when displaying where to find a monster.
//
// JSON Example:
//
//	{
//	  "monster_id": 1002,
//	  "monster_name": "Poring",
//	  "maps": ["prt_fild08", "prt_fild01", "prt_fild06"],
//	  "spawns": [...]
//	}
type MonsterLocationInfo struct {
	// MonsterID is the mob ID.
	MonsterID int `json:"monster_id"`

	// MonsterName is the display name.
	MonsterName string `json:"monster_name"`

	// Maps is a list of all map names where this monster spawns.
	// Sorted alphabetically for consistent display.
	Maps []string `json:"maps"`

	// Spawns is the complete list of spawn entries for this monster.
	Spawns []SpawnInfo `json:"spawns"`
}
