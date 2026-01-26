# ragnaDataSDK - LLM Development Guide

**Last Updated**: January 2026  
**Target Audience**: LLM agents, AI coding assistants, automated development tools

This document provides essential context and guidelines for LLM agents contributing to ragnaDataSDK.

---

## Project Overview

**ragnaDataSDK** is a production-ready Go library and CLI tool for Ragnarok Online game mechanics and combat analysis.

### Core Purpose
Provide a **pure data API** that returns factual calculations and game data without opinions or recommendations. Strategic decisions are left to the consumer (application layer or LLM).

### Key Stats
- **Language**: Go 1.23+
- **Tests**: 1,300+ passing (85%+ coverage)
- **Database**: 3,000+ monsters, 10,000+ items, 7,800+ NPCs
- **Status**: Production-ready (v1.1.0)
- **Architecture**: Clean, type-safe, zero technical debt

---

## Architecture Quick Reference

```
ragnaDataSDK/
├── pkg/ragnarokSDK/              # Public SDK API (main entry point)
│   ├── sdk.go                    # SDK struct and core methods
│   ├── types.go                  # Public data structures
│   └── search.go                 # Search functionality
├── internal/
│   ├── database/                 # rAthena YAML loader
│   │   ├── loader.go            # Main database loader
│   │   ├── monster_loader.go    # Monster data parsing
│   │   ├── item_loader.go       # Item data parsing
│   │   └── errors.go            # Custom error types
│   ├── calculator/              # Combat analysis engine
│   │   ├── calculator.go        # Matchup analysis
│   │   └── stats.go             # Stat calculations
│   ├── formulas/                # Game mechanics formulas
│   │   ├── iro/                 # IRO Renewal formulas
│   │   └── classic/             # Pre-Renewal formulas
│   ├── cache/                   # LRU caching layer
│   └── types/                   # Internal data structures
├── cmd/ragnadata/               # CLI tool
│   ├── main.go
│   └── commands/                # CLI commands
├── examples/                     # Usage examples
├── test/                        # Test helpers and mocks
└── docs/                        # Design docs and user stories
```

### Data Flow
```
rAthena DB Files (YAML)
    ↓
internal/database (loader)
    ↓
internal/types (structs)
    ↓
internal/calculator + formulas
    ↓
pkg/ragnarokSDK (public API)
    ↓
Consumer (application/LLM)
```

---

## Development Standards

### 1. Test-Driven Development (TDD)

**CRITICAL**: Always write tests before implementation.

```go
// ✅ CORRECT: Test first
func TestCalculatePhysicalDamage(t *testing.T) {
    // Arrange
    input := calculator.DamageInput{ATK: 100, DEF: 50}
    // Act
    result := calculator.CalculatePhysicalDamage(input)
    // Assert
    if result != 50 {
        t.Errorf("expected 50, got %d", result)
    }
}

// Then implement
func CalculatePhysicalDamage(input DamageInput) int {
    return input.ATK - input.DEF
}
```

### 2. Type Safety

**NEVER** use `map[string]interface{}` or `interface{}` for data structures.

```go
// ❌ WRONG
type Monster map[string]interface{}

// ✅ CORRECT
type Monster struct {
    ID       int    `yaml:"Id"`
    Name     string `yaml:"Name"`
    Level    int    `yaml:"Level"`
    HP       int    `yaml:"Hp"`
    BaseExp  int    `yaml:"BaseExp"`
}
```

### 3. Error Handling

Use structured errors with context:

```go
// ✅ CORRECT
type SDKError struct {
    Op      string  // Operation that failed
    Code    string  // Error code (ErrNotFound, ErrInvalidInput, etc.)
    Message string  // Human-readable message
    Err     error   // Underlying error
}

func (e *SDKError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("%s: %s: %v", e.Op, e.Message, e.Err)
    }
    return fmt.Sprintf("%s: %s", e.Op, e.Message)
}

// Usage
if monster == nil {
    return nil, &SDKError{
        Op:      "GetMonsterByID",
        Code:    ErrNotFound,
        Message: fmt.Sprintf("monster %d not found", id),
    }
}
```

### 4. Pure Data API

**NEVER** include recommendations or strategic advice in return values:

