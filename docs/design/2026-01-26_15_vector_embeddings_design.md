# Vector Embeddings for Semantic Retrieval
## Enabling LLM-Powered Natural Language Search

**Date:** 2026-01-26  
**Status:** Design Phase  
**Epic:** Vector Search & Semantic Retrieval

---

## Executive Summary

This design document outlines the architecture for adding **vector embedding generation and semantic retrieval** capabilities to ragnaDataSDK. The goal is to enable LLMs to perform natural language queries over game data while maintaining the SDK's core philosophy of providing pure, factual data.

### Key Objectives

1. **Generate rich textual representations** of structured game data (monsters, items, combat results)
2. **Enable semantic search** via natural language queries
3. **Maintain hybrid approach**: Vector search + exact filtering
4. **Preserve SDK purity**: No AI/ML dependencies in core SDK
5. **Provide integration points** for external vector databases

---

## Design Philosophy

### ✅ What This Feature Does
- Generates embedding-ready text from structured data
- Provides optional vector database integration layer
- Enables semantic queries: "tanky fire demons good for farming"
- Combines fuzzy semantic search with exact numeric filters
- Enriches LLM context with both semantic and factual data

### ❌ What This Feature Does NOT Do
- Include embedding models in core SDK (remain lightweight)
- Make recommendations (maintains pure data philosophy)
- Replace existing search APIs (augments them)
- Require vector DB for basic SDK functionality

**The SDK provides embedding-ready data. External services handle vectorization and retrieval.**

---

## Problem Statement

### Current State

The SDK provides powerful exact-match search:
```go
query := MonsterSearchQuery{
    MinLevel: 20,
    MaxLevel: 30,
    Elements: []string{"Fire"},
    Races: []string{"Demon"},
}
results := sdk.SearchMonsters(query, FormulaModeRenewal)
```

**Limitations:**
- Requires structured queries with exact field names
- No semantic understanding of "beginner friendly" or "good drops"
- Cannot handle natural language: "monsters that are easy to farm for materials"
- LLMs must know exact schema to construct queries

### Desired State

Enable natural language semantic queries:
```
"Find beginner-friendly water monsters with valuable drops"
"Which fire demons around level 50 are tanky but slow?"
"Good farming targets for a level 30 swordsman"
```

These should combine:
- **Semantic matching**: "beginner-friendly", "tanky", "good drops"
- **Exact filtering**: level ranges, elements, races
- **Contextual understanding**: "for a swordsman" implies stat considerations

---

## Architecture Overview

### Three-Layer Design

```
┌─────────────────────────────────────────────────────────┐
│                    LLM Application                      │
│  (Makes semantic queries in natural language)          │
└───────────────────────┬─────────────────────────────────┘
                        │
                        │ Natural language query
                        │
┌───────────────────────▼─────────────────────────────────┐
│              Vector Database Layer                      │
│  (Pinecone, Weaviate, Qdrant, Chroma, etc.)           │
│  • Stores embeddings + metadata                        │
│  • Performs semantic search                            │
│  • Applies metadata filters                            │
└───────────────────────┬─────────────────────────────────┘
                        │
                        │ Returns matched IDs
                        │
┌───────────────────────▼─────────────────────────────────┐
│          ragnaDataSDK (Core - NEW Module)               │
│                                                          │
│  pkg/ragnarokSDK/embeddings/                           │
│  • GenerateMonsterEmbeddingText()                      │
│  • GenerateItemEmbeddingText()                         │
│  • GenerateMatchupEmbeddingText()                      │
│  • GenerateBatchEmbeddings()                           │
│                                                          │
│  Optional: pkg/ragnarokSDK/vectordb/                   │
│  • Interface for vector DB clients                     │
│  • Reference implementations                            │
└───────────────────────┬─────────────────────────────────┘
                        │
                        │ Queries raw data
                        │
┌───────────────────────▼─────────────────────────────────┐
│         Existing SDK Core (Unchanged)                   │
│  • Database (internal/database/)                        │
│  • Calculator (internal/calculator/)                    │
│  • Search (existing APIs)                               │
└─────────────────────────────────────────────────────────┘
```

---

## Detailed Design

### 1. Embedding Text Generation Module

**Location:** `pkg/ragnarokSDK/embeddings/`

This module generates **rich, natural language descriptions** of structured data optimized for embedding models.

#### 1.1 Monster Embedding Text

**Goal:** Convert structured monster data into semantic-rich text

```go
package embeddings

// MonsterEmbeddingText generates embedding-ready text for a monster
func (sdk *SDK) GenerateMonsterEmbeddingText(monsterID int, mode FormulaMode) (string, error)

// MonsterEmbeddingOptions controls text generation
type MonsterEmbeddingOptions struct {
    IncludeDrops        bool  // Include drop information
    IncludeSpawns       bool  // Include spawn locations
    IncludeDifficulty   bool  // Add difficulty context
    IncludeUsage        bool  // Add "good for farming/exp" hints
    MaxDrops            int   // Top N drops to include
    MaxSpawns           int   // Top N spawns to include
}
```

