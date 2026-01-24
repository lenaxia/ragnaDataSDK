// Package ragnarokSDK provides a public-facing API for Ragnarok Online game data and combat calculations.
//
// The SDK allows querying monsters, items, and performing combat matchup analysis using either
// Renewal (Re:Start) or Pre-Renewal (Classic) formulas. All methods accept a FormulaMode parameter
// to support runtime selection between these two game modes.
//
// Basic usage:
//
//	config := ragnarokSDK.Config{
//		RathenaDBPath: "/path/to/rathena/db",
//	}
//	sdk, err := ragnarokSDK.NewSDK(config)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer sdk.Close()
//
//	// Query a monster in Renewal mode
//	monster, err := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("Monster: %s (Level %d)\n", monster.Name, monster.Level)
package ragnarokSDK

import "time"

// FormulaMode represents the formula calculation mode (Renewal vs Classic)
type FormulaMode string

const (
	// FormulaModeRenewal represents Renewal (Re:Start) formulas
	FormulaModeRenewal FormulaMode = "re"

	// FormulaModeClassic represents Pre-Renewal (Classic) formulas
	FormulaModeClassic FormulaMode = "pre-re"
)

// Config holds SDK initialization configuration
type Config struct {
	// RathenaDBPath is the path to the rAthena database directory containing re/ and pre-re/ subdirectories
	RathenaDBPath string `json:"rathena_db_path"`

	// Mode specifies the formula mode (Renewal or Classic)
	// Default: FormulaModeRenewal
	Mode FormulaMode `json:"mode"`

	// Region specifies the regional formula variant (iro, kro, jro)
	// Default: "iro"
	Region string `json:"region"`

	// Cache configuration for performance optimization
	Cache CacheConfig `json:"cache"`

	// DamageVariance specifies the damage calculation variance (0.0-1.0)
	// Default: 0.05 (±5%)
	DamageVariance float64 `json:"damage_variance,omitempty"`
}

// CacheConfig specifies cache behavior
type CacheConfig struct {
	// Enabled determines if caching is enabled
	Enabled bool `json:"enabled"`

	// MaxSize is the maximum number of cached entries
	// Default: 1000
	MaxSize int `json:"max_size"`

	// DefaultTTL is the default time-to-live for cache entries
	// Default: 5 minutes
	DefaultTTL time.Duration `json:"default_ttl"`
}

// DefaultConfig returns a Config with sensible defaults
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

// MonsterInfo represents complete monster/mob information from the game database.
// All stats are directly from rAthena's mob_db.yml files.
type MonsterInfo struct {
	// Basic identification
	ID        int    `json:"id"`
	AegisName string `json:"aegis_name"`
	Name      string `json:"name"`

	// Level and experience
	Level   int `json:"level"`
	HP      int `json:"hp"`
	SP      int `json:"sp"`
	BaseExp int `json:"base_exp"`
	JobExp  int `json:"job_exp"`
	MvpExp  int `json:"mvp_exp,omitempty"`

	// Combat stats
	ATK             int `json:"atk"`                        // Minimum attack
	ATK2            int `json:"atk2"`                       // Maximum attack
	DEF             int `json:"def"`                        // Physical defense
	MDEF            int `json:"mdef"`                       // Magical defense
	Resistance      int `json:"resistance,omitempty"`       // Renewal physical resistance
	MagicResistance int `json:"magic_resistance,omitempty"` // Renewal magical resistance

	// Base stats
	STR int `json:"str"`
	AGI int `json:"agi"`
	VIT int `json:"vit"`
	INT int `json:"int"`
	DEX int `json:"dex"`
	LUK int `json:"luk"`

	// Ranges
	AttackRange int `json:"attack_range"` // Physical attack range
	SkillRange  int `json:"skill_range"`  // Skill cast range
	ChaseRange  int `json:"chase_range"`  // Aggro/detection range

	// Monster properties
	Size         string          `json:"size"`                  // Small, Medium, or Large
	Race         string          `json:"race"`                  // Monster race (e.g., Brute, Demon)
	RaceGroups   map[string]bool `json:"race_groups,omitempty"` // Additional race classifications
	Element      string          `json:"element"`               // Element type (e.g., Fire, Water)
	ElementLevel int             `json:"element_level"`         // Element level (1-4)
	AI           string          `json:"ai"`                    // AI behavior type
	Class        string          `json:"class,omitempty"`       // Monster class (Normal, Boss, etc.)
	Modes        map[string]bool `json:"modes,omitempty"`       // Behavioral modes

	// Behavior flags (extracted from Modes)
	IsAggressive bool `json:"is_aggressive"` // Monster attacks on sight
	CanAssist    bool `json:"can_assist"`    // Monster helps nearby allies
	IsBoss       bool `json:"is_boss"`       // Boss/MVP monster
	IsPlant      bool `json:"is_plant"`      // Plant-type monster (immobile)

	// Movement and timing
	WalkSpeed    int `json:"walk_speed"`
	AttackDelay  int `json:"attack_delay"`
	AttackMotion int `json:"attack_motion"`
	DamageMotion int `json:"damage_motion"`

	// Drops
	Drops    []ItemDrop `json:"drops,omitempty"`
	MvpDrops []ItemDrop `json:"mvp_drops,omitempty"`
}

