# IRO Calculator - Cognitive Analysis Module Design
## Strategic Combat Analysis for LLM Decision Making

**Goal:** Provide rich, contextual combat analysis data to LLMs for strategic bot decision-making, not real-time combat calls.

---

## Architecture Shift: Cognitive Analysis vs Real-time Combat

### ❌ NOT This (Real-time)
```go
// Every tick: Can I attack this monster right now?
if CanEngageMonster() {
    attack()
}
```

### ✅ THIS (Strategic Analysis)
```go
// Periodic analysis: What's the strategic situation?
analysis := analyzer.AnalyzeCombatSituation(context)

// Feed rich data to LLM
llmPrompt := fmt.Sprintf(`
Combat Analysis:
- Nearby threats: %s
- Combat capability: %s
- Resource situation: %s
- Strategic recommendations: %s

What should the bot do?
`, analysis.ToJSON())

decision := llm.Query(llmPrompt)
```

---

## Updated Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         goKore Bot Manager                       │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │                    SharedResources                         │  │
│  │  ┌─────────────────┐  ┌──────────────────────────────┐   │  │
│  │  │ GlobalActorMgr  │  │  IRO Analysis Module         │   │  │
│  │  │  - Monsters     │  │  (NOT real-time combat)      │   │  │
│  │  │  - Players      │  │                              │   │  │
│  │  │  - NPCs         │  │  - Database Loader           │   │  │
│  │  └─────────────────┘  │  - Combat Calculator         │   │  │
│  │                       │  - Strategic Analyzer        │   │  │
│  │  ┌─────────────────┐  │  - Situation Assessor        │   │  │
│  │  │ Cognitive       │  └──────────────────────────────┘   │  │
│  │  │ System          │                                      │  │
│  │  │  - LLM API      │◄─────────┐                          │  │
│  │  │  - Context Mgr  │          │                          │  │
│  │  └─────────────────┘          │                          │  │
│  └───────────────────────────────┼──────────────────────────┘  │
│                                   │                              │
│  ┌──────────────┐                │                              │
│  │ BotInstance  │                │                              │
│  │              │                │                              │
│  │  Cognitive   │                │                              │
│  │  Behavior    │                │                              │
│  │  ┌─────────┐ │                │                              │
│  │  │ Context │ │                │                              │
│  │  │ Builder │─┼────────────────┘                              │
│  │  └─────────┘ │  Queries analysis API                        │
│  │              │  periodically (e.g. every 5s)                 │
│  └──────────────┘                                               │
└─────────────────────────────────────────────────────────────────┘
```

---

## Module Structure

### Package: `pkg/ragnarokSDK` (Exposed as SDK)

```
goKore/
├── pkg/
│   └── ragnarokSDK/              # PUBLIC API
│       ├── analyzer.go           # Main analyzer interface
│       ├── types.go              # Public data structures
│       └── client.go             # HTTP client (if remote)
│
├── internal/
│   └── combat/
│       └── calc/                 # PRIVATE implementation
│           ├── database.go       # rAthena DB loader
│           ├── formulas.go       # RO calculation formulas
│           ├── calculator.go     # Core calculator
│           ├── situation.go      # Situation assessment
│           ├── strategic.go      # Strategic analysis
│           ├── bonus_parser.go   # Item script parser
│           └── cache.go          # Caching layer
```

---

## API Design: Rich Data for LLM Context

### Core Analysis API

```go
package ragnarokSDK

// Analyzer provides strategic combat analysis for cognitive systems
type Analyzer struct {
    calc *calc.Calculator
}

// NewAnalyzer creates a new analyzer instance
func NewAnalyzer(config Config) (*Analyzer, error)

// AnalyzeSituation provides comprehensive combat situation analysis
// This is the main entry point for cognitive systems
func (a *Analyzer) AnalyzeSituation(req SituationRequest) (*SituationAnalysis, error)

// AnalyzeMonster provides detailed analysis of a specific monster
func (a *Analyzer) AnalyzeMonster(req MonsterRequest) (*MonsterAnalysis, error)