**Example Output:**

```text
Poring (ID: 1002) - Level 1 Monster

Type: Small plant-type creature with water element (level 1).

Stats Profile:
- Health: 55 HP (very low durability)
- Attack: 1-1 damage (minimal threat)
- Defense: 2 DEF (soft target)
- Magic Defense: 5 MDEF
- Primary Stats: 6 STR, 0 AGI, 6 DEX, 5 LUK

Combat Characteristics:
- Non-aggressive (passive)
- Does not assist other monsters
- Small size (easily surrounded)
- Water element: Weak to wind attacks, resistant to fire

Drops:
- Jellopy: 70% drop rate (common material)
- Sticky Mucus: 40% drop rate
- Apple: 10% drop rate (consumable)
- Empty Bottle: 15% drop rate
- Poring Card: 0.01% drop rate (collector item)

Spawn Locations:
- Prontera Fields (prt_fild08): 50 spawns
- Culvert (prt_sewers): 30 spawns
- Izlude Fields (izlude_b): 25 spawns

Experience:
- Base EXP: 150 (low)
- Job EXP: 40 (low)

Usage Context:
Beginner-friendly target. Very low HP makes this an ideal first monster for new characters.
Popular for farming Jellopy (used in many quests). Common in starter areas. 
Water element provides elemental training opportunities. Passive behavior allows safe
hunting without aggro concerns.

Difficulty: Trivial for any character level 1+
Farming Value: High (abundant spawns, valuable common drops)
```

**Key Features:**
- ✅ Natural language descriptions
- ✅ Contextual qualifiers ("very low", "minimal threat", "beginner-friendly")
- ✅ Implied semantic relationships (water → weak to wind)
- ✅ Usage hints (farming, exp, elemental training)
- ✅ All factual data preserved

#### 1.2 Item Embedding Text

```go
// GenerateItemEmbeddingText creates embedding text for an item
func (sdk *SDK) GenerateItemEmbeddingText(itemID int) (string, error)
```

**Example Output:**

```text
Falchion (ID: 1104) - One-Handed Sword

Equipment Type: Weapon (One-Handed Sword)
Attack Power: 39
Required Level: 4
Weight: 60
Weapon Level: 1

Stats Provided:
None (pure damage weapon)

Refineable: Yes (can be upgraded via NPC)
Slots: 3 (accepts 3 cards)

Usable By:
- Swordsman class tree (Swordsman, Knight, Crusader)
- Merchant class tree (Merchant, Blacksmith, Alchemist)
- Thief class tree (Thief, Assassin, Rogue)
- Novice

Acquisition:
- Dropped by: Bigfoot (10%), Metaller (8%), Mummy (5%)
- NPC Price: 3,000 zeny (buy) / 1,500 zeny (sell)
- Quest Reward: Swordsman Job Change Quest (alternative)

Usage Context:
Early-game weapon for physical attackers. Strong choice for levels 4-20.
Three slots make this excellent for card customization. Affordable price
makes it accessible for new characters. Wide job compatibility.

Best For: Early-game swordsmen, merchants, thieves
Upgrade Path: Replace with Blade (Level 4+) or Katana (Level 4+) for higher damage
Card Recommendations: Consider damage-boosting cards or element cards
```

#### 1.3 Combat Matchup Embedding Text

**Goal:** Semantic search over combat analysis results

```go
// GenerateMatchupEmbeddingText creates embedding text for combat analysis
func (sdk *SDK) GenerateMatchupEmbeddingText(matchup *MatchupResult) (string, error)
```

**Example Output:**

```text
Combat Analysis: Level 25 Swordsman vs Orc Warrior (Level 44)

Monster: Orc Warrior
- Level 44 medium earth-type humanoid
- 1,434 HP (moderate durability)
- High STR (strong physical attacks)
- Aggressive behavior (will initiate combat)

Player Profile: Level 25 Swordsman
- STR-focused build (40 STR)
- Using Falchion +5 (equipped weapon)
- 1,200 HP / 45 DEF

Damage Analysis:
- Player deals 85-125 damage per hit (average: 105)
- Monster deals 35-50 damage per hit (average: 42.5)
- Player hit rate: 78% (acceptable accuracy)
- Monster hit rate: 65% (moderate threat)

Combat Projections:
- Time to kill: 18.5 seconds (13.7 successful hits needed)
- Player survival rate: 72% (moderate risk)
- Overall success rate: 56% (challenging encounter)
- Experience per second: 129 base EXP/s (if successful)

Risk Assessment:
This is a CHALLENGING fight for a level 25 swordsman. Success rate of 56% indicates
high risk. Monster's 65% hit rate and 42.5 damage per hit pose significant threat.
Consider fighting in a safer environment or with healing items.

Viability: Moderate (proceed with caution)
Recommended: Better suited for level 30+ characters or party situations
Alternative: Consider lower-level humanoids like Orc Skeleton (Level 28)
```

