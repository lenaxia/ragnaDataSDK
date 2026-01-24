# User Story 6.11: SDK Documentation

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.11  
**Status:** Not Started  
**Priority:** High (P1)  
**Effort Estimate:** 0.5 days  
**Dependencies:** All US-6.1 through US-6.10 (complete API)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **Go Documentation:** [Godoc](https://go.dev/blog/godoc)
- **Style Guide:** [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

---

## User Story Statement

**As a** SDK consumer  
**I want to** comprehensive, clear documentation  
**So that** I can use the SDK effectively without reading source code

---

## Context & Background

Documentation is the first impression developers have of the SDK. Good documentation:

1. **Reduces support burden:** Self-service answers
2. **Accelerates adoption:** Quick starts and examples
3. **Prevents errors:** Clear explanations prevent misuse
4. **Builds trust:** Professional documentation signals quality

**Documentation Types:**
- **Package docs:** Overview in doc.go
- **API reference:** Godoc on all exports
- **Usage guides:** Common workflows
- **Examples:** Runnable code samples
- **README:** Quick start and overview

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** Package documentation (doc.go)
  - Overview of SDK purpose
  - Quick start example
  - Common workflows
  - Links to detailed docs
  
- [ ] **AC2:** Godoc on all exported types
  - Type description
  - Field descriptions with units
  - Usage examples
  
- [ ] **AC3:** Godoc on all exported functions
  - Function purpose
  - Parameter descriptions
  - Return value descriptions
  - Error conditions
  - Usage examples
  
- [ ] **AC4:** README.md with quick start
  - Installation instructions
  - Basic usage example
  - Feature overview
  - Links to documentation
  
- [ ] **AC5:** Runnable examples
  - Example tests (`Example*` functions)
  - Cover common use cases
  - Verified to compile and run
  
- [ ] **AC6:** Usage guides for workflows
  - Monster lookup and search
  - Item lookup and search
  - Matchup analysis
  - Finding suitable monsters

### Quality Requirements

- [ ] **AC7:** Clear, concise writing
  - Simple language, no jargon
  - Active voice
  - Short sentences
  
- [ ] **AC8:** Code examples that work
  - All examples compile
  - Examples use realistic data
  - Examples show best practices
  
- [ ] **AC9:** Documentation is up-to-date
  - Matches current API
  - No references to removed features
  - Version information included
  
- [ ] **AC10:** Generated docs readable
  - `go doc` output is useful
  - `godoc -http` looks professional
  - Links work correctly

---

## Technical Implementation Guide

### Documentation Files Required

1. **pkg/ragnarokSDK/doc.go** - Package documentation (already created in US-6.9)
2. **pkg/ragnarokSDK/examples_test.go** - Runnable examples
3. **pkg/ragnarokSDK/README.md** or **README.md** - User-facing guide
4. **Godoc comments** - On all exported types/functions

### Example Test File

**File:** `pkg/ragnarokSDK/examples_test.go`

```go
package ragnarokSDK_test

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func ExampleNewSDK() {
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/path/to/rathena/db",
        Mode:          "re",
        Region:        "iro",
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sdk.Close()
    
    fmt.Println("SDK initialized")
    // Output: SDK initialized
}

func ExampleSDK_GetMonsterByID() {
    sdk := initTestSDK() // Helper function
    defer sdk.Close()
    
    monster, err := sdk.GetMonsterByID(1002) // Poring
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("%s (Level %d)\n", monster.Name, monster.Level)
    // Output: Poring (Level 1)
}

func ExampleSDK_SearchMonsters() {
    sdk := initTestSDK()
    defer sdk.Close()
    
    results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
        MinLevel:  1,
        MaxLevel:  10,
        Element:   "Water",
        SortBy:    "level",
        Limit:     5,
    })
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d monsters\n", len(results))
    // Output: Found 5 monsters
}

func ExampleSDK_AnalyzeMatchup() {
    sdk := initTestSDK()
    defer sdk.Close()
    
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
        WeaponID:  1104, // Falchion
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002) // vs Poring
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Success: %.0f%%\n", result.SuccessRate*100)
    // Output: Success: 99%
}

func ExampleSDK_FindSuitableMonsters() {
    sdk := initTestSDK()
    defer sdk.Close()
    
    char := ragnarokSDK.CharacterInput{
        BaseLevel: 25,
        JobLevel:  15,
        STR: 35, AGI: 20, VIT: 25,
        INT: 1,  DEX: 25, LUK: 1,
        JobClass:  "Swordman",
    }
    
    suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
        MinSuccessRate: 0.80,
        MaxResults:     3,
    })
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d suitable monsters\n", len(suitable))
    // Output: Found 3 suitable monsters
}
```

### README.md Content

**File:** `README.md` (project root)

```markdown
# goKoreCalcSDK

Pure data API SDK for Ragnarok Online combat analysis. Provides factual game data and calculations for LLM-based decision making.

[![Go Reference](https://pkg.go.dev/badge/github.com/lenaxia/goKoreCalcSDK.svg)](https://pkg.go.dev/github.com/lenaxia/goKoreCalcSDK)
[![Go Report Card](https://goreportcard.com/badge/github.com/lenaxia/goKoreCalcSDK)](https://goreportcard.com/report/github.com/lenaxia/goKoreCalcSDK)

## Features

- **Monster Lookup & Search**: Query monsters by ID, name, or filters (level, element, race, etc.)
- **Item Lookup & Search**: Query items with complex filters
- **Drop Source Search**: Find which monsters drop specific items
- **Matchup Analysis**: Calculate combat outcomes (success rate, time to kill, damage)
- **Suitable Monster Finder**: Find optimal farming targets
- **Formula Support**: Renewal (RE) and Pre-Renewal (Pre-RE) mechanics
- **Regional Variants**: iRO, kRO, jRO formula variations
- **Pure Data API**: Returns facts, never recommendations

## Installation

```bash
go get github.com/lenaxia/goKoreCalcSDK
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Initialize SDK
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/path/to/rathena/db",
        Mode:          "re",      // Renewal mode
        Region:        "iro",     // iRO formulas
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
    monster, err := sdk.GetMonsterByName("Poring")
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
        WeaponID:  1104, // Falchion
    }
    
    result, err := sdk.AnalyzeMatchup(char, 1002) // vs Poring
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
    fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
}
```

## Usage Examples

### Monster Search

```go
results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
    MinLevel: 20,
    MaxLevel: 30,
    Element:  "Fire",
    Race:     "Demon",
    SortBy:   "base_exp",
    Limit:    10,
})
```

### Item Search

```go
weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
    Type:      "Weapon",
    SubType:   "Dagger",
    MinAttack: 30,
    SortBy:    "attack",
})
```

### Drop Source Search

```go
droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10) // 10%+
for _, dropper := range droppers {
    fmt.Printf("%s: %.1f%%\n", dropper.Monster.Name, dropper.DropRate*100)
}
```

### Find Suitable Monsters

```go
suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
    MinSuccessRate: 0.80,
    MaxTimeToKill:  20.0,
    MaxResults:     10,
})
```

## Documentation

- [API Reference](https://pkg.go.dev/github.com/lenaxia/goKoreCalcSDK)
- [Design Documents](docs/design/)
- [User Stories](docs/user-stories/)
- [Examples](examples/)

## Formula Modes

### Renewal (RE)
Post-Episode 13.1 mechanics with revised stat formulas and damage calculations.

### Pre-Renewal (Pre-RE)
Classic RO mechanics before Episode 13.1.

Configure via `Config.Mode`: "re" or "pre-re"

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

## Requirements

- Go 1.21 or higher
- rAthena database files
- ~100MB memory for database

## Performance

- Monster/Item lookup: < 1ms
- Search operations: < 100ms
- Matchup analysis: < 5ms
- Cached operations: < 1ms

## Thread Safety

The SDK is thread-safe for concurrent reads after initialization.

## License

[License information]

## Contributing

[Contributing guidelines]

## Support

[Support information]
```