```go
// ❌ WRONG
type MatchupResult struct {
    SuccessRate float64
    Recommendation string  // "This is a good monster to farm"
}

// ✅ CORRECT
type MatchupResult struct {
    SuccessRate      float64  // 0.0 to 1.0
    TimeToKill       float64  // seconds
    PlayerDamage     int      // damage per hit
    MonsterDamage    int      // damage per hit
    HitRate          float64  // 0.0 to 1.0
}
```

### 5. Zero Technical Debt

**NO** TODO comments, stub functions, or incomplete implementations in production code.

```go
// ❌ WRONG
func CalculateMagicDamage(input DamageInput) int {
    // TODO: Implement magic damage formula
    return 0
}

// ✅ CORRECT - Either implement fully or don't commit
func CalculateMagicDamage(input DamageInput) int {
    baseDamage := input.MATK * input.SkillMultiplier
    reduction := calculateMagicReduction(input.MDEF)
    return applyElementModifier(baseDamage - reduction, input.Element)
}
```

---

## Common Tasks

### Adding a New Feature

1. **Write user story** in `docs/user-stories/epic-XX/`
2. **Write tests** in appropriate `*_test.go` file
3. **Implement** feature to pass tests
4. **Update documentation** if API changes
5. **Run full CI**: `make ci`

### Adding a New Formula

1. **Research formula** - reference iRO Wiki or rAthena source
2. **Write test cases** with known inputs/outputs
3. **Implement in appropriate package**:
   - IRO Renewal: `internal/formulas/iro/`
   - Pre-Renewal: `internal/formulas/classic/`
4. **Benchmark if performance-critical**

Example test:
```go
func TestPhysicalDamage_KnownScenario(t *testing.T) {
    // From iRO Wiki: ATK 150 vs DEF 50 = 100 damage
    calc := iro.NewCalculator()
    input := iro.PhysicalDamageInput{
        ATK: 150,
        DEF: 50,
        ElementModifier: 1.0,
        SizeModifier: 1.0,
    }
    result := calc.CalculatePhysicalDamage(input)
    if result != 100 {
        t.Errorf("expected 100, got %d", result)
    }
}
```

### Modifying Existing Code

1. **Read existing tests** to understand behavior
2. **Add new test cases** for your changes
3. **Modify implementation**
4. **Ensure all tests pass**: `go test ./...`
5. **Run linter**: `make lint`

---

## Code Style Guide

### File Organization

```go
// Standard Go file structure:
package calculator

import (
    // stdlib first
    "fmt"
    "math"
    
    // third-party packages
    "github.com/example/pkg"
    
    // internal packages
    "github.com/lenaxia/ragnaDataSDK/internal/types"
)

// Constants
const (
    MaxLevel = 99
    MinLevel = 1
)

// Types
type Calculator struct {
    mode FormulaMode
}

// Constructor
func NewCalculator(mode FormulaMode) *Calculator {
    return &Calculator{mode: mode}
}

// Methods
func (c *Calculator) AnalyzeMatchup(...) (*MatchupResult, error) {
    // implementation
}
```

### Naming Conventions

- **Exported types**: `PascalCase` (e.g., `MonsterInfo`, `MatchupResult`)
- **Unexported types**: `camelCase` (e.g., `cacheEntry`, `searchQuery`)
- **Constants**: `PascalCase` (e.g., `FormulaModeRenewal`)
- **Functions**: `PascalCase` for exported, `camelCase` for private
- **Interfaces**: `-er` suffix (e.g., `FormulaCalculator`, `DataLoader`)

### Comments

```go
// ✅ CORRECT: Package-level comment
// Package calculator provides combat analysis and matchup calculations
// for Ragnarok Online game mechanics.
package calculator

// ✅ CORRECT: Exported function comment
// CalculatePhysicalDamage computes physical damage dealt by an attacker
// to a target, applying all relevant modifiers including element, size,
// and race multipliers.
//
// The calculation follows iRO Renewal mechanics:
//   damage = (ATK - DEF) * elementMod * sizeMod * raceMod
func CalculatePhysicalDamage(input DamageInput) int {
    // implementation
}

// ✅ CORRECT: Inline comment explaining non-obvious logic
// Element table uses 1-indexed values (1=Neutral, 2=Water, etc.)
// so we offset by 1 when accessing the slice
elementMod := elementTable[element-1][targetElement-1]
```

