# Contributing to goKoreCalcSDK

Thank you for your interest in contributing to goKoreCalcSDK! This document provides guidelines and standards for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Standards](#development-standards)
- [Testing Requirements](#testing-requirements)
- [Documentation Guidelines](#documentation-guidelines)
- [Pull Request Process](#pull-request-process)
- [Formula Accuracy](#formula-accuracy)

## Code of Conduct

This project follows professional software engineering standards. Be respectful, collaborative, and constructive in all interactions.

## For LLM Agents 🤖

**Quick Commands for AI Assistants:**
```bash
make setup      # Setup everything (first time)
make fmt        # Format code (ALWAYS before commit)
make ci         # Run full CI locally
make pre-commit # Pre-commit checks (fmt + lint + test)
```

**Common Pitfalls:**
- ⚠️ Run `gofmt -s -w .` before every commit
- ⚠️ Use `=` not `:=` when reusing error variables (shadow check)
- ⚠️ Example tests match EXACT output (database changes break them)
- ⚠️ Use `internal/logger` not `fmt.Fprintf(os.Stderr, ...)` for warnings

See [Linting Philosophy](#linting-philosophy) section below for details.

## Getting Started

### Prerequisites

- Go 1.23 or higher (pinned version)
- rAthena database files for testing
- Git for version control
- Familiarity with Ragnarok Online game mechanics

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/lenaxia/goKoreCalcSDK.git
cd goKoreCalcSDK

# Install dependencies and setup hooks
make setup

# Or manually:
go mod download
./scripts/setup-hooks.sh

# Run tests to verify setup
make test
```

## Development Standards

### 1. Test-Driven Development (TDD)

**All code must be test-driven.** Write tests before implementation.

```go
// Example: Write test first
func TestGetMonsterByID(t *testing.T) {
    sdk := setupTestSDK(t)
    monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
    
    require.NoError(t, err)
    assert.Equal(t, "Poring", monster.Name)
    assert.Equal(t, 1, monster.Level)
}

// Then implement the function
func (s *SDK) GetMonsterByID(id int, mode FormulaMode) (*MonsterInfo, error) {
    // Implementation
}
```

### 2. Type Safety

- **No `interface{}`** in public APIs
- **No `map[string]interface{}`** in public types
- Use strongly-typed structs for all data
- All types must be JSON-serializable

**Good:**
```go
type MonsterInfo struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Level int    `json:"level"`
}
```

**Bad:**
```go
type MonsterInfo map[string]interface{} // ❌ Never do this
```

### 3. Pure Data Philosophy

The SDK returns **ONLY factual data**, never recommendations or opinions.

**Good:**
```go
return &MatchupResult{
    SuccessRate: 0.85,        // 85% success rate
    TimeToKill:  12.3,        // 12.3 seconds
    DamageRange: DamageRange{Min: 45, Max: 55},
}
```

**Bad:**
```go
return &MatchupResult{
    Recommendation: "Good monster to hunt",  // ❌ No opinions
    Difficulty:     "Easy",                  // ❌ No subjective assessments
}
```

### 4. Code Style

Follow standard Go conventions:

- Use `gofmt -s` for formatting (simplified)
- Use `golangci-lint` for linting
- Follow [Effective Go](https://golang.org/doc/effective_go)
- Follow [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

```bash
# Format code (ALWAYS run before commit)
make fmt

# Run linter
make lint

# Run everything
make ci
```

## Linting Philosophy

We balance **code quality** with **practicality**:

### ✅ Enabled Linters (Keep These Clean)
- **errcheck**: Catch unchecked errors (critical)
- **govet**: Catch common mistakes and bugs  
- **staticcheck**: Static analysis for bugs
- **gosec**: Security vulnerability detection
- **gofmt**: Code formatting consistency
- **goimports**: Import statement formatting
- **gocyclo**: Complexity check (threshold: 40)
- **gosimple**: Simplification suggestions
- **unused**: Dead code detection

### ❌ Disabled Linters (Intentionally)
- **gocritic (style rules)**: Too opinionated, creates maintenance burden
  - We keep diagnostic/performance but disable style checks
- **dupl (in formulas/)**: Physical and magical damage use same formula (intentional)
- **dupl (in database/)**: Index building has similar patterns (intentional)  
- **unused/unparam (in test/mocks/)**: Mocks implement full interfaces (required)
- **G306 (gosec)**: File permissions - we intentionally use 0644 for config files

**Why?** Focus on correctness over style. Reduce LLM/developer friction.

### Common Issues & Solutions

#### Shadow Variables ⚠️
```go
// ❌ BAD - creates shadow
err := doThing1()
if err := doThing2(); err != nil { // shadows outer err!
    return err
}

// ✅ GOOD - reuse variable  
err := doThing1()
if err != nil {
    return err
}
err = doThing2()
if err != nil {
    return err
}
```

#### Example Tests Are Fragile ⚠️
```go
// Example tests match EXACT output
func ExampleSDK_SearchMonsters() {
    // ... code ...
    // Output:
    // Red Plant (Level 1)  // Must match exactly, including whitespace!
}
```
**Impact**: Changing database data or adding warnings breaks example tests.

#### Logger Usage ⚠️
```go
// ❌ Don't use fmt for warnings (breaks example tests)
fmt.Fprintf(os.Stderr, "Warning: %s\n", msg)

// ✅ Use logger (respects GOKORECALC_DEBUG env var)
import "github.com/lenaxia/goKoreCalcSDK/internal/logger"
logger.Warnf("Warning: %s", msg)
```

### 5. Error Handling

Use structured errors with clear context:

```go
// Good error handling
if monster == nil {
    return NewNotFoundError("GetMonsterByID", "monster", fmt.Sprintf("ID %d", id))
}

// Include operation context
if err != nil {
    return nil, &SDKError{
        Op:      "AnalyzeMatchup",
        Err:     err,
        Message: "failed to calculate damage",
        Code:    "CALCULATION_FAILED",
    }
}
```

## Testing Requirements

### Test Coverage

- Minimum 80% test coverage
- All public APIs must have tests
- All error paths must be tested
- Edge cases must be covered

```bash
# Run tests with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Test Organization

```go
// Table-driven tests for multiple cases
func TestSearchMonsters(t *testing.T) {
    tests := []struct {
        name    string
        query   MonsterSearchQuery
        want    int
        wantErr bool
    }{
        {
            name:  "level range 1-10",
            query: MonsterSearchQuery{MinLevel: 1, MaxLevel: 10},
            want:  15,
        },
        {
            name:    "invalid level range",
            query:   MonsterSearchQuery{MinLevel: 10, MaxLevel: 1},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### Benchmark Tests

Performance-critical code should include benchmarks:

```go
func BenchmarkGetMonsterByID(b *testing.B) {
    sdk := setupTestSDK(b)
    b.ResetTimer()
    
    for i := 0; i < b.N; i++ {
        _, _ = sdk.GetMonsterByID(1002, FormulaModeRenewal)
    }
}
```

## Documentation Guidelines

### 1. Godoc Comments

All exported types and functions must have godoc comments:

```go
// MonsterInfo represents complete monster data from the database.
//
// Contains all monster properties including stats, behavior, and drops.
// All fields are JSON-serializable for easy integration with external systems.
//
// Example:
//
//	monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("%s (Level %d)\n", monster.Name, monster.Level)
type MonsterInfo struct {
    // ID is the unique monster identifier from mob_db.yml.
    // Example: 1002 (Poring), 1003 (Fabre)
    ID int `json:"id"`
    
    // Name is the display name shown to players.
    Name string `json:"name"`
}
```

### 2. Field Documentation

Document all struct fields with:
- Purpose and meaning
- Units (seconds, percentage, etc.)
- Valid ranges
- Examples

```go
// TimeToKill is the estimated time to kill in seconds.
// Based on average damage and attack speed.
// Example: 12.5 = 12.5 seconds
TimeToKill float64 `json:"time_to_kill"`

// SuccessRate is the probability of winning (0.0-1.0).
// 0.85 = 85% success rate
SuccessRate float64 `json:"success_rate"`
```

### 3. Examples

Provide runnable examples in `*_test.go` files:

```go
func ExampleSDK_GetMonsterByID() {
    sdk, _ := NewSDK(Config{RathenaDBPath: "/path/to/db"})
    defer sdk.Close()
    
    monster, _ := sdk.GetMonsterByID(1002, FormulaModeRenewal)
    fmt.Printf("%s (Level %d)\n", monster.Name, monster.Level)
    // Output: Poring (Level 1)
}
```

## Pull Request Process

### 1. Before Submitting

Run the pre-commit checks:
```bash
make pre-commit
```

This runs:
- [ ] Code formatting: `gofmt -s -w .`
- [ ] All tests pass: `go test -short ./...`
- [ ] Linter passes: `golangci-lint run`
- [ ] Test coverage is adequate (80%+)
- [ ] Documentation is updated
- [ ] Examples are provided for new features

### 2. Commit Messages

Use conventional commits format:
```
feat: add FindSuitableMonsters API

Implements US-6.8 to find monsters suitable for farming based on
character stats and efficiency criteria.

- Add FindSuitableMonsters method
- Add SuitabilityCriteria type  
- Add comprehensive tests
- Update documentation
```

Types: `feat`, `fix`, `docs`, `test`, `refactor`, `chore`

### 3. Pull Request Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Tests added/updated
- [ ] All tests pass
- [ ] Manual testing performed

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] No breaking changes (or documented)
```

## Formula Accuracy

### Validation Requirements

All formulas must be validated against official Ragnarok Online mechanics:

1. **Reference Sources**:
   - iRO Wiki formulas: https://irowiki.org/wiki/Attack
   - rAthena source code
   - Official kRO documentation

2. **Accuracy Tolerance**: ±5% from official calculations

3. **Test Data**: Use known monster/character combinations with verified results

### Formula Documentation

Document all formulas with:
- Formula expression
- Variable definitions
- Mode-specific variations
- Reference links

```go
// calculateDamage computes physical damage using the Renewal formula.
//
// Formula: ATK × (1 + STR/100) × ElementModifier × SizeModifier
//
// Variables:
//   - ATK: Total attack power (weapon + stats)
//   - STR: Character strength stat
//   - ElementModifier: Element vs element multiplier (0.0-2.0)
//   - SizeModifier: Weapon size penalty (0.75-1.0)
//
// Reference: https://irowiki.org/wiki/Attack#Renewal
func calculateDamage(atk, str int, elem, size float64) int {
    // Implementation
}
```

## Makefile Commands

All common development tasks have Makefile targets:

| Command | Description |
|---------|-------------|
| `make setup` | Install tools and setup pre-commit hooks (first time) |
| `make fmt` | Format all Go files with `gofmt -s` |
| `make lint` | Run golangci-lint |
| `make test` | Run all tests |
| `make test-short` | Run tests without race detector (faster) |
| `make test-race` | Run tests with race detector (slower, thorough) |
| `make ci` | Run full CI checks locally (fmt + lint + test) |
| `make build` | Build the CLI tool |
| `make clean` | Remove build artifacts |
| `make pre-commit` | Run pre-commit checks (use before `git commit`) |
| `make help` | Show all available commands |

**For LLMs:** Always run `make fmt` before generating code diffs.

## Questions?

- Open an issue for bugs or feature requests
- Check [README-LLM.md](README-LLM.md) for detailed implementation guidelines
- Review existing code for examples

Thank you for contributing to goKoreCalcSDK!
