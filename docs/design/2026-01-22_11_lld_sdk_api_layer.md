# Low-Level Design: SDK API Layer

**Document:** 2026-01-22_11_lld_sdk_api_layer.md  
**Domain:** SDK API Layer (`pkg/iroanalyzer`)  
**Status:** Design - Authoritative  
**Related:**
- 2026-01-22_01_sdk_pure_data_design.md (HLDS - Authoritative API spec)
- 2026-01-22_07_test_architecture_strategy.md (Test Strategy)
- All other domain LLDs (Database, Calculator, Search, Cache)

---

## Purpose

The SDK API Layer is the **only public-facing interface** of goKoreCalcSDK. It:
1. **Exposes clean, stable API** for external consumers
2. **Coordinates internal domains** (Database, Calculator, Search, Cache)
3. **Enforces pure data philosophy** (no recommendations, only facts)
4. **Provides type-safe** strongly-typed structs (JSON-serializable)
5. **Handles errors gracefully** with context

This is the **contract** between SDK and consumers. Changes here must be backward-compatible.

---

## Architecture

### Package Structure

```
pkg/
└── iroanalyzer/
    ├── sdk.go           # Main SDK struct and initialization
    ├── types.go         # Public data structures
    ├── queries.go       # Search query types
    ├── monster_api.go   # Monster lookup/search methods
    ├── item_api.go      # Item lookup/search methods
    ├── matchup_api.go   # Combat calculation methods
    ├── errors.go        # Public error types
    └── doc.go           # Package documentation
```

### Package Visibility

```go
package iroanalyzer // pkg/iroanalyzer - EXPORTED/PUBLIC
```

**All types in this package are public and stable.**

---

## Core Types

### SDK Struct

```go
// SDK is the main entry point for goKoreCalcSDK
type SDK struct {
    // Internal dependencies (not exported)
    db         *database.Database
    calculator *calculator.Calculator
    cache      *cache.Cache
    
    // Configuration
    config Config
    
    // Thread safety
    initialized bool
}

// Config specifies SDK initialization parameters
type Config struct {
    // Database
    RathenaDBPath string // Path to rAthena database folder
    Mode          string // "re" or "pre-re"
    
    // Regional Formulas
    Region string // "iro", "kro", "jro" (default: "iro")
    
    // Performance
    CacheEnabled bool // Enable result caching
    CacheSize    int  // LRU cache size (default: 1000)
    
    // Calculation Options
    DamageVariance float64 // Damage variance (default: 0.05 = ±5%)
}

// NewSDK creates and initializes the SDK
func NewSDK(config Config) (*SDK, error) {
    if err := validateConfig(config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }
    
    // Set defaults
    if config.Region == "" {
        config.Region = "iro"
    }
    if config.CacheSize == 0 {
        config.CacheSize = 1000
    }
    if config.DamageVariance == 0 {
        config.DamageVariance = 0.05
    }
    
    // Load database
    db, err := database.LoadDatabase(config.RathenaDBPath, config.Mode)
    if err != nil {
        return nil, fmt.Errorf("failed to load database: %w", err)
    }
    
    // Create calculator
    calc, err := calculator.NewCalculator(db, calculator.CalculatorConfig{
        Region:         config.Region,
        Mode:           config.Mode,
        CacheEnabled:   config.CacheEnabled,
        DamageVariance: config.DamageVariance,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create calculator: %w", err)
    }
    
    // Create cache (optional)
    var cacheInst *cache.Cache
    if config.CacheEnabled {
        cacheInst = cache.NewLRUCache(config.CacheSize)
    }
    
    sdk := &SDK{
        db:          db,
        calculator:  calc,
        cache:       cacheInst,
        config:      config,
        initialized: true,
    }
    
    return sdk, nil
}

func validateConfig(config Config) error {
    if config.RathenaDBPath == "" {
        return errors.New("RathenaDBPath cannot be empty")
    }
    
    if config.Mode != "re" && config.Mode != "pre-re" {
        return fmt.Errorf("invalid Mode: %s (must be 're' or 'pre-re')", config.Mode)
    }
    
    validRegions := []string{"iro", "kro", "jro"}
    if config.Region != "" && !contains(validRegions, config.Region) {
        return fmt.Errorf("invalid Region: %s", config.Region)
    }
    
    return nil
}
```

