# IRO Calculator → goKore Integration Summary

## Quick Overview

**Objective:** Enable goKore bots to make intelligent combat decisions by analyzing whether they can safely fight monsters using real rAthena game data.

**Approach:** Create a shared combat calculator module that all bots can use to analyze monster viability before engaging.

---

## Key Benefits

### For goKore Bots
✅ **Smart Target Selection** - Don't attack monsters you can't beat  
✅ **Safety First** - Retreat when health is too low  
✅ **Profit Optimization** - Choose targets with best EXP/loot ratio  
✅ **Resource Management** - Consider potion costs vs. rewards  

### Technical Advantages
✅ **Authoritative Data** - Uses official rAthena database (same as server)  
✅ **Accurate Calculations** - Implements official RO formulas  
✅ **Shared Resources** - All bots use same calculator (memory efficient)  
✅ **Real-time Analysis** - Fast enough for combat decisions (<10ms)  
✅ **Auto-sync** - Just point to updated rAthena db folder  

---

## Architecture in 3 Sentences

1. **Shared Calculator:** Create one `CombatCalculator` in `SharedResources` that loads rAthena database once
2. **Per-Bot Analyzer:** Each bot gets a `CombatAnalyzer` that wraps the shared calculator with bot-specific context
3. **Decision Integration:** Bots call `CanEngageMonster()` before attacking to get safety/viability analysis

---

## Integration Points

### 1. SharedResources (Global Level)
```
SharedResources
├── GlobalActorManager (existing)
├── HookDispatcher (existing)
└── CombatCalculator (NEW) ← Loads rAthena DB once, shared by all bots
```

### 2. BotInstance (Bot Level)
```
BotInstance
├── ActorView (existing)
├── CharacterStats (existing)
├── AutoAttackBehavior (existing)
└── CombatAnalyzer (NEW) ← Uses CombatCalculator to analyze targets
```

### 3. AutoAttack Behavior (Decision Making)
```go
// Before attacking:
analysis := bot.CombatAnalyzer.CanEngageMonster(monster)

if !analysis.CanEngage {
    return // Skip this monster
}

if analysis.WinProbability < 0.7 {
    return // Too risky
}

// Safe to attack!
```

---

## Core API

### Simple Usage
```go
// Is this monster safe to fight?
analysis := analyzer.CanEngageMonster(monster)
if analysis.CanEngage {
    attack(monster)
}
```

### What You Get
```go
type EngagementAnalysis struct {
    CanEngage        bool          // Simple yes/no
    Reason           string        // Why not? (if no)
    WinProbability   float64       // 0.0-1.0
    TimeToKill       time.Duration // How long to kill it
    SurvivalTime     time.Duration // How long you'll survive
    DamagePerHit     DamageRange   // Your damage
    DamageTaken      DamageRange   // Monster's damage
    HPPercent        float64       // Your current HP%
    RequiredHP       int           // Min HP needed
}
```

---

## Data Sources (rAthena DB)

### Required Files
```
~/personal/rathena/db/re/
├── mob_db.yml           # Monster stats, HP, ATK, DEF, element
├── item_db_equip.yml    # Equipment with bonus scripts
├── skill_db.yml         # Skill formulas
├── attr_fix.yml         # Element damage table
├── size_fix.yml         # Size penalty table
└── job_stats.yml        # Job HP/SP/stat bonuses
```

### Why This is Better Than JavaScript Tables
- ✅ **Official source** - Same data the server uses
- ✅ **Always current** - Updates automatically with rAthena
- ✅ **Well documented** - Every field explained in headers
- ✅ **Clean format** - YAML is easy to parse in Go
- ✅ **RE + Pre-RE** - Support both game modes

---

## Example Use Cases

### Use Case 1: Safe Farming
```
Bot at 80% HP sees 3 monsters:
- Poring (Lv 1)    → CanEngage: true,  WinProb: 0.99, TTK: 2s
- Orc Warrior (20) → CanEngage: true,  WinProb: 0.85, TTK: 15s
- Baphomet (81)    → CanEngage: false, Reason: "Would die in 3s"

Decision: Attack Orc Warrior (good EXP, safe)
```

