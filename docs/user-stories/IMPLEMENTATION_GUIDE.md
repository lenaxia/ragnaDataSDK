# goKoreCalcSDK - LLM Implementation Guide

**Project**: goKoreCalcSDK - Ragnarok Online Damage Calculator SDK  
**Purpose**: Prompt templates and guidelines for LLM-driven implementation  
**Version**: 1.0  
**Status**: Ready for Use

---

## Overview

This document provides standardized prompt templates for implementing user stories in goKoreCalcSDK using LLM agents. All stories follow **Test-Driven Development (TDD)** methodology and have comprehensive documentation.

**Architecture**: Pure data SDK with clean separation between domains (Database, Formulas, Calculator, Search, Cache, API).

---

## Quick Reference

### Epic Status

| Epic | Name | Stories | Status | Priority |
|------|------|---------|--------|----------|
| Epic 1 | Database Loader Foundation | 8 stories | 1/8 implemented | Critical |
| Epic 2 | Formula Abstraction Layer | 12 stories | Documentation ready | Critical |
| Epic 3 | Combat Calculator Engine | 12 stories | Documentation ready | High |
| Epic 4 | Search & Query Engine | 12 stories | Documentation ready | Medium |
| Epic 5 | Caching Layer | 12 stories | Documentation ready | Low |
| Epic 6 | SDK API Layer | 12 stories | Documentation ready | Critical |

---

## Prompt 1: Story Implementation

Use this prompt to implement any user story in goKoreCalcSDK:

```
Start with ./README-LLM.md to familiarize yourself with this repo.

Then read these documents IN ORDER:
1. docs/user-stories/epic-{N}/US-{N}.{X}-{story-name}.md (PRIMARY - story specification)
2. docs/design/2026-01-22_{NN}_lld_{domain}_*.md (domain-specific LLD)
3. docs/design/2026-01-22_07_test_architecture_strategy.md (testing approach)
4. test/fixtures/validation/iro_formulas.json (formula validation data, if applicable)
5. test/README.md (test infrastructure overview)

Then implement Epic {N} Story {X} following Test-Driven Development:

**Phase 1: Understand & Plan (30 minutes)**
- Read user story completely
- Review acceptance criteria (all must be met)
- Review technical implementation guide
- Identify files to create/modify
- Review common pitfalls section

**Phase 2: Setup Tests (1-2 hours)**
- Write ALL tests FIRST (they must fail initially)
- Use test builders from test/helpers/builders/
- Use test assertions from test/helpers/assertions/
- Use mock implementations from test/mocks/
- Load test fixtures from test/fixtures/
- Follow test examples in story document

**Phase 3: Implement Code (2-4 hours)**
- Follow implementation guide step-by-step
- Implement minimal code to make tests pass
- Use code examples from story document
- Follow existing patterns in internal/*/
- Handle errors properly (wrap with context)

**Phase 4: Validation (1 hour)**
- Run all tests: `go test ./...`
- Check coverage: `go test -cover ./...`
- Run race detector: `go test -race ./...`
- Run linter: `go vet ./...` and `golangci-lint run`
- Run benchmarks (if applicable): `go test -bench=. ./...`
- Verify Definition of Done checklist

Critical requirements:
- **TDD always**: Tests first, then implementation
- **Follow patterns**: Use existing code as reference
- **Type safety**: No interface{} or map[string]interface{}
- **Error handling**: Wrap errors with context using fmt.Errorf
- **Thread safety**: Use sync.RWMutex where specified
- **Performance**: Meet targets in story (e.g., <100ms, <100ns)
- **No shortcuts**: Complete all work fully
- **Test coverage**: Achieve coverage target (usually 85-90%)

Reference Sources:
1. **User Story** - `docs/user-stories/epic-{N}/US-{N}.{X}-*.md` (PRIMARY)
2. **LLD** - `docs/design/*_lld_*.md` (domain design)
3. **Test Infrastructure** - `test/README.md`, `test/example_test.go`
4. **Test Helpers** - `test/helpers/builders/*.go`, `test/helpers/assertions/*.go`
5. **Test Mocks** - `test/mocks/*.go`
6. **Validation Data** - `test/fixtures/validation/iro_formulas.json`
7. **Real Data** - `test/fixtures/re/*.yml`

The story is complete when:
- [ ] All acceptance criteria met (check story document)
- [ ] All unit tests pass (story specifies minimum count)
- [ ] All integration tests pass (if applicable)
- [ ] Test coverage meets target (usually 85-90%)
- [ ] No race conditions (`go test -race`)
- [ ] Performance benchmarks meet targets
- [ ] Code passes linting (`go vet`, `golangci-lint`)
- [ ] Documentation comments added (godoc format)
- [ ] Definition of Done checklist complete
- [ ] **ALL project tests pass**: `go test ./...`
```

---

## Prompt 2: Story Validation

Use this prompt to validate story completion:

```
Start with ./README-LLM.md to familiarize yourself with this repo.

Then read these documents:
1. docs/user-stories/epic-{N}/US-{N}.{X}-{story-name}.md (story specification)
2. docs/design/2026-01-22_{NN}_lld_{domain}_*.md (architecture requirements)

Validate that Epic {N} Story {X} has been fully implemented to specification.

DO NOT trust status updates or completion claims. Validate by:

1. **Acceptance Criteria Validation**
   - Read all acceptance criteria in story document
   - Verify each criterion is met (check code, tests, output)
   - Test each criterion manually if needed
   - Document which criteria pass/fail

2. **Test Coverage Validation**
   - Count unit tests (story specifies minimum count)
   - Count integration tests (if applicable)
   - Verify tests test the RIGHT things (not just passing)
   - Check test quality:
     * Happy paths covered
     * Unhappy paths covered (errors, edge cases)
     * Boundary conditions tested
     * Example: TestLoadMonsters_ValidFile, TestLoadMonsters_InvalidFile, etc.
   - Run tests: `go test -v ./internal/*/...`
   - Check coverage: `go test -cover ./internal/*/...`
   - Verify coverage meets target (usually 85-90%)

3. **Code Quality Validation**
   - Verify follows Go conventions (exported/unexported, naming)
   - Check type safety (no interface{}, proper types)
   - Verify error handling (errors wrapped with context)
   - Check thread safety (RWMutex used correctly)
   - Verify performance (run benchmarks if specified)
   - Check for code smells (duplication, complexity)
   - Run linter: `go vet ./...` and `golangci-lint run`

4. **Integration Validation**
   - Verify integrates with other components
   - Check domain boundaries (no circular dependencies)
   - Test with real data (rAthena fixtures)
   - Verify end-to-end flow works
   - Example: Load database → Build indices → Lookup monster

5. **Performance Validation**
   - Check load times (story specifies targets)
   - Verify lookup times (usually <100ns for O(1))
   - Test with large datasets (real rAthena data)
   - Run benchmarks: `go test -bench=. ./internal/*/...`
   - Check memory usage (if specified)

6. **Formula Validation** (if applicable)
   - Load test/fixtures/validation/iro_formulas.json
   - Run formula tests against validation data
   - Verify calculations match expected results (within tolerance)
   - Check all element modifiers
   - Check all size modifiers
   - Verify damage ranges

7. **Thread Safety Validation** (if applicable)
   - Run with race detector: `go test -race ./...`
   - Check RWMutex usage (Lock for writes, RLock for reads)
   - Test concurrent access (100+ goroutines)
   - Verify no deadlocks or race conditions

8. **Documentation Validation**
   - Verify godoc comments on exported types
   - Check godoc comments on exported functions
   - Verify package documentation (doc.go if needed)
   - Check inline comments for complex logic

If gaps exist, provide:
- **What** needs to be addressed (specific, actionable)
- **Why** it needs to be addressed (impact, risk)
- **How** it should be addressed (concrete steps)
- **File/Line** references (exact locations)
- **Priority** (critical, high, medium, low)

Format gaps as:
```
GAP 1: [Brief description]
File: [path/to/file.go:line]
Priority: [CRITICAL/HIGH/MEDIUM/LOW]
Impact: [What breaks if not fixed]
Fix: [Specific steps to address]
Validation: [How to verify fix]
```

Run full validation:
```bash
go test ./...
go test -cover ./...
go test -race ./...
go vet ./...
golangci-lint run
```

If ALL validations pass, respond with:
"✓ Epic {N} Story {X} validated. All acceptance criteria met. Ready for next story."

If gaps exist, provide detailed gap report for resolution.
```