---

## Public Data Types

### Monster Information

```go
// MonsterInfo contains complete monster data
type MonsterInfo struct {
    // Identity
    ID        int    `json:"id"`
    AegisName string `json:"aegis_name"`
    Name      string `json:"name"`
    Level     int    `json:"level"`
    
    // Stats
    HP  int `json:"hp"`
    SP  int `json:"sp"`
    ATK int `json:"atk"`
    ATK2 int `json:"atk2"` // MATK in Renewal
    DEF  int `json:"def"`
    MDEF int `json:"mdef"`
    
    // Base Stats
    STR int `json:"str"`
    AGI int `json:"agi"`
    VIT int `json:"vit"`
    INT int `json:"int"`
    DEX int `json:"dex"`
    LUK int `json:"luk"`
    
    // Properties
    Element      string `json:"element"`
    ElementLevel int    `json:"element_level"`
    Race         string `json:"race"`
    Size         string `json:"size"`
    
    // Behavior
    IsAggressive bool `json:"is_aggressive"`
    CanAssist    bool `json:"can_assist"`
    IsBoss       bool `json:"is_boss"`
    IsPlant      bool `json:"is_plant"`
    
    // Movement
    WalkSpeed    int `json:"walk_speed"`
    AttackRange  int `json:"attack_range"`
    ChaseRange   int `json:"chase_range"`
    
    // Rewards
    BaseExp int `json:"base_exp"`
    JobExp  int `json:"job_exp"`
    
    // Drops (optional)
    Drops []ItemDrop `json:"drops,omitempty"`
}

// ItemDrop represents a drop entry
type ItemDrop struct {
    ItemID   int     `json:"item_id"`
    ItemName string  `json:"item_name"`
    Rate     float64 `json:"rate"`   // 0.0-1.0
    Amount   int     `json:"amount"`
}

// convertMonsterFromDB converts internal monster to public type
func (sdk *SDK) convertMonsterFromDB(m *database.Monster) *MonsterInfo {
    return &MonsterInfo{
        ID:           m.ID,
        AegisName:    m.AegisName,
        Name:         m.Name,
        Level:        m.Level,
        HP:           m.HP,
        SP:           m.SP,
        ATK:          m.Attack,
        ATK2:         m.Attack2,
        DEF:          m.Defense,
        MDEF:         m.MagicDefense,
        STR:          m.Str,
        AGI:          m.Agi,
        VIT:          m.Vit,
        INT:          m.Int,
        DEX:          m.Dex,
        LUK:          m.Luk,
        Element:      m.Element,
        ElementLevel: m.ElementLevel,
        Race:         m.Race,
        Size:         m.Size,
        IsAggressive: m.Modes.Aggressive,
        CanAssist:    m.Modes.Assist,
        IsBoss:       m.Modes.Boss,
        IsPlant:      m.Modes.Plant,
        WalkSpeed:    m.WalkSpeed,
        AttackRange:  m.AttackRange,
        ChaseRange:   m.ChaseRange,
        BaseExp:      m.BaseExp,
        JobExp:       m.JobExp,
        Drops:        sdk.convertDrops(m.Drops),
    }
}
```

### Item Information