**Usage in RAG:**

LLM can now answer:
- "Is Orc Warrior safe for me at level 25?" → Semantic search finds this matchup
- "What monsters challenge but don't overwhelm a level 25 swordsman?" → Success rate 40-70%

---

### 2. Text Generation Strategy

#### 2.1 Information Architecture

Each embedding text contains **5 layers**:

1. **Identity Layer** (Who/What)
   - Name, ID, level, type
   - Core classification (race, element, size)

2. **Factual Stats Layer** (Numbers)
   - Raw numbers with context
   - "1,434 HP (moderate durability)" vs just "1434"

3. **Semantic Qualifiers Layer** (Descriptive)
   - "very low", "minimal threat", "high value"
   - "beginner-friendly", "tanky", "glass cannon"

4. **Relationship Layer** (Connections)
   - Drops, spawns, weaknesses
   - "Water element: weak to wind, resistant to fire"

5. **Usage Context Layer** (Strategic)
   - "Good for farming materials"
   - "Popular training spot"
   - "Requires healing items"

#### 2.2 Semantic Enhancement Rules

Transform raw data into semantic meaning:

| Raw Data | Semantic Enhancement |
|----------|---------------------|
| HP: 55 (level 1) | "very low durability", "one-shot candidate" |
| HP: 5000 (level 30) | "tanky", "high durability", "requires sustained DPS" |
| ATK: 200, ASPD: 150 | "glass cannon - high burst damage, low defense" |
| Drop rate: 70% | "common drop", "farmable", "reliable source" |
| Drop rate: 0.01% | "rare drop", "collector item", "low farm efficiency" |
| Aggro: Yes, Assist: Yes | "dangerous when grouped", "high aggro risk" |
| Element: Fire | "weak to water attacks, resistant to earth" |
| Race: Demon | "weak to holy property, damaged by angelus" |

#### 2.3 Context Window Optimization

**Problem:** Embedding models have token limits (8k for OpenAI ada-002)

**Solution:** Tiered text generation

```go
type EmbeddingVerbosity int

const (
    VerbosityMinimal  EmbeddingVerbosity = iota  // ~200 tokens - core facts only
    VerbosityStandard                              // ~500 tokens - balanced (default)
    VerbosityDetailed                              // ~1000 tokens - comprehensive
    VerbosityMaximum                               // ~2000 tokens - everything
)

options := MonsterEmbeddingOptions{
    Verbosity: VerbosityStandard,
    IncludeDrops: true,
    MaxDrops: 5,  // Top 5 drops only
}
```

---

### 3. Vector Database Integration Layer

**Location:** `pkg/ragnarokSDK/vectordb/` (optional)

Provides **interface** for vector DB clients without forcing dependencies.

#### 3.1 Core Interface

```go
package vectordb

// VectorStore defines the interface for vector database operations
type VectorStore interface {
    // Insert stores embeddings with metadata
    Insert(ctx context.Context, records []VectorRecord) error
    
    // Search performs semantic search with optional filters
    Search(ctx context.Context, query SearchQuery) (*SearchResults, error)
    
    // Update updates existing vectors or metadata
    Update(ctx context.Context, id string, record VectorRecord) error
    
    // Delete removes vectors by ID
    Delete(ctx context.Context, ids []string) error
    
    // CreateIndex initializes vector index with schema
    CreateIndex(ctx context.Context, config IndexConfig) error
}

// VectorRecord represents a single embedded entity
type VectorRecord struct {
    ID          string                 // "monster_1002", "item_1104"
    Vector      []float64              // Embedding vector
    Text        string                 // Original text used for embedding
    Metadata    map[string]interface{} // Filterable metadata
    EntityType  string                 // "monster", "item", "matchup"
}

// SearchQuery defines semantic search parameters
type SearchQuery struct {
    Vector      []float64              // Query embedding
    Text        string                 // Or query text (if DB handles embedding)
    Filters     map[string]interface{} // Metadata filters
    Limit       int                    // Max results
    MinScore    float64                // Similarity threshold
}

// SearchResults contains matched records
type SearchResults struct {
    Matches []SearchMatch
    Took    time.Duration
}

// SearchMatch represents a single result
type SearchMatch struct {
    ID          string
    Score       float64  // Similarity score (0-1)
    Text        string
    Metadata    map[string]interface{}
}
```

#### 3.2 Reference Implementations

Provide **optional** adapters for popular vector DBs:

```go
// pkg/ragnarokSDK/vectordb/pinecone/
type PineconeStore struct { ... }

// pkg/ragnarokSDK/vectordb/weaviate/
type WeaviateStore struct { ... }

// pkg/ragnarokSDK/vectordb/qdrant/
type QdrantStore struct { ... }

// pkg/ragnarokSDK/vectordb/chroma/
type ChromaStore struct { ... }
```

