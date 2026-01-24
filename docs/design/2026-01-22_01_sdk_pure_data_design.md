# IRO Calculator SDK - Pure Data API
## Factual Combat Analysis Without Recommendations

**Goal:** Provide pure factual data about monsters and combat matchups. No recommendations, no opinions - just math and game data. Let the LLM do the reasoning.

---

## Design Philosophy

### ✅ What This SDK Does
- Calculates success rate, time to kill, damage numbers
- Provides monster data (element, race, size, aggro, assist)
- Analyzes 1v1, 1v2, 1v3 scenarios
- Returns pure facts and statistics

### ❌ What This SDK Does NOT Do
- Make recommendations ("you should hunt X")
- Provide opinions ("this is easy/hard")
- Filter or rank monsters
- Make strategic decisions

**The LLM decides strategy. The SDK provides data.**

---

## SDK Architecture

```
┌─────────────────────────────────────────┐
│         Bot Cognitive System            │
│    (LLM makes strategic decisions)      │
└──────────────┬──────────────────────────┘
               │
               │ Query for facts
               │
┌──────────────▼──────────────────────────┐
│       pkg/ragnarokSDK (SDK)             │
│                                          │
│  Pure Data Methods:                     │
│  • GetMonster(id/name)                  │
│  • GetMonstersDropping(item)            │
│  • CalculateMatchup(monster, stats)     │
│  • CalculateMultiMonster(count, ...)    │
│                                          │
│  Returns: Facts only, no opinions       │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│   internal/combat/calc                  │
│   • Database (rAthena)                  │
│   • Calculator (formulas)               │
└─────────────────────────────────────────┘
```

---

## SDK API

### Core Interface

```go
package ragnarokSDK

// SDK provides factual combat analysis
type SDK struct {
    db   *Database
    calc *Calculator
}

// NewSDK creates a new SDK instance
func NewSDK(config Config) (*SDK, error)

// Config for initialization
type Config struct {
    RathenaDBPath string // Path to ~/personal/rathena/db
    Mode          string // "re" or "pre-re"
    CacheEnabled  bool
}

// === Monster Information (Lookup & Search) ===

// GetMonster retrieves complete monster data by ID or name
func (sdk *SDK) GetMonster(identifier string) (*MonsterInfo, error)

// GetMonsters retrieves multiple monsters at once
func (sdk *SDK) GetMonsters(identifiers []string) ([]*MonsterInfo, error)

// SearchMonsters searches monsters with filters
func (sdk *SDK) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error)

// GetMonstersDropping finds all monsters that drop an item
func (sdk *SDK) GetMonstersDropping(itemName string) ([]*DropSource, error)

// GetMonstersOnMap returns monsters that spawn on a map
func (sdk *SDK) GetMonstersOnMap(mapName string) ([]*MonsterInfo, error)

// === Item Information (Lookup & Search) ===

// GetItem retrieves complete item data by ID or name
func (sdk *SDK) GetItem(identifier string) (*ItemInfo, error)

// GetItems retrieves multiple items at once
func (sdk *SDK) GetItems(identifiers []string) ([]*ItemInfo, error)

// SearchItems searches items with filters
func (sdk *SDK) SearchItems(query ItemSearchQuery) ([]*ItemInfo, error)

// === Map Information ===

// GetMap retrieves map information
func (sdk *SDK) GetMap(mapName string) (*MapInfo, error)

// ListAllMaps returns all available maps
func (sdk *SDK) ListAllMaps() ([]string, error)

// === Combat Calculations ===

// CalculateMatchup analyzes combat between character and monster
func (sdk *SDK) CalculateMatchup(req MatchupRequest) (*MatchupResult, error)

// CalculateMultiMonster analyzes fighting multiple monsters
func (sdk *SDK) CalculateMultiMonster(req MultiMonsterRequest) (*MultiMonsterResult, error)

// CalculateBatch analyzes multiple matchups efficiently
func (sdk *SDK) CalculateBatch(monsters []string, character CharacterState) ([]*MatchupResult, error)
```

---

## Data Structures

### Monster Information (Pure Data)