```go
// ItemInfo contains complete item data
type ItemInfo struct {
    // Identity
    ID        int    `json:"id"`
    AegisName string `json:"aegis_name"`
    Name      string `json:"name"`
    
    // Type
    Type    string `json:"type"`
    SubType string `json:"sub_type,omitempty"`
    
    // Stats
    Attack       int `json:"attack,omitempty"`
    MagicAttack  int `json:"magic_attack,omitempty"`
    Defense      int `json:"defense,omitempty"`
    Weight       int `json:"weight"`
    Slots        int `json:"slots,omitempty"`
    
    // Requirements
    EquipLevel int      `json:"equip_level,omitempty"`
    Jobs       []string `json:"jobs,omitempty"`
    Gender     string   `json:"gender,omitempty"`
    Location   string   `json:"location,omitempty"`
    
    // Scripts
    Script string `json:"script,omitempty"`
    
    // Economy
    BuyPrice  int `json:"buy_price,omitempty"`
    SellPrice int `json:"sell_price,omitempty"`
}
```

### Character State

```go
// CharacterState represents a character for calculations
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
    
    // Equipment
    Weapon     string `json:"weapon,omitempty"`
    OffHand    string `json:"off_hand,omitempty"`
    Armor      string `json:"armor,omitempty"`
    Garment    string `json:"garment,omitempty"`
    Shoes      string `json:"shoes,omitempty"`
    Accessory1 string `json:"accessory1,omitempty"`
    Accessory2 string `json:"accessory2,omitempty"`
    HeadTop    string `json:"head_top,omitempty"`
    HeadMid    string `json:"head_mid,omitempty"`
    HeadLow    string `json:"head_low,omitempty"`
    
    // Buffs (future)
    Buffs []string `json:"buffs,omitempty"`
}
```

### Matchup Result

```go
// MatchupResult contains complete 1v1 combat analysis
type MatchupResult struct {
    // Monster
    MonsterID    int    `json:"monster_id"`
    MonsterName  string `json:"monster_name"`
    MonsterLevel int    `json:"monster_level"`
    
    // Player Offense
    PlayerDamage DamageStats `json:"player_damage"`
    TimeToKill   float64     `json:"time_to_kill"`    // seconds
    HitsToKill   int         `json:"hits_to_kill"`
    HitRate      float64     `json:"hit_rate"`        // 0.0-1.0
    
    // Monster Offense
    MonsterDamage DamageStats `json:"monster_damage"`
    TimeToDeath   float64     `json:"time_to_death"`   // seconds
    HitsToDeath   int         `json:"hits_to_death"`
    FleeRate      float64     `json:"flee_rate"`       // 0.0-1.0
    
    // Overall
    SuccessRate float64 `json:"success_rate"` // 0.0-1.0
    
    // Resources
    EstimatedDamageTaken int            `json:"estimated_damage_taken"`
    EstimatedPotionUse   PotionEstimate `json:"estimated_potion_use"`
    
    // Efficiency
    BaseExpPerSecond float64 `json:"base_exp_per_second"`
    JobExpPerSecond  float64 `json:"job_exp_per_second"`
    
    // Calculated Stats
    CalculatedStats CombatStats `json:"calculated_stats"`
}

// DamageStats contains damage calculations
type DamageStats struct {
    Min     int     `json:"min"`
    Max     int     `json:"max"`
    Average float64 `json:"average"`
    DPS     float64 `json:"dps"` // Damage per second
    
    // Critical
    CritMin  int     `json:"crit_min,omitempty"`
    CritMax  int     `json:"crit_max,omitempty"`
    CritRate float64 `json:"crit_rate"` // 0.0-1.0
}

// PotionEstimate estimates healing item usage
type PotionEstimate struct {
    TotalDamageTaken int     `json:"total_damage_taken"`
    RedPotions       float64 `json:"red_potions"`    // 45 HP
    OrangePotions    float64 `json:"orange_potions"` // 105 HP
    YellowPotions    float64 `json:"yellow_potions"` // 175 HP
    WhitePotions     float64 `json:"white_potions"`  // 325 HP
}

// CombatStats shows calculated combat stats
type CombatStats struct {
    ATK         int     `json:"atk"`
    MATK        int     `json:"matk"`
    HIT         int     `json:"hit"`
    FLEE        int     `json:"flee"`
    CRIT        int     `json:"crit"`
    DEF         int     `json:"def"`
    MDEF        int     `json:"mdef"`
    ASPD        float64 `json:"aspd"`
    AttackDelay float64 `json:"attack_delay"` // seconds
}
```