// ItemDrop represents an item drop from a monster
type ItemDrop struct {
	ItemID         int     `json:"item_id"`                   // Item ID
	ItemName       string  `json:"item_name"`                 // Item name
	Rate           float64 `json:"rate"`                      // Drop rate (0.0-1.0, where 1.0 = 100%)
	Amount         int     `json:"amount"`                    // Stack size
	StealProtected bool    `json:"steal_protected,omitempty"` // Cannot be stolen
}

// MonsterDrop is an alias for ItemDrop for backward compatibility
type MonsterDrop = ItemDrop

// ItemInfo represents complete item information from the game database.
// All fields are directly from rAthena's item_db*.yml files.
type ItemInfo struct {
	// Basic identification
	ID        int    `json:"id"`
	AegisName string `json:"aegis_name"`
	Name      string `json:"name"`
	Type      string `json:"type"`               // Item type (e.g., Weapon, Armor, Consumable)
	SubType   string `json:"sub_type,omitempty"` // Sub-type (e.g., Sword, Helm)

	// Economy
	Buy    int `json:"buy,omitempty"`    // Buy price in Zeny
	Sell   int `json:"sell,omitempty"`   // Sell price in Zeny
	Weight int `json:"weight,omitempty"` // Weight in units

	// Combat stats
	ATK   int `json:"atk,omitempty"`   // Physical attack power
	MATK  int `json:"matk,omitempty"`  // Magical attack power
	DEF   int `json:"def,omitempty"`   // Defense value
	Range int `json:"range,omitempty"` // Attack range

	// Equipment properties
	Slots         int             `json:"slots,omitempty"`
	Jobs          map[string]bool `json:"jobs,omitempty"`            // Job restrictions
	Classes       map[string]bool `json:"classes,omitempty"`         // Class restrictions
	Gender        string          `json:"gender,omitempty"`          // Gender restriction
	Locations     map[string]bool `json:"locations,omitempty"`       // Equip slot locations
	WeaponLevel   int             `json:"weapon_level,omitempty"`    // Weapon level (1-4)
	EquipLevelMin int             `json:"equip_level_min,omitempty"` // Minimum equip level
	EquipLevelMax int             `json:"equip_level_max,omitempty"` // Maximum equip level
	Refineable    bool            `json:"refineable,omitempty"`      // Can be refined

	// Scripts (item effects)
	Script        string `json:"script,omitempty"`
	EquipScript   string `json:"equip_script,omitempty"`
	UnequipScript string `json:"unequip_script,omitempty"`
}

// CharacterInput represents character configuration for combat calculations.
// All fields are required unless marked omitempty.
type CharacterInput struct {
	// Levels
	BaseLevel int    `json:"base_level"` // Character base level (1-99/175)
	JobLevel  int    `json:"job_level"`  // Character job level (1-50/70)
	JobClass  string `json:"job_class"`  // Job class name (e.g., "Swordman", "Knight")

	// Base stats (must be >= 1)
	STR int `json:"str"` // Strength
	AGI int `json:"agi"` // Agility
	VIT int `json:"vit"` // Vitality
	INT int `json:"int"` // Intelligence
	DEX int `json:"dex"` // Dexterity
	LUK int `json:"luk"` // Luck

	// Health
	MaxHP int `json:"max_hp"` // Maximum HP for survival calculations

	// Equipment
	Equipment EquipmentInput `json:"equipment,omitempty"`
}

