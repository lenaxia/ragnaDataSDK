# Vector Embeddings Module

Transform structured Ragnarok Online game data into rich, semantic text for AI/LLM applications.

## Overview

The `embeddings` package generates embedding-ready natural language descriptions from structured game data (monsters, items, combat results). This enables:

- **Semantic Search**: Query monsters with natural language like "tanky fire demons good for farming"
- **RAG Pipelines**: Provide rich context to LLMs for intelligent game assistance
- **Hybrid Search**: Combine fuzzy semantic matching with exact attribute filtering
- **Vector Databases**: Ready for Pinecone, Weaviate, Qdrant, Chroma, etc.

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
    "github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK/embeddings"
)

func main() {
    // Initialize SDK
    config := ragnarokSDK.DefaultConfig("./test/fixtures")
    sdk, _ := ragnarokSDK.NewSDK(config)
    defer sdk.Close()

    // Create embedding generator
    generator := embeddings.NewGenerator(sdk)

    // Generate embedding text for Poring (monster ID 1002)
    text, _ := generator.MonsterEmbeddingText(
        1002, 
        ragnarokSDK.FormulaModeRenewal, 
        nil, // Use default options
    )

    fmt.Println(text)
    // Output:
    // Poring (ID: 1002) - Level 1 Monster
    // 
    // Type: Medium plant-type creature with water element (level 1).
    // 
    // Stats Profile:
    // - Health: 55 HP (low durability)
    // - Attack: 1-1 damage (minimal threat)
    // ...
}
```

## Features

### 🎯 Semantic Enhancement

Converts raw numbers into meaningful descriptions:

| Raw Data | Semantic Text |
|----------|---------------|
| `HP: 55, Level: 1` | "55 HP (low durability)" |
| `ATK: 1, Level: 1` | "1-1 damage (minimal threat)" |
| `Drop rate: 0.70` | "70.0% drop rate (common drop)" |
| `Element: Water` | "Weak to wind attacks, resistant to fire" |

### 📊 Multiple Verbosity Levels

Control text length based on your needs:

```go
// Minimal: ~200 chars - Core facts only
options := &embeddings.MonsterEmbeddingOptions{
    Verbosity: embeddings.VerbosityMinimal,
}

// Standard: ~500 chars - Balanced (default)
options := &embeddings.MonsterEmbeddingOptions{
    Verbosity: embeddings.VerbosityStandard,
}

// Detailed: ~1000 chars - Comprehensive
options := &embeddings.MonsterEmbeddingOptions{
    Verbosity: embeddings.VerbosityDetailed,
}

// Maximum: ~2000 chars - Exhaustive
options := &embeddings.MonsterEmbeddingOptions{
    Verbosity: embeddings.VerbosityMaximum,
}
```

### ⚙️ Flexible Options

Customize what's included:

```go
options := &embeddings.MonsterEmbeddingOptions{
    Verbosity:     embeddings.VerbosityStandard,
    IncludeDrops:  true,  // Include drop information
    IncludeSpawns: false, // Exclude spawn locations
    IncludeUsage:  true,  // Include usage context
    MaxDrops:      5,     // Top 5 drops only
    MaxSpawns:     3,     // Top 3 spawn locations
}

text, _ := generator.MonsterEmbeddingText(1002, mode, options)
```

## Example Output

### Standard Verbosity (Default)

```
Poring (ID: 1002) - Level 1 Monster

Type: Medium plant-type creature with water element (level 1).

Stats Profile:
- Health: 55 HP (low durability)
- Attack: 1-1 damage (minimal threat)
- Defense: 2 DEF (soft target)
- Magic Defense: 5 MDEF
- Primary Stats: 6 STR, 0 AGI, 6 DEX, 5 LUK

Combat Characteristics:
- Non-aggressive (passive)
- Does not assist other monsters
- Medium size
- Water element: Weak to wind attacks, resistant to fire

Drops:
- Jellopy: 70.0% drop rate (common drop)
- Apple: 10.0% drop rate (rare drop)
- Wing_Of_Fly: 5.0% drop rate (rare drop)
- Sticky_Mucus: 4.0% drop rate (very rare drop)
- Apple: 1.5% drop rate (very rare drop)

Experience:
- Base EXP: 150 (high)
- Job EXP: 40 (low)

Usage Context:
Beginner-friendly target. Very low HP makes this an ideal first monster 
for new characters. Popular farming target due to valuable drops and/or 
good experience. Reliable source of Jellopy.

Difficulty: Trivial
Farming Value: High
```

## Integration with Vector Databases

### Step 1: Generate Embedding Text

```go
text, _ := generator.MonsterEmbeddingText(1002, mode, options)
```

### Step 2: Embed with External Service

```go
// Use OpenAI, Cohere, or any embedding service
embedding := openai.CreateEmbedding(ctx, openai.EmbeddingRequest{
    Model: "text-embedding-3-small",
    Input: []string{text},
})
```

### Step 3: Store in Vector DB

```go
// Example with Pinecone
vectorDB.Upsert(ctx, &pinecone.UpsertRequest{
    Vectors: []*pinecone.Vector{{
        Id:     "monster_1002",
        Values: embedding.Data[0].Embedding,
        Metadata: map[string]interface{}{
            "id":            1002,
            "name":          "Poring",
            "level":         1,
            "element":       "Water",
            "race":          "Plant",
            "hp":            55,
            "is_aggressive": false,
        },
    }},
})
```

### Step 4: Semantic Search

```go
// Natural language query
results := vectorDB.Query(ctx, &pinecone.QueryRequest{
    Vector: embedQuery("beginner friendly water monsters"),
    Filter: map[string]interface{}{
        "level": map[string]int{"$lte": 10},
        "element": "Water",
    },
    TopK: 10,
})
```

## Use Cases

### 1. LLM-Powered Game Assistant

```python
# User asks: "What should I hunt at level 25 as a swordsman?"

