# IRO Calculator Integration Design
## High-Level Design for goKore Bot Manager Integration

**Goal:** Enable goKore bots to perform real-time combat analysis and decision-making using rAthena database calculations to determine if they can safely engage monsters.

---

## Table of Contents
1. [Architecture Overview](#architecture-overview)
2. [Module Structure](#module-structure)
3. [Integration Points](#integration-points)
4. [API Design](#api-design)
5. [Data Flow](#data-flow)
6. [Usage Examples](#usage-examples)
7. [Implementation Phases](#implementation-phases)

---

## Architecture Overview

### High-Level Component Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                         goKore Bot Manager                       │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                    SharedResources                         │  │
│  │  ┌─────────────────┐  ┌──────────────────────────────┐   │  │
│  │  │ GlobalActorMgr  │  │  IRO Calculator Module       │   │  │
│  │  │  - Monsters     │  │  - Database Loader           │   │  │
│  │  │  - Players      │  │  - Damage Calculator         │   │  │
│  │  │  - NPCs         │  │  - Combat Analyzer           │   │  │
│  │  └─────────────────┘  │  - Stat Calculator           │   │  │
│  │                       └──────────────────────────────┘   │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │ BotInstance  │  │ BotInstance  │  │ BotInstance  │          │
│  │   - AIQueue  │  │   - AIQueue  │  │   - AIQueue  │          │
│  │   - TargetSel│  │   - TargetSel│  │   - TargetSel│          │
│  │   - AutoAtk  │  │   - AutoAtk  │  │   - AutoAtk  │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└─────────────────────────────────────────────────────────────────┘
           │                    │                    │
           └────────────────────┴────────────────────┘
                              │
                    ┌─────────▼──────────┐
                    │   rAthena DB       │
                    │  ~/rathena/db/re   │
                    │  - item_db.yml     │
                    │  - mob_db.yml      │
                    │  - skill_db.yml    │
                    │  - attr_fix.yml    │
                    │  - size_fix.yml    │
                    └────────────────────┘
```

---

## Module Structure

### Package: `internal/combat/calc`

```
goKore/
├── internal/
│   ├── combat/
│   │   ├── calc/                    # NEW MODULE
│   │   │   ├── calculator.go        # Main calculator interface
│   │   │   ├── database.go          # Database loader
│   │   │   ├── damage.go            # Damage calculation
│   │   │   ├── analyzer.go          # Combat analysis
│   │   │   ├── formulas.go          # RO formulas (ATK, MATK, etc.)
│   │   │   ├── bonus_parser.go      # rAthena script parser
│   │   │   ├── stats.go             # Character stat calculations
│   │   │   ├── types.go             # Data structures
│   │   │   └── cache.go             # Calculation caching
│   │   ├── posture.go               # Existing
│   │   └── damage_tracker.go        # Existing
│   └── ...
```

---

## Integration Points

### 1. **SharedResources Extension**

**File:** `internal/bot/shared_resources.go`

```go
// SharedResources contains resources shared across all bot instances
type SharedResources struct {
    HookDispatcher     *hook.Dispatcher
    GlobalActorManager *actor.GlobalManager
    CombatCalculator   *calc.Calculator  // NEW: Shared calculator
}

func NewSharedResources(dispatcher *hook.Dispatcher) *SharedResources {
    resources := &SharedResources{
        HookDispatcher:     dispatcher,
        GlobalActorManager: actor.NewGlobalManager(),
    }
    
    // Initialize combat calculator with rAthena database
    calculator, err := calc.NewCalculator(&calc.Config{
        RathenaDBPath: os.ExpandEnv("$HOME/personal/rathena/db"),
        Mode:          "re", // or "pre-re"
        EnableCache:   true,
    })
    if err != nil {
        log.Error("Failed to initialize combat calculator", "error", err)
    } else {
        resources.CombatCalculator = calculator
    }
    
    return resources
}
```

### 2. **BotInstance Access**

**File:** `internal/bot/instance.go`

```go
type BotInstance struct {
    // ... existing fields ...
    
    // Combat Analysis (access to shared calculator)
    CombatAnalyzer *calc.Analyzer
}

func NewBotInstance(id string, cfg config.Config, sharedResources *SharedResources) (*BotInstance, error) {
    // ... existing initialization ...
    
    // Create combat analyzer for this bot
    if sharedResources.CombatCalculator != nil {
        bot.CombatAnalyzer = calc.NewAnalyzer(
            sharedResources.CombatCalculator,
            bot.ActorView,
            bot.CharacterStats,
        )
    }
    
    return bot, nil
}
```

### 3. **Target Selection Integration**

**File:** `internal/bot/ai/target_selector.go` (or create if doesn't exist)

```go
type TargetSelector struct {
    botView          *actor.BotView
    combatAnalyzer   *calc.Analyzer  // NEW
    // ... other fields ...
}

// SelectTarget finds the best target considering combat viability
func (ts *TargetSelector) SelectTarget(ctx context.Context) (actor.Actor, error) {
    monsters := ts.botView.GetNearbyMonsters(15.0) // 15 cell radius
    
    var bestTarget actor.Actor
    var bestScore float64
    
    for _, monster := range monsters {
        // Check if we can safely engage this monster
        analysis := ts.combatAnalyzer.CanEngageMonster(monster)
        
        if !analysis.CanEngage {
            continue // Skip monsters we can't handle
        }
        
        // Score based on distance, HP, and win probability
        score := ts.scoreTarget(monster, analysis)
        
        if score > bestScore {
            bestScore = score
            bestTarget = monster
        }
    }
    
    return bestTarget, nil
}
```

### 4. **AutoAttack Behavior Enhancement**

**File:** `internal/bot/ai/behaviors/auto_attack.go`

```go
// OnAITick is called every game loop tick
func (aab *AutoAttackBehavior) OnAITick(ctx context.Context) error {
    // ... existing checks ...
    
    // Get current or new target
    target := aab.findOrSelectTarget(ctx)
    if target == nil {
        return nil
    }
    
    // NEW: Analyze if we should continue fighting
    if aab.botView.CombatAnalyzer != nil {
        analysis := aab.botView.CombatAnalyzer.CanEngageMonster(target)
        
        if !analysis.CanEngage {
            aab.ClearTarget()
            // Consider retreat if in danger
            if analysis.Reason == calc.ReasonHealthTooLow {
                aab.Retreat()
            }
            return nil
        }
    }
    
    // Continue with attack logic...
}
```

---

## API Design

### Core Calculator API

```go
package calc

// Calculator is the main entry point for combat calculations
type Calculator struct {
    db    *Database
    cache *Cache
    mode  string // "re" or "pre-re"
}

// NewCalculator creates a new calculator instance
func NewCalculator(cfg *Config) (*Calculator, error)

// Database provides access to rAthena data
type Database struct {
    Items     map[int]*Item
    Monsters  map[int]*Monster
    Skills    map[int]*Skill
    Elements  *ElementTable
    SizeFix   *SizeFixTable
}

// LoadDatabase loads rAthena YAML files
func LoadDatabase(path string, mode string) (*Database, error)

// CalculateDamage computes damage for an attack
func (c *Calculator) CalculateDamage(params *DamageParams) *DamageResult

// CalculateStats computes character stats with equipment
func (c *Calculator) CalculateStats(char *CharacterState) *StatsResult

// GetMonsterData retrieves monster data by ID or name
func (c *Calculator) GetMonsterData(identifier interface{}) (*Monster, error)

// GetItemData retrieves item data by ID or name
func (c *Calculator) GetItemData(identifier interface{}) (*Item, error)
```

### Combat Analysis API

```go
// Analyzer provides high-level combat analysis
type Analyzer struct {
    calc          *Calculator
    actorView     *actor.BotView
    characterStats *stats.CharacterStats
}

// NewAnalyzer creates a combat analyzer for a bot
func NewAnalyzer(calc *Calculator, view *actor.BotView, stats *stats.CharacterStats) *Analyzer

// CanEngageMonster analyzes if bot can safely fight a monster
func (a *Analyzer) CanEngageMonster(target actor.Actor) *EngagementAnalysis

// EstimateTimeToKill estimates how long it will take to kill a monster
func (a *Analyzer) EstimateTimeToKill(target actor.Actor) time.Duration

// EstimateSurvivability calculates how long bot can survive against monster
func (a *Analyzer) EstimateSurvivability(target actor.Actor) time.Duration

// GetThreatLevel returns threat level (0.0 = safe, 1.0 = deadly)
func (a *Analyzer) GetThreatLevel(target actor.Actor) float64
```

### Data Structures

```go
// EngagementAnalysis contains analysis of whether to fight a monster
type EngagementAnalysis struct {
    CanEngage        bool
    Reason           string
    WinProbability   float64      // 0.0 to 1.0
    TimeToKill       time.Duration
    SurvivalTime     time.Duration
    DamagePerHit     DamageRange
    DamageTaken      DamageRange
    HPPercent        float64      // Bot's current HP%
    RequiredHP       int          // Recommended HP to engage
    ExpectedProfit   int          // EXP gain vs potion cost
}

// DamageParams contains all parameters for damage calculation
type DamageParams struct {
    Attacker   *CharacterState
    Defender   *MonsterState
    Skill      *Skill       // nil for basic attack
    Element    Element      // Weapon element
    RangeType  RangeType    // Melee, Ranged, Magic
}

// DamageResult contains damage calculation results
type DamageResult struct {
    MinDamage    int
    MaxDamage    int
    AvgDamage    float64
    CritChance   float64
    CritDamage   int
    HitChance    float64
}

// CharacterState represents a character's combat state
type CharacterState struct {
    // Base stats
    BaseLevel    int
    JobLevel     int
    JobClass     string
    Stats        Stats   // STR, AGI, VIT, INT, DEX, LUK
    
    // Combat stats (from CharacterStats)
    ATK          int
    MATK         int
    HIT          int
    FLEE         int
    CritRate     float64
    ASPD         float64
    
    // Current state
    CurrentHP    int
    MaxHP        int
    CurrentSP    int
    MaxSP        int
    
    // Equipment (item IDs)
    Weapon       int
    OffHand      int
    Armor        int
    Headgear     []int  // Top, Mid, Low
    Accessories  []int
    Cards        []int
    
    // Buffs/Skills
    ActiveBuffs  []Buff
    ActiveSkills []Skill
}

// MonsterState represents a monster's state
type MonsterState struct {
    ID           int
    Name         string
    Level        int
    HP           int
    ATK          int
    DEF          int
    MDEF         int
    Element      Element
    ElementLevel int
    Race         Race
    Size         Size
    IsBoss       bool
    
    // Current state
    CurrentHP    int
    Position     position.Position
    Statuses     []Status
}

// Stats represents character base stats
type Stats struct {
    STR int
    AGI int
    VIT int
    INT int
    DEX int
    LUK int
}
```

---

## Data Flow

### Flow Diagram: Target Selection with Combat Analysis

```
┌─────────────┐
│ Auto-Attack │
│  Behavior   │
└──────┬──────┘
       │
       ▼
┌─────────────────────┐
│  Get Nearby         │
│  Monsters           │
│  (ActorView)        │
└──────┬──────────────┘
       │
       ▼
┌─────────────────────┐      ┌──────────────────┐
│  For Each Monster:  │─────▶│ CombatAnalyzer   │
│  Analyze Viability  │      │ .CanEngageMonster│
└──────┬──────────────┘      └────────┬─────────┘
       │                              │
       │                              ▼
       │                     ┌─────────────────┐
       │                     │  Calculator     │
       │                     │  .Calculate     │
       │                     │   - GetMonster  │
       │                     │   - GetItems    │
       │                     │   - CalcDamage  │
       │                     │   - CalcDefense │
       │                     └────────┬────────┘
       │                              │
       │                              ▼
       │                     ┌─────────────────┐
       │                     │  rAthena DB     │
       │                     │  - mob_db.yml   │
       │                     │  - item_db.yml  │
       │                     │  - size_fix.yml │
       │                     │  - attr_fix.yml │
       │                     └─────────────────┘
       │
       ▼
┌─────────────────────┐
│  Filter & Score     │
│  Valid Targets      │
└──────┬──────────────┘
       │
       ▼
┌─────────────────────┐
│  Select Best Target │
│  Based on Score     │
└──────┬──────────────┘
       │
       ▼
┌─────────────────────┐
│  Attack Target      │
└─────────────────────┘
```

---

## Usage Examples

### Example 1: Basic Target Selection

```go
// In auto_attack.go
func (aab *AutoAttackBehavior) findOrSelectTarget(ctx context.Context) actor.Actor {
    // Check current target
    if aab.currentTarget != 0 {
        target := aab.botView.GetActor(aab.currentTarget)
        if target != nil {
            // Re-evaluate if we should continue
            analysis := aab.combatAnalyzer.CanEngageMonster(target)
            if analysis.CanEngage {
                return target
            }
            // Target no longer viable
            aab.ClearTarget()
        }
    }
    
    // Find new target
    return aab.selectBestTarget(ctx)
}

func (aab *AutoAttackBehavior) selectBestTarget(ctx context.Context) actor.Actor {
    monsters := aab.botView.GetNearbyMonsters(15.0)
    
    var bestTarget actor.Actor
    var bestScore float64
    
    for _, monster := range monsters {
        analysis := aab.combatAnalyzer.CanEngageMonster(monster)
        
        if !analysis.CanEngage {
            continue
        }
        
        // Score = profit / time, weighted by safety
        score := (float64(monster.GetMaxHP()) * analysis.WinProbability) / 
                 analysis.TimeToKill.Seconds()
        
        if score > bestScore {
            bestScore = score
            bestTarget = monster
        }
    }
    
    return bestTarget
}
```

### Example 2: Health-Based Decision Making

```go
// In auto_attack.go
func (aab *AutoAttackBehavior) shouldRetreat(target actor.Actor) bool {
    if aab.combatAnalyzer == nil {
        return false
    }
    
    analysis := aab.combatAnalyzer.CanEngageMonster(target)
    
    // Retreat if:
    // 1. Can't engage
    // 2. HP is below required
    // 3. Survival time is too short
    if !analysis.CanEngage {
        return true
    }
    
    if analysis.HPPercent < 0.3 { // Below 30% HP
        return true
    }
    
    if analysis.SurvivalTime < 10*time.Second {
        return true
    }
    
    return false
}
```

### Example 3: Multi-Target Priority

```go
// In target_selector.go
func (ts *TargetSelector) SelectWithPriority(ctx context.Context) (actor.Actor, error) {
    monsters := ts.botView.GetNearbyMonsters(15.0)
    
    type scoredMonster struct {
        actor    actor.Actor
        analysis *calc.EngagementAnalysis
        score    float64
    }
    
    var candidates []scoredMonster
    
    for _, monster := range monsters {
        analysis := ts.combatAnalyzer.CanEngageMonster(monster)
        
        if !analysis.CanEngage {
            continue
        }
        
        // Priority factors:
        // - Win probability (safety)
        // - Kill speed (efficiency)
        // - Distance (convenience)
        distance := ts.botView.GetDistanceTo(monster)
        
        score := analysis.WinProbability * 0.5 +
                 (1.0 / analysis.TimeToKill.Seconds()) * 0.3 +
                 (1.0 / distance) * 0.2
        
        candidates = append(candidates, scoredMonster{
            actor:    monster,
            analysis: analysis,
            score:    score,
        })
    }
    
    // Sort by score
    sort.Slice(candidates, func(i, j int) bool {
        return candidates[i].score > candidates[j].score
    })
    
    if len(candidates) > 0 {
        return candidates[0].actor, nil
    }
    
    return nil, ErrNoViableTarget
}
```

### Example 4: Profit Analysis

```go
// In analyzer.go
func (a *Analyzer) CalculateProfitability(monster actor.Actor) *ProfitAnalysis {
    analysis := a.CanEngageMonster(monster)
    
    if !analysis.CanEngage {
        return &ProfitAnalysis{Profitable: false}
    }
    
    // Get monster data from database
    monsterData, _ := a.calc.GetMonsterData(monster.GetName())
    
    // Estimate costs
    estimatedDamage := analysis.DamageTaken.AvgDamage * 
                       int(analysis.TimeToKill.Seconds() / 2) // Attacks per 2s
    potionCost := a.estimatePotionCost(estimatedDamage)
    
    // Expected gains
    baseExp := monsterData.BaseExp
    jobExp := monsterData.JobExp
    lootValue := a.estimateLootValue(monsterData)
    
    netProfit := lootValue - potionCost
    
    return &ProfitAnalysis{
        Profitable:   netProfit > 0,
        NetProfit:    netProfit,
        BaseExp:      baseExp,
        JobExp:       jobExp,
        TimeToKill:   analysis.TimeToKill,
        ExpPerSecond: float64(baseExp) / analysis.TimeToKill.Seconds(),
    }
}
```

---

## Implementation Phases

### Phase 1: Core Calculator (Week 1-2)
**Goal:** Load rAthena database and perform basic calculations

- [ ] Create `internal/combat/calc` package
- [ ] Implement YAML database loader
  - [ ] Load `mob_db.yml` (monsters)
  - [ ] Load `item_db_equip.yml` (equipment)
  - [ ] Load `attr_fix.yml` (element tables)
  - [ ] Load `size_fix.yml` (size modifiers)
- [ ] Implement basic data structures
  - [ ] `Monster`, `Item`, `Skill`, `Stats`
  - [ ] Element and size tables
- [ ] Implement core formulas
  - [ ] Basic attack damage calculation
  - [ ] Element modifier calculation
  - [ ] Size modifier calculation
- [ ] Unit tests for formulas

### Phase 2: Character State (Week 3)
**Goal:** Calculate character combat stats

- [ ] Implement `CharacterState` builder
  - [ ] Load stats from `CharacterStats`
  - [ ] Apply equipment bonuses
  - [ ] Calculate ATK, MATK, HIT, FLEE
- [ ] Implement basic bonus parsing
  - [ ] Parse simple bonuses: `bonus bStr,5`
  - [ ] Parse race bonuses: `bonus2 bAddRace,RC_Demon,20`
  - [ ] Parse element bonuses
- [ ] Integration with goKore's `CharacterStats`

### Phase 3: Combat Analysis (Week 4)
**Goal:** Implement high-level combat analysis

- [ ] Create `Analyzer` interface
- [ ] Implement `CanEngageMonster()`
  - [ ] Damage calculation (player → monster)
  - [ ] Damage calculation (monster → player)
  - [ ] Time-to-kill estimation
  - [ ] Survivability estimation
- [ ] Implement threat level calculation
- [ ] Add safety thresholds (configurable)

### Phase 4: Integration (Week 5)
**Goal:** Integrate into goKore bot system

- [ ] Add `CombatCalculator` to `SharedResources`
- [ ] Create `CombatAnalyzer` for each bot
- [ ] Integrate with `TargetSelector`
- [ ] Enhance `AutoAttackBehavior`
  - [ ] Pre-engagement checks
  - [ ] Continuous safety monitoring
  - [ ] Retreat logic
- [ ] Configuration options
  - [ ] Safety thresholds
  - [ ] Min HP for engagement
  - [ ] Target priority weights

### Phase 5: Advanced Features (Week 6+)
**Goal:** Add advanced analysis capabilities

- [ ] Caching for performance
- [ ] Skill damage calculations
- [ ] Multi-monster scenarios
- [ ] Party/buff considerations
- [ ] Equipment optimizer (find best gear for monster type)
- [ ] Farming spot analyzer (best maps for level/equipment)

---

## Configuration

### Example Bot Config

```yaml
# config.yaml
bot:
  ai:
    enabled: true
    combat:
      calculator:
        enabled: true
        database_path: "~/personal/rathena/db"
        mode: "re"  # or "pre-re"
        cache_enabled: true
      
      safety:
        min_hp_percent: 40       # Don't engage if below 40% HP
        min_survival_time: 15    # Need at least 15s survivability
        min_win_probability: 0.7 # Need 70% win chance
        
      targeting:
        max_range: 15              # Max target distance
        prefer_weak: true          # Prefer easier monsters
        profit_weight: 0.4         # Weight profit in scoring
        safety_weight: 0.6         # Weight safety in scoring
```

---

## Performance Considerations

### Caching Strategy

1. **Monster Data Cache**
   - Cache monster stats by ID/name
   - TTL: Indefinite (static data)

2. **Calculation Cache**
   - Cache damage calculations by hash of (char stats, monster, skill)
   - TTL: Until character stats change
   - Invalidate on: equipment change, level up, buff change

3. **Database Cache**
   - Keep full database in memory
   - Reload only on config change

### Optimization

- **Lazy Loading:** Only load database tables when first needed
- **Concurrent Reads:** Use `sync.RWMutex` for database access
- **Batch Analysis:** Analyze multiple targets in parallel
- **Incremental Updates:** Only recalculate when state changes

---

## Testing Strategy

### Unit Tests
- Formula accuracy (compare against known RO calculations)
- Database loading
- Bonus parsing
- Edge cases (buffs, element interactions)

### Integration Tests
- Full character + monster damage calculation
- Multi-bot scenarios with shared calculator
- Configuration loading

### Validation Tests
- Compare against actual game behavior
- Compare against IRO-calc JavaScript implementation
- Compare against rAthena source code formulas

---

## Future Enhancements

### Potential Features
1. **Web API:** Expose calculator as HTTP service for debugging
2. **Visualization:** Damage charts, threat heatmaps
3. **Machine Learning:** Learn from actual combat results
4. **Strategy Advisor:** Suggest best skills/equipment for target
5. **Party Coordination:** Multi-bot combat analysis
6. **Economy Integration:** Consider market prices in profit calculations

---

## Success Criteria

### Minimum Viable Product (MVP)
- ✅ Load rAthena database successfully
- ✅ Calculate basic attack damage accurately
- ✅ Provide "can engage" decision for monsters
- ✅ Integrate with at least one bot behavior (AutoAttack)

### Production Ready
- ✅ All core formulas implemented (ATK, MATK, DEF, MDEF)
- ✅ Element/race/size modifiers working
- ✅ Equipment bonuses parsed correctly
- ✅ Performance: <10ms per analysis
- ✅ Memory: <100MB for full database
- ✅ 90% accuracy compared to actual game

### Advanced
- ✅ Skill damage calculations
- ✅ Buff/debuff support
- ✅ Party scenarios
- ✅ Equipment optimization
- ✅ Profit analysis
- ✅ Multiple server modes (RE/Pre-RE)

---

## Conclusion

This design provides a comprehensive integration of rAthena database-driven combat calculations into goKore's bot management system. By placing the calculator in `SharedResources` and creating per-bot analyzers, we achieve:

1. **Shared Data:** All bots use the same database (memory efficient)
2. **Independent Analysis:** Each bot makes its own decisions
3. **Clean Integration:** Minimal changes to existing bot code
4. **Extensible:** Easy to add new analysis types
5. **Performant:** Caching and lazy loading optimize performance

The phased implementation approach ensures we can deliver value incrementally, starting with basic "can I fight this?" decisions and evolving to sophisticated combat optimization strategies.