**Import Strategy:**
```go
// Core SDK has no dependencies
import "github.com/yourusername/ragnaDataSDK/pkg/ragnarokSDK"

// Optional: Import vector DB adapter
import "github.com/yourusername/ragnaDataSDK/pkg/ragnarokSDK/vectordb/pinecone"
```

---

### 4. Metadata Schema for Hybrid Search

**Critical:** Store both embeddings AND structured metadata for exact filtering

#### 4.1 Monster Metadata

```go
type MonsterMetadata struct {
    // Identity
    ID        int    `json:"id"`
    Name      string `json:"name"`
    AegisName string `json:"aegis_name"`
    
    // Exact filters
    Level         int      `json:"level"`
    MinLevel      int      `json:"min_level"`  // For range queries
    MaxLevel      int      `json:"max_level"`
    HP            int      `json:"hp"`
    Element       string   `json:"element"`
    ElementLevel  int      `json:"element_level"`
    Race          string   `json:"race"`
    Size          string   `json:"size"`
    
    // Behavioral
    IsAggressive  bool     `json:"is_aggressive"`
    CanAssist     bool     `json:"can_assist"`
    CanMove       bool     `json:"can_move"`
    
    // Farming metrics
    BaseExpPerHP  float64  `json:"base_exp_per_hp"`  // Exp efficiency
    JobExpPerHP   float64  `json:"job_exp_per_hp"`
    HasValuableDrops bool  `json:"has_valuable_drops"`  // Drop > 10k zeny
    
    // Spawn data
    SpawnMaps     []string `json:"spawn_maps"`
    TotalSpawns   int      `json:"total_spawns"`
    
    // Difficulty (computed)
    DifficultyTier string  `json:"difficulty_tier"`  // "trivial", "easy", "medium", "hard", "boss"
    
    // Formula mode
    Mode          string   `json:"mode"`  // "renewal" or "classic"
}
```

#### 4.2 Item Metadata

```go
type ItemMetadata struct {
    ID          int      `json:"id"`
    Name        string   `json:"name"`
    AegisName   string   `json:"aegis_name"`
    Type        string   `json:"type"`      // "Weapon", "Armor", "Consumable"
    SubType     string   `json:"sub_type"`  // "1hSword", "Armor", "Healing"
    
    // Stats
    Attack      int      `json:"attack"`
    Defense     int      `json:"defense"`
    RequiredLevel int    `json:"required_level"`
    
    // Features
    Refineable  bool     `json:"refineable"`
    Slots       int      `json:"slots"`
    
    // Value
    NPCPrice    int      `json:"npc_price"`
    ValueTier   string   `json:"value_tier"`  // "cheap", "moderate", "expensive", "rare"
    
    // Usability
    UsableByJobs []string `json:"usable_by_jobs"`
    
    // Acquisition
    IsQuestReward bool   `json:"is_quest_reward"`
    IsDroppable   bool   `json:"is_droppable"`
}
```

#### 4.3 Matchup Metadata

```go
type MatchupMetadata struct {
    // Identity
    CharacterLevel int    `json:"character_level"`
    CharacterJob   string `json:"character_job"`
    MonsterID      int    `json:"monster_id"`
    MonsterName    string `json:"monster_name"`
    MonsterLevel   int    `json:"monster_level"`
    
    // Results
    SuccessRate    float64 `json:"success_rate"`  // 0.0 - 1.0
    TimeToKill     float64 `json:"time_to_kill"`  // seconds
    SurvivalRate   float64 `json:"survival_rate"`
    
    // Efficiency
    ExpPerSecond   float64 `json:"exp_per_second"`
    
    // Classification
    ViabilityTier  string  `json:"viability_tier"`  // "trivial", "easy", "moderate", "challenging", "dangerous"
    
    // Context
    Mode           string  `json:"mode"`  // "renewal" or "classic"
}
```

#### 4.4 Hybrid Search Example

```go
// LLM query: "Find tanky water monsters around level 30 good for farming"

query := SearchQuery{
    Text: "tanky water monsters good for farming valuable drops",  // Semantic
    Filters: map[string]interface{}{
        "level": map[string]int{"$gte": 25, "$lte": 35},          // Exact range
        "element": "Water",                                         // Exact match
        "has_valuable_drops": true,                                 // Boolean filter
        "hp": map[string]int{"$gte": 2000},                        // "Tanky" → HP filter
    },
    Limit: 10,
}

results := vectorStore.Search(ctx, query)
// Returns: Monster IDs with high semantic + filter match

// Then fetch full data
fullData := sdk.GetMonsters(results.GetIDs())
```

---

### 5. Workflow & Integration Patterns

#### 5.1 Pattern 1: External Embedding Service

**Use case:** Production with OpenAI, Cohere, etc.