// AnalyzeLocation provides area-wide threat assessment
func (a *Analyzer) AnalyzeLocation(req LocationRequest) (*LocationAnalysis, error)

// GetEquipmentRecommendations suggests optimal gear for a scenario
func (a *Analyzer) GetEquipmentRecommendations(req EquipmentRequest) (*EquipmentRecommendations, error)
```

### Data Structures for LLM Context

```go
// SituationAnalysis contains comprehensive strategic analysis
// Designed to be serialized to JSON for LLM consumption
type SituationAnalysis struct {
    // Timestamp and context
    Timestamp   time.Time           `json:"timestamp"`
    Location    LocationInfo        `json:"location"`
    Character   CharacterSummary    `json:"character"`
    
    // Immediate situation
    NearbyThreats     []ThreatAssessment  `json:"nearby_threats"`
    SafeTargets       []TargetAnalysis    `json:"safe_targets"`
    DangerousTargets  []TargetAnalysis    `json:"dangerous_targets"`
    
    // Strategic metrics
    OverallThreatLevel  float64           `json:"overall_threat_level"` // 0-10
    CombatEfficiency    float64           `json:"combat_efficiency"`    // 0-100%
    SustainabilityScore float64           `json:"sustainability_score"` // 0-100%
    
    // Resource analysis
    ResourceStatus    ResourceAnalysis    `json:"resource_status"`
    RetreatNeeded     bool                `json:"retreat_needed"`
    RetreatReason     string              `json:"retreat_reason,omitempty"`
    
    // Strategic recommendations
    Recommendations   []Recommendation    `json:"recommendations"`
    OptimalActions    []ActionSuggestion  `json:"optimal_actions"`
    
    // Supporting data
    CombatCapabilities CombatProfile      `json:"combat_capabilities"`
    EnvironmentFactors EnvironmentInfo    `json:"environment_factors"`
}

// ThreatAssessment analyzes a single entity's threat
type ThreatAssessment struct {
    MonsterID       uint32        `json:"monster_id"`
    MonsterName     string        `json:"monster_name"`
    Level           int           `json:"level"`
    
    // Combat metrics
    CanDefeat       bool          `json:"can_defeat"`
    WinProbability  float64       `json:"win_probability"`  // 0-1
    TimeToKill      Duration      `json:"time_to_kill"`
    TimeToDefeat    Duration      `json:"time_to_defeat"`   // How long until we die
    
    // Damage analysis
    OurDamageRange  DamageRange   `json:"our_damage_range"`
    TheirDamageRange DamageRange  `json:"their_damage_range"`
    
    // Threat scoring
    ThreatScore     float64       `json:"threat_score"`     // 0-10
    ThreatCategory  string        `json:"threat_category"`  // "trivial", "easy", "moderate", "hard", "deadly"
    
    // Strategic factors
    Distance        float64       `json:"distance"`
    IsAggressive    bool          `json:"is_aggressive"`
    IsRanged        bool          `json:"is_ranged"`
    GroupSize       int           `json:"group_size"`       // Number of same mob type nearby
    
    // Value analysis
    ExpReward       int           `json:"exp_reward"`
    ExpPerSecond    float64       `json:"exp_per_second"`
    EstimatedLoot   LootEstimate  `json:"estimated_loot"`
    
    // Why this assessment?
    Reasoning       string        `json:"reasoning"`
}

// TargetAnalysis is similar but focused on offensive opportunities
type TargetAnalysis struct {
    ThreatAssessment                      // Embedded
    
    // Additional target-specific metrics
    PriorityScore    float64       `json:"priority_score"`   // Combined score for targeting
    OptimalStrategy  string        `json:"optimal_strategy"` // "melee", "ranged", "magic", "skill: XYZ"
    RequiredBuffs    []string      `json:"required_buffs"`   // Buffs that would help
    Warnings         []string      `json:"warnings"`         // Important considerations
}

