# IRO Calculator Integration - Visual Architecture

## System Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              goKore Application                              │
│                                                                               │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                          BotManager                                  │   │
│  │  ┌───────────────────────────────────────────────────────────────┐  │   │
│  │  │                     SharedResources                            │  │   │
│  │  │                                                                 │  │   │
│  │  │  ┌──────────────────┐       ┌─────────────────────────────┐  │  │   │
│  │  │  │ GlobalActorMgr   │       │   CombatCalculator (NEW)    │  │  │   │
│  │  │  │                  │       │                             │  │  │   │
│  │  │  │ - All Monsters   │◄──────┤  Database                  │  │  │   │
│  │  │  │ - All Players    │       │  ├─ Items (1000+)          │  │  │   │
│  │  │  │ - All NPCs       │       │  ├─ Monsters (1000+)       │  │  │   │
│  │  │  │ (Shared State)   │       │  ├─ Skills (700+)          │  │  │   │
│  │  │  └──────────────────┘       │  ├─ Element Tables         │  │  │   │
│  │  │                              │  └─ Size Fix Tables        │  │  │   │
│  │  │  ┌──────────────────┐       │                             │  │  │   │
│  │  │  │  HookDispatcher  │       │  Formulas                   │  │  │   │
│  │  │  │  (Event System)  │       │  ├─ Attack Damage          │  │  │   │
│  │  │  └──────────────────┘       │  ├─ Magic Damage           │  │  │   │
│  │  │                              │  ├─ Defense Calc           │  │  │   │
│  │  │                              │  ├─ Element Modifiers      │  │  │   │
│  │  │                              │  └─ Hit/Flee/Crit          │  │  │   │
│  │  │                              │                             │  │  │   │
│  │  │                              │  Cache                      │  │  │   │
│  │  │                              │  └─ LRU Cache (Results)    │  │  │   │
│  │  │                              └─────────────────────────────┘  │  │   │
│  │  └───────────────────────────────────────────────────────────────┘  │   │
│  │                                                                       │   │
│  │  Bot Instances (1 to N)                                              │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                 │   │
│  │  │ BotInstance │  │ BotInstance │  │ BotInstance │                 │   │
│  │  │  Bot #1     │  │  Bot #2     │  │  Bot #3     │                 │   │
│  │  │             │  │             │  │             │                 │   │
│  │  │ ActorView   │  │ ActorView   │  │ ActorView   │                 │   │
│  │  │ (Scoped     │  │ (Scoped     │  │ (Scoped     │                 │   │
│  │  │  to Bot)    │  │  to Bot)    │  │  to Bot)    │                 │   │
│  │  │             │  │             │  │             │                 │   │
│  │  │ ┌─────────┐ │  │ ┌─────────┐ │  │ ┌─────────┐ │                 │   │
│  │  │ │ Combat  │ │  │ │ Combat  │ │  │ │ Combat  │ │                 │   │
│  │  │ │Analyzer │ │  │ │Analyzer │ │  │ │Analyzer │ │                 │   │
│  │  │ │  (NEW)  │ │  │ │  (NEW)  │ │  │ │  (NEW)  │ │                 │   │
│  │  │ └────┬────┘ │  │ └────┬────┘ │  │ └────┬────┘ │                 │   │
│  │  │      │      │  │      │      │  │      │      │                 │   │
│  │  │      │      │  │      │      │  │      │      │                 │   │
│  │  │ ┌────▼────┐ │  │ ┌────▼────┐ │  │ ┌────▼────┐ │                 │   │
│  │  │ │ Auto    │ │  │ │ Auto    │ │  │ │ Auto    │ │                 │   │
│  │  │ │ Attack  │ │  │ │ Attack  │ │  │ │ Attack  │ │                 │   │
│  │  │ │Behavior │ │  │ │Behavior │ │  │ │Behavior │ │                 │   │
│  │  │ └─────────┘ │  │ └─────────┘ │  │ └─────────┘ │                 │   │
│  │  └─────────────┘  └─────────────┘  └─────────────┘                 │   │
│  └───────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
                                  │
                                  │ Loads at startup
                                  ▼
                    ┌─────────────────────────────┐
                    │    rAthena Database         │
                    │  ~/personal/rathena/db/re   │
                    │                             │
                    │  Files (YAML format):       │
                    │  ├─ mob_db.yml (2.3MB)      │
                    │  ├─ item_db_equip.yml (6MB) │
                    │  ├─ skill_db.yml (973KB)    │
                    │  ├─ attr_fix.yml            │
                    │  ├─ size_fix.yml            │
                    │  └─ job_stats.yml           │
                    └─────────────────────────────┘
```

---

## Combat Decision Flow

```
┌─────────────────┐
│  Game Loop Tick │
│  (Every 100ms)  │
└────────┬────────┘
         │
         ▼