---

## Epic-Specific Implementation Guides

### Epic 1: Database Loader Foundation

**Overview**: Load rAthena YAML files into strongly-typed Go structures with O(1) indices.

**Story Sequence**:
1. US-1.1: Load Monster Database (3 days) ← **COMPLETE**
2. US-1.2: Build Monster Indices (1 day)
3. US-1.3: Load Item Database (3 days)
4. US-1.4: Build Item Indices (1 day)
5. US-1.5: Generate Drop Tables (2 days)
6. US-1.6: Load Modifier Tables (1 day)
7. US-1.7: Database Error Handling (0.5 days)
8. US-1.8: Database Thread Safety (0.5 days)

**Key Files**:
- `internal/database/types.go` - Data structures
- `internal/database/yaml_loader.go` - YAML parsing
- `internal/database/database.go` - Main Database struct
- `internal/database/indices.go` - Index building
- `internal/database/drops.go` - Drop tables
- `internal/database/modifiers.go` - Modifier tables
- `internal/database/errors.go` - Error types
- `internal/database/loader.go` - Main Load() method

**Critical Requirements**:
- Parse rAthena YAML format exactly
- O(1) lookups (use maps, not arrays)
- Thread-safe (sync.RWMutex)
- Case-insensitive name lookups
- Load time <100ms for full database
- Memory <200MB for full database
- Test coverage ≥85%

**Common Pitfalls**:
- ❌ Wrong YAML tags (case-sensitive: `yaml:"Id"` not `yaml:"id"`)
- ❌ Not handling optional fields (`omitempty`)
- ❌ Returning slice element pointers (unstable)
- ❌ Forgetting to lock (race conditions)
- ❌ Using Lock instead of RLock for reads
- ✅ Use pointers in maps (`*Monster`)
- ✅ Normalize names for case-insensitive search
- ✅ Validate data during load
- ✅ Build indices in single pass

**Validation Checklist**:
- [ ] Loads real rAthena data (2,675+ monsters, 8,000+ items)
- [ ] All lookups O(1) performance
- [ ] Case-insensitive name search works
- [ ] No race conditions with `-race` flag
- [ ] Error messages include context
- [ ] Tests cover happy + unhappy paths

---

### Epic 2: Formula Abstraction Layer

**Overview**: Implement FormulaProvider interface with iRO Renewal formulas.

**Story Sequence**: 12 stories covering stat calculations, damage formulas, modifiers, and validation.

**Key Files**:
- `internal/formulas/provider.go` - Interface
- `internal/formulas/iro/iro.go` - iRO implementation
- `internal/formulas/iro/stats.go` - Stat calculations
- `internal/formulas/iro/damage.go` - Damage formulas
- `internal/formulas/iro/modifiers.go` - Modifier lookups

**Critical Requirements**:
- Match validation data (±2% tolerance)
- Calculation time <1µs
- No allocations in hot path
- Deterministic results
- Test coverage ≥90%

**Validation Source**: `test/fixtures/validation/iro_formulas.json`

---

### Epic 3: Combat Calculator Engine

**Overview**: Combine database + formulas to analyze matchups and predict outcomes.

**Story Sequence**: 12 stories covering stat calculation, damage prediction, success rates.

**Key Files**:
- `internal/calculator/calculator.go` - Main calculator
- `internal/calculator/stats.go` - Stat calculations
- `internal/calculator/damage.go` - Damage calculations
- `internal/calculator/matchup.go` - Matchup analysis
- `internal/calculator/rates.go` - Success rate heuristics

**Critical Requirements**:
- Matchup analysis <100µs
- Success rate heuristics documented
- Test coverage ≥85%
- Match validation scenarios (±10%)

---

### Epic 4: Search & Query Engine

**Overview**: Flexible search with filtering, sorting, and matchup-aware queries.

**Story Sequence**: 12 stories covering monster/item search, filtering, pagination.

**Key Files**:
- `internal/search/search.go` - Main search
- `internal/search/monsters.go` - Monster search
- `internal/search/items.go` - Item search
- `internal/search/filters.go` - Filter logic

**Critical Requirements**:
- Simple search <10ms
- Complex search <50ms
- Matchup-aware search <500ms
- Test coverage ≥80%

---

### Epic 5: Caching Layer