```
┌──────────────┐
│ Application  │
└──────┬───────┘
       │
       │ 1. Generate embedding text
       ▼
┌─────────────────────┐
│   ragnaDataSDK      │
│ embeddings.Generate │
└──────┬──────────────┘
       │
       │ 2. Returns text
       ▼
┌─────────────────────┐
│  OpenAI API         │
│  text-embedding-3   │
└──────┬──────────────┘
       │
       │ 3. Returns vector
       ▼
┌─────────────────────┐
│  Pinecone/Weaviate  │
│  Store + Metadata   │
└─────────────────────┘
```

**Code:**
```go
// 1. Generate embedding text
text, _ := sdk.GenerateMonsterEmbeddingText(1002, FormulaModeRenewal)

// 2. Embed via OpenAI (external)
embedding := openai.CreateEmbedding(text)

// 3. Store in vector DB with metadata
record := VectorRecord{
    ID: "monster_1002",
    Vector: embedding,
    Text: text,
    Metadata: extractMonsterMetadata(sdk.GetMonster(1002)),
}
vectorDB.Insert(ctx, []VectorRecord{record})
```

#### 5.2 Pattern 2: Batch Ingestion Pipeline

**Use case:** Embed entire database for semantic search

```go
// Batch embed all monsters
monsters, _ := sdk.ListAllMonsters(FormulaModeRenewal)

for _, monster := range monsters {
    text, _ := sdk.GenerateMonsterEmbeddingText(monster.ID, FormulaModeRenewal)
    
    // Embed (external service)
    embedding := embeddingService.Embed(text)
    
    // Insert with metadata
    vectorDB.Insert(ctx, VectorRecord{
        ID: fmt.Sprintf("monster_%d", monster.ID),
        Vector: embedding,
        Text: text,
        Metadata: map[string]interface{}{
            "id": monster.ID,
            "name": monster.Name,
            "level": monster.Level,
            "element": monster.Element,
            "race": monster.Race,
            "hp": monster.HP,
            "is_aggressive": monster.Mode.IsAggressive,
            "has_valuable_drops": calculateHasValuableDrops(monster),
        },
    })
}
```

#### 5.3 Pattern 3: LLM RAG Query

**Use case:** LLM answers user query with semantic + exact data

```python
# User asks LLM: "What should I hunt at level 25 as a swordsman?"

def answer_hunting_query(user_query, character_level, character_job):
    # 1. LLM decomposes query
    semantic_query = "monsters suitable for hunting"
    filters = {
        "level": {"$gte": character_level - 5, "$lte": character_level + 10},
        "success_rate": {"$gte": 0.6},  # If matchups pre-computed
    }
    
    # 2. Semantic search in vector DB
    results = vector_db.search(
        text=semantic_query,
        filters=filters,
        limit=10
    )
    
    # 3. Fetch full data from SDK
    monster_ids = [r.metadata["id"] for r in results.matches]
    monsters = sdk.get_monsters(monster_ids)
    
    # 4. Compute matchups for character
    matchups = sdk.calculate_batch(monster_ids, {
        "level": character_level,
        "job": character_job,
        "str": 40,  # Example stats
        # ...
    })
    
    # 5. LLM synthesizes answer with full context
    context = {
        "monsters": monsters,
        "matchups": matchups,
        "character": {"level": character_level, "job": character_job}
    }
    
    return llm.complete(context + user_query)
```

---

## Implementation Plan

### Phase 1: Embedding Text Generation (Week 1)

**Goals:**
- ✅ Core embedding text generation
- ✅ Monster, Item, Matchup text generators
- ✅ Verbosity controls
- ✅ Unit tests

**Deliverables:**
```
pkg/ragnarokSDK/embeddings/
├── embeddings.go           # Public API
├── monster_text.go         # Monster text generation
├── item_text.go            # Item text generation
├── matchup_text.go         # Matchup text generation
├── options.go              # Configuration options
├── templates.go            # Text templates
└── embeddings_test.go      # Tests (100% coverage)
```

**Success Criteria:**
- Generate high-quality embedding text for all entity types
- Configurable verbosity levels
- All tests passing
- Documentation complete

---

### Phase 2: Vector DB Interface (Week 2)

**Goals:**
- ✅ Define VectorStore interface
- ✅ Create metadata schemas
- ✅ Implement reference adapter (Pinecone or Weaviate)
- ✅ Integration tests

**Deliverables:**
```
pkg/ragnarokSDK/vectordb/
├── interface.go            # VectorStore interface
├── types.go                # VectorRecord, SearchQuery, etc.
├── metadata.go             # Metadata schemas
├── pinecone/
│   ├── client.go           # Pinecone adapter
│   └── client_test.go
└── vectordb_test.go        # Integration tests
```

**Success Criteria:**
- Clean interface for vector DB operations
- At least one working adapter
- Hybrid search (semantic + filters) working
- Integration tests with real vector DB (Docker)

---

### Phase 3: Examples & Documentation (Week 3)

**Goals:**
- ✅ Complete working examples
- ✅ RAG pipeline example
- ✅ Batch ingestion scripts
- ✅ LLM integration guide

