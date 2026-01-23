# goKoreCalcSDK

A pure data API SDK for Ragnarok Online combat analysis and game mechanics calculations.

## Overview

goKoreCalcSDK is a Go library that provides factual game data and combat calculations for Ragnarok Online. It loads rAthena database files and exposes a clean API for querying monster information, calculating damage, and analyzing combat matchups.

**Key Design Principle:** This SDK returns pure data and calculations—no recommendations, no opinions, no strategic decisions. It's a calculator, not an advisor.

## Features

- **Data Queries**: Look up monsters, items, skills, and maps from rAthena database
- **Combat Calculations**: Accurate damage formulas, hit rates, time-to-kill estimates
- **Search & Filtering**: Complex queries by level, element, race, map location
- **Item Hunting**: Find which monsters drop specific items
- **Matchup Analysis**: Calculate 1v1, 1v2, 1v3 combat scenarios
- **Pure Data API**: JSON-serializable results with no embedded opinions

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/lenaxia/goKoreCalcSDK/pkg/iroanalyzer"
)

func main() {
    // Initialize SDK
    sdk, err := iroanalyzer.NewSDK(iroanalyzer.Config{
        RathenaDBPath: "/path/to/rathena/db",
        Mode:          "re",  // or "pre-re"
    })
    if err != nil {
        panic(err)
    }
    
    // Look up a monster
    monster, err := sdk.GetMonster("Poring")
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("%s - Level %d, HP %d\n", 
        monster.Name, monster.Level, monster.HP)
    
    // Calculate combat matchup
    result, err := sdk.CalculateMatchup(iroanalyzer.MatchupRequest{
        MonsterName: "Poring",
        Character: iroanalyzer.CharacterState{
            BaseLevel: 10,
            JobClass:  "Novice",
            STR: 10, AGI: 10, VIT: 10,
        },
    })
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
    fmt.Printf("Time to Kill: %.1f seconds\n", result.TimeToKill)
}
```

## Installation

```bash
go get github.com/lenaxia/goKoreCalcSDK
```

## Requirements

- Go 1.21 or higher
- rAthena database files (YAML format)

## Documentation

### For Users
- **API Documentation**: See [docs/design/2026-01-22_01_sdk_pure_data_design.md](docs/design/2026-01-22_01_sdk_pure_data_design.md)
- **Integration Guide**: See [docs/design/2026-01-22_02_integration_summary.md](docs/design/2026-01-22_02_integration_summary.md)
- **Architecture**: See [docs/design/2026-01-22_03_architecture_diagrams.md](docs/design/2026-01-22_03_architecture_diagrams.md)

### For Developers & LLMs
- **Implementation Guide**: See [README-LLM.md](README-LLM.md)
- **Development Standards**: See [README-LLM.md](README-LLM.md#critical-guidelines--hard-rules)
- **Testing Requirements**: See [README-LLM.md](README-LLM.md#testing-requirements)

### Additional Resources
- **Design Documents**: [docs/design/](docs/design/)
- **Work Logs**: [docs/worklog/](docs/worklog/)
- **User Stories**: [docs/user-stories/](docs/user-stories/)

## Design Philosophy

### What This SDK Does ✅
- Calculates success rate, time to kill, damage numbers
- Provides monster data (element, race, size, behavior)
- Analyzes combat scenarios with factual outcomes
- Returns pure statistics and calculations

### What This SDK Does NOT Do ❌
- Make recommendations ("you should hunt X")
- Provide opinions ("this is easy/hard")
- Filter or rank monsters by suitability
- Make strategic decisions for the user

**The SDK provides facts. You provide strategy.**

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with timeout (recommended)
go test -timeout 30s ./...

# Run tests with race detector
go test -race ./...
```

## Project Status

**Current Version**: Early Development  
**Test Coverage**: 80%+ target  
**Formula Accuracy**: ±5% tolerance vs official RO mechanics

### Completed
- ✅ rAthena YAML database loader
- ✅ Basic monster/item lookup APIs
- ✅ Core damage calculation formulas
- ✅ Search and filtering

### In Progress
- 🔨 Additional combat formulas
- 🔨 Comprehensive test coverage
- 🔨 Performance optimization

### Planned
- 📋 Equipment bonus script parsing
- 📋 Skill damage calculations
- 📋 Status effect simulation
- 📋 Party combat scenarios

## Contributing

This project follows strict development standards:
- **Test-Driven Development (TDD)**: Tests written before code
- **Type Safety**: Strongly-typed structs, no `map[string]interface{}`
- **Formula Accuracy**: All calculations validated against official RO mechanics
- **Zero Technical Debt**: Complete implementations only, no TODOs or stubs

See [README-LLM.md](README-LLM.md) for complete development guidelines.

## License

MIT License - See LICENSE file for details

## References

- **Original iRO Calculator**: Archived in [docs/references/iro-calc/](docs/references/iro-calc/)
- **iRO Wiki Formulas**: https://irowiki.org/wiki/Attack
- **rAthena Project**: https://github.com/rathena/rathena

---

**Note**: This SDK is designed for bot/LLM integration and programmatic use. For a web-based calculator interface, see the original implementation in docs/references/iro-calc/.
