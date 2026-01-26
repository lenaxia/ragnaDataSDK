# ragnaDataSDK

[![Go Reference](https://pkg.go.dev/badge/github.com/lenaxia/ragnaDataSDK.svg)](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK)
[![Go Report Card](https://goreportcard.com/badge/github.com/lenaxia/ragnaDataSDK)](https://goreportcard.com/report/github.com/lenaxia/ragnaDataSDK)
[![CI](https://github.com/lenaxia/ragnaDataSDK/workflows/CI%20-%20Build%20and%20Test/badge.svg)](https://github.com/lenaxia/ragnaDataSDK/actions)

A production-ready Go SDK for Ragnarok Online game data and combat mechanics calculations.

## What is ragnaDataSDK?

ragnaDataSDK is a comprehensive library that loads rAthena database files and provides a clean, type-safe API for:
- **Game Data Access**: Query monsters, items, NPCs, maps, and spawn locations
- **Combat Analysis**: Calculate damage, hit rates, success rates, and time-to-kill
- **Strategic Planning**: Find suitable farming targets based on character stats
- **Formula Support**: Both Renewal (RE) and Pre-Renewal (Pre-RE) mechanics
- **CLI Tool**: Command-line interface for quick queries

**Design Philosophy**: Returns pure data and calculations—no recommendations or strategic decisions. You get the facts, you make the choices.

## Quick Start

### Installation

**As a Go Library:**
```bash
go get github.com/lenaxia/ragnaDataSDK@latest
```

**As a CLI Tool (Pre-built with Database):**

Download from [Releases](https://github.com/lenaxia/ragnaDataSDK/releases/latest) - includes bundled rAthena database, no setup required.

**Or install with Go:**
```bash
go install github.com/lenaxia/ragnaDataSDK/cmd/ragnadata@latest
```
*Note: Requires separate rAthena database setup*

### Requirements

- Go 1.23 or higher (for library/building from source)
- rAthena database files from https://github.com/rathena/rathena (unless using pre-built release)

## Library Usage

```go
package main

import (
    "fmt"
    "log"
    "github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

func main() {
    // Initialize SDK
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/path/to/rathena/db",
        Mode:          ragnarokSDK.FormulaModeRenewal,
        Region:        "iro",
        Cache: ragnarokSDK.CacheConfig{
            Enabled: true,
            MaxSize: 1000,
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sdk.Close()
    
    // Look up a monster
    monster, err := sdk.GetMonsterByName("Poring", ragnarokSDK.FormulaModeRenewal)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("%s (Lv %d) - HP: %d, Base Exp: %d\n", 
        monster.Name, monster.Level, monster.HP, monster.BaseExp)
    
    // Analyze combat matchup
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25, JobLevel: 15,
        STR: 35, AGI: 20, VIT: 25, INT: 1, DEX: 25, LUK: 1,
        JobClass: "Swordman", MaxHP: 1200,
        Equipment: ragnarokSDK.EquipmentInput{
            Weapon: &ragnarokSDK.ItemInput{ID: 1104}, // Falchion
        },
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Success Rate: %.1f%%, Time to Kill: %.1fs\n", 
        result.SuccessRate*100, result.TimeToKill)
}
```

### Common Operations

**Search for Monsters:**
```go
// Find fire demons level 20-30
results, _ := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    MinLevel: 20, MaxLevel: 30,
    Elements: []string{"Fire"},
    Races:    []string{"Demon"},
    SortBy:   "base_exp",
    Limit:    10,
}, ragnarokSDK.FormulaModeRenewal)

// Find monsters by spawn location
fieldMonsters, _ := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    SpawnMap: "prt_fild08",  // Prontera Field 08
    MaxLevel: 30,
}, ragnarokSDK.FormulaModeRenewal)
```

**Find Where Monsters Spawn:**
```go
locations, _ := sdk.GetMonsterSpawnLocations(1002, ragnarokSDK.FormulaModeRenewal) // Poring
fmt.Printf("%s spawns on %d maps\n", locations.MonsterName, len(locations.Maps))
```

**Find Drop Sources:**
```go
droppers, _ := sdk.GetMonstersDropping(909, 0.10, ragnarokSDK.FormulaModeRenewal) // Jellopy, 10%+
for _, d := range droppers {
    fmt.Printf("%s: %.1f%%\n", d.Monster.Name, d.DropRate*100)
}
```

**Find Suitable Monsters:**
```go
suitable, _ := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.80,  // 80%+ success rate
    MaxTimeToKill:  20.0,  // Kill in < 20 seconds
    MaxResults:     10,
}, ragnarokSDK.FormulaModeRenewal)
```

## CLI Usage

```bash
# Query a monster
ragnadata monster Poring --db ~/rathena/db

# Find spawn locations
ragnadata spawns "Thief Bug" --db ~/rathena/db

# Analyze combat matchup
ragnadata matchup character.json "Orc Warrior" --db ~/rathena/db

# Find suitable farming targets
ragnadata find character.json --min-success 80 --db ~/rathena/db

# Search for item drops
ragnadata drops Jellopy --min-rate 0.1 --db ~/rathena/db
```

**Character File Format** (character.json):
```json
{
  "base_level": 25,
  "job_level": 15,
  "str": 35, "agi": 20, "vit": 25,
  "int": 1, "dex": 25, "luk": 1,
  "job_class": "Swordman",
  "max_hp": 1200,
  "equipment": {
    "weapon": {"id": 1104}
  }
}
```

## Features

### Game Data Access
- **Monster Database**: 3,000+ monsters with stats, skills, drops, and spawns
- **Item Database**: 10,000+ items with complete attributes
- **NPC Database**: 7,800+ NPCs with locations and categories
- **Map Data**: Spawn locations and monster distributions
- **Dual Mode Support**: Renewal and Pre-Renewal mechanics

### Combat Analysis
- **Damage Calculation**: Physical and magical damage with all modifiers
- **Hit Rate Calculation**: Accuracy vs evasion with DEX/LUK factors
- **Success Rate Analysis**: Overall combat success probability
- **Time-to-Kill Calculation**: Expected kill time including miss rate
- **Multi-Monster Scenarios**: 1v2, 1v3 simultaneous combat analysis

### Search & Discovery
- **Advanced Filtering**: Level, element, race, size, spawn location
- **Drop Source Search**: Find which monsters drop specific items
- **Spawn Queries**: Where monsters spawn and map population
- **Suitability Analysis**: Find optimal farming targets for character stats

### Performance
- Monster/Item lookup: < 1ms
- Search operations: < 100ms  
- Combat analysis: < 5ms
- Cached operations: < 1ms
- 1,300+ tests with 85%+ code coverage

## Formula Modes & Regions

**Modes:**
- `FormulaModeRenewal` - Post-Episode 13.1 mechanics (default)
- `FormulaModeClassic` - Pre-Episode 13.1 mechanics

**Regions:**
- `iro` - International Ragnarok Online (default)
- `kro` - Korean Ragnarok Online
- `jro` - Japanese Ragnarok Online

## Architecture

```
pkg/ragnarokSDK/         # Public SDK API
internal/
  ├── database/          # rAthena YAML loader
  ├── calculator/        # Combat analysis engine
  ├── formulas/          # Formula implementations (IRO/Classic)
  ├── cache/            # LRU caching layer
  └── types/            # Core data structures
cmd/ragnadata/          # CLI tool
examples/               # Usage examples
```

## Error Handling

The SDK provides structured errors:

```go
monster, err := sdk.GetMonsterByID(99999, ragnarokSDK.FormulaModeRenewal)
if err != nil {
    if ragnarokSDK.IsNotFoundError(err) {
        // Handle not found
    }
    var sdkErr *ragnarokSDK.SDKError
    if errors.As(err, &sdkErr) {
        log.Printf("Operation: %s, Code: %s", sdkErr.Op, sdkErr.Code)
    }
}
```

Error types: `ErrNotFound`, `ErrInvalidInput`, `ErrInvalidConfig`, `ErrUnsupportedMode`

## Documentation

- [API Reference](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK) - Complete godoc
- [Examples Directory](examples/) - Working code examples
- [CLI Guide](cmd/ragnadata/README.md) - Command-line tool documentation
- [Interactive Search Tool](examples/interactive-search/README.md) - Sample application

**For Contributors:**
- [README-LLM.md](README-LLM.md) - Development guidelines for LLM agents
- [PROJECT_STATUS.md](PROJECT_STATUS.md) - Project metrics and status
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines

## Development

```bash
# Clone and setup
git clone https://github.com/lenaxia/ragnaDataSDK.git
cd ragnaDataSDK
make setup  # Installs tools and pre-commit hooks

# Run tests
make test

# Run linter
make lint

# Run full CI checks locally
make ci

# Build CLI tool
make build
```

## Testing

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# With race detector
go test -race ./...

# Benchmarks
go test -bench=. ./internal/formulas/...
```

## Design Philosophy

**Pure Data API**: This SDK returns ONLY factual data, never recommendations.

✅ Returns: "Success rate: 85%", "Time to kill: 12.3s", "Drop rate: 45%"  
❌ Never returns: "Good farming spot", "You should hunt here", "This is better"

Strategic decisions are left to the application layer or LLM consumer.

**Thread-Safe**: All operations are safe for concurrent use after initialization.

**Type-Safe**: Strong typing throughout, no `map[string]interface{}` or dynamic types.

**Zero Technical Debt**: Complete implementations only, no TODOs or stubs in production code.

## Production Status

- ✅ **v1.1.0 Released** - January 2026
- ✅ **1,300+ Tests Passing** - 85%+ code coverage
- ✅ **7,800+ NPCs Loaded** - Complete database support
- ✅ **Performance Validated** - 3x-200x faster than targets
- ✅ **CI/CD Pipeline** - Automated testing and releases

## License

MIT License - See [LICENSE](LICENSE) file for details.

## Acknowledgments

- **rAthena Project**: https://github.com/rathena/rathena - Database source
- **iRO Wiki**: https://irowiki.org - Formula references
- **Original iRO Calculator**: Inspiration for formula implementations

---

**Need Help?** Check the [examples/](examples/) directory or [open an issue](https://github.com/lenaxia/ragnaDataSDK/issues).