---

## Testing Guidelines

### Test Structure

Follow **Arrange-Act-Assert** pattern:

```go
func TestSearchMonsters_ByLevel(t *testing.T) {
    // Arrange - setup test data
    db := setupTestDatabase(t)
    sdk := setupTestSDK(db)
    query := ragnarokSDK.MonsterSearchQuery{
        MinLevel: 20,
        MaxLevel: 30,
    }
    
    // Act - execute the operation
    results, err := sdk.SearchMonsters(query, ragnarokSDK.FormulaModeRenewal)
    
    // Assert - verify results
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(results) == 0 {
        t.Error("expected results, got none")
    }
    for _, monster := range results {
        if monster.Level < 20 || monster.Level > 30 {
            t.Errorf("monster %s level %d outside range", monster.Name, monster.Level)
        }
    }
}
```

### Test Coverage Expectations

- **Critical paths**: 90-100% coverage
- **Overall average**: 85%+ coverage
- **Performance code**: Benchmarks required

```bash
# Check coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Writing Benchmarks

```go
func BenchmarkCalculatePhysicalDamage(b *testing.B) {
    calc := iro.NewCalculator()
    input := iro.PhysicalDamageInput{
        ATK: 150,
        DEF: 50,
        ElementModifier: 1.0,
        SizeModifier: 1.0,
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        calc.CalculatePhysicalDamage(input)
    }
}
```

---

## Git Workflow

### Before Committing

**ALWAYS** run these commands:

```bash
make fmt      # Format code
make lint     # Run linter
make test     # Run tests
```

Or run all at once:
```bash
make ci       # Runs fmt + lint + test
```

### Pre-commit Hooks

Pre-commit hooks are installed automatically via `make setup` and run:
1. `gofmt -s` - Format code
2. `golangci-lint` - Lint code
3. `go test -short` - Run tests

To skip hooks (not recommended):
```bash
git commit --no-verify
```

### Commit Messages

Follow conventional commits format:

```
<type>: <description>

[optional body]
[optional footer]
```

Types:
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `refactor:` - Code refactoring
- `test:` - Test additions/changes
- `chore:` - Build/tooling changes

Examples:
```
feat: add spawn location filtering to monster search

Implements US-X.X requirement for filtering monsters
by spawn map and spawn count.

fix: correct element modifier calculation for Ghost element

The ghost vs ghost matchup was returning incorrect values.
Fixed by using proper element table index.
```

---

## Common Pitfalls

### ❌ Don't Forget Mode Parameter

Most SDK methods require a `FormulaMode` parameter:

```go
// ❌ WRONG - missing mode
monster, err := sdk.GetMonsterByName("Poring")

// ✅ CORRECT
monster, err := sdk.GetMonsterByName("Poring", ragnarokSDK.FormulaModeRenewal)
```

### ❌ Don't Use Float for Game Stats

Game stats are integers - using floats introduces rounding errors:

```go
// ❌ WRONG
type Stats struct {
    STR float64
    AGI float64
}

// ✅ CORRECT
type Stats struct {
    STR int
    AGI int
}
```

### ❌ Don't Ignore Errors

Always handle errors explicitly:

```go
// ❌ WRONG
monster, _ := sdk.GetMonsterByID(1002, mode)

// ✅ CORRECT
monster, err := sdk.GetMonsterByID(1002, mode)
if err != nil {
    return fmt.Errorf("failed to get monster: %w", err)
}
```

### ❌ Don't Modify Shared Data

The SDK is designed for concurrent read access:

```go
// ❌ WRONG - modifying returned data
monster, _ := sdk.GetMonsterByID(1002, mode)
monster.HP = 9999  // Modifies cached data!