```go
// MonsterInfo contains all factual data about a monster
type MonsterInfo struct {
    // Basic Identity
    ID           int    `json:"id"`
    AegisName    string `json:"aegis_name"`  // Internal name
    Name         string `json:"name"`        // Display name
    Level        int    `json:"level"`
    
    // Stats
    HP           int    `json:"hp"`
    SP           int    `json:"sp"`
    ATK          int    `json:"atk"`
    ATK2         int    `json:"atk2"`        // Max attack (or MATK in RE)
    DEF          int    `json:"def"`
    MDEF         int    `json:"mdef"`
    STR          int    `json:"str"`
    AGI          int    `json:"agi"`
    VIT          int    `json:"vit"`
    INT          int    `json:"int"`
    DEX          int    `json:"dex"`
    LUK          int    `json:"luk"`
    
    // Properties
    Element      string `json:"element"`      // e.g., "Fire", "Water", "Neutral"
    ElementLevel int    `json:"element_level"` // 1-4
    Race         string `json:"race"`         // e.g., "Demi-Human", "Brute", "Fish"
    Size         string `json:"size"`         // "Small", "Medium", "Large"
    
    // Behavior
    IsAggressive bool   `json:"is_aggressive"` // Will it attack on sight?
    CanAssist    bool   `json:"can_assist"`    // Will it help nearby allies?
    IsBoss       bool   `json:"is_boss"`
    IsPlant      bool   `json:"is_plant"`      // Immobile
    
    // Movement
    WalkSpeed    int    `json:"walk_speed"`
    AttackRange  int    `json:"attack_range"`  // Cells
    ChaseRange   int    `json:"chase_range"`   // Cells
    
    // Rewards
    BaseExp      int    `json:"base_exp"`
    JobExp       int    `json:"job_exp"`
    
    // Drops
    Drops        []ItemDrop `json:"drops,omitempty"`
    
    // Spawn Locations
    SpawnMaps    []string `json:"spawn_maps,omitempty"`
}

// ItemDrop represents a drop entry
type ItemDrop struct {
    ItemID   int     `json:"item_id"`
    ItemName string  `json:"item_name"`
    Rate     float64 `json:"rate"`     // 0.0 to 1.0 (0% to 100%)
    Amount   int     `json:"amount"`   // Quantity
}

// DropSource represents a monster that drops an item
type DropSource struct {
    MonsterID    int     `json:"monster_id"`
    MonsterName  string  `json:"monster_name"`
    MonsterLevel int     `json:"monster_level"`
    DropRate     float64 `json:"drop_rate"`
    DropAmount   int     `json:"drop_amount"`
}

// === Search Queries ===

// MonsterSearchQuery specifies search criteria for monsters
type MonsterSearchQuery struct {
    // Text search
    NameContains string `json:"name_contains,omitempty"` // Partial name match
    
    // Level range
    MinLevel     int    `json:"min_level,omitempty"`
    MaxLevel     int    `json:"max_level,omitempty"`
    
    // Properties
    Element      string `json:"element,omitempty"`       // e.g., "Fire", "Water"
    Race         string `json:"race,omitempty"`          // e.g., "Brute", "Fish"
    Size         string `json:"size,omitempty"`          // "Small", "Medium", "Large"
    
    // Behavior filters
    IsAggressive *bool  `json:"is_aggressive,omitempty"` // Pointer to allow null
    CanAssist    *bool  `json:"can_assist,omitempty"`
    IsBoss       *bool  `json:"is_boss,omitempty"`
    
    // Map filter
    SpawnsOnMap  string `json:"spawns_on_map,omitempty"`
    
    // Pagination
    Limit        int    `json:"limit,omitempty"`         // Max results (0 = no limit)
    Offset       int    `json:"offset,omitempty"`        // Skip N results
}

// ItemSearchQuery specifies search criteria for items
type ItemSearchQuery struct {
    // Text search
    NameContains string `json:"name_contains,omitempty"` // Partial name match
    
    // Item properties
    Type         string `json:"type,omitempty"`          // "Weapon", "Armor", "Usable", "Etc"
    SubType      string `json:"sub_type,omitempty"`      // "1hSword", "Bow", etc.
    
    // Equipment filters (for Type=Weapon or Armor)
    MinLevel     int    `json:"min_level,omitempty"`     // Equip level
    MaxLevel     int    `json:"max_level,omitempty"`
    
    Slots        int    `json:"slots,omitempty"`         // Number of card slots
    
    // Job restriction
    UsableBy     string `json:"usable_by,omitempty"`     // Job class name
    
    // Drop source filter
    DroppedBy    string `json:"dropped_by,omitempty"`    // Monster name
    
    // Pagination
    Limit        int    `json:"limit,omitempty"`
    Offset       int    `json:"offset,omitempty"`
}

// === Item Data ===

// ItemInfo contains complete item data
type ItemInfo struct {
    // Basic Identity
    ID          int    `json:"id"`
    AegisName   string `json:"aegis_name"`
    Name        string `json:"name"`
    
    // Type
    Type        string `json:"type"`         // "Weapon", "Armor", "Usable", "Etc"
    SubType     string `json:"sub_type"`     // "1hSword", "Bow", "Healing", etc.
    
    // Stats (for equipment)
    Attack      int    `json:"attack,omitempty"`
    MagicAttack int    `json:"magic_attack,omitempty"`
    Defense     int    `json:"defense,omitempty"`
    Weight      int    `json:"weight"`
    Slots       int    `json:"slots,omitempty"`
    
    // Requirements (for equipment)
    EquipLevel  int    `json:"equip_level,omitempty"`
    Jobs        []string `json:"jobs,omitempty"`         // Allowed job classes
    Gender      string `json:"gender,omitempty"`         // "Male", "Female", "Both"
    
    // Location (for equipment)
    Location    string `json:"location,omitempty"`       // "Right_Hand", "Armor", etc.
    
    // Script (bonus effects)
    Script      string `json:"script,omitempty"`
    
    // Drop sources
    DroppedBy   []DropSource `json:"dropped_by,omitempty"`
    
    // Economy
    BuyPrice    int    `json:"buy_price,omitempty"`
    SellPrice   int    `json:"sell_price,omitempty"`
}

// === Map Data ===

// MapInfo contains map information
type MapInfo struct {
    Name         string   `json:"name"`
    DisplayName  string   `json:"display_name,omitempty"`
    Type         string   `json:"type"`          // "Field", "Dungeon", "Town", "Guild"
    Monsters     []string `json:"monsters"`      // Monster names that spawn here
    MonsterCount int      `json:"monster_count"` // Total unique monster types
}
```