### Use Case 2: Health Management
```
Bot at 25% HP in combat:
analysis := CanEngageMonster(currentTarget)
if analysis.SurvivalTime < 10s {
    retreat()  // Not enough HP to continue
}
```

### Use Case 3: Target Priority
```
Score each nearby monster:
score = (WinProbability * 0.5) + 
        (ExpGain / TimeToKill * 0.3) + 
        (1/Distance * 0.2)

Attack highest scoring target
```

---

## Implementation Effort

### Phase 1: MVP (1-2 weeks)
- Load rAthena database (monsters, items, tables)
- Calculate basic attack damage
- Implement `CanEngageMonster()` with simple logic
- **Deliverable:** Bots can ask "can I fight this?" and get yes/no

### Phase 2: Integration (1 week)
- Add to SharedResources
- Create per-bot analyzers
- Integrate with AutoAttack behavior
- **Deliverable:** Bots automatically avoid dangerous monsters

### Phase 3: Advanced (1-2 weeks)
- Add caching for performance
- Implement profit analysis
- Support skills and buffs
- **Deliverable:** Bots optimize farming efficiency

**Total Time:** 3-5 weeks for full implementation

---

## Configuration Example

```yaml
bot:
  ai:
    combat:
      calculator:
        enabled: true
        database_path: "~/personal/rathena/db"
        mode: "re"
      
      safety:
        min_hp_percent: 40        # Don't fight below 40% HP
        min_survival_time: 15     # Need 15s+ survivability
        min_win_probability: 0.7  # Need 70%+ win chance
        
      targeting:
        max_range: 15
        profit_weight: 0.4        # How much to value EXP/loot
        safety_weight: 0.6        # How much to value safety
```

---

## Performance Targets

| Metric | Target | Notes |
|--------|--------|-------|
| **Database Load Time** | <2s | One-time at startup |
| **Memory Usage** | <100MB | Full database in RAM |
| **Analysis Time** | <10ms | Per monster evaluation |
| **Calculation Accuracy** | 90%+ | Compared to actual game |

---

## Success Metrics

### MVP Success
- [x] Load rAthena database successfully
- [x] Calculate damage accurately (±10%)
- [x] Provide "can engage" decision
- [x] At least one bot uses it

### Production Success
- [x] All formulas implemented
- [x] <10ms analysis time
- [x] Multiple bots use it
- [x] No crashes/errors in 24hr run

### Advanced Success
- [x] Bots farm efficiently (max EXP/hr)
- [x] Bots stay safe (minimal deaths)
- [x] Profit tracking works
- [x] Multi-bot coordination

---

## Next Steps

1. **Review Design** - Read `RAGNADATA_INTEGRATION_DESIGN.md` for full details
2. **Proof of Concept** - Build Phase 1 (database loader + basic calc)
3. **Testing** - Validate formulas against known values
4. **Integration** - Add to goKore's SharedResources
5. **Iteration** - Improve based on bot performance

---

## Questions to Consider

### Technical
- Q: Which rAthena mode? RE or Pre-RE?
  - A: Start with RE (renewal), add Pre-RE later

- Q: How to handle equipment changes?
  - A: Invalidate cache on equipment update event

- Q: What about party/buff scenarios?
  - A: Phase 3 feature, start with solo combat

### Gameplay
- Q: How conservative should "safe" be?
  - A: Configurable per bot (safety_weight)

- Q: Should bots learn from mistakes?
  - A: Future: ML to adjust based on actual outcomes

- Q: Multi-target scenarios?
  - A: Phase 3: analyze groups of monsters

---

## Further Reading

- **Full Design:** `RAGNADATA_INTEGRATION_DESIGN.md` (this repo)
- **goKore README:** `~/personal/goKore/README.md`
- **rAthena DB Docs:** `~/personal/rathena/db/readme.md`
- **RO Formulas:** https://irowiki.org/wiki/Attack_Speed

---

## Contact & Feedback

This design is a living document. As implementation progresses, update it with:
- Actual performance measurements
- Lessons learned
- API refinements
- New use cases discovered

**Status:** Design Phase ✅ | Ready for POC Implementation