---

## API Methods

### Monster Lookup

```go
// GetMonster retrieves complete monster data by ID or name
func (sdk *SDK) GetMonster(identifier string) (*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    monster, err := sdk.db.GetMonster(identifier)
    if err != nil {
        return nil, fmt.Errorf("monster lookup failed: %w", err)
    }
    
    return sdk.convertMonsterFromDB(monster), nil
}

// GetMonsters retrieves multiple monsters at once
func (sdk *SDK) GetMonsters(identifiers []string) ([]*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    results := make([]*MonsterInfo, 0, len(identifiers))
    
    for _, id := range identifiers {
        monster, err := sdk.GetMonster(id)
        if err != nil {
            return nil, err
        }
        results = append(results, monster)
    }
    
    return results, nil
}

// GetMonstersDropping finds all monsters that drop an item
func (sdk *SDK) GetMonstersDropping(itemName string) ([]*DropSource, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    sources, err := sdk.db.GetMonstersDropping(itemName)
    if err != nil {
        return nil, fmt.Errorf("drop lookup failed: %w", err)
    }
    
    // Convert to public type
    results := make([]*DropSource, len(sources))
    for i, src := range sources {
        results[i] = &DropSource{
            MonsterID:    src.MonsterID,
            MonsterName:  src.MonsterName,
            MonsterLevel: src.MonsterLevel,
            DropRate:     src.DropRate,
            DropAmount:   src.DropAmount,
        }
    }
    
    return results, nil
}
```

### Monster Search

```go
// SearchMonsters searches monsters with filters
func (sdk *SDK) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate query
    if err := validateMonsterSearchQuery(&query); err != nil {
        return nil, fmt.Errorf("invalid query: %w", err)
    }
    
    // Convert to internal query type
    internalQuery := convertToInternalMonsterQuery(query)
    
    // Execute search
    results, err := search.SearchMonsters(sdk.db, internalQuery)
    if err != nil {
        return nil, fmt.Errorf("search failed: %w", err)
    }
    
    // Convert results to public type
    publicResults := make([]*MonsterInfo, len(results.Monsters))
    for i, m := range results.Monsters {
        publicResults[i] = sdk.convertMonsterFromDB(m)
    }
    
    return publicResults, nil
}

// MonsterSearchQuery specifies search criteria
type MonsterSearchQuery struct {
    NameContains string `json:"name_contains,omitempty"`
    
    MinLevel int `json:"min_level,omitempty"`
    MaxLevel int `json:"max_level,omitempty"`
    
    Element string `json:"element,omitempty"`
    Race    string `json:"race,omitempty"`
    Size    string `json:"size,omitempty"`
    
    IsAggressive *bool `json:"is_aggressive,omitempty"`
    CanAssist    *bool `json:"can_assist,omitempty"`
    IsBoss       *bool `json:"is_boss,omitempty"`
    
    Limit  int `json:"limit,omitempty"`
    Offset int `json:"offset,omitempty"`
}
```

### Item Lookup & Search

```go
// GetItem retrieves item by ID or name
func (sdk *SDK) GetItem(identifier string) (*ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    item, err := sdk.db.GetItem(identifier)
    if err != nil {
        return nil, fmt.Errorf("item lookup failed: %w", err)
    }
    
    return sdk.convertItemFromDB(item), nil
}

// SearchItems searches items with filters
func (sdk *SDK) SearchItems(query ItemSearchQuery) ([]*ItemInfo, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Similar to SearchMonsters...
    internalQuery := convertToInternalItemQuery(query)
    results, err := search.SearchItems(sdk.db, internalQuery)
    if err != nil {
        return nil, err
    }
    
    publicResults := make([]*ItemInfo, len(results.Items))
    for i, item := range results.Items {
        publicResults[i] = sdk.convertItemFromDB(item)
    }
    
    return publicResults, nil
}

// ItemSearchQuery specifies item search criteria
type ItemSearchQuery struct {
    NameContains string `json:"name_contains,omitempty"`
    Type         string `json:"type,omitempty"`
    SubType      string `json:"sub_type,omitempty"`
    MinAttack    int    `json:"min_attack,omitempty"`
    Slots        *int   `json:"slots,omitempty"`
    UsableByJob  string `json:"usable_by_job,omitempty"`
    Limit        int    `json:"limit,omitempty"`
    Offset       int    `json:"offset,omitempty"`
}
```