### Combat Analysis (Pure Calculations)

```go
// MatchupRequest specifies what to calculate
type MatchupRequest struct {
    // Monster to analyze (ID or name)
    MonsterID   int    `json:"monster_id,omitempty"`
    MonsterName string `json:"monster_name,omitempty"`
    
    // Character state
    Character CharacterState `json:"character"`
}

// CharacterState represents character for calculations
type CharacterState struct {
    // Basic
    BaseLevel int    `json:"base_level"`
    JobLevel  int    `json:"job_level"`
    JobClass  string `json:"job_class"`
    
    // Base Stats
    STR int `json:"str"`
    AGI int `json:"agi"`
    VIT int `json:"vit"`
    INT int `json:"int"`
    DEX int `json:"dex"`
    LUK int `json:"luk"`
    
    // Current State
    CurrentHP int `json:"current_hp"`
    MaxHP     int `json:"max_hp"`
    CurrentSP int `json:"current_sp"`
    MaxSP     int `json:"max_sp"`
    
    // Equipment (item IDs or names)
    Weapon      string   `json:"weapon,omitempty"`
    OffHand     string   `json:"off_hand,omitempty"`
    Armor       string   `json:"armor,omitempty"`
    Garment     string   `json:"garment,omitempty"`
    Shoes       string   `json:"shoes,omitempty"`
    Accessory1  string   `json:"accessory1,omitempty"`
    Accessory2  string   `json:"accessory2,omitempty"`
    HeadTop     string   `json:"head_top,omitempty"`
    HeadMid     string   `json:"head_mid,omitempty"`
    HeadLow     string   `json:"head_low,omitempty"`
    
    // Cards (if separate from equipment)
    Cards       []string `json:"cards,omitempty"`
    
    // Active Buffs
    Buffs       []string `json:"buffs,omitempty"`
}

// MatchupResult contains calculated combat data
type MatchupResult struct {
    // Monster Info (for reference)
    MonsterID    int    `json:"monster_id"`
    MonsterName  string `json:"monster_name"`
    MonsterLevel int    `json:"monster_level"`
    
    // === YOUR OFFENSE ===
    PlayerDamage DamageStats `json:"player_damage"`
    
    // Time Calculations
    TimeToKill   float64 `json:"time_to_kill"`    // Seconds to kill monster
    HitsToKill   int     `json:"hits_to_kill"`    // Number of hits needed
    
    // === MONSTER OFFENSE ===
    MonsterDamage DamageStats `json:"monster_damage"`
    
    // Survival Calculations
    TimeToDeath  float64 `json:"time_to_death"`   // Seconds until you die
    HitsToDeath  int     `json:"hits_to_death"`   // Hits you can take
    
    // === SUCCESS RATE ===
    SuccessRate  float64 `json:"success_rate"`    // 0.0 to 1.0 (probability of winning)
    
    // === ACCURACY ===
    HitRate      float64 `json:"hit_rate"`        // 0.0 to 1.0 (chance to hit monster)
    FleeRate     float64 `json:"flee_rate"`       // 0.0 to 1.0 (chance to dodge monster)
    CritRate     float64 `json:"crit_rate"`       // 0.0 to 1.0 (critical hit chance)
    
    // === RESOURCE COSTS ===
    EstimatedPotionUse PotionEstimate `json:"estimated_potion_use"`
    
    // === EFFICIENCY ===
    BaseExpPerSecond float64 `json:"base_exp_per_second"`
    JobExpPerSecond  float64 `json:"job_exp_per_second"`
    
    // === CALCULATED STATS (for reference) ===
    CalculatedStats CombatStats `json:"calculated_stats"`
}

// DamageStats contains damage calculations
type DamageStats struct {
    Min     int     `json:"min"`
    Max     int     `json:"max"`
    Average float64 `json:"average"`
    
    // Damage per second
    DPS     float64 `json:"dps"`
    
    // On critical hit
    CritMin int     `json:"crit_min,omitempty"`
    CritMax int     `json:"crit_max,omitempty"`
}

// PotionEstimate estimates resource usage
type PotionEstimate struct {
    TotalDamageTaken int     `json:"total_damage_taken"`
    WhitePotions     float64 `json:"white_potions"`  // Red Potion (45 HP)
    OrangeePotions   float64 `json:"orange_potions"` // Orange Potion (105 HP)
    YellowPotions    float64 `json:"yellow_potions"` // Yellow Potion (175 HP)
}

// CombatStats shows calculated combat stats
type CombatStats struct {
    ATK      int     `json:"atk"`
    MATK     int     `json:"matk"`
    HIT      int     `json:"hit"`
    FLEE     int     `json:"flee"`
    CRIT     int     `json:"crit"`
    DEF      int     `json:"def"`
    MDEF     int     `json:"mdef"`
    ASPD     float64 `json:"aspd"`
    AttackDelay float64 `json:"attack_delay"` // Seconds between attacks
}
```