┌──────────────────────┐
│ AutoAttackBehavior   │
│ .OnAITick()          │
└────────┬─────────────┘
         │
         ▼
┌──────────────────────┐      No     ┌─────────────┐
│ Current Target?      ├────────────►│ Find New    │
└────────┬─────────────┘             │ Target      │
         │Yes                        └──────┬──────┘
         │                                  │
         ▼                                  │
┌──────────────────────┐                   │
│ Still Alive?         ├──No───────────────┤
└────────┬─────────────┘                   │
         │Yes                               │
         │                                  │
         ▼                                  │
┌──────────────────────┐                   │
│ In Range?            ├──No───────────────┤
└────────┬─────────────┘                   │
         │Yes                               │
         │                                  │
         ▼                                  │
┌──────────────────────────────────────┐   │
│         CombatAnalyzer               │◄──┘
│      .CanEngageMonster()             │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 1. Get Monster Data            │ │
│  │    - From GlobalActorManager   │ │
│  │    - Lookup in Calculator DB   │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 2. Get Character State         │ │
│  │    - From CharacterStats       │ │
│  │    - From ActorView (self)     │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 3. Calculate Damage            │ │
│  │    Player → Monster:           │ │
│  │    - Base ATK calculation      │ │
│  │    - Apply element modifier    │ │
│  │    - Apply size modifier       │ │
│  │    - Apply race modifier       │ │
│  │    Result: [min, avg, max]     │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 4. Calculate Defense           │ │
│  │    Monster → Player:           │ │
│  │    - Monster ATK               │ │
│  │    - Player DEF reduction      │ │
│  │    - Apply element resist      │ │
│  │    Result: [min, avg, max]     │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 5. Estimate Time to Kill       │ │
│  │    TTK = MonsterHP / AvgDPS    │ │
│  │    DPS = AvgDmg * ASPD         │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 6. Estimate Survivability      │ │
│  │    Survival = CurrentHP /      │ │
│  │               MonsterDPS       │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 7. Safety Checks               │ │
│  │    ✓ Survival > TTK ?          │ │
│  │    ✓ HP > MinHPThreshold?      │ │
│  │    ✓ WinProb > Threshold?      │ │
│  └────────────────────────────────┘ │
│                                      │
│  ┌────────────────────────────────┐ │
│  │ 8. Return Analysis             │ │
│  │    {                           │ │
│  │      CanEngage: true/false     │ │
│  │      Reason: "..."             │ │
│  │      WinProbability: 0.85      │ │
│  │      TimeToKill: 12s           │ │
│  │      SurvivalTime: 45s         │ │
│  │    }                           │ │
│  └────────────────────────────────┘ │
└────────────┬─────────────────────────┘
             │
             ▼
┌────────────────────────┐
│  Decision               │
│                         │
│  if CanEngage:          │
│    → Attack Monster     │
│  else if Reason ==      │
│    "HealthTooLow":      │
│    → Retreat to Safety  │
│  else:                  │
│    → Find Different     │
│       Target            │
└─────────────────────────┘
```

---

## Data Structure Relationships

```
┌─────────────────────────────────────────────────────────────┐
│                       Calculator                             │
│                                                               │
│  ┌──────────────┐      ┌──────────────┐                     │
│  │   Database   │      │    Cache     │                     │
│  │              │      │              │                     │
│  │ Items        │      │ Calculations │                     │
│  │ ├─ Weapon    │      │ └─ LRU 1000  │                     │
│  │ ├─ Armor     │      └──────────────┘                     │
│  │ └─ Cards     │                                            │
│  │              │                                            │
│  │ Monsters     │      ┌──────────────┐                     │
│  │ ├─ Stats     │      │  Formulas    │                     │
│  │ ├─ Element   │      │              │                     │
│  │ └─ Race      │      │ CalcATK()    │                     │
│  │              │      │ CalcMATK()   │                     │
│  │ Skills       │      │ CalcDef()    │                     │
│  │ └─ Formulas  │      │ CalcElement()│                     │
│  │              │      │ CalcSize()   │                     │
│  │ Tables       │      │ CalcRace()   │                     │
│  │ ├─ Elements  │      │              │                     │
│  │ └─ Sizes     │      └──────────────┘                     │
│  └──────────────┘                                            │
└───────────────────────────────────────────────────────────────┘
        ▲                           ▲
        │                           │
        │ Uses                      │ Uses
        │                           │
┌───────┴──────────┐       ┌────────┴──────────┐
│    Analyzer      │       │   CharacterState  │
│                  │       │                   │
│ CanEngage()      │◄──────┤ BaseLevel         │
│ EstimateTTK()    │       │ JobClass          │
│ GetThreatLevel() │       │ Stats (STR...)    │
│                  │       │ Equipment         │
│                  │       │ HP/SP             │
└──────────────────┘       └───────────────────┘
        ▲
        │
        │ Created by
        │