**Overview**: Optional in-memory cache for performance optimization.

**Story Sequence**: 12 stories covering cache implementation, TTL, LRU eviction.

**Key Files**:
- `internal/cache/cache.go` - Cache interface
- `internal/cache/memory.go` - In-memory implementation
- `internal/cache/lru.go` - LRU eviction

**Critical Requirements**:
- Cache hit <100ns
- 10x+ speedup on cache hits
- Optional (SDK works without it)
- Test coverage ≥75%

---

### Epic 6: SDK API Layer

**Overview**: Public-facing API that coordinates all internal domains.

**Story Sequence**: 12 stories covering initialization, lookups, matchup analysis, documentation.

**Key Files**:
- `pkg/ragnarokSDK/sdk.go` - Main SDK
- `pkg/ragnarokSDK/types.go` - Public types
- `pkg/ragnarokSDK/monster_api.go` - Monster methods
- `pkg/ragnarokSDK/item_api.go` - Item methods
- `pkg/ragnarokSDK/matchup_api.go` - Matchup methods

**Critical Requirements**:
- All types JSON-serializable
- Backward compatible API
- Comprehensive documentation
- Test coverage ≥90%

---

## Critical Rules for All Stories

1. **TDD Always**: Write tests first, implementation second
2. **Type Safety**: Use strongly-typed structs, avoid interface{}
3. **Error Handling**: Wrap errors with context using fmt.Errorf
4. **Thread Safety**: Use sync.RWMutex where specified
5. **Performance**: Meet targets in story documents
6. **Test Coverage**: Achieve story-specific targets (85-90%)
7. **No Shortcuts**: Complete all work fully
8. **All Tests Must Pass**: Not just new tests, ALL project tests
9. **Follow Patterns**: Use existing code as reference
10. **Documentation**: Add godoc comments for exported items

---

## Common Pitfalls Across All Epics

### Type Safety
- ❌ Using `interface{}` or `map[string]interface{}`
- ❌ Type assertions without checking
- ✅ Use strongly-typed structs
- ✅ Use generics where appropriate (Go 1.18+)

### Error Handling
- ❌ Returning bare errors: `return err`
- ❌ Ignoring errors: `_ = something()`
- ✅ Wrap with context: `return fmt.Errorf("failed to load: %w", err)`
- ✅ Check all errors

### Thread Safety
- ❌ No locking on shared data
- ❌ Using Lock for reads (blocks other readers)
- ✅ Use RWMutex (Lock for writes, RLock for reads)
- ✅ Test with `-race` flag

### Testing
- ❌ Testing implementation details
- ❌ Only testing happy paths
- ❌ Ignoring test coverage
- ✅ Test behavior, not implementation
- ✅ Test happy + unhappy + edge cases
- ✅ Achieve coverage targets

### Performance
- ❌ Not measuring performance
- ❌ Premature optimization
- ❌ Allocations in hot paths
- ✅ Write benchmarks
- ✅ Profile before optimizing
- ✅ Minimize allocations

---

## Validation Commands

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Check test coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run with race detector
go test -race ./...

# Run linter
go vet ./...
golangci-lint run

# Run benchmarks
go test -bench=. ./...

# Run specific domain tests
go test ./internal/database/...
go test ./internal/formulas/...
go test ./internal/calculator/...

# Test with timeout
go test -timeout 30s ./...

# Build project
go build ./...
```

---

## Test Infrastructure Usage

### Using Test Builders

```go
// Monster builder
monster := builders.Poring()
custom := builders.NewMonster().
    ID(9999).
    Name("Test Monster").
    Level(50).
    Build()

// Item builder
item := builders.Knife()
weapon := builders.NewItem().
    ID(5000).
    Attack(100).
    Build()

// Character builder
char, equip := builders.MidLevelSwordman()
```

### Using Test Assertions

```go
// Damage assertions
damageAssert := assertions.NewDamageAssertion(t)
damageAssert.InRange(damage, 50, 100)
damageAssert.WithinTolerance(damage, 75, 10.0)

// Stat assertions
statAssert := assertions.NewStatAssertion(t)
statAssert.Equals(atk, 100, "ATK")