// CombatProfile describes character's combat capabilities
type CombatProfile struct {
    // Offense
    PhysicalDPS     DPSBreakdown  `json:"physical_dps"`
    MagicalDPS      DPSBreakdown  `json:"magical_dps"`
    AttackRange     float64       `json:"attack_range"`
    HitRate         float64       `json:"hit_rate"`
    CriticalRate    float64       `json:"critical_rate"`
    
    // Defense
    PhysicalDefense DefenseStats  `json:"physical_defense"`
    MagicalDefense  DefenseStats  `json:"magical_defense"`
    Evasion         float64       `json:"evasion"`
    
    // Survivability
    CurrentHP       int           `json:"current_hp"`
    MaxHP           int           `json:"max_hp"`
    HPPercent       float64       `json:"hp_percent"`
    HPRegenRate     float64       `json:"hp_regen_rate"` // HP/sec
    
    CurrentSP       int           `json:"current_sp"`
    MaxSP           int           `json:"max_sp"`
    SPPercent       float64       `json:"sp_percent"`
    
    // Sustainability
    PotionCount     PotionInventory `json:"potion_count"`
    EstimatedUptime Duration       `json:"estimated_uptime"` // How long can fight before needing resupply
    
    // Strengths/Weaknesses
    Strengths       []string      `json:"strengths"`       // ["High DEX", "Fire element weapon"]
    Weaknesses      []string      `json:"weaknesses"`      // ["Low HP", "Weak vs Undead"]
}

// LocationAnalysis provides area-wide assessment
type LocationAnalysis struct {
    MapName         string        `json:"map_name"`
    CurrentPosition Position      `json:"current_position"`
    
    // Threat density
    ThreatDensity   ThreatDensity `json:"threat_density"`
    SafeZones       []Zone        `json:"safe_zones"`
    DangerZones     []Zone        `json:"danger_zones"`
    
    // Monster composition
    MonsterTypes    []MonsterTypeInfo `json:"monster_types"`
    TotalMonsters   int           `json:"total_monsters"`
    HostileCount    int           `json:"hostile_count"`
    
    // Strategic assessment
    IsSafe          bool          `json:"is_safe"`
    RecommendStay   bool          `json:"recommend_stay"`
    BestFarmingSpot *Position     `json:"best_farming_spot,omitempty"`
    
    // Contextual info
    NearbyPlayers   []PlayerInfo  `json:"nearby_players"`
    Resources       []ResourceNode `json:"resources"` // NPCs, portals, etc.
}

// Recommendation provides strategic advice
type Recommendation struct {
    Priority    string        `json:"priority"`     // "critical", "high", "medium", "low"
    Type        string        `json:"type"`         // "retreat", "engage", "reposition", "buff", "resupply"
    Action      string        `json:"action"`       // Human-readable action
    Reasoning   string        `json:"reasoning"`    // Why this recommendation
    Expected    string        `json:"expected"`     // Expected outcome
    
    // Structured action data (for programmatic use)
    ActionData  interface{}   `json:"action_data,omitempty"`
}

// Duration is a JSON-friendly duration
type Duration struct {
    Seconds float64 `json:"seconds"`
    Display string  `json:"display"` // "2.5s", "1m 30s", etc.
}

// DamageRange represents min/avg/max damage
type DamageRange struct {
    Min     int     `json:"min"`
    Average float64 `json:"average"`
    Max     int     `json:"max"`
    Display string  `json:"display"` // "10-25 (avg: 17.5)"
}
```

---

## Usage Pattern: Cognitive System Integration

### Periodic Analysis for Strategic Decisions

```go
// In cognitive behavior (runs every 5-10 seconds)
func (cb *CognitiveBehavior) Analyze(ctx context.Context) {
    // 1. Gather context from bot state
    req := ragnarokSDK.SituationRequest{
        Character: cb.GetCharacterState(),
        Location:  cb.GetCurrentLocation(),
        Radius:    20.0, // Analyze 20 cell radius
    }
    
    // 2. Get comprehensive analysis
    analysis, err := cb.analyzer.AnalyzeSituation(req)
    if err != nil {
        log.Error("Analysis failed", "error", err)
        return
    }
    
    // 3. Build LLM context
    llmContext := buildLLMContext(analysis)
    
    // 4. Query LLM for strategic decision
    prompt := fmt.Sprintf(`
You are a strategic advisor for a Ragnarok Online bot.

Current Situation:
%s

Based on this analysis, what should the bot do next? Choose from:
1. Continue current activity
2. Switch to safer target
3. Retreat to town
4. Reposition to better location
5. Buff up before engaging
6. Other (explain)

Provide reasoning for your decision.
`, llmContext)
    
    decision, err := cb.llm.Query(ctx, prompt)
    if err != nil {
        log.Error("LLM query failed", "error", err)
        return
    }
    
    // 5. Parse and execute LLM decision
    cb.ExecuteStrategicDecision(decision)
}