// EquipmentInput represents equipped items for combat calculations
type EquipmentInput struct {
	Weapon     *ItemInput `json:"weapon,omitempty"`
	Shield     *ItemInput `json:"shield,omitempty"`
	Helm       *ItemInput `json:"helm,omitempty"`
	Armor      *ItemInput `json:"armor,omitempty"`
	Garment    *ItemInput `json:"garment,omitempty"`
	Boots      *ItemInput `json:"boots,omitempty"`
	Accessory1 *ItemInput `json:"accessory1,omitempty"`
	Accessory2 *ItemInput `json:"accessory2,omitempty"`
}

// ItemInput represents an equipped item with refinement
type ItemInput struct {
	ID         int    `json:"id"`                   // Item ID
	Name       string `json:"name,omitempty"`       // Item name (for readability)
	Refinement int    `json:"refinement,omitempty"` // Refinement level (+0 to +10)
}

// MatchupResult represents the complete result of a combat matchup analysis.
// This includes damage calculations, hit rates, time-to-kill, and survival metrics.
type MatchupResult struct {
	// Monster identification
	MonsterID   int    `json:"monster_id"`
	MonsterName string `json:"monster_name"`

	// Damage ranges
	PlayerDamage     DamageRange `json:"player_damage"`      // Normal attack damage
	PlayerCritDamage DamageRange `json:"player_crit_damage"` // Critical attack damage
	MonsterDamage    DamageRange `json:"monster_damage"`     // Monster attack damage

	// Hit and flee rates (0.0 to 1.0)
	PlayerHitRate   float64 `json:"player_hit_rate"`   // Chance to hit monster
	PlayerFleeRate  float64 `json:"player_flee_rate"`  // Chance to dodge monster attacks
	PlayerCritRate  float64 `json:"player_crit_rate"`  // Critical hit rate
	MonsterHitRate  float64 `json:"monster_hit_rate"`  // Monster's chance to hit player
	MonsterFleeRate float64 `json:"monster_flee_rate"` // Monster's chance to dodge

	// Time-to-kill metrics
	TimeToKill      float64 `json:"time_to_kill"`     // Seconds to kill the monster
	HitsToKill      int     `json:"hits_to_kill"`     // Number of hits needed (perfect accuracy)
	ActualHits      float64 `json:"actual_hits"`      // Actual hits accounting for misses
	EffectiveDamage float64 `json:"effective_damage"` // Average damage per hit

	// Survival metrics
	SurvivalRate      float64 `json:"survival_rate"`       // Probability of surviving the fight (0.0-1.0)
	TimeUntilDeath    float64 `json:"time_until_death"`    // Seconds until player death
	HitsToTakeDeath   int     `json:"hits_to_take_death"`  // Hits player can survive
	ExpectedHitsTaken float64 `json:"expected_hits_taken"` // Expected hits taken during fight

	// Overall success rate (0.0 to 1.0)
	SuccessRate float64 `json:"success_rate"` // Combined metric of kill speed and survival
}

// DamageRange represents a damage range with min, max, and average values
type DamageRange struct {
	Min     int     `json:"min"`     // Minimum damage
	Max     int     `json:"max"`     // Maximum damage
	Average float64 `json:"average"` // Average damage
}

// MonsterSearchQuery defines search criteria for finding monsters
type MonsterSearchQuery struct {
	// Name filtering (AC2)
	NameContains string `json:"name_contains,omitempty"` // Partial name match (case-insensitive substring)

	// Level filtering (AC2)
	MinLevel int `json:"min_level,omitempty"` // Minimum monster level (inclusive)
	MaxLevel int `json:"max_level,omitempty"` // Maximum monster level (inclusive)

	// Property filtering (AC2)
	Elements []string `json:"elements,omitempty"` // Element types to match (Fire, Water, Earth, Wind, etc.)
	Races    []string `json:"races,omitempty"`    // Race types to match (Demon, Undead, Dragon, etc.)
	Sizes    []string `json:"sizes,omitempty"`    // Size types to match (Small, Medium, Large)

	// Experience filtering (AC2)
	MinBaseExp int `json:"min_base_exp,omitempty"` // Minimum base experience
	MaxBaseExp int `json:"max_base_exp,omitempty"` // Maximum base experience

	// Behavior filtering (AC2) - nil = ignore, true/false = filter
	IsAggressive *bool `json:"is_aggressive,omitempty"` // Monster attacks on sight
	CanAssist    *bool `json:"can_assist,omitempty"`    // Monster helps nearby allies
	IsBoss       *bool `json:"is_boss,omitempty"`       // Boss/MVP monster
	IsPlant      *bool `json:"is_plant,omitempty"`      // Plant-type monster (immobile)

	// Pagination (AC4)
	Limit  int `json:"limit,omitempty"`  // Maximum results (0 = no limit)
	Offset int `json:"offset,omitempty"` // Skip first N results (default: 0)

	// Sorting (AC5)
	SortBy    string `json:"sort_by,omitempty"`    // Sort field: "level", "hp", "base_exp", "job_exp", "name"
	SortOrder string `json:"sort_order,omitempty"` // Sort order: "asc", "desc" (default: "asc")
}