### Combat Calculations

```go
// CalculateMatchup analyzes 1v1 combat scenario
func (sdk *SDK) CalculateMatchup(req MatchupRequest) (*MatchupResult, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate request
    if err := validateMatchupRequest(&req); err != nil {
        return nil, fmt.Errorf("invalid request: %w", err)
    }
    
    // Check cache (if enabled)
    if sdk.cache != nil {
        cacheKey := generateMatchupCacheKey(req)
        if cached, found := sdk.cache.Get(cacheKey); found {
            return cached.(*MatchupResult), nil
        }
    }
    
    // Convert to internal request
    internalReq := convertToInternalMatchupRequest(req)
    
    // Calculate
    result, err := sdk.calculator.CalculateMatchup(internalReq)
    if err != nil {
        return nil, fmt.Errorf("calculation failed: %w", err)
    }
    
    // Convert to public result
    publicResult := convertMatchupResult(result)
    
    // Cache result
    if sdk.cache != nil {
        cacheKey := generateMatchupCacheKey(req)
        sdk.cache.Set(cacheKey, publicResult)
    }
    
    return publicResult, nil
}

// MatchupRequest specifies combat scenario
type MatchupRequest struct {
    MonsterID   int             `json:"monster_id,omitempty"`
    MonsterName string          `json:"monster_name,omitempty"`
    Character   CharacterState  `json:"character"`
}

// CalculateMultiMonster analyzes fighting multiple monsters
func (sdk *SDK) CalculateMultiMonster(req MultiMonsterRequest) (*MultiMonsterResult, error) {
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate
    if req.Count < 1 || req.Count > 10 {
        return nil, errors.New("count must be between 1 and 10")
    }
    
    // Convert and calculate
    internalReq := convertToInternalMultiMonsterRequest(req)
    result, err := sdk.calculator.CalculateMultiMonster(internalReq)
    if err != nil {
        return nil, err
    }
    
    return convertMultiMonsterResult(result), nil
}

// MultiMonsterRequest specifies multi-combat scenario
type MultiMonsterRequest struct {
    MonsterName string         `json:"monster_name"`
    Count       int            `json:"count"` // 1-10
    Character   CharacterState `json:"character"`
}
```

### Batch Operations

```go
// CalculateBatch analyzes multiple matchups efficiently
func (sdk *SDK) CalculateBatch(
    monsters []string,
    character CharacterState,
) ([]*MatchupResult, error) {
    
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    results := make([]*MatchupResult, 0, len(monsters))
    
    for _, monsterName := range monsters {
        result, err := sdk.CalculateMatchup(MatchupRequest{
            MonsterName: monsterName,
            Character:   character,
        })
        if err != nil {
            return nil, fmt.Errorf("batch failed on %s: %w", monsterName, err)
        }
        results = append(results, result)
    }
    
    return results, nil
}
```

---

## Error Handling

### Public Errors