func buildLLMContext(analysis *ragnarokSDK.SituationAnalysis) string {
    return fmt.Sprintf(`
## Character Status
- Level: %d
- HP: %d/%d (%.0f%%)
- Location: %s
- Combat Efficiency: %.0f%%

## Threat Assessment
Overall Threat Level: %.1f/10 (%s)

Nearby Threats:
%s

Safe Targets:
%s

Dangerous Targets:
%s

## Resource Status
- Potions: %d white, %d blue
- Estimated uptime: %s
- Sustainability: %.0f%%

## Recommendations
%s

## Combat Capabilities
Strengths: %s
Weaknesses: %s

Physical DPS: %.1f
Can engage targets: %d/%d nearby monsters
`,
        analysis.Character.Level,
        analysis.Character.HP, analysis.Character.MaxHP, analysis.Character.HPPercent*100,
        analysis.Location.MapName,
        analysis.CombatEfficiency,
        analysis.OverallThreatLevel, getThreatLabel(analysis.OverallThreatLevel),
        formatThreats(analysis.NearbyThreats),
        formatTargets(analysis.SafeTargets),
        formatTargets(analysis.DangerousTargets),
        analysis.ResourceStatus.WhitePotions, analysis.ResourceStatus.BluePotions,
        analysis.ResourceStatus.EstimatedUptime.Display,
        analysis.SustainabilityScore,
        formatRecommendations(analysis.Recommendations),
        strings.Join(analysis.CombatCapabilities.Strengths, ", "),
        strings.Join(analysis.CombatCapabilities.Weaknesses, ", "),
        analysis.CombatCapabilities.PhysicalDPS.Total,
        len(analysis.SafeTargets), len(analysis.NearbyThreats),
    )
}
```

### Specific Query Examples

```go
// Example 1: Should I attack this specific monster?
monsterAnalysis, _ := analyzer.AnalyzeMonster(ragnarokSDK.MonsterRequest{
    MonsterID: 1002, // Poring
    Character: myChar,
})

llmPrompt := fmt.Sprintf(`
Monster: %s (Lv %d)
- Can defeat: %v
- Win probability: %.0f%%
- Time to kill: %s
- Our damage: %s
- Their damage: %s
- Exp reward: %d (%.1f exp/sec)
- Threat category: %s

Reasoning: %s

Should we engage?
`,
    monsterAnalysis.Name,
    monsterAnalysis.Level,
    monsterAnalysis.CanDefeat,
    monsterAnalysis.WinProbability*100,
    monsterAnalysis.TimeToKill.Display,
    monsterAnalysis.OurDamageRange.Display,
    monsterAnalysis.TheirDamageRange.Display,
    monsterAnalysis.ExpReward,
    monsterAnalysis.ExpPerSecond,
    monsterAnalysis.ThreatCategory,
    monsterAnalysis.Reasoning,
)

// Example 2: Where should I farm?
locationAnalysis, _ := analyzer.AnalyzeLocation(ragnarokSDK.LocationRequest{
    MapName:   "prt_fild08",
    Character: myChar,
})