**Deliverables:**
```
examples/
├── embeddings/
│   ├── generate_text.go         # Basic text generation
│   ├── batch_ingest.go          # Ingest all monsters
│   ├── semantic_search.go       # Semantic search demo
│   └── rag_pipeline.go          # Full RAG example
docs/
├── EMBEDDINGS_GUIDE.md          # User guide
├── VECTOR_DB_SETUP.md           # Setup instructions
└── RAG_INTEGRATION.md           # LLM integration patterns
```

**Success Criteria:**
- All examples run successfully
- Documentation covers all use cases
- Clear setup instructions for popular vector DBs
- LLM integration patterns documented

---

## Technical Specifications

### 6.1 Embedding Text Format

**Template Structure:**

```go
const monsterEmbeddingTemplate = `
{{.Name}} (ID: {{.ID}}) - Level {{.Level}} Monster

Type: {{.Size}} {{.Race}}-type creature with {{.Element}} element (level {{.ElementLevel}}).

Stats Profile:
- Health: {{.HP}} HP {{.HPQualifier}}
- Attack: {{.ATK}}-{{.ATK2}} damage {{.ATKQualifier}}
- Defense: {{.DEF}} DEF {{.DEFQualifier}}
- Magic Defense: {{.MDEF}} MDEF
- Primary Stats: {{.STR}} STR, {{.AGI}} AGI, {{.DEX}} DEX, {{.LUK}} LUK

Combat Characteristics:
- {{.AggroDescription}}
- {{.AssistDescription}}
- {{.SizeDescription}}
- {{.ElementDescription}}

{{if .IncludeDrops}}
Drops:
{{range .TopDrops}}
- {{.ItemName}}: {{.DropRate}}% drop rate {{.DropQualifier}}
{{end}}
{{end}}

{{if .IncludeSpawns}}
Spawn Locations:
{{range .TopSpawns}}
- {{.MapName}}: {{.Count}} spawns
{{end}}
{{end}}

Experience:
- Base EXP: {{.BaseExp}} {{.ExpQualifier}}
- Job EXP: {{.JobExp}} {{.ExpQualifier}}

Usage Context:
{{.UsageContext}}

Difficulty: {{.DifficultyTier}}
Farming Value: {{.FarmingValue}}
`
```

### 6.2 Semantic Qualifier Functions

```go
// HPQualifier converts raw HP to semantic description
func HPQualifier(hp, level int) string {
    hpPerLevel := float64(hp) / float64(level)
    
    switch {
    case hpPerLevel < 50:
        return "(very low durability)"
    case hpPerLevel < 100:
        return "(low durability)"
    case hpPerLevel < 200:
        return "(moderate durability)"
    case hpPerLevel < 400:
        return "(high durability)"
    default:
        return "(very high durability - tanky)"
    }
}

// ATKQualifier converts raw ATK to semantic description
func ATKQualifier(atk, level int) string {
    atkPerLevel := float64(atk) / float64(level)
    
    switch {
    case atkPerLevel < 2:
        return "(minimal threat)"
    case atkPerLevel < 5:
        return "(low threat)"
    case atkPerLevel < 10:
        return "(moderate threat)"
    case atkPerLevel < 20:
        return "(high threat)"
    default:
        return "(very high threat - dangerous)"
    }
}

// DifficultyTier calculates overall difficulty
func DifficultyTier(monster *Monster) string {
    score := 0
    
    // HP contribution
    if monster.HP < 100 {
        score += 0
    } else if monster.HP < 1000 {
        score += 1
    } else if monster.HP < 5000 {
        score += 2
    } else {
        score += 3
    }
    
    // ATK contribution
    if monster.ATK < 50 {
        score += 0
    } else if monster.ATK < 150 {
        score += 1
    } else if monster.ATK < 300 {
        score += 2
    } else {
        score += 3
    }
    
    // Behavioral modifiers
    if monster.Mode.IsAggressive {
        score += 1
    }
    if monster.Mode.CanAssist {
        score += 1
    }
    
    switch {
    case score <= 1:
        return "Trivial"
    case score <= 3:
        return "Easy"
    case score <= 5:
        return "Medium"
    case score <= 7:
        return "Hard"
    default:
        return "Boss-tier"
    }
}
```

### 6.3 Performance Targets

| Operation | Target | Notes |
|-----------|--------|-------|
| Generate single monster text | < 1ms | No external calls |
| Generate batch (100 monsters) | < 50ms | Parallel processing |
| Vector DB insertion (single) | < 10ms | Depends on DB |
| Vector DB insertion (batch 100) | < 200ms | Batched writes |
| Semantic search query | < 50ms | Depends on DB & index size |
| Hybrid search (semantic + filters) | < 100ms | Combined query |
| Full RAG pipeline (query → results) | < 500ms | End-to-end |

---

## Testing Strategy

### 7.1 Unit Tests