// ✅ CORRECT - copy if you need to modify
monster, _ := sdk.GetMonsterByID(1002, mode)
modifiedMonster := *monster
modifiedMonster.HP = 9999
```

---

## Formula References

### Primary Sources

1. **iRO Wiki**: https://irowiki.org/wiki/Attack
   - Physical damage formulas
   - ASPD calculations
   - Element tables

2. **rAthena Source**: https://github.com/rathena/rathena
   - `src/map/battle.cpp` - Combat calculations
   - `src/map/status.cpp` - Stat calculations
   - `src/map/mob.cpp` - Monster behavior

3. **Divine Pride**: https://www.divine-pride.net/
   - Database verification
   - Drop rates
   - Spawn data

### Formula Mode Differences

**Renewal (Post-EP 13.1)**:
- ATK = StatusATK + WeaponATK
- DEF = HardDEF + SoftDEF
- Weapon level affects damage
- New ASPD formula

**Pre-Renewal (Classic)**:
- ATK = (StatusATK + WeaponATK) * 2
- DEF subtractive only
- Simpler ASPD calculation

---

## Performance Guidelines

### Target Benchmarks

- Monster/Item lookup: < 1ms
- Search operations: < 100ms
- Combat analysis: < 5ms
- Cached reads: < 1ms

### Optimization Tips

1. **Use caching** for repeated lookups
2. **Pre-compute** values in constructors
3. **Avoid allocations** in hot paths
4. **Use integer math** instead of float where possible

Example:
```go
// ✅ GOOD - pre-computed multiplier
type Calculator struct {
    elementTable [10][10]float64  // Computed once
}

// ✅ GOOD - integer math
damage := (atk * 100 / def)  // Returns integer

// ❌ BAD - repeated allocation
for _, monster := range monsters {
    table := loadElementTable()  // Loads every iteration!
}
```

---

## Debugging Tips

### Enable Debug Logging

```go
sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
    // ... other config
    Logger: ragnarokSDK.LoggerConfig{
        Level: "debug",
        Output: os.Stderr,
    },
})
```

### Use Test Helpers

```go
// Use test builders for complex objects
monster := test.NewMonsterBuilder().
    WithID(1002).
    WithName("Poring").
    WithLevel(1).
    WithHP(50).
    Build()
```

### Print Intermediate Values

```go
// Useful for debugging formulas
t.Logf("ATK=%d DEF=%d Mod=%.2f Result=%d", 
    atk, def, modifier, result)
```

---

## Release Process

Releases are automated via GitHub Actions when tags are pushed:

```bash
# Create and push tag
git tag v1.2.0
git push origin v1.2.0
```

The workflow will:
1. Run full test suite
2. Build binaries for all platforms
3. Bundle rAthena database
4. Create GitHub release with artifacts

---

## Support & Resources

### Documentation
- [README.md](README.md) - User-facing documentation
- [PROJECT_STATUS.md](PROJECT_STATUS.md) - Complete project metrics
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines
- [docs/design/](docs/design/) - Design documents
- [docs/user-stories/](docs/user-stories/) - Feature specifications

### Getting Help
- Check [examples/](examples/) directory
- Read existing tests for usage patterns
- Review [API documentation](https://pkg.go.dev/github.com/lenaxia/ragnaDataSDK)

### Making Changes
1. Read relevant user story in `docs/user-stories/`
2. Check existing tests for patterns
3. Write tests first (TDD)
4. Implement feature
5. Run `make ci` before committing
6. Push and let CI validate

---

## Quick Command Reference

```bash
# Development
make setup          # One-time setup (installs tools & hooks)
make fmt            # Format code
make lint           # Run linter
make test           # Run all tests
make ci             # Run full CI locally (fmt + lint + test)

# Building
make build          # Build CLI tool
make build-all      # Build for all platforms

# Testing
go test ./...                    # All tests
go test -short ./...             # Skip slow tests
go test -race ./...              # Race detector
go test -cover ./...             # With coverage
go test -bench=. ./internal/...  # Benchmarks

# Running CLI
./bin/ragnadata monster Poring --db ~/rathena/db
./bin/ragnadata --help
```

---

## Final Checklist

Before submitting changes, verify:

- [ ] Tests written before implementation (TDD)
- [ ] All tests passing (`go test ./...`)
- [ ] Code formatted (`make fmt`)
- [ ] Linter passing (`make lint`)
- [ ] No `TODO` comments in production code
- [ ] All functions have godoc comments
- [ ] Error handling is explicit
- [ ] Types are strongly-typed (no `interface{}`)
- [ ] Performance benchmarks added if needed
- [ ] Documentation updated if API changed

---

**Remember**: This is a pure data API. Return facts, not opinions. Let the consumer make strategic decisions.