// Rate assertions
rateAssert := assertions.NewRateAssertion(t)
rateAssert.InRange(hitRate, 0.80, 0.95, "Hit Rate")
```

### Using Test Mocks

```go
// Mock database
mockDB := mocks.NewMockDatabaseLoader()
mockDB.AddMonster(builders.Poring())
mockDB.SetElementTable(mocks.NewDefaultElementTable())

// Mock formula provider
mockFormulas := mocks.NewMockFormulaProvider("iro", "re")
mockFormulas.SetATK(100)
mockFormulas.SetPhysicalDamage(mocks.DamageRange{Min: 80, Max: 120})

// Mock cache
cache := mocks.NewMockCache(5*time.Minute, 100)
cache.Set("key", value, 0)
```

### Loading Test Fixtures

```go
// Load validation formulas
formulas, err := helpers.LoadValidationFormulas()

// Load mock database with fixtures
mockDB, err := helpers.LoadMockDatabase("minimal") // or "rathena"
```

---

## Success Criteria Summary

### Story Implementation Success
- ✓ All acceptance criteria met
- ✓ All tests passing (unit + integration)
- ✓ Test coverage meets target
- ✓ No race conditions
- ✓ Performance targets met
- ✓ Code passes linting
- ✓ Documentation complete
- ✓ Definition of Done checklist complete

### Epic Completion Success
- ✓ All stories in epic complete
- ✓ Integration tests pass
- ✓ Performance benchmarks pass
- ✓ All project tests pass
- ✓ Ready for next epic

---

## Key Architecture References

**MUST READ**:
1. [SDK Pure Data Design](../design/2026-01-22_01_sdk_pure_data_design.md) - HLDS
2. [Test Architecture Strategy](../design/2026-01-22_07_test_architecture_strategy.md) - Testing approach
3. [Formula Abstraction Design](../design/2026-01-22_06_formula_abstraction_design.md) - Formula patterns
4. Domain-specific LLDs in `docs/design/2026-01-22_*_lld_*.md`

**Supporting**:
5. [Test README](../../test/README.md) - Test infrastructure
6. [Example Tests](../../test/example_test.go) - Testing patterns
7. [Epic Documents](.) - All epic specifications

---

## Document Locations

```
goKoreCalcSDK/
├── README-LLM.md (project overview)
├── docs/
│   ├── design/ (14 design documents)
│   │   ├── 2026-01-22_01_sdk_pure_data_design.md (HLDS)
│   │   ├── 2026-01-22_06_formula_abstraction_design.md
│   │   ├── 2026-01-22_07_test_architecture_strategy.md
│   │   ├── 2026-01-22_08_lld_database_loader.md
│   │   ├── 2026-01-22_09_lld_combat_calculator.md
│   │   ├── 2026-01-22_10_lld_search_query.md
│   │   ├── 2026-01-22_11_lld_sdk_api_layer.md
│   │   └── 2026-01-22_12_lld_cache_layer.md
│   └── user-stories/ (epic and story documents)
│       ├── EPIC-01-database-loader.md
│       ├── EPIC-02-formula-abstraction.md
│       ├── EPIC-03-combat-calculator.md
│       ├── EPIC-04-search-query.md
│       ├── EPIC-05-caching-layer.md
│       ├── EPIC-06-sdk-api-layer.md
│       ├── ROADMAP.md
│       └── epic-01/ (8 detailed user stories)
│           ├── README.md
│           ├── US-1.1-load-monster-database.md
│           ├── US-1.2-build-monster-indices.md
│           ├── US-1.3-load-item-database.md
│           ├── US-1.4-build-item-indices.md
│           ├── US-1.5-generate-drop-tables.md
│           ├── US-1.6-load-modifier-tables.md
│           ├── US-1.7-database-error-handling.md
│           └── US-1.8-database-thread-safety.md
├── test/ (test infrastructure)
│   ├── README.md
│   ├── mocks/ (mock implementations)
│   ├── helpers/ (builders and assertions)
│   ├── fixtures/ (test data)
│   └── example_test.go (testing patterns)
└── internal/ (implementation)
    ├── database/
    ├── formulas/
    ├── calculator/
    ├── search/
    └── cache/
```

---

**Last Updated**: January 22, 2026  
**Version**: 1.0  
**Status**: Ready for Use

---

**This guide provides standardized prompts and guidelines for implementing all stories in goKoreCalcSDK following TDD methodology and achieving high code quality.**