### Multi-Monster Analysis

```go
// MultiMonsterRequest analyzes fighting multiple monsters
type MultiMonsterRequest struct {
    MonsterName string         `json:"monster_name"`
    Count       int            `json:"count"`        // 1, 2, or 3
    Character   CharacterState `json:"character"`
}

// MultiMonsterResult contains multi-combat data
type MultiMonsterResult struct {
    MonsterName  string  `json:"monster_name"`
    MonsterCount int     `json:"monster_count"`
    
    // Combined Stats
    TotalHP            int     `json:"total_hp"`
    CombinedDPS        float64 `json:"combined_dps"`  // Their total DPS
    
    // Your Performance
    PlayerDamage       DamageStats `json:"player_damage"`
    TimeToKillAll      float64 `json:"time_to_kill_all"`
    TimeToDeath        float64 `json:"time_to_death"`
    
    // Success Rate
    SuccessRate        float64 `json:"success_rate"`
    
    // Per-Monster Breakdown
    SingleMonster      *MatchupResult `json:"single_monster"`  // 1v1 reference
    
    // Resource Usage
    EstimatedPotionUse PotionEstimate `json:"estimated_potion_use"`
}
```

---

## Usage Examples

### Example 1: Monster Lookup (No Combat)

```go
// Just get monster data
monster, err := sdk.GetMonster("Kukre")

fmt.Printf(`
Monster: %s (Level %d)
HP: %d
Element: %s Level %d
Race: %s
Size: %s
Aggressive: %v
Can Assist: %v
Attack Range: %d cells
Base Exp: %d
Job Exp: %d

Drops:
`, monster.Name, monster.Level, monster.HP,
   monster.Element, monster.ElementLevel,
   monster.Race, monster.Size,
   monster.IsAggressive, monster.CanAssist,
   monster.AttackRange,
   monster.BaseExp, monster.JobExp)

for _, drop := range monster.Drops {
    fmt.Printf("  - %s: %.2f%% (x%d)\n", 
        drop.ItemName, drop.Rate*100, drop.Amount)
}
```

**Output:**
```
Monster: Kukre (Level 5)
HP: 85
Element: Water Level 1
Race: Fish
Size: Small
Aggressive: false
Can Assist: true
Attack Range: 1 cells
Base Exp: 105
Job Exp: 70

Drops:
  - Tentacle: 70.00% (x1)
  - Scallop: 4.50% (x1)
  - Sticky Mucus: 35.00% (x1)
```

---

### Example 2: Combat Calculation (1v1)