// ItemSearchQuery defines search criteria for finding items
type ItemSearchQuery struct {
	// Name filtering
	NameContains string `json:"name_contains,omitempty"` // Partial name match (case-insensitive)

	// Type filtering
	Type    string `json:"type,omitempty"`     // Item type (exact match)
	SubType string `json:"sub_type,omitempty"` // Item sub-type (exact match)

	// Stat filtering
	MinAttack  int `json:"min_attack,omitempty"`  // Minimum attack value
	MaxAttack  int `json:"max_attack,omitempty"`  // Maximum attack value
	MinDefense int `json:"min_defense,omitempty"` // Minimum defense value
	MaxDefense int `json:"max_defense,omitempty"` // Maximum defense value
	MinMATK    int `json:"min_matk,omitempty"`    // Minimum magic attack value
	MaxMATK    int `json:"max_matk,omitempty"`    // Maximum magic attack value
	MaxWeight  int `json:"max_weight,omitempty"`  // Maximum weight

	// Level filtering
	MaxRequiredLevel int `json:"max_required_level,omitempty"` // Maximum equip level (character can equip)

	// Job filtering
	Jobs []string `json:"jobs,omitempty"` // Job restrictions to match (OR logic - item must allow at least one)

	// Property filtering
	MinSlots         int  `json:"min_slots,omitempty"`          // Minimum number of slots
	MustBeRefineable bool `json:"must_be_refineable,omitempty"` // Must be refineable
	MustBeTradeable  bool `json:"must_be_tradeable,omitempty"`  // Must be tradeable

	// Pagination
	Limit  int `json:"limit,omitempty"`  // Maximum results (0 = unlimited)
	Offset int `json:"offset,omitempty"` // Skip first N results (for pagination)

	// Sorting
	SortBy    string `json:"sort_by,omitempty"`    // Sort field (attack, defense, weight, required_level, name)
	SortOrder string `json:"sort_order,omitempty"` // Sort order (asc, desc)
}

// MonsterDropSource represents a monster that drops a specific item (legacy - simple format)
type MonsterDropSource struct {
	MonsterID   int     `json:"monster_id"`
	MonsterName string  `json:"monster_name"`
	DropRate    float64 `json:"drop_rate"` // Drop rate as decimal (0.0-1.0)
	ItemName    string  `json:"item_name"`
}

// MonsterDropInfo represents a monster that drops a specific item with complete details (US-6.06)
// This type includes the full MonsterInfo struct for comprehensive drop source information.
type MonsterDropInfo struct {
	Monster    MonsterInfo `json:"monster"`     // Complete monster information
	DropRate   float64     `json:"drop_rate"`   // Drop rate as 0.0-1.0 (where 1.0 = 100%)
	DropAmount int         `json:"drop_amount"` // Stack size dropped
	DropRank   int         `json:"drop_rank"`   // Ranking within monster's drop table (1 = best drop)
}

// SuitabilityCriteria specifies filtering for suitable monsters (US-6.08)
type SuitabilityCriteria struct {
	// Success filtering
	MinSuccessRate float64 `json:"min_success_rate,omitempty"` // Default: 0.70
	MaxTimeToKill  float64 `json:"max_time_to_kill,omitempty"` // Default: 60.0 seconds

	// Level filtering
	LevelMin int `json:"level_min,omitempty"` // Default: char level - 5
	LevelMax int `json:"level_max,omitempty"` // Default: char level + 5

	// Result limiting
	MaxResults int `json:"max_results,omitempty"` // Default: 10

	// Sorting
	SortBy string `json:"sort_by,omitempty"` // "efficiency", "exp", "success_rate", "time_to_kill"
}

// SuitableMonster represents a monster suitable for farming (US-6.08)
type SuitableMonster struct {
	Monster      MonsterInfo   `json:"monster"`
	Matchup      MatchupResult `json:"matchup"`
	Efficiency   float64       `json:"efficiency"`     // (exp/sec) × success_rate
	ExpPerSecond float64       `json:"exp_per_second"` // BaseExp / TimeToKill
}