llmPrompt := fmt.Sprintf(`
Location: %s

Threat Density:
- Total monsters: %d
- Hostile: %d
- Density: %s

Monster Types:
%s

Safe zones: %d
Danger zones: %d

Assessment:
- Is safe: %v
- Recommend staying: %v
- Best farming spot: %v

Should we stay here or move to a different map?
`,
    locationAnalysis.MapName,
    locationAnalysis.TotalMonsters,
    locationAnalysis.HostileCount,
    locationAnalysis.ThreatDensity.Description,
    formatMonsterTypes(locationAnalysis.MonsterTypes),
    len(locationAnalysis.SafeZones),
    len(locationAnalysis.DangerZones),
    locationAnalysis.IsSafe,
    locationAnalysis.RecommendStay,
    locationAnalysis.BestFarmingSpot,
)

// Example 3: What equipment should I use?
equipRecs, _ := analyzer.GetEquipmentRecommendations(ragnarokSDK.EquipmentRequest{
    Character:    myChar,
    TargetMonster: "Orc Warrior",
    Goal:         "maximize_efficiency",
})

llmPrompt := fmt.Sprintf(`
Equipment recommendations for fighting %s:

Current DPS: %.1f
Potential DPS with recommended gear: %.1f (%.0f%% increase)

Recommendations:
%s

Should we switch equipment?
`,
    equipRecs.TargetMonster,
    equipRecs.CurrentDPS,
    equipRecs.OptimalDPS,
    ((equipRecs.OptimalDPS/equipRecs.CurrentDPS)-1)*100,
    formatEquipmentRecs(equipRecs.Recommendations),
)
```

---

## HTTP API (Optional Remote Access)

### REST Endpoints

```
POST /api/v1/analyze/situation
POST /api/v1/analyze/monster
POST /api/v1/analyze/location
POST /api/v1/analyze/equipment
GET  /api/v1/database/monster/{id_or_name}
GET  /api/v1/database/item/{id_or_name}
GET  /api/v1/health
```

### Example Request/Response

```bash
# Request
curl -X POST http://localhost:8080/api/v1/analyze/situation \
  -H "Content-Type: application/json" \
  -d '{
    "character": {
      "level": 10,
      "job": "Novice",
      "stats": {"str": 10, "agi": 10, "vit": 10, "int": 10, "dex": 10, "luk": 10},
      "hp": 200,
      "max_hp": 250,
      "equipment": {
        "weapon": 1201
      }
    },
    "location": {
      "map": "prt_fild08",
      "position": {"x": 100, "y": 150}
    },
    "nearby_monsters": [
      {"id": 1002, "name": "Poring", "distance": 5},
      {"id": 1031, "name": "Poporing", "distance": 8}
    ],
    "radius": 20.0
  }'

# Response
{
  "timestamp": "2026-01-22T14:30:00Z",
  "location": {
    "map_name": "prt_fild08",
    "position": {"x": 100, "y": 150}
  },
  "character": {
    "level": 10,
    "job": "Novice",
    "hp": 200,
    "max_hp": 250,
    "hp_percent": 0.8
  },
  "nearby_threats": [
    {
      "monster_id": 1002,
      "monster_name": "Poring",
      "level": 1,
      "can_defeat": true,
      "win_probability": 0.99,
      "time_to_kill": {"seconds": 3.5, "display": "3.5s"},
      "time_to_defeat": {"seconds": 180, "display": "3m"},
      "our_damage_range": {"min": 8, "average": 11, "max": 14, "display": "8-14 (avg: 11)"},
      "their_damage_range": {"min": 1, "average": 2, "max": 3, "display": "1-3 (avg: 2)"},
      "threat_score": 0.5,
      "threat_category": "trivial",
      "distance": 5.0,
      "exp_reward": 27,
      "exp_per_second": 7.7,
      "reasoning": "Significantly weaker than character. Safe target with low risk."
    }
  ],
  "safe_targets": [...],
  "dangerous_targets": [],
  "overall_threat_level": 1.2,
  "combat_efficiency": 85.0,
  "sustainability_score": 92.0,
  "resource_status": {
    "white_potions": 50,
    "blue_potions": 30,
    "estimated_uptime": {"seconds": 3600, "display": "1h"}
  },
  "retreat_needed": false,
  "recommendations": [
    {
      "priority": "high",
      "type": "engage",
      "action": "Engage Poring - excellent training target",
      "reasoning": "Very low threat, good exp rate, sustainable",
      "expected": "Safe combat with steady exp gain"
    }
  ],
  "combat_capabilities": {
    "physical_dps": {"total": 3.14},
    "hit_rate": 0.95,
    "strengths": ["High accuracy for level", "Good HP pool"],
    "weaknesses": ["Low damage output", "No elemental advantage"]
  }
}
```

---

## Implementation: Layered Architecture

```
┌─────────────────────────────────────────────────────────┐
│              LLM / Cognitive System                      │
│  (Queries analyzer periodically for strategic context)   │
└────────────────────┬────────────────────────────────────┘
                     │
                     │ JSON API calls (every 5-10s)
                     │