┌───────┴──────────┐
│   BotInstance    │
│                  │
│ - ActorView      │
│ - CharacterStats │
│ - CombatAnalyzer │
│ - AutoAttack     │
└──────────────────┘
```

---

## Calculation Example: Can Bot Fight Orc Warrior?

```
┌────────────────────────────────────────────────────────────────┐
│ Input: Novice Level 10 vs Orc Warrior Level 24                │
├────────────────────────────────────────────────────────────────┤
│                                                                 │
│ 1. CHARACTER STATE                                             │
│    ├─ BaseLevel: 10                                            │
│    ├─ JobClass: Novice                                         │
│    ├─ Stats: STR 10, AGI 10, VIT 10, INT 10, DEX 10, LUK 10   │
│    ├─ Equipment: Knife (ATK 17)                                │
│    ├─ HP: 200/250 (80%)                                        │
│    └─ Calculated ATK: 35                                       │
│                                                                 │
│ 2. MONSTER STATE (from rAthena DB)                             │
│    ├─ Name: Orc Warrior                                        │
│    ├─ Level: 24                                                │
│    ├─ HP: 1,200                                                │
│    ├─ ATK: 72                                                  │
│    ├─ DEF: 24                                                  │
│    ├─ Element: Earth 1                                         │
│    ├─ Race: Demi-Human                                         │
│    └─ Size: Medium                                             │
│                                                                 │
│ 3. DAMAGE CALCULATION (Player → Monster)                       │
│    ├─ Base ATK: 35                                             │
│    ├─ Weapon Element: Neutral                                  │
│    ├─ Element Mod (Neutral vs Earth): 100%                     │
│    ├─ Size Mod (Knife vs Medium): 75%                          │
│    ├─ DEF Reduction: 35 - 24 = 11                             │
│    └─ Result: 8-14 damage per hit (avg: 11)                   │
│                                                                 │
│ 4. DAMAGE CALCULATION (Monster → Player)                       │
│    ├─ Monster ATK: 72                                          │
│    ├─ Player DEF: 5 (low VIT)                                  │
│    ├─ DEF Reduction: 72 - 5 = 67                              │
│    └─ Result: 60-74 damage per hit (avg: 67)                  │
│                                                                 │
│ 5. TIME ESTIMATES                                              │
│    ├─ Time to Kill: 1200 HP / (11 dmg * 1 hit/2s) = 218s !!   │
│    ├─ Survival Time: 200 HP / (67 dmg * 1 hit/3s) = 9s !!     │
│    └─ Analysis: Die in 9s, need 218s to kill                  │
│                                                                 │
│ 6. SAFETY CHECKS                                               │
│    ├─ Survival > TTK? 9s < 218s → ❌ FAIL                      │
│    ├─ HP > 40% threshold? 80% > 40% → ✅ PASS                  │
│    └─ Win Probability: 0.04 (4%) → ❌ FAIL                     │
│                                                                 │
│ 7. RESULT                                                      │
│    {                                                            │
│      CanEngage: false                                          │
│      Reason: "Monster too strong - would die in 9 seconds"     │
│      WinProbability: 0.04                                      │
│      TimeToKill: 218s                                          │
│      SurvivalTime: 9s                                          │
│      Recommendation: "Find weaker target (Poring, Lunatic)"    │
│    }                                                            │
└────────────────────────────────────────────────────────────────┘
```

---

## Module Dependency Graph

```
internal/combat/calc/
│
├─ calculator.go        (Main interface, depends on: database, formulas, cache)
│  └─ NewCalculator()
│
├─ database.go          (YAML loader, depends on: gopkg.in/yaml.v3)
│  ├─ LoadDatabase()
│  └─ GetMonster() / GetItem()
│
├─ formulas.go          (RO formulas, no external deps)
│  ├─ CalculateATK()
│  ├─ CalculateMATK()
│  ├─ ApplyElementModifier()
│  └─ ApplySizeModifier()
│
├─ damage.go            (Damage calc, depends on: formulas, types)
│  └─ CalculateDamage()
│
├─ analyzer.go          (High-level analysis, depends on: calculator, actor, stats)
│  ├─ CanEngageMonster()
│  ├─ EstimateTimeToKill()
│  └─ GetThreatLevel()
│
├─ stats.go             (Character stats, depends on: database, types)
│  └─ CalculateStats()
│
├─ bonus_parser.go      (Script parser, depends on: regex, types)
│  └─ ParseBonusScript()
│
├─ types.go             (Data structures, no deps)
│  ├─ Item
│  ├─ Monster
│  ├─ CharacterState
│  └─ EngagementAnalysis
│
└─ cache.go             (LRU cache, depends on: sync, time)
   └─ CachedCalculation()