```go
// embeddings_test.go

func TestGenerateMonsterEmbeddingText(t *testing.T) {
    tests := []struct{
        name      string
        monsterID int
        options   MonsterEmbeddingOptions
        contains  []string  // Must contain these phrases
        notContains []string // Must NOT contain these
    }{
        {
            name: "Poring basic embedding",
            monsterID: 1002,
            options: MonsterEmbeddingOptions{
                Verbosity: VerbosityStandard,
            },
            contains: []string{
                "Poring",
                "Level 1",
                "water element",
                "plant-type",
                "beginner-friendly",
            },
        },
        {
            name: "Verbosity minimal",
            monsterID: 1002,
            options: MonsterEmbeddingOptions{
                Verbosity: VerbosityMinimal,
            },
            contains: []string{"Poring", "Level 1"},
            notContains: []string{"Usage Context", "Spawn Locations"},
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            text, err := sdk.GenerateMonsterEmbeddingText(tt.monsterID, tt.options)
            require.NoError(t, err)
            
            for _, phrase := range tt.contains {
                assert.Contains(t, text, phrase)
            }
            
            for _, phrase := range tt.notContains {
                assert.NotContains(t, text, phrase)
            }
        })
    }
}

func TestHPQualifier(t *testing.T) {
    tests := []struct{
        hp       int
        level    int
        expected string
    }{
        {55, 1, "(low durability)"},
        {5000, 50, "(moderate durability)"},
        {50000, 99, "(very high durability - tanky)"},
    }
    
    for _, tt := range tests {
        result := HPQualifier(tt.hp, tt.level)
        assert.Contains(t, result, tt.expected)
    }
}
```

### 7.2 Integration Tests

```go
// vectordb_test.go

func TestHybridSearch(t *testing.T) {
    // Setup: Start Qdrant in Docker
    vectorDB := setupQdrantContainer(t)
    defer vectorDB.Close()
    
    // Ingest test data
    monsters := []int{1002, 1113, 1150} // Poring, Drops, Medusa
    for _, id := range monsters {
        text, _ := sdk.GenerateMonsterEmbeddingText(id, FormulaModeRenewal)
        embedding := testEmbedding(text)
        
        vectorDB.Insert(ctx, VectorRecord{
            ID: fmt.Sprintf("monster_%d", id),
            Vector: embedding,
            Metadata: extractMetadata(sdk.GetMonster(id)),
        })
    }
    
    // Test semantic + filter search
    results, err := vectorDB.Search(ctx, SearchQuery{
        Text: "beginner friendly water creature",
        Filters: map[string]interface{}{
            "level": map[string]int{"$lte": 10},
            "element": "Water",
        },
        Limit: 5,
    })
    
    require.NoError(t, err)
    assert.Len(t, results.Matches, 1)
    assert.Equal(t, "monster_1002", results.Matches[0].ID) // Should match Poring
}
```

### 7.3 End-to-End Tests

```python
# test_rag_pipeline.py

def test_llm_rag_hunting_query():
    """Test full RAG pipeline with LLM"""
    
    # User query
    query = "What should I hunt at level 25 as a swordsman for experience?"
    
    # 1. Semantic search
    results = vector_db.search(
        text="good experience targets for level 25 melee fighter",
        filters={"level": {"$gte": 20, "$lte": 35}},
        limit=10
    )
    
    # 2. Fetch full data
    monster_ids = [r.metadata["id"] for r in results.matches]
    monsters = sdk.get_monsters(monster_ids)
    
    # 3. Calculate matchups
    matchups = sdk.calculate_batch(monster_ids, {
        "level": 25,
        "job": "Swordsman",
        "str": 40,
        # ...
    })
    
    # 4. LLM synthesizes answer
    context = format_context(monsters, matchups)
    response = llm.complete(context + query)
    
    # Assertions
    assert "Orc Skeleton" in response or "Orc Warrior" in response
    assert "success rate" in response.lower()
    assert "experience per second" in response.lower()
```

---

## Migration & Backwards Compatibility

### 8.1 Zero Breaking Changes

The embeddings module is **additive only**:

```go
// Existing code continues to work unchanged
sdk, _ := ragnarokSDK.NewSDK(config)
monsters, _ := sdk.SearchMonsters(query, mode)

// New functionality is opt-in
embeddingText, _ := sdk.GenerateMonsterEmbeddingText(1002, mode)
```

### 8.2 Dependency Management

**Core SDK:** No new dependencies

**Optional modules:**
```go
// go.mod (if using vector DB adapters)

// Optional - only if imported
require (
    github.com/pinecone-io/go-pinecone v1.0.0  // Optional
    github.com/weaviate/weaviate-go-client v4.0.0  // Optional
)
```

---

## Security & Privacy Considerations

### 9.1 Data Exposure

**Risk:** Embedding text may expose information not intended for public consumption

**Mitigation:**
- Generate text only from public rAthena database (already public)
- No user data in embeddings
- Configurable verbosity to control information density