┌────────────────────▼────────────────────────────────────┐
│           pkg/ragnarokSDK (Public API)                   │
│                                                           │
│  - AnalyzeSituation()                                    │
│  - AnalyzeMonster()                                      │
│  - AnalyzeLocation()                                     │
│  Returns: Rich, LLM-friendly JSON structures            │
└────────────────────┬────────────────────────────────────┘
                     │
                     │ Calls internal implementation
                     │
┌────────────────────▼────────────────────────────────────┐
│       internal/combat/calc (Private Implementation)      │
│                                                           │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐        │
│  │ Database   │  │ Calculator │  │ Strategic  │        │
│  │ Loader     │  │            │  │ Analyzer   │        │
│  │            │  │ Formulas   │  │            │        │
│  │ - Items    │  │ - ATK      │  │ - Assess   │        │
│  │ - Monsters │  │ - DEF      │  │ - Score    │        │
│  │ - Skills   │  │ - Element  │  │ - Recommend│        │
│  └────────────┘  └────────────┘  └────────────┘        │
└─────────────────────────────────────────────────────────┘
                     │
                     │ Loads at startup
                     │
┌────────────────────▼────────────────────────────────────┐
│              rAthena Database (YAML)                     │
│  ~/personal/rathena/db/re/                              │
└─────────────────────────────────────────────────────────┘
```

---

## Cognitive System Integration

### In goKore's Cognitive Behavior

```go
// File: internal/bot/cognitive/combat_strategy.go

type CombatStrategyModule struct {
    analyzer *ragnarokSDK.Analyzer
    llm      LLMClient
    
    lastAnalysis time.Time
    analysisInterval time.Duration // e.g., 5 seconds
}

func (csm *CombatStrategyModule) Tick(ctx context.Context) error {
    // Only analyze periodically, not every tick
    if time.Since(csm.lastAnalysis) < csm.analysisInterval {
        return nil
    }
    
    csm.lastAnalysis = time.Now()
    
    // Get strategic analysis
    analysis, err := csm.analyzer.AnalyzeSituation(csm.buildRequest())
    if err != nil {
        return err
    }
    
    // Check for critical situations
    if analysis.RetreatNeeded {
        return csm.handleRetreat(analysis)
    }
    
    // Build rich context for LLM
    llmContext := csm.buildLLMContext(analysis)
    
    // Query LLM for strategic decision
    decision, err := csm.llm.QueryStructured(ctx, llmContext)
    if err != nil {
        return err
    }
    
    // Execute decision
    return csm.executeDecision(decision, analysis)
}

