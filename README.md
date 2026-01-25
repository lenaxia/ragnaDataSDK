# ragnaDataSDK

[![Go Reference](https://pkg.go.dev/badge/github.com/lenaxia/ragnaDataSDK.svg)](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK)
[![Go Report Card](https://goreportcard.com/badge/github.com/lenaxia/ragnaDataSDK)](https://goreportcard.com/report/github.com/lenaxia/ragnaDataSDK)

A pure data API SDK for Ragnarok Online combat analysis and game mechanics calculations.

## Overview

ragnaDataSDK is a Go library that provides factual game data and combat calculations for Ragnarok Online. It loads rAthena database files and exposes a clean API for querying monster information, calculating damage, and analyzing combat matchups.

**Key Design Principle:** This SDK returns pure data and calculations—no recommendations, no opinions, no strategic decisions. It's a calculator, not an advisor.

## Features

- **Monster Lookup & Search**: Query monsters by ID, name, or filters (level, element, race, etc.)
- **Item Lookup & Search**: Query items with complex filters
- **NPC Lookup & Search**: Find NPCs by name, map location, or category
- **Spawn Location Tracking**: Find where monsters spawn and what spawns on each map
- **Drop Source Search**: Find which monsters drop specific items
- **Matchup Analysis**: Calculate combat outcomes (success rate, time to kill, damage)
- **Suitable Monster Finder**: Find optimal farming targets based on character stats
- **Formula Support**: Renewal (RE) and Pre-Renewal (Pre-RE) mechanics
- **Regional Variants**: iRO, kRO, jRO formula variations
- **Pure Data API**: Returns facts, never recommendations
- **CLI Tool**: Command-line interface for quick queries and analysis

## Installation

### As a Library

```bash
go get github.com/lenaxia/ragnaDataSDK
```

### As a CLI Tool

```bash
go install github.com/lenaxia/ragnaDataSDK/cmd/ragnadata@latest
```

## Requirements

- Go 1.23 or higher
- rAthena database files (clone from https://github.com/rathena/rathena)
- ~100MB memory for database

## For Contributors

**Quick setup:**
```bash
git clone https://github.com/lenaxia/ragnaDataSDK.git
cd ragnaDataSDK
make setup  # Installs tools and sets up pre-commit hooks
make ci     # Runs full CI checks locally
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

**For LLM Agents:** Always run `make fmt` before committing. See [CONTRIBUTING.md](CONTRIBUTING.md) for common pitfalls.

## Quick Start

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
        Mode:          ragnarokSDK.FormulaModeRenewal, // Renewal mode
        Region:        "iro",                          // iRO formulas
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
    
    fmt.Printf("Monster: %s (Lv %d)\n", monster.Name, monster.Level)
    fmt.Printf("HP: %d, Base Exp: %d\n", monster.HP, monster.BaseExp)
    
    // Analyze matchup
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
        MaxHP:     1200,
        Equipment: ragnarokSDK.EquipmentInput{
            Weapon: &ragnarokSDK.ItemInput{ID: 1104}, // Falchion
        },
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal) // vs Poring
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
    fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
}
```

## CLI Usage

### Quick Start

```bash
# Query a monster
ragnadata monster Poring --db ~/rathena/db

# Find where a monster spawns
ragnadata spawns Poring --db ~/rathena/db

# Analyze combat matchup
ragnadata matchup character.json "Orc Warrior" --db ~/rathena/db

# Find suitable monsters for your character
ragnadata find character.json --min-success 80 --db ~/rathena/db

# Search for item drop sources
ragnadata drops Jellopy --db ~/rathena/db
```

### CLI Commands

**Monster Query**
```bash
ragnadata monster <name-or-id> [flags]

Flags:
  --db string     Path to rAthena database directory
  --mode string   Formula mode: re (Renewal) or pre-re (Classic) (default "re")
  --json          Output in JSON format
```

**Spawn Location Query**
```bash
ragnadata spawns <monster-name-or-id> [flags]

Flags:
  --db string     Path to rAthena database directory
  --mode string   Formula mode: re or pre-re (default "re")
  --json          Output in JSON format

Examples:
  ragnadata spawns Poring
  ragnadata spawns 1002
  ragnadata spawns "Thief Bug Female" --json
```

**Combat Matchup Analysis**
```bash
ragnadata matchup <character-file> <monster-name> [flags]

Flags:
  --db string     Path to rAthena database directory
  --mode string   Formula mode: re or pre-re (default "re")
  --json          Output in JSON format
```

**Find Suitable Monsters**
```bash
ragnadata find <character-file> [flags]

Flags:
  --db string           Path to rAthena database directory
  --mode string         Formula mode (default "re")
  --min-success float   Minimum success rate (0-100) (default 70)
  --max-ttk float       Maximum time to kill in seconds
  --limit int           Maximum number of results (default 10)
```

**Search Drop Sources**
```bash
ragnadata drops <item-name> [flags]

Flags:
  --db string         Path to rAthena database directory
  --mode string       Formula mode (default "re")
  --min-rate float    Minimum drop rate (0-1.0)
```

### Configuration

Create a config file at `~/.ragnadata/config.yaml`:

```yaml
database:
  path: /home/user/rathena/db
  mode: re
  region: iro

output:
  format: table  # or json
  color: true
  verbose: false
```

## Library Usage Examples

### Monster Search

```go
// Basic search by level and element
results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    MinLevel: 20,
    MaxLevel: 30,
    Elements: []string{"Fire"},
    Races:    []string{"Demon"},
    SortBy:   "base_exp",
    Limit:    10,
}, ragnarokSDK.FormulaModeRenewal)

// Search by spawn availability
commonMonsters, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    MinSpawnCount: 100,  // At least 100 total spawns
    MinMapCount:   5,    // Spawns on at least 5 different maps
    SortBy:        "level",
}, ragnarokSDK.FormulaModeRenewal)

// Find monsters on a specific map
fieldMonsters, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    SpawnMap: "prt_fild08",  // Only monsters spawning on Prontera Field 08
    MaxLevel: 30,
}, ragnarokSDK.FormulaModeRenewal)
```

### Item Search

```go
weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:      "Weapon",
    SubType:   "Dagger",
    MinAttack: 30,
    SortBy:    "atk",
}, ragnarokSDK.FormulaModeRenewal)
```

### Drop Source Search

```go
droppers, err := sdk.GetMonstersDropping(909, 0.10, ragnarokSDK.FormulaModeRenewal) // Jellopy, 10%+
for _, dropper := range droppers {
    fmt.Printf("%s: %.1f%%\n", dropper.Monster.Name, dropper.DropRate*100)
}
```

### Spawn Location Queries

```go
// Find where a monster spawns
locations, err := sdk.GetMonsterSpawnLocations(1002, ragnarokSDK.FormulaModeRenewal) // Poring
if err == nil {
    fmt.Printf("%s spawns on %d maps\n", locations.MonsterName, len(locations.Maps))
    for _, spawn := range locations.Spawns {
        fmt.Printf("  - %s: %d monsters\n", spawn.Map, spawn.Amount)
    }
}

// Find all monsters on a map
mapSpawns, err := sdk.GetMapSpawns("prt_fild08", ragnarokSDK.FormulaModeRenewal)
if err == nil {
    fmt.Printf("Found %d monster types on %s:\n", len(mapSpawns.Monsters), mapSpawns.Map)
    for _, monster := range mapSpawns.Monsters {
        fmt.Printf("  - %s: %d total (%d spawn points)\n", 
            monster.MonsterName, monster.TotalCount, monster.SpawnLocations)
    }
}
```

### Find Suitable Monsters

```go
suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.80,
    MaxTimeToKill:  20.0,
    MaxResults:     10,
}, ragnarokSDK.FormulaModeRenewal)
```

### NPC Lookup

```go
// Find all Kafra Employees
kafras, err := sdk.GetNPCsByName("Kafra Employee")
for _, npc := range kafras {
    fmt.Printf("%s at %s (%d,%d)\n", npc.Name, npc.Map, npc.X, npc.Y)
}

// Get all NPCs in Prontera
npcs, err := sdk.GetNPCsByMap("prontera")

// Get NPCs by category
merchants := sdk.GetNPCsByCategory("merchants")
```

## Documentation

- [API Reference](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK) - Complete godoc documentation
- [CLI Tool Guide](cmd/ragnadata/examples/README.md) - CLI usage examples
- [Interactive Search Tool](examples/interactive-search/README.md) - Sample application with slash commands
- [Design Documents](docs/design/) - Architecture and design decisions
- [User Stories](docs/user-stories/) - Feature specifications

### For Developers
- [README-LLM.md](README-LLM.md) - Development guidelines and standards
- [PROJECT_STATUS.md](PROJECT_STATUS.md) - Complete project status and metrics
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contributing guidelines

## Formula Modes

### Renewal (RE)
Post-Episode 13.1 mechanics with revised stat formulas and damage calculations.

### Pre-Renewal (Pre-RE)
Classic RO mechanics before Episode 13.1.

Configure via `Config.Mode`: `FormulaModeRenewal` or `FormulaModeClassic`

## Regional Variants

- **iRO**: International Ragnarok Online
- **kRO**: Korean Ragnarok Online
- **jRO**: Japanese Ragnarok Online

Configure via `Config.Region`: "iro", "kro", or "jro"

## Pure Data Philosophy

This SDK returns **ONLY factual data**, never recommendations:

✓ "Success rate: 85%"  
✓ "Time to kill: 12.3 seconds"  
✓ "Drop rate: 0.45 (45%)"  

✗ "This is a good monster to hunt"  
✗ "You should farm here"  
✗ "This equipment is better"  

Strategic decisions are left to the LLM consumer.

## Performance

- Monster/Item lookup: < 1ms
- Search operations: < 100ms
- Matchup analysis: < 5ms
- Cached operations: < 1ms

## Thread Safety

The SDK is thread-safe for concurrent reads after initialization.

## Error Handling

The SDK provides structured error handling:

```go
monster, err := sdk.GetMonsterByID(99999, ragnarokSDK.FormulaModeRenewal)
if err != nil {
    // Check error type
    if ragnarokSDK.IsNotFoundError(err) {
        // Handle not found case
    }
    
    // Extract detailed error info
    var sdkErr *ragnarokSDK.SDKError
    if errors.As(err, &sdkErr) {
        fmt.Printf("Operation: %s\n", sdkErr.Op)
        fmt.Printf("Code: %s\n", sdkErr.Code)
    }
}
```

Error types:
- `ErrNotFound` - Entity not found
- `ErrInvalidInput` - Invalid parameters
- `ErrInvalidConfig` - Invalid configuration
- `ErrUnsupportedMode` - Invalid formula mode

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detector
go test -race ./...

# View examples
go test -v -run Example
```

## Contributing

This project follows strict development standards:
- **Test-Driven Development (TDD)**: Tests written before code
- **Type Safety**: Strongly-typed structs, no `map[string]interface{}`
- **Formula Accuracy**: All calculations validated against official RO mechanics
- **Zero Technical Debt**: Complete implementations only, no TODOs or stubs

See [CONTRIBUTING.md](CONTRIBUTING.md) for complete development guidelines.

## License

MIT License - See LICENSE file for details

## References

- **Original iRO Calculator**: Archived in [docs/references/iro-calc/](docs/references/iro-calc/)
- **iRO Wiki Formulas**: https://irowiki.org/wiki/Attack
- **rAthena Project**: https://github.com/rathena/rathena

---

**Note**: This SDK is designed for bot/LLM integration and programmatic use. For a web-based calculator interface, see the original implementation in docs/references/iro-calc/.