```go
// Calculate matchup
result, err := sdk.CalculateMatchup(ragnarokSDK.MatchupRequest{
    MonsterName: "Kukre",
    Character: ragnarokSDK.CharacterState{
        BaseLevel: 25,
        JobLevel:  15,
        JobClass:  "Swordman",
        STR: 35, AGI: 20, VIT: 30, INT: 1, DEX: 25, LUK: 1,
        CurrentHP: 1200,
        MaxHP:     1500,
        Weapon:    "Bastard Sword",
        Armor:     "Chain Mail",
    },
})

fmt.Printf(`
=== Combat Analysis: You vs %s ===

YOUR OFFENSE:
  Damage per hit: %d-%d (avg: %.1f)
  DPS: %.1f
  Hits to kill: %d
  Time to kill: %.1f seconds
  Hit rate: %.1f%%
  Crit rate: %.1f%%

MONSTER OFFENSE:
  Damage per hit: %d-%d (avg: %.1f)
  DPS: %.1f
  Hits to kill you: %d
  Time to kill you: %.1f seconds
  Your flee rate: %.1f%%

SUCCESS RATE: %.1f%%

RESOURCES:
  Estimated damage taken: %d HP
  Estimated potions: %.1f white / %.1f orange

EFFICIENCY:
  Base Exp/sec: %.1f
  Job Exp/sec: %.1f

CALCULATED STATS:
  Your ATK: %d
  Your HIT: %d
  Your DEF: %d
  Your FLEE: %d
  Attack delay: %.2fs
`,
    result.MonsterName,
    result.PlayerDamage.Min, result.PlayerDamage.Max, result.PlayerDamage.Average,
    result.PlayerDamage.DPS,
    result.HitsToKill,
    result.TimeToKill,
    result.HitRate*100,
    result.CritRate*100,
    result.MonsterDamage.Min, result.MonsterDamage.Max, result.MonsterDamage.Average,
    result.MonsterDamage.DPS,
    result.HitsToDeath,
    result.TimeToDeath,
    result.FleeRate*100,
    result.SuccessRate*100,
    result.EstimatedPotionUse.TotalDamageTaken,
    result.EstimatedPotionUse.WhitePotions,
    result.EstimatedPotionUse.OrangeePotions,
    result.BaseExpPerSecond,
    result.JobExpPerSecond,
    result.CalculatedStats.ATK,
    result.CalculatedStats.HIT,
    result.CalculatedStats.DEF,
    result.CalculatedStats.FLEE,
    result.CalculatedStats.AttackDelay,
)
```

**Output:**
```
=== Combat Analysis: You vs Kukre ===

YOUR OFFENSE:
  Damage per hit: 45-65 (avg: 55.0)
  DPS: 27.5
  Hits to kill: 2
  Time to kill: 3.1 seconds
  Hit rate: 98.5%
  Crit rate: 5.2%

MONSTER OFFENSE:
  Damage per hit: 1-8 (avg: 4.5)
  DPS: 1.5
  Hits to kill you: 267
  Time to kill you: 800.0 seconds
  Your flee rate: 75.3%

SUCCESS RATE: 99.8%

RESOURCES:
  Estimated damage taken: 14 HP
  Estimated potions: 0.3 white / 0.1 orange

EFFICIENCY:
  Base Exp/sec: 33.9
  Job Exp/sec: 22.6

CALCULATED STATS:
  Your ATK: 185
  Your HIT: 85
  Your DEF: 45
  Your FLEE: 55
  Attack delay: 2.00s
```

---

### Example 3: Multi-Monster Analysis

```go
// Calculate fighting 3 Kukres at once
result, err := sdk.CalculateMultiMonster(ragnarokSDK.MultiMonsterRequest{
    MonsterName: "Kukre",
    Count:       3,
    Character:   myChar,
})

fmt.Printf(`
=== Multi-Monster: You vs %dx %s ===

COMBINED ENEMY STATS:
  Total HP: %d
  Combined DPS: %.1f
  Time to kill all: %.1f seconds
  Time until death: %.1f seconds

YOUR PERFORMANCE:
  Damage per hit: %d-%d (avg: %.1f)
  Success rate: %.1f%%

RESOURCES:
  Total damage taken: %d HP
  Estimated potions: %.1f orange / %.1f yellow

REFERENCE (1v1):
  Single monster TTK: %.1f seconds
  Single monster success: %.1f%%
`,
    result.MonsterCount, result.MonsterName,
    result.TotalHP,
    result.CombinedDPS,
    result.TimeToKillAll,
    result.TimeToDeath,
    result.PlayerDamage.Min, result.PlayerDamage.Max, result.PlayerDamage.Average,
    result.SuccessRate*100,
    result.EstimatedPotionUse.TotalDamageTaken,
    result.EstimatedPotionUse.OrangeePotions,
    result.EstimatedPotionUse.YellowPotions,
    result.SingleMonster.TimeToKill,
    result.SingleMonster.SuccessRate*100,
)
```

