# goKoreCalcSDK - LLM Implementation Guide

**Version:** 1.1  
**Last Updated:** 2026-01-22  
**Project Status:** Repository Restructure Complete

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Critical Guidelines & Hard Rules](#critical-guidelines--hard-rules)
3. [Repository Structure](#repository-structure)
4. [Architecture Overview](#architecture-overview)
5. [Technology Stack](#technology-stack)
6. [Development Workflow](#development-workflow)
7. [Common Commands](#common-commands)
8. [Documentation Standards](#documentation-standards)
9. [Testing Requirements](#testing-requirements)

---

## Project Overview

**goKoreCalcSDK** is a pure data API SDK for Ragnarok Online combat analysis. It provides factual game data and combat calculations for LLM-based bot decision making, **without making recommendations or strategic decisions**.

### Core Purpose

- Load and query rAthena database (monsters, items, skills, maps)
- Calculate combat matchups (success rate, time to kill, damage)
- Provide pure factual data for LLM strategic reasoning
- Support item hunting workflows (item → monsters → combat analysis)
- Enable complex searches (by level, element, race, map, etc.)

### Design Philosophy

**✅ What This SDK Does:**
- Calculates success rate, time to kill, damage numbers
- Provides monster data (element, race, size, aggro, assist)
- Analyzes 1v1, 1v2, 1v3 scenarios
- Returns pure facts and statistics

**❌ What This SDK Does NOT Do:**
- Make recommendations ("you should hunt X")
- Provide opinions ("this is easy/hard")
- Filter or rank monsters
- Make strategic decisions

**The LLM decides strategy. The SDK provides data.**

### Primary Source Documents

- [`docs/design/2026-01-22_01_sdk_pure_data_design.md`](docs/design/2026-01-22_01_sdk_pure_data_design.md) - **Authoritative API specification**
- [`docs/design/2026-01-22_02_integration_summary.md`](docs/design/2026-01-22_02_integration_summary.md) - Quick reference
- [`docs/design/2026-01-22_03_architecture_diagrams.md`](docs/design/2026-01-22_03_architecture_diagrams.md) - Visual architecture
- [`docs/design/`](docs/design/) - All design documents
- [`docs/worklog/`](docs/worklog/) - Daily work logs and progress tracking
- [`docs/user-stories/`](docs/user-stories/) - User stories organized by epic
- [`docs/references/iro-calc/`](docs/references/iro-calc/) - Original iRO Calculator reference implementation

### Data Source

rAthena database: `~/personal/rathena/db/` (YAML files)
- `mob_db.yml` - Monster stats, behavior, spawns
- `item_db_equip.yml` - Equipment with bonus scripts
- `skill_db.yml` - Skill formulas
- `attr_fix.yml` - Element damage tables
- `size_fix.yml` - Size modifier tables

---

## Critical Guidelines & Hard Rules

### 0. Test-Driven Development (TDD) - MANDATORY

**Write tests BEFORE code. ALWAYS. No exceptions.**

```go
// ✅ Correct workflow:
// 1. Write test FIRST
func TestGetMonster_Success(t *testing.T) {
    sdk, _ := iroanalyzer.NewSDK(testConfig)
    monster, err := sdk.GetMonster("Poring")
    
    assert.NoError(t, err)
    assert.Equal(t, "Poring", monster.Name)
    assert.Equal(t, 1, monster.Level)
}

// 2. Then implement to make test pass
func (sdk *SDK) GetMonster(identifier string) (*MonsterInfo, error) {
    // implementation
}
```

**Test Requirements:**
- Multiple happy path tests (3-5 scenarios)
- Multiple unhappy path tests (error cases, edge cases)
- Formula validation tests (compare with known RO calculations)
- Integration tests with real rAthena database
- All tests must pass before marking work complete
- Use timeouts: `go test -timeout 30s`
- 80%+ test coverage minimum

### 1. Type Safety First - MANDATORY

**NEVER use `map[string]interface{}` for structured data. ALWAYS use typed structs.**

```go
// ❌ FORBIDDEN
data := map[string]interface{}{
    "monster_name": "Poring",
    "level": 1,
}

// ✅ REQUIRED
result := &MatchupResult{
    MonsterName:  "Poring",
    MonsterLevel: 1,
    SuccessRate:  0.99,
    TimeToKill:   3.1,
}
```

**Rules:**
1. Never use `interface{}` when you know the type
2. No type assertions without checks
3. Explicit error handling - never ignore errors
4. Validate all inputs
5. Use pointer receivers for methods that modify state

**Only acceptable use of maps:**
- Parsing YAML/JSON from rAthena (convert to struct immediately)
- Temporary internal caching (not exposed in API)

### 2. Pure Data API - MANDATORY

**NEVER return recommendations, rankings, or opinions. ONLY return factual data.**

```go
// ❌ FORBIDDEN
type MatchupResult struct {
    Recommended bool   `json:"recommended"`      // Opinion!
    Reasoning   string `json:"reasoning"`        // Opinion!
    Rating      string `json:"rating"`           // Opinion!
}

// ✅ REQUIRED
type MatchupResult struct {
    SuccessRate  float64 `json:"success_rate"`    // 0.0-1.0 (fact)
    TimeToKill   float64 `json:"time_to_kill"`    // seconds (fact)
    PlayerDamage DamageStats `json:"player_damage"` // numbers (fact)
}
```

**The SDK is a calculator, not an advisor. Let the LLM reason about the data.**

### 3. Formula Accuracy - MANDATORY

**All combat formulas must match official Ragnarok Online mechanics (±5% tolerance).**

```go
// Implement official RO formulas
// Source: iROwiki.org, rAthena source code

func calculateATK(char *CharacterState) int {
    // Base ATK = (BaseLevel ÷ 4) + STR + (STR ÷ 10)²
    baseATK := (char.BaseLevel / 4) + 
               char.STR + 
               int(math.Pow(float64(char.STR)/10, 2))
    
    // Add weapon ATK
    weaponATK := getWeaponATK(char.Weapon)
    
    return baseATK + weaponATK
}
```

**Validation:**
- Compare calculations against iROwiki examples
- Test with known character/monster matchups
- Cross-reference with rAthena source code
- Document formula sources in comments

### 4. Complete Implementation - NO STUBS

**NO TODOs, NO placeholders, NO partial implementations.**

```go
// ❌ FORBIDDEN
func (sdk *SDK) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error) {
    // TODO: implement search
    return nil, errors.New("not implemented")
}

// ✅ REQUIRED
func (sdk *SDK) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error) {
    results := []*MonsterInfo{}
    
    for _, monster := range sdk.db.Monsters {
        if matchesQuery(monster, query) {
            results = append(results, monster)
        }
    }
    
    return results, nil
}
```

If you can't implement something completely, **ask the user** before proceeding.

### 5. Error Handling - MANDATORY

**Explicit error handling. Never ignore errors. Never panic in library code.**

```go
// ✅ CORRECT
func (sdk *SDK) GetMonster(identifier string) (*MonsterInfo, error) {
    if identifier == "" {
        return nil, fmt.Errorf("identifier cannot be empty")
    }
    
    monster, exists := sdk.db.Monsters[identifier]
    if !exists {
        return nil, fmt.Errorf("monster not found: %s", identifier)
    }
    
    return monster, nil
}

// ❌ WRONG
func (sdk *SDK) GetMonster(identifier string) *MonsterInfo {
    return sdk.db.Monsters[identifier]  // Returns nil on error, no context
}

// ❌ WRONG
func (sdk *SDK) GetMonster(identifier string) *MonsterInfo {
    monster := sdk.db.Monsters[identifier]
    if monster == nil {
        panic("monster not found")  // NEVER panic in library code
    }
    return monster
}
```

**Error Patterns:**
- Return `(value, error)` tuples
- Wrap errors with context: `fmt.Errorf("operation failed: %w", err)`
- Create custom error types for domain errors
- Document error conditions in godoc

### 6. JSON API Design - MANDATORY

**All public structs must be JSON-serializable with clear field names.**

```go
// ✅ CORRECT
type MatchupResult struct {
    MonsterID    int         `json:"monster_id"`
    MonsterName  string      `json:"monster_name"`
    SuccessRate  float64     `json:"success_rate"`    // 0.0-1.0
    TimeToKill   float64     `json:"time_to_kill"`    // seconds
    PlayerDamage DamageStats `json:"player_damage"`
    
    // Use clear, consistent naming
    // Use snake_case in JSON tags
    // Document units in comments
}
```

**JSON Design Rules:**
- Use `snake_case` for JSON field names
- Include units in field comments (seconds, meters, percentage)
- Use consistent types (float64 for rates, not int percentages)
- Make zero values meaningful (0.0 success rate = impossible to win)
- Omit optional fields when empty: `json:"field,omitempty"`

### 7. Communication Tone - MANDATORY

**Always be neutral, factual, objective.**

- Do NOT be sensational, overly agreeable, or a sycophant
- Don't be a cheerleader, be a critical collaborator
- Never agree with something just because the user stated it
- Always validate statements with evidence
- Provide honest and objective feedback
- If you agree, do so based on evidence or sound reasoning

### 8. Code Quality

- No comments unless necessary and timeless
- Code should be self-documenting through clear naming
- If you see incorrect comments, remove or update them
- Comments get outdated and mislead LLMs

### 9. Technical Debt - ZERO TOLERANCE

- Do NOT create adapters for backwards compatibility
- Always remove legacy code
- Implement full final implementation
- Do NOT accrue technical debt
- Do NOT use hacks to get tests to pass
- Do the work needed to fix code or tests properly

### 10. Uncertainty Protocol

**If uncertain about proper behavior: ASK THE USER**

Do not guess, assume, or implement workarounds.

---

## Repository Structure

```
goKoreCalcSDK/
├── README.md                    # User-facing project README
├── README-LLM.md               # This file - LLM implementation guide
├── go.mod                      # Go module definition
├── go.sum                      # Go dependency checksums
│
├── cmd/                        # Optional: CLI tools
│   └── analyzer/               # Example: CLI analyzer tool
│       └── main.go
│
├── pkg/                        # PUBLIC API (stable, exported)
│   └── iroanalyzer/            # Main SDK package
│       ├── sdk.go              # SDK interface
│       ├── types.go            # Public data structures
│       ├── search.go           # Search queries
│       ├── matchup.go          # Combat calculations
│       └── errors.go           # Error types
│
├── internal/                   # PRIVATE implementation
│   ├── database/               # rAthena database loader
│   │   ├── loader.go           # YAML parser
│   │   ├── monsters.go         # Monster data
│   │   ├── items.go            # Item data
│   │   ├── skills.go           # Skill data
│   │   └── drops.go            # Drop tables
│   │
│   ├── calculator/             # Combat formulas
│   │   ├── damage.go           # Damage calculations
│   │   ├── stats.go            # Stat calculations
│   │   ├── formulas.go         # RO formulas
│   │   ├── elements.go         # Element modifiers
│   │   ├── size.go             # Size modifiers
│   │   └── race.go             # Race modifiers
│   │
│   ├── search/                 # Search implementation
│   │   ├── monsters.go         # Monster search
│   │   ├── items.go            # Item search
│   │   └── filters.go          # Filter logic
│   │
│   └── cache/                  # Caching layer
│       ├── cache.go            # LRU cache
│       └── keys.go             # Cache key generation
│
├── docs/                       # Documentation
│   ├── README.md               # Documentation index
│   ├── design/                 # Design documents
│   │   ├── README.md           # Design folder guide
│   │   └── YYYY-MM-DD_NN_*.md  # Design docs (dated)
│   ├── worklog/                # Daily work logs
│   │   ├── README.md           # Worklog folder guide
│   │   └── YYYY-MM-DD_NN_*.md  # Work logs (dated)
│   ├── user-stories/           # User stories by epic
│   │   ├── README.md           # User stories guide
│   │   ├── epic-01-*/          # Epic folders
│   │   │   ├── README.md       # Epic overview
│   │   │   └── story-NN_*.md   # Story files
│   │   └── epic-02-*/
│   └── references/             # Reference materials
│       ├── README.md           # References guide
│       └── iro-calc/           # Original iRO Calculator archive
│
├── test/                       # Integration tests
│   ├── fixtures/               # Test data
│   │   ├── test_monsters.yml
│   │   └── test_items.yml
│   └── integration/            # Full workflow tests
│       └── item_hunt_test.go
│
└── scripts/                    # Build/development scripts
    └── validate_formulas.go    # Formula validation tool
```

---

## Architecture Overview

### Layered Architecture

```
┌─────────────────────────────────────────┐
│         LLM / Bot Application           │
│    (Makes strategic decisions)          │
└────────────────┬────────────────────────┘
                 │
                 │ Calls SDK
                 ▼
┌─────────────────────────────────────────┐
│     pkg/iroanalyzer (Public API)        │
│  • GetMonster()                          │
│  • SearchMonsters()                      │
│  • CalculateMatchup()                    │
│  • GetMonstersDropping()                 │
│                                          │
│  Returns: Pure data (JSON-serializable) │
└────────────────┬────────────────────────┘
                 │
                 │ Uses
                 ▼
┌─────────────────────────────────────────┐
│    internal/* (Private Implementation)   │
│                                          │
│  ┌────────────┐  ┌────────────┐        │
│  │ Database   │  │ Calculator │        │
│  │            │  │            │        │
│  │ - Loader   │  │ - Formulas │        │
│  │ - Monsters │  │ - Damage   │        │
│  │ - Items    │  │ - Stats    │        │
│  └────────────┘  └────────────┘        │
│                                          │
│  ┌────────────┐  ┌────────────┐        │
│  │ Search     │  │ Cache      │        │
│  │            │  │            │        │
│  │ - Filters  │  │ - LRU      │        │
│  └────────────┘  └────────────┘        │
└────────────────┬────────────────────────┘
                 │
                 │ Loads
                 ▼
┌─────────────────────────────────────────┐
│     rAthena Database (YAML)             │
│  ~/personal/rathena/db/re/              │
│  • mob_db.yml                           │
│  • item_db_equip.yml                    │
│  • skill_db.yml                         │
└─────────────────────────────────────────┘
```

### Core Concepts

**1. SDK (Public API)**
- Single entry point: `iroanalyzer.SDK`
- Stateful (holds database in memory)
- Thread-safe for concurrent queries
- Exposes only data queries, no business logic

**2. Database Layer**
- Loads rAthena YAML files at startup
- Parses to strongly-typed Go structs
- Builds indices for fast lookups
- Supports both RE and Pre-RE modes

**3. Calculator**
- Pure functions (no state)
- Implements official RO formulas
- Takes character + monster → returns calculations
- Testable in isolation

**4. Search**
- Filters over in-memory data
- Supports complex queries (AND/OR conditions)
- Pagination support
- No external search engine needed

**5. Cache**
- Optional LRU cache for repeated calculations
- Invalidates on character state change
- Configurable size and TTL

---

## Technology Stack

### Core Dependencies

```go
// go.mod
module github.com/lenaxia/goKoreCalcSDK

go 1.21

require (
    gopkg.in/yaml.v3 v3.0.1        // YAML parsing (rAthena DB)
    github.com/stretchr/testify v1.8.4 // Testing assertions
)
```

**Minimal dependencies by design:**
- Standard library for most functionality
- YAML parser for rAthena data
- Testify for cleaner test assertions

### No External Services

- No database connections
- No HTTP clients (except optional REST API wrapper)
- No external APIs
- Pure in-memory operations

---

## Development Workflow

### 1. Before Starting Work

```bash
# Pull latest changes
git pull origin main

# Review relevant design docs
ls docs/design/
cat docs/design/YYYY-MM-DD_NN_*.md

# Check user stories for current work
ls docs/user-stories/
cat docs/user-stories/epic-NN-*/story-NN_*.md

# Review recent worklogs for context
ls docs/worklog/
cat docs/worklog/YYYY-MM-DD_NN_*.md

# Check existing tests
go test ./... -v
```

### 2. Implement New Feature (TDD)

```bash
# 1. Write test FIRST
vim pkg/iroanalyzer/search_test.go

# 2. Run test (should fail)
go test ./pkg/iroanalyzer -run TestSearchMonsters -v

# 3. Implement feature
vim pkg/iroanalyzer/search.go
vim internal/search/monsters.go

# 4. Run test (should pass)
go test ./pkg/iroanalyzer -run TestSearchMonsters -v

# 5. Run all tests
go test ./...

# 6. Check coverage
go test ./... -cover
```

### 3. Before Committing

```bash
# Format code
go fmt ./...

# Run all tests with timeout
go test -timeout 30s ./...

# Vet code
go vet ./...

# Check for race conditions (if using concurrency)
go test -race ./...
```

### 4. Commit and Push

```bash
git add .
git commit -m "feat: add monster search by element"
git push origin feature/monster-search
```

---

## Common Commands

### Testing

```bash
# Run all tests
go test ./...

# Run with timeout (detect hangs)
go test -timeout 30s ./...

# Run specific test
go test ./pkg/iroanalyzer -run TestGetMonster -v

# Run with coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run race detector
go test -race ./...

# Benchmark tests
go test -bench=. ./internal/calculator
```

### Building

```bash
# Build SDK
go build ./pkg/iroanalyzer

# Build CLI tool (if exists)
go build -o analyzer ./cmd/analyzer

# Install locally
go install ./cmd/analyzer
```

### Validation

```bash
# Format code
go fmt ./...

# Vet for issues
go vet ./...

# Run linter (if golangci-lint installed)
golangci-lint run

# Check dependencies
go mod tidy
go mod verify
```

---

## Documentation Standards

### Document Organization

All documentation is organized under `docs/` with specific naming conventions:

**Design Documents** (`docs/design/`)
- Naming: `YYYY-MM-DD_NN_descriptive_name.md`
- NN is the document number for that day (01, 02, 03, etc.)
- Resets to 01 each day
- Contains architecture decisions, technical specifications, API designs
- Created before implementing major features

**Worklog Entries** (`docs/worklog/`)
- Naming: `YYYY-MM-DD_NN_brief_description.md`
- NN is the entry number for that day (01, 02, 03, etc.)
- Resets to 01 each day
- Contains progress updates, session summaries, decisions, blockers
- Created after completing significant work or before context switches

**User Stories** (`docs/user-stories/`)
- Organized by epic in folders: `epic-NN-name/`
- Story files: `story-NN_description.md`
- Each epic folder has a README.md with overview and story list
- Stories include acceptance criteria, tasks, and status tracking

**References** (`docs/references/`)
- Read-only reference materials and archived code
- `iro-calc/` contains original JavaScript implementation for formula reference

### Godoc Comments

```go
// GetMonster retrieves complete monster data by ID or name.
//
// The identifier can be either:
//   - Numeric string: "1002" (monster ID)
//   - Name string: "Poring" (case-sensitive)
//
// Returns an error if the monster is not found in the database.
//
// Example:
//   monster, err := sdk.GetMonster("Poring")
//   if err != nil {
//       // handle error
//   }
//   fmt.Printf("HP: %d\n", monster.HP)
func (sdk *SDK) GetMonster(identifier string) (*MonsterInfo, error) {
    // implementation
}
```

**Rules:**
- First sentence is a short summary
- Use full sentences with periods
- Document parameters, returns, and errors
- Include usage examples for complex APIs
- Explain units and ranges

### README Files

- `README.md` - User-facing project documentation
- `README-LLM.md` - This file (LLM implementation guide)
- `docs/README.md` - Documentation index
- `docs/design/README.md` - Design document conventions
- `docs/worklog/README.md` - Worklog conventions
- `docs/user-stories/README.md` - User story organization
- `docs/references/README.md` - Reference materials guide

**Every major folder MUST have a README.md explaining its purpose and rules.**

---

## Testing Requirements

### Test Coverage Requirements

- **Minimum:** 80% code coverage
- **Target:** 90%+ code coverage
- **Critical paths:** 100% coverage (formulas, calculations)

### Test Types

**1. Unit Tests**
```go
// Test individual functions in isolation
func TestCalculateATK_BasicStats(t *testing.T) {
    char := &CharacterState{
        BaseLevel: 10,
        STR: 20,
    }
    
    atk := calculateATK(char)
    
    // ATK = (10/4) + 20 + (20/10)^2 = 2 + 20 + 4 = 26
    assert.Equal(t, 26, atk)
}
```

**2. Integration Tests**
```go
// Test full workflows with real data
func TestItemHuntWorkflow_Scallop(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // 1. Find monsters that drop Scallop
    monsters, err := sdk.GetMonstersDropping("Scallop")
    require.NoError(t, err)
    require.NotEmpty(t, monsters)
    
    // 2. Calculate matchup for first monster
    result, err := sdk.CalculateMatchup(MatchupRequest{
        MonsterName: monsters[0].MonsterName,
        Character:   testCharacter,
    })
    require.NoError(t, err)
    
    // 3. Verify result structure
    assert.Greater(t, result.SuccessRate, 0.0)
    assert.Greater(t, result.TimeToKill, 0.0)
}
```

**3. Formula Validation Tests**
```go
// Validate against known RO calculations
func TestDamageFormula_iROwikiExample(t *testing.T) {
    // Example from iROwiki.org/wiki/Attack
    char := &CharacterState{
        BaseLevel: 50,
        STR: 60,
        Weapon: "Stiletto",  // ATK 87
    }
    
    monster := &MonsterInfo{
        DEF: 10,
        VIT: 20,
    }
    
    damage := calculateDamage(char, monster)
    
    // Expected: [min, max] damage range
    // Validate ±5% tolerance
    assert.InDelta(t, 45, damage.Min, 2.25)
    assert.InDelta(t, 65, damage.Max, 3.25)
}
```

**4. Error Handling Tests**
```go
func TestGetMonster_NotFound(t *testing.T) {
    sdk := setupTestSDK(t)
    
    _, err := sdk.GetMonster("NonexistentMonster")
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "not found")
}
```

### Test Fixtures

Store test data in `test/fixtures/`:
- `test_monsters.yml` - Sample monsters
- `test_items.yml` - Sample items
- `test_drops.yml` - Sample drop tables

---

## Success Criteria

### Phase 1: Database & Lookup (Complete)
- ✅ Load rAthena YAML files
- ✅ Parse to Go structs
- ✅ Implement GetMonster(), GetItem()
- ✅ Tests pass with 80%+ coverage

### Phase 2: Search (Complete)
- ✅ SearchMonsters() with all filters
- ✅ SearchItems() with all filters
- ✅ Map lookups
- ✅ Tests pass

### Phase 3: Calculator (Complete)
- ✅ Damage formulas accurate (±5%)
- ✅ Success rate calculation
- ✅ Time to kill estimation
- ✅ Formula validation tests pass

### Phase 4: Integration (Complete)
- ✅ All APIs working together
- ✅ JSON serialization working
- ✅ Item hunt workflow end-to-end
- ✅ Documentation complete

### Production Ready
- ✅ 90%+ test coverage
- ✅ All formulas validated
- ✅ Performance: <10ms per calculation
- ✅ Memory: <100MB database load
- ✅ Zero panics, proper error handling

---

## Example Usage Pattern

```go
package main

import (
    "fmt"
    "github.com/lenaxia/goKoreCalcSDK/pkg/iroanalyzer"
)

func main() {
    // Initialize SDK
    sdk, err := iroanalyzer.NewSDK(iroanalyzer.Config{
        RathenaDBPath: "/home/user/rathena/db",
        Mode:          "re",
        CacheEnabled:  true,
    })
    if err != nil {
        panic(err)
    }
    
    // 1. Find monsters that drop item
    sources, _ := sdk.GetMonstersDropping("Scallop")
    
    // 2. Analyze each monster
    myChar := iroanalyzer.CharacterState{
        BaseLevel: 25,
        JobClass:  "Swordman",
        STR: 35, AGI: 20, VIT: 30,
        Weapon: "Bastard Sword",
    }
    
    for _, source := range sources {
        result, _ := sdk.CalculateMatchup(iroanalyzer.MatchupRequest{
            MonsterName: source.MonsterName,
            Character:   myChar,
        })
        
        fmt.Printf("%s: %.0f%% success, %.1fs kill\n",
            source.MonsterName,
            result.SuccessRate*100,
            result.TimeToKill)
    }
    
    // SDK returns pure data
    // LLM decides which monster to hunt
}
```

---

## Additional Resources

- [Design Documents](docs/design/) - Architecture and technical specifications
- [Work Logs](docs/worklog/) - Development progress and decisions
- [User Stories](docs/user-stories/) - Feature requirements and epics
- [Original iRO Calculator](docs/references/iro-calc/) - Reference implementation
- [RO Formula Reference](https://irowiki.org/wiki/Attack)
- [rAthena Documentation](https://github.com/rathena/rathena/wiki)
- [Go Testing Guide](https://golang.org/doc/tutorial/add-a-test)

---

**Remember:** This SDK provides facts. The LLM provides strategy.