### 9.2 Vector Database Access

**Risk:** Unauthorized access to vector DB could leak game data

**Mitigation:**
- Vector DB credentials managed by application (not SDK)
- SDK provides interface, not storage
- Application responsible for access control

### 9.3 Embedding Costs

**Risk:** External embedding APIs (OpenAI) have costs

**Mitigation:**
- Batch embedding during ingestion (one-time cost)
- Cache embeddings in vector DB
- Provide cost estimation tools

```go
// Cost estimation helper
func EstimateBatchEmbeddingCost(entityCount int, embeddingService string) float64 {
    // OpenAI ada-002: $0.0001 per 1K tokens
    // Assume ~500 tokens per entity (standard verbosity)
    tokensPerEntity := 500
    totalTokens := entityCount * tokensPerEntity
    
    switch embeddingService {
    case "openai-ada-002":
        return float64(totalTokens) / 1000.0 * 0.0001
    case "openai-text-embedding-3-small":
        return float64(totalTokens) / 1000.0 * 0.00002
    default:
        return 0
    }
}

// Example: 3000 monsters × $0.0001/1K tokens × 500 tokens = $0.15
cost := EstimateBatchEmbeddingCost(3000, "openai-ada-002")
fmt.Printf("Estimated cost: $%.2f\n", cost)  // $0.15
```

---

## Success Metrics

### 10.1 Technical Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Embedding text generation speed | < 1ms per entity | Benchmark tests |
| Text quality score | > 0.8 (semantic coherence) | LLM evaluation |
| Search relevance @ k=10 | > 0.85 (nDCG) | Relevance testing |
| Hybrid search precision | > 0.90 | Manual validation |
| Test coverage | > 90% | go test -cover |

### 10.2 User Experience Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Query response time (end-to-end) | < 500ms | Integration tests |
| Semantic search accuracy | > 85% correct results | User testing |
| False positive rate | < 10% | Manual review |
| Documentation completeness | 100% API coverage | Doc review |

### 10.3 Adoption Metrics

| Metric | Target | Measurement |
|--------|--------|-------------|
| Example success rate | 100% run without errors | CI/CD |
| Integration ease | < 1 hour setup time | User feedback |
| Vector DB compatibility | >= 3 DBs supported | Adapters |

---

## Future Enhancements

### Phase 4+: Advanced Features (Post-MVP)

1. **Fine-Tuned Embeddings**
   - Train custom embedding model on Ragnarok domain
   - Better semantic understanding of game-specific terms
   - "MVP", "mini-boss", "farming", "grinding"

2. **Multi-Modal Embeddings**
   - Combine text + structured numeric features
   - Improve ranking for hybrid queries

3. **Semantic Caching**
   - Cache embeddings for common queries
   - Reduce API calls to external services

4. **Query Expansion**
   - Auto-expand queries: "tanky" → "high HP, high DEF"
   - Synonym handling: "mage" → "magician", "wizard"

5. **Embeddings API Endpoint**
   - RESTful API for embedding generation
   - gRPC service for high-performance access

6. **Monitoring & Analytics**
   - Track query patterns
   - Identify low-quality embeddings
   - Optimize text generation based on usage

---

## Appendix

### A. Glossary

| Term | Definition |
|------|------------|
| **Embedding** | Dense vector representation of text/data in semantic space |
| **Vector Database** | Database optimized for storing and searching embeddings |
| **Semantic Search** | Search based on meaning rather than exact keywords |
| **Hybrid Search** | Combines semantic search with exact metadata filtering |
| **RAG** | Retrieval-Augmented Generation - LLM pattern using external data |
| **Metadata** | Structured data stored alongside embeddings for filtering |
| **nDCG** | Normalized Discounted Cumulative Gain - relevance metric |

### B. References

**Vector Databases:**
- [Pinecone Documentation](https://docs.pinecone.io/)
- [Weaviate Documentation](https://weaviate.io/developers/weaviate)
- [Qdrant Documentation](https://qdrant.tech/documentation/)
- [Chroma Documentation](https://docs.trychroma.com/)

**Embedding Models:**
- [OpenAI Embeddings](https://platform.openai.com/docs/guides/embeddings)
- [Cohere Embeddings](https://docs.cohere.com/docs/embeddings)
- [Sentence Transformers](https://www.sbert.net/)

**RAG Patterns:**
- [LangChain RAG](https://python.langchain.com/docs/use_cases/question_answering/)
- [LlamaIndex](https://docs.llamaindex.ai/en/stable/)

### C. Code Examples Reference

All code examples in this document are for **illustration purposes**. 
Production implementations will follow project standards and include:
- Complete error handling
- Comprehensive logging
- Performance benchmarks
- Full test coverage
- API documentation

---

## Document History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-26 | OpenCode AI | Initial design document |

---

## Approval & Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Lead Developer | TBD | | |
| Technical Reviewer | TBD | | |
| Product Owner | TBD | | |

---

**End of Design Document**