---

### Example 4: Batch Analysis for Item Hunt

```go
// Bot wants Scallop - find all monsters that drop it
dropSources, _ := sdk.GetMonstersDropping("Scallop")

// Get character state
myChar := getMyCharacterState()

// Analyze all in batch
var monsterNames []string
for _, source := range dropSources {
    monsterNames = append(monsterNames, source.MonsterName)
}

results, _ := sdk.CalculateBatch(monsterNames, myChar)

// Print pure data for LLM
fmt.Println("Monsters that drop Scallop:")
fmt.Println()

for i, result := range results {
    source := dropSources[i]
    
    fmt.Printf("Monster: %s (Level %d)\n", result.MonsterName, result.MonsterLevel)
    fmt.Printf("  Drop rate: %.2f%%\n", source.DropRate*100)
    fmt.Printf("  Success rate: %.1f%%\n", result.SuccessRate*100)
    fmt.Printf("  Time to kill: %.1f seconds\n", result.TimeToKill)
    fmt.Printf("  Damage dealt: %d-%d\n", result.PlayerDamage.Min, result.PlayerDamage.Max)
    fmt.Printf("  Damage taken: %d-%d\n", result.MonsterDamage.Min, result.MonsterDamage.Max)
    fmt.Printf("  Exp/second: %.1f\n", result.BaseExpPerSecond)
    fmt.Println()
}
```

**Output (Pure Data):**
```
Monsters that drop Scallop:

Monster: Kukre (Level 5)
  Drop rate: 4.50%
  Success rate: 99.8%
  Time to kill: 3.1 seconds
  Damage dealt: 45-65
  Damage taken: 1-8
  Exp/second: 33.9

Monster: Marina (Level 21)
  Drop rate: 5.00%
  Success rate: 78.5%
  Time to kill: 15.2 seconds
  Damage dealt: 35-50
  Damage taken: 25-40
  Exp/second: 12.4

Monster: Plankton (Level 1)
  Drop rate: 3.00%
  Success rate: 100.0%
  Time to kill: 1.8 seconds
  Damage dealt: 60-80
  Damage taken: 1-2
  Exp/second: 8.3
```

Now LLM decides based on facts only.

---

### Example 5: Map Analysis (Pure Data)

```go
// Get all monsters on a map
monsters, _ := sdk.GetMonstersOnMap("prt_fild07")

// Get monster info only (no combat calc)
for _, monster := range monsters {
    fmt.Printf("%s (Lv %d) - %s/%s/%s - Aggro:%v Assist:%v\n",
        monster.Name,
        monster.Level,
        monster.Element,
        monster.Race,
        monster.Size,
        monster.IsAggressive,
        monster.CanAssist,
    )
}

// Now calculate combat for specific ones
myChar := getMyCharacterState()
result, _ := sdk.CalculateMatchup(ragnarokSDK.MatchupRequest{
    MonsterName: "Poring",
    Character:   myChar,
})
```

---

## LLM Integration Pattern

```go
// Build pure factual context for LLM
func buildLLMContext(sdk *ragnarokSDK.SDK, itemGoal string, myChar ragnarokSDK.CharacterState) string {
    // Get monsters that drop item
    dropSources, _ := sdk.GetMonstersDropping(itemGoal)
    
    // Get full monster info
    var monsters []*ragnarokSDK.MonsterInfo
    for _, source := range dropSources {
        monster, _ := sdk.GetMonster(source.MonsterName)
        monsters = append(monsters, monster)
    }
    
    // Calculate combat for each
    results, _ := sdk.CalculateBatch(getMonsterNames(monsters), myChar)
    
    // Build pure data context
    context := fmt.Sprintf(`GOAL: Obtain "%s"

MY CHARACTER:
Level: %d %s
HP: %d/%d (%.0f%%)
Stats: STR %d, AGI %d, VIT %d, INT %d, DEX %d, LUK %d
Equipment: %s

MONSTERS THAT DROP THIS ITEM:

`, itemGoal, myChar.BaseLevel, myChar.JobClass,
        myChar.CurrentHP, myChar.MaxHP, float64(myChar.CurrentHP)/float64(myChar.MaxHP)*100,
        myChar.STR, myChar.AGI, myChar.VIT, myChar.INT, myChar.DEX, myChar.LUK,
        myChar.Weapon)
    
    for i, monster := range monsters {
        result := results[i]
        dropRate := getDropRate(dropSources, monster.Name)
        
        context += fmt.Sprintf(`