func (csm *CombatStrategyModule) buildLLMContext(analysis *ragnarokSDK.SituationAnalysis) LLMContext {
    return LLMContext{
        SystemPrompt: `You are a strategic advisor for an MMORPG bot. 
Analyze the combat situation and recommend actions based on:
- Safety: Prioritize character survival
- Efficiency: Maximize exp/hour and loot
- Resource management: Consider potion usage
- Long-term strategy: Not just immediate combat`,
        
        UserPrompt: fmt.Sprintf(`
Current Situation Analysis:

LOCATION: %s
THREAT LEVEL: %.1f/10 (%s)
COMBAT EFFICIENCY: %.0f%%
SUSTAINABILITY: %.0f%%

CHARACTER STATUS:
- Level %d %s
- HP: %d/%d (%.0f%%)
- Potions: %d white, %d blue
- Estimated uptime: %s

NEARBY MONSTERS:
Safe Targets (%d):
%s

Dangerous Targets (%d):
%s

Immediate Threats (%d):
%s

STRATEGIC RECOMMENDATIONS:
%s

COMBAT CAPABILITIES:
Strengths: %s
Weaknesses: %s
Physical DPS: %.1f
Attack Range: %.1f

QUESTION: What should the bot do next?

Respond with a JSON object:
{
  "action": "continue" | "switch_target" | "retreat" | "reposition" | "buff" | "resupply",
  "target": "monster_name or null",
  "reasoning": "brief explanation",
  "priority": "low" | "medium" | "high" | "critical",
  "confidence": 0.0-1.0
}
`,
            analysis.Location.MapName,
            analysis.OverallThreatLevel, getThreatDescription(analysis.OverallThreatLevel),
            analysis.CombatEfficiency,
            analysis.SustainabilityScore,
            analysis.Character.Level, analysis.Character.Job,
            analysis.Character.HP, analysis.Character.MaxHP, analysis.Character.HPPercent*100,
            analysis.ResourceStatus.WhitePotions, analysis.ResourceStatus.BluePotions,
            analysis.ResourceStatus.EstimatedUptime.Display,
            len(analysis.SafeTargets), formatTargetList(analysis.SafeTargets),
            len(analysis.DangerousTargets), formatTargetList(analysis.DangerousTargets),
            len(analysis.NearbyThreats), formatThreatList(analysis.NearbyThreats),
            formatRecommendations(analysis.Recommendations),
            strings.Join(analysis.CombatCapabilities.Strengths, ", "),
            strings.Join(analysis.CombatCapabilities.Weaknesses, ", "),
            analysis.CombatCapabilities.PhysicalDPS.Total,
            analysis.CombatCapabilities.AttackRange,
        ),
        
        MaxTokens: 500,
        Temperature: 0.7,
    }
}
```

---

## Example LLM Conversation

```
USER (Bot's cognitive system):
Current Situation Analysis:

LOCATION: prt_fild08
THREAT LEVEL: 3.2/10 (Low-Moderate)
COMBAT EFFICIENCY: 72%
SUSTAINABILITY: 85%

CHARACTER STATUS:
- Level 15 Swordman
- HP: 450/600 (75%)
- Potions: 23 white, 15 blue
- Estimated uptime: 45 minutes

NEARBY MONSTERS:
Safe Targets (3):
- Poring (Lv 1): WinProb 99%, TTK 2s, Exp 27 (13.5/s), Distance 5m
- Lunatic (Lv 3): WinProb 98%, TTK 3s, Exp 45 (15.0/s), Distance 8m
- Fabre (Lv 2): WinProb 99%, TTK 2.5s, Exp 35 (14.0/s), Distance 12m

Dangerous Targets (2):
- Orc Warrior (Lv 24): WinProb 35%, TTK 45s, Damage to us: 60-80, Distance 15m
- Goblin (Lv 13): WinProb 65%, TTK 12s, Exp 180 (15.0/s), Distance 10m

Immediate Threats (0):
None - all monsters non-aggressive

STRATEGIC RECOMMENDATIONS:
[HIGH] Engage Goblin - manageable risk, excellent exp rate
[MEDIUM] Stay in current area - good monster density
[LOW] Consider repositioning closer to safe zone

COMBAT CAPABILITIES:
Strengths: High VIT, Good physical defense, Fire element weapon
Weaknesses: Low AGI (poor flee), No ranged options
Physical DPS: 8.5
Attack Range: 1.0

QUESTION: What should the bot do next?

---

ASSISTANT (LLM Response):
{
  "action": "switch_target",
  "target": "Goblin",
  "reasoning": "Goblin offers best risk/reward: 65% win probability is acceptable given 
               15 exp/sec (same as safe targets but better total exp). Current 75% HP 
               provides safety margin. Fire weapon likely effective vs Goblin. Avoid Orc 
               Warrior (too risky at 35% win prob). Safe targets are inefficient for 
               level 15.",
  "priority": "medium",
  "confidence": 0.78
}

---

USER (Follow-up, 30 seconds later):
Goblin engaged. Current HP: 380/600 (63%). Combat lasting 8s so far. 
Goblin HP: ~40% remaining. Poring wandering close (3m away).

New threat detected: Hornet (Lv 8) approaching from south, 7m away, aggressive.

What should the bot do?

---

ASSISTANT:
{
  "action": "continue",
  "target": "Goblin",
  "reasoning": "Combat going well (8s elapsed, 12s TTK estimated, on track). HP at 63% 
               still safe. Finish Goblin quickly then reassess. Poring is no threat. 
               Hornet is concerning but 7m gives time to finish current fight and 
               reposition if needed. Switching targets now wastes 8s of damage.",
  "priority": "high",
  "confidence": 0.85
}
```

---

## Updated Implementation Phases

### Phase 1: Core Analysis Engine (Week 1-2)
- [ ] Load rAthena database (YAML parser)
- [ ] Implement core formulas (damage, defense)
- [ ] Build calculator with element/size/race modifiers
- [ ] Create threat assessment algorithm
- [ ] Unit tests for calculations

### Phase 2: Strategic Analyzer (Week 2-3)
- [ ] Implement situation analysis
- [ ] Build threat scoring system
- [ ] Create recommendation engine
- [ ] Implement resource analysis
- [ ] Format output for LLM consumption

### Phase 3: Public API (Week 3-4)
- [ ] Design `pkg/ragnarokSDK` public interface
- [ ] Implement JSON serialization
- [ ] Create builder functions for requests
- [ ] Add documentation and examples
- [ ] (Optional) REST API wrapper

### Phase 4: Cognitive Integration (Week 4-5)
- [ ] Integrate with goKore cognitive system
- [ ] Build LLM context formatters
- [ ] Implement decision execution layer
- [ ] Add logging and metrics
- [ ] End-to-end testing with LLM

### Phase 5: Refinement (Week 5-6)
- [ ] Performance optimization and caching
- [ ] Equipment recommendation system
- [ ] Location analysis enhancements
- [ ] Multi-monster group analysis
- [ ] Strategic planning features

**Total: 5-6 weeks** for full cognitive analysis system

---

## Configuration

```yaml
# config.yaml
bot:
  cognitive:
    combat_strategy:
      enabled: true
      analysis_interval: 5s      # How often to run strategic analysis
      
      analyzer:
        database_path: "~/personal/rathena/db"
        mode: "re"
        cache_size: 1000
        cache_ttl: 300s           # Cache calculations for 5 minutes
      
      llm:
        provider: "openai"         # or "anthropic", "local", etc.
        model: "gpt-4"
        max_tokens: 500
        temperature: 0.7
        
      strategy:
        risk_tolerance: 0.65       # 0-1, how risky decisions can be
        efficiency_weight: 0.6     # Prioritize efficiency vs safety
        sustainability_weight: 0.4
        
      thresholds:
        critical_hp: 0.30          # Below 30% HP is critical
        retreat_threat: 7.0        # Threat level >7 = retreat
        min_win_probability: 0.60  # Need 60% win chance to engage risky target
```

---

## Success Criteria (Updated)

### MVP (Weeks 1-2)
- ✅ Load rAthena database
- ✅ Calculate damage accurately
- ✅ Provide threat assessment
- ✅ Generate JSON output for LLM

### Cognitive Integration (Weeks 3-4)
- ✅ LLM can parse analysis
- ✅ Strategic recommendations make sense
- ✅ Bot can execute LLM decisions
- ✅ Periodic analysis working (<10ms latency)

### Production (Weeks 5-6)
- ✅ LLM makes smart decisions
- ✅ Bot farms efficiently with LLM guidance
- ✅ Resource management working
- ✅ Multi-scenario testing passed

---

This design positions the IRO calculator as a **strategic intelligence module** that provides rich, contextual data to LLMs for cognitive decision-making, rather than a real-time combat controller.