---

## Test Coverage Requirements

### Example Tests

```go
func TestExamples(t *testing.T) {
    // Verify all Example* functions compile and run
    // This is automatic with `go test`
}
```

---

## Definition of Done

- [ ] Package doc.go complete with overview
- [ ] Godoc comments on all exported types
- [ ] Godoc comments on all exported functions
- [ ] README.md complete with quick start
- [ ] Example functions written and tested
- [ ] All examples compile and run
- [ ] Documentation reviewed for clarity
- [ ] Links verified
- [ ] Generated godoc looks professional

---

## Common Pitfalls

### Pitfall 1: Outdated Examples
**Problem:** Examples reference removed APIs  
**Solution:** Keep examples in sync with API changes

### Pitfall 2: Examples That Don't Run
**Problem:** Example code doesn't compile  
**Solution:** Use Example* test functions (verified by `go test`)

### Pitfall 3: Too Much Detail
**Problem:** Documentation overwhelming with implementation details  
**Solution:** Focus on "what" and "how", not "why internally"

### Pitfall 4: Missing Units
**Problem:** "TimeToKill" - is it seconds? milliseconds?  
**Solution:** Always specify units in comments

### Pitfall 5: No Quick Start
**Problem:** Users can't get started quickly  
**Solution:** Provide minimal working example in README

---

## Notes

- Good documentation is as important as good code
- Example functions are tested automatically
- Keep README short and actionable
- Link to full documentation for details
- Update docs with every API change