```go
// errors.go

var (
    // Initialization errors
    ErrNotInitialized = errors.New("SDK not initialized")
    ErrInvalidConfig  = errors.New("invalid configuration")
    
    // Lookup errors
    ErrMonsterNotFound = errors.New("monster not found")
    ErrItemNotFound    = errors.New("item not found")
    
    // Validation errors
    ErrInvalidQuery   = errors.New("invalid query")
    ErrInvalidRequest = errors.New("invalid request")
)

// SDKError wraps errors with context
type SDKError struct {
    Operation string // "GetMonster", "CalculateMatchup", etc.
    Cause     error
}

func (e *SDKError) Error() string {
    return fmt.Sprintf("%s failed: %v", e.Operation, e.Cause)
}

func (e *SDKError) Unwrap() error {
    return e.Cause
}

// wrapError wraps internal errors for public API
func wrapError(operation string, err error) error {
    return &SDKError{
        Operation: operation,
        Cause:     err,
    }
}
```

---

## Testing Strategy

### Test Coverage Goals
- **API methods:** 90%+
- **Type conversions:** 100%
- **Error handling:** 100%
- **Integration:** End-to-end workflows

### Unit Tests

```go
// sdk_test.go

func TestNewSDK_Success(t *testing.T) {
    sdk, err := NewSDK(Config{
        RathenaDBPath: "../../test/fixtures/re",
        Mode:          "re",
        Region:        "iro",
    })
    
    require.NoError(t, err)
    assert.NotNil(t, sdk)
    assert.True(t, sdk.initialized)
}

func TestNewSDK_InvalidConfig(t *testing.T) {
    _, err := NewSDK(Config{
        RathenaDBPath: "",
        Mode:          "re",
    })
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "RathenaDBPath")
}

func TestSDK_GetMonster_Success(t *testing.T) {
    sdk := setupTestSDK(t)
    
    monster, err := sdk.GetMonster("Poring")
    
    require.NoError(t, err)
    assert.Equal(t, 1002, monster.ID)
    assert.Equal(t, "Poring", monster.Name)
}

func TestSDK_CalculateMatchup_EndToEnd(t *testing.T) {
    sdk := setupTestSDK(t)
    
    char := CharacterState{
        BaseLevel: 25,
        JobClass:  "Swordman",
        STR: 35, AGI: 20, VIT: 30,
        CurrentHP: 1200,
        MaxHP:     1500,
        Weapon:    "Falchion",
    }
    
    result, err := sdk.CalculateMatchup(MatchupRequest{
        MonsterName: "Poring",
        Character:   char,
    })
    
    require.NoError(t, err)
    assert.Greater(t, result.SuccessRate, 0.95)
    assert.Less(t, result.TimeToKill, 5.0)
}
```

---

## JSON Serialization

All public types must be JSON-serializable:

```go
func TestMatchupResult_JSONSerialization(t *testing.T) {
    result := &MatchupResult{
        MonsterName:  "Poring",
        SuccessRate:  0.99,
        TimeToKill:   3.5,
        PlayerDamage: DamageStats{Min: 45, Max: 65, Average: 55},
    }
    
    // Marshal
    jsonData, err := json.Marshal(result)
    require.NoError(t, err)
    
    // Unmarshal
    var decoded MatchupResult
    err = json.Unmarshal(jsonData, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, result.MonsterName, decoded.MonsterName)
    assert.Equal(t, result.SuccessRate, decoded.SuccessRate)
}
```

---

## Alignment with HLDS

### HLDS Requirements Met
✅ Clean public API (pkg/iroanalyzer)  
✅ All methods from HLDS spec implemented  
✅ Type-safe structs (no map[string]interface{})  
✅ JSON-serializable types  
✅ Pure data output (no recommendations)  
✅ Error handling with context  
✅ Thread-safe (read-only after init)  
✅ Caching support (optional)  
✅ Regional formula support (via Config.Region)  

### HLDS Deviations
None. Fully implements HLDS API specification.

---

## Summary

The SDK API Layer provides:
- **Clean public interface** separating internal implementation
- **Type-safe operations** with strongly-typed structs
- **JSON-serializable** for REST API wrapping
- **Pure data output** (no opinions)
- **Comprehensive error handling** with context
- **Performance optimization** via optional caching
- **Regional formula support** (iRO, kRO, jRO)
- **90%+ test coverage** with end-to-end scenarios

**Status:** Ready for implementation.