# 1. Semantic search for suitable monsters
results = vector_db.search(
    text="suitable hunting targets for melee fighter",
    filters={"level": {"$gte": 20, "$lte": 35}},
    limit=10
)

# 2. Fetch full data from SDK
monsters = sdk.get_monsters([r.id for r in results])

# 3. Calculate matchups
matchups = sdk.calculate_batch(monsters, character_stats)

# 4. LLM synthesizes answer
response = llm.complete(context=matchups, query=user_query)
```

### 2. Monster Wiki with Semantic Search

```javascript
// User searches: "tanky demons that drop rare items"
const results = await vectorDB.search({
  query: "tanky demons rare drops",
  filters: {
    race: "Demon",
    hp: { $gte: 5000 }
  }
});

// Display results with highlighted semantic matches
```

### 3. Quest Planning Assistant

```go
// Find monsters that drop required quest items
questItems := []string{"Jellopy", "Fluff", "Feather"}

for _, item := range questItems {
    // Semantic search: "monsters that commonly drop {item}"
    query := fmt.Sprintf("monsters common reliable drop %s", item)
    results := vectorDB.Search(query)
    
    // Present farming options to user
}
```

## Performance

Embedding text generation is **extremely fast**:

```
BenchmarkMonsterEmbeddingText_Minimal    134,162 ops    9.2 µs/op    2.7 KB/op
BenchmarkMonsterEmbeddingText_Standard    73,896 ops   14.7 µs/op    6.5 KB/op
```

- **Minimal**: ~9 microseconds per monster
- **Standard**: ~15 microseconds per monster
- **Batch 3000 monsters**: < 50 milliseconds

## Architecture

```
┌─────────────────────────────────────┐
│      LLM Application                │
│  (Natural language queries)         │
└──────────┬──────────────────────────┘
           │
           ▼
┌─────────────────────────────────────┐
│   Vector Database (Pinecone, etc.)  │
│  • Semantic search                  │
│  • Metadata filtering               │
└──────────┬──────────────────────────┘
           │
           ▼
┌─────────────────────────────────────┐
│  ragnaDataSDK/embeddings            │
│  • GenerateMonsterEmbeddingText()   │
│  • Semantic qualifiers              │
│  • Usage context                    │
└──────────┬──────────────────────────┘
           │
           ▼
┌─────────────────────────────────────┐
│    ragnaDataSDK Core                │
│  • Database queries                 │
│  • Combat calculations              │
└─────────────────────────────────────┘
```

## Design Philosophy

### ✅ What This Module Does
- Generates rich, natural language text from structured data
- Adds semantic qualifiers ("tanky", "beginner-friendly")
- Provides usage context ("good for farming")
- Enables semantic search over game data

### ❌ What This Module Does NOT Do
- Does not call embedding APIs (bring your own service)
- Does not store vectors (bring your own vector DB)
- Does not make recommendations (maintains SDK purity)
- Does not require any ML dependencies

**Principle**: Generate embedding-ready text. External services handle vectorization.

## API Reference

### Generator

```go
type Generator struct {}

func NewGenerator(sdk *ragnarokSDK.SDK) *Generator
```

### Monster Embedding

```go
func (g *Generator) MonsterEmbeddingText(
    monsterID int,
    mode ragnarokSDK.FormulaMode,
    options *MonsterEmbeddingOptions,
) (string, error)
```

### Options

```go
type MonsterEmbeddingOptions struct {
    Verbosity     EmbeddingVerbosity // Minimal/Standard/Detailed/Maximum
    IncludeDrops  bool               // Include drop information
    IncludeSpawns bool               // Include spawn locations
    IncludeUsage  bool               // Include usage context
    MaxDrops      int                // Limit drops shown
    MaxSpawns     int                // Limit spawns shown
}
```

### Verbosity Levels

```go
const (
    VerbosityMinimal   // ~200 chars
    VerbosityStandard  // ~500 chars (default)
    VerbosityDetailed  // ~1000 chars
    VerbosityMaximum   // ~2000 chars
)
```

## Testing

Run tests:
```bash
go test ./pkg/ragnarokSDK/embeddings/... -v
```

Run benchmarks:
```bash
go test ./pkg/ragnarokSDK/embeddings/... -bench=. -benchmem
```

## Examples

See `examples/embeddings/` for complete examples:

- `generate_text.go` - Basic text generation
- More examples coming soon (batch ingestion, RAG pipeline, etc.)

## Roadmap

### ✅ Phase 1: Complete
- [x] Monster embedding text generation
- [x] Multiple verbosity levels
- [x] Semantic qualifiers
- [x] Usage context
- [x] Tests and benchmarks
- [x] Examples

### 🚧 Phase 2: In Progress
- [ ] Item embedding text generation
- [ ] Combat matchup embedding text generation
- [ ] Batch generation utilities

### 📋 Phase 3: Planned
- [ ] Vector DB interface
- [ ] Reference adapter (Pinecone or Weaviate)
- [ ] Complete RAG pipeline example
- [ ] Cost estimation tools

## Contributing

Contributions welcome! See the main project CONTRIBUTING.md for guidelines.

## License

Same as parent project - see LICENSE file.

## Related Documentation

- [Design Document](../../docs/design/2026-01-26_15_vector_embeddings_design.md) - Complete architecture
- [Main README](../../README.md) - SDK overview
- [API Documentation](../../docs/) - Full API reference

---

**Questions?** Open an issue or see the [design document](../../docs/design/2026-01-26_15_vector_embeddings_design.md) for details.