```

---

## Performance Profile

```
┌─────────────────────────────────────────────────────────────┐
│ Operation Timing (Target vs Actual)                         │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│ Database Load (One-time at startup)                         │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓ 2000ms (target: <2s)                  │
│                                                              │
│ Monster Lookup (Cached)                                     │
│ ▓ 0.1ms (target: <1ms)                                      │
│                                                              │
│ Item Lookup (Cached)                                        │
│ ▓ 0.1ms (target: <1ms)                                      │
│                                                              │
│ Damage Calculation (No cache)                               │
│ ▓▓▓▓▓ 5ms (target: <10ms)                                   │
│                                                              │
│ Full Analysis (First time)                                  │
│ ▓▓▓▓▓▓▓▓ 8ms (target: <10ms)                                │
│                                                              │
│ Full Analysis (Cached)                                      │
│ ▓ 0.5ms (target: <1ms)                                      │
│                                                              │
│ Memory Usage (Full Database)                                │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓ 75MB (target: <100MB)            │
│                                                              │
└─────────────────────────────────────────────────────────────┘

Cache Hit Rates (Expected):
├─ Monster Lookups: 95%
├─ Item Lookups: 90%
└─ Damage Calculations: 60% (state changes frequently)
```

---

## Configuration Hierarchy

```
config.yaml
│
└─ bot:
   ├─ ai:
   │  ├─ enabled: true
   │  └─ combat:
   │     │
   │     ├─ calculator:
   │     │  ├─ enabled: true              ← Master switch
   │     │  ├─ database_path: ~/rathena/db
   │     │  ├─ mode: re                   ← re or pre-re
   │     │  └─ cache_enabled: true
   │     │
   │     ├─ safety:                        ← Bot behavior
   │     │  ├─ min_hp_percent: 40
   │     │  ├─ min_survival_time: 15
   │     │  └─ min_win_probability: 0.7
   │     │
   │     └─ targeting:                     ← Target selection
   │        ├─ max_range: 15
   │        ├─ profit_weight: 0.4
   │        └─ safety_weight: 0.6
   │
   └─ network:
      └─ server_address: ...
```

---

## Error Handling Flow

```
┌────────────────────────┐
│ Calculator.New()       │
└───────┬────────────────┘
        │
        ▼
┌────────────────────────┐     Error
│ Load Database          ├──────────┐
└───────┬────────────────┘          │
        │ Success                   │
        ▼                           ▼
┌────────────────────────┐   ┌─────────────────┐
│ Initialize Cache       │   │ Log Error       │
└───────┬────────────────┘   │ Return nil      │
        │                    └─────────────────┘
        ▼                           │
┌────────────────────────┐          │
│ Return Calculator      │          │
└────────────────────────┘          │
                                    │
┌───────────────────────────────────┘
│
│ Bot continues without calculator
│ (fallback behavior: fight everything)
│
└──► AutoAttack checks:
     if bot.CombatAnalyzer != nil {
         // Use smart targeting
     } else {
         // Use simple targeting
     }
```

---

## Testing Strategy Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Testing Pyramid                           │
│                                                               │
│                       ╱╲                                      │
│                      ╱  ╲                                     │
│                     ╱ E2E╲                                    │
│                    ╱ Tests╲                                   │
│                   ╱────────╲                                  │
│                  ╱Integration╲                                │
│                 ╱    Tests    ╲                               │
│                ╱──────────────╲                               │
│               ╱   Unit Tests   ╲                              │
│              ╱──────────────────╲                             │
│             ╱  Formula Validation╲                            │
│            ╱──────────────────────╲                           │
│                                                               │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│ LEVEL 1: Formula Validation (100+ tests)                     │
│   • Test each formula against known values                   │
│   • Compare with iROwiki calculations                        │
│   • Verify element tables                                    │
│   • Check size modifiers                                     │
│                                                               │
│ LEVEL 2: Unit Tests (50+ tests)                              │
│   • Database loading                                         │
│   • Bonus parsing                                            │
│   • Cache behavior                                           │
│   • Error handling                                           │
│                                                               │
│ LEVEL 3: Integration Tests (20+ tests)                       │
│   • Full damage calculation                                  │
│   • Character + Equipment + Monster                          │
│   • Analyzer.CanEngageMonster()                              │
│   • Multi-bot scenarios                                      │
│                                                               │
│ LEVEL 4: E2E Tests (5+ tests)                                │
│   • Bot selects safe target                                  │
│   • Bot avoids dangerous target                              │
│   • Bot retreats when low HP                                 │
│   • Multi-bot farming efficiency                             │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

This architecture provides a complete visual reference for understanding how the IRO calculator integrates into goKore's bot management system.