%s (Level %d)
  Element: %s Lv%d | Race: %s | Size: %s
  HP: %d | ATK: %d-%d | DEF: %d
  Behavior: Aggressive=%v, CanAssist=%v, AttackRange=%d
  
  DROP RATE: %.2f%%
  
  COMBAT ANALYSIS (1v1):
    Success Rate: %.1f%%
    Time to Kill: %.1f seconds
    My Damage: %d-%d (%.1f avg) - %.1f DPS
    Their Damage: %d-%d (%.1f avg) - %.1f DPS
    Hits to Kill Them: %d
    Hits Until I Die: %d
    My Hit Rate: %.1f%% | My Flee Rate: %.1f%%
    Exp Efficiency: %.1f exp/sec
    Estimated Potions: %.1f white, %.1f orange

`,
            monster.Name, monster.Level,
            monster.Element, monster.ElementLevel, monster.Race, monster.Size,
            monster.HP, monster.ATK, monster.ATK2, monster.DEF,
            monster.IsAggressive, monster.CanAssist, monster.AttackRange,
            dropRate*100,
            result.SuccessRate*100,
            result.TimeToKill,
            result.PlayerDamage.Min, result.PlayerDamage.Max, result.PlayerDamage.Average, result.PlayerDamage.DPS,
            result.MonsterDamage.Min, result.MonsterDamage.Max, result.MonsterDamage.Average, result.MonsterDamage.DPS,
            result.HitsToKill,
            result.HitsToDeath,
            result.HitRate*100, result.FleeRate*100,
            result.BaseExpPerSecond,
            result.EstimatedPotionUse.WhitePotions,
            result.EstimatedPotionUse.OrangeePotions,
        )
    }
    
    context += "\nBased on these facts, which monster should I hunt?"
    
    return context
}
```

**LLM receives pure data and makes strategic decision.**

---

## HTTP REST API (Optional)

```
# Monster endpoints
GET  /api/v1/monster/{id_or_name}
GET  /api/v1/monsters?map={map_name}
POST /api/v1/monsters/search
GET  /api/v1/monsters/dropping/{item_name}

# Item endpoints
GET  /api/v1/item/{id_or_name}
POST /api/v1/items/search

# Map endpoints
GET  /api/v1/map/{map_name}
GET  /api/v1/maps

# Combat calculation endpoints
POST /api/v1/matchup/calculate
POST /api/v1/matchup/multi
POST /api/v1/matchup/batch

# Health check
GET  /api/v1/health
```

### Example REST API Calls

```bash
# Search for monsters
curl -X POST http://localhost:8080/api/v1/monsters/search \
  -H "Content-Type: application/json" \
  -d '{
    "element": "Fire",
    "min_level": 10,
    "max_level": 20,
    "is_aggressive": false
  }'

# Search for items
curl -X POST http://localhost:8080/api/v1/items/search \
  -H "Content-Type: application/json" \
  -d '{
    "type": "Weapon",
    "sub_type": "1hSword",
    "min_level": 15,
    "slots": 1
  }'

# Get map information
curl http://localhost:8080/api/v1/map/prt_fild08

# Calculate matchup
curl -X POST http://localhost:8080/api/v1/matchup/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "monster_name": "Kukre",
    "character": {
      "base_level": 25,
      "job_class": "Swordman",
      "str": 35, "agi": 20, "vit": 30,
      "weapon": "Bastard Sword"
    }
  }'
```

---

## Implementation Phases

### Phase 1: Database & Lookup (Week 1-2)
- [ ] Load rAthena YAML (mob_db, item_db)
- [ ] Parse drops data and spawn locations
- [ ] Implement `GetMonster()`, `GetItem()`
- [ ] Implement `GetMonstersDropping()`
- [ ] Monster behavior flags (aggro, assist)
- [ ] Map data structure

### Phase 2: Search & Filtering (Week 2-3)
- [ ] Implement `SearchMonsters()` with all filters
- [ ] Implement `SearchItems()` with all filters
- [ ] Map lookups (`GetMap()`, `ListAllMaps()`)
- [ ] Pagination support
- [ ] Index optimization for searches

### Phase 3: Combat Calculator (Week 3-4)
- [ ] Damage calculation formulas (element, race, size)
- [ ] Hit rate, flee rate, critical rate
- [ ] Time to kill / time to death
- [ ] Success rate algorithm

### Phase 4: Multi-Monster & Batch (Week 4-5)
- [ ] Multi-monster DPS calculations
- [ ] Batch processing optimization
- [ ] Potion usage estimation
- [ ] Exp efficiency calculations

### Phase 5: Public SDK (Week 5-6)
- [ ] Clean public API (`pkg/ragnarokSDK`)
- [ ] JSON serialization
- [ ] Error handling
- [ ] Documentation

### Phase 6: Testing & Polish (Week 6-7)
- [ ] Unit tests (formulas, searches)
- [ ] Integration tests
- [ ] (Optional) HTTP REST API
- [ ] Performance optimization

**Total: 6-7 weeks**

---

## Success Criteria

- ✅ Accurate damage calculations (±5% of actual game)
- ✅ Complete monster data (element, race, size, behavior)
- ✅ Multi-monster (1v1, 1v2, 1v3) calculations
- ✅ Clean JSON output (no opinions, just facts)
- ✅ <50ms per matchup calculation
- ✅ <200ms for batch of 10 monsters
- ✅ LLM can parse and reason about output

---

## What the LLM Sees (Pure Facts)

```json
{
  "monster_id": 1005,
  "monster_name": "Kukre",
  "monster_level": 5,
  "player_damage": {
    "min": 45,
    "max": 65,
    "average": 55.0,
    "dps": 27.5
  },
  "monster_damage": {
    "min": 1,
    "max": 8,
    "average": 4.5,
    "dps": 1.5
  },
  "time_to_kill": 3.1,
  "hits_to_kill": 2,
  "time_to_death": 800.0,
  "hits_to_death": 267,
  "success_rate": 0.998,
  "hit_rate": 0.985,
  "flee_rate": 0.753,
  "crit_rate": 0.052,
  "base_exp_per_second": 33.9,
  "job_exp_per_second": 22.6,
  "estimated_potion_use": {
    "total_damage_taken": 14,
    "white_potions": 0.3,
    "orange_potions": 0.1
  }
}
```

**No "recommended: true" or "reasoning: ..." - just math.**

The LLM does the thinking.

---

This design provides pure, factual data. The SDK is a calculator, not an advisor.

---

## Additional Search Examples

### Example 6: Monster Search by Criteria

```go
// Find all Fire element monsters level 10-20
results, _ := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    Element:  "Fire",
    MinLevel: 10,
    MaxLevel: 20,
})

fmt.Printf("Fire monsters (Lv 10-20):\n")
for _, monster := range results {
    fmt.Printf("  %s (Lv %d) - Race: %s, Size: %s\n",
        monster.Name, monster.Level, monster.Race, monster.Size)
}

// Find all aggressive Brute monsters on a specific map
isAggro := true
results, _ = sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    Race:         "Brute",
    IsAggressive: &isAggro,
    SpawnsOnMap:  "moc_fild02",
})

// Search by partial name
results, _ = sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    NameContains: "Orc",  // Finds Orc Warrior, Orc Zombie, High Orc, etc.
})

// Find all boss monsters
isBoss := true
results, _ = sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    IsBoss: &isBoss,
    Limit:  10,  // Top 10 bosses
})
```

---

### Example 7: Item Search and Lookup

```go
// Get specific item
item, _ := sdk.GetItem("Scallop")

fmt.Printf("Item: %s, Type: %s, Weight: %d\n", item.Name, item.Type, item.Weight)
fmt.Println("Dropped by:")
for _, source := range item.DroppedBy {
    fmt.Printf("  - %s (Lv %d): %.2f%%\n",
        source.MonsterName, source.MonsterLevel, source.DropRate*100)
}

// Search for weapons
weapons, _ := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:     "Weapon",
    SubType:  "1hSword",
    MinLevel: 15,
    MaxLevel: 30,
    Slots:    1,
})

// Search items by partial name
potions, _ := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    NameContains: "Potion",
    Type:         "Usable",
})

// Find all items dropped by a specific monster
items, _ := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    DroppedBy: "Poring",
})
```

---

### Example 8: Map Analysis

```go
// Get all monsters on a map
mapInfo, _ := sdk.GetMap("prt_fild08")
fmt.Printf("Map: %s, Type: %s, Monster count: %d\n",
    mapInfo.Name, mapInfo.Type, mapInfo.MonsterCount)

// Get detailed info for all monsters on map
monsters, _ := sdk.GetMonstersOnMap("prt_fild08")

// Group by characteristics
for _, m := range monsters {
    if m.IsAggressive {
        fmt.Printf("  ⚠ %s (Lv %d) - Aggro, Range: %d\n",
            m.Name, m.Level, m.AttackRange)
    } else {
        fmt.Printf("  ✓ %s (Lv %d) - Passive\n", m.Name, m.Level)
    }
}

// List all maps
allMaps, _ := sdk.ListAllMaps()
fmt.Printf("Total maps: %d\n", len(allMaps))
```

---

