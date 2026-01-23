# Epic 1: Database Loader Foundation - User Stories

**Epic Status:** Not Started  
**Priority:** Critical  
**Total Effort:** ~2 weeks

## Overview

Load and parse rAthena YAML database files into strongly-typed Go structures with fast O(1) lookup indices.

---

## User Stories

| ID | Story | Status | Priority | Effort | Assignee |
|----|-------|--------|----------|--------|----------|
| US-1.1 | [Load Monster Database](./US-1.1-load-monster-database.md) | Not Started | Critical | 3 days | - |
| US-1.2 | [Build Monster Indices](./US-1.2-build-monster-indices.md) | Not Started | Critical | 1 day | - |
| US-1.3 | [Load Item Database](./US-1.3-load-item-database.md) | Not Started | Critical | 3 days | - |
| US-1.4 | [Build Item Indices](./US-1.4-build-item-indices.md) | Not Started | High | 1 day | - |
| US-1.5 | [Generate Drop Tables](./US-1.5-generate-drop-tables.md) | Not Started | High | 2 days | - |
| US-1.6 | [Load Modifier Tables](./US-1.6-load-modifier-tables.md) | Not Started | Critical | 1 day | - |
| US-1.7 | [Database Error Handling](./US-1.7-database-error-handling.md) | Not Started | Medium | 0.5 days | - |
| US-1.8 | [Database Thread Safety](./US-1.8-database-thread-safety.md) | Not Started | High | 0.5 days | - |

**Total:** 8 user stories, ~12 days of work

---

## Dependencies

- ✅ Test infrastructure (complete)
- ✅ Test fixtures (rAthena DB files)
- ✅ Design documents (LLD)

---

## Success Criteria

- [ ] All 8 user stories completed
- [ ] Load 4,056 monsters in <50ms
- [ ] Load 8,867 items in <50ms
- [ ] All lookups O(1) performance
- [ ] Thread-safe concurrent access
- [ ] 85%+ test coverage
- [ ] All integration tests pass

---

## Implementation Order

**Phase 1: Monsters (US-1.1, US-1.2)** - 4 days
1. US-1.1: Load Monster Database
2. US-1.2: Build Monster Indices

**Phase 2: Items (US-1.3, US-1.4)** - 4 days
3. US-1.3: Load Item Database
4. US-1.4: Build Item Indices

**Phase 3: Advanced (US-1.5, US-1.6)** - 3 days
5. US-1.5: Generate Drop Tables
6. US-1.6: Load Modifier Tables

**Phase 4: Polish (US-1.7, US-1.8)** - 1 day
7. US-1.7: Database Error Handling
8. US-1.8: Database Thread Safety

---

## Key Files

- `internal/database/types.go` - Monster and Item structs
- `internal/database/database.go` - Main Database struct
- `internal/database/yaml_loader.go` - YAML parsing
- `internal/database/monsters.go` - Monster loading
- `internal/database/items.go` - Item loading
- `internal/database/indices.go` - Index building and lookups
- `internal/database/drops.go` - Drop table generation
- `internal/database/modifiers.go` - Modifier tables
- `internal/database/errors.go` - Error types
- `internal/database/loader.go` - Main Load() method

---

## Testing Strategy

- **Unit Tests**: Each function tested individually
- **Integration Tests**: Load real rAthena fixtures
- **Benchmark Tests**: Verify performance targets
- **Race Tests**: Run with `-race` flag
- **Coverage Goal**: 85%+

---

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Test Fixtures:** [test/fixtures/re/](../../../test/fixtures/re/)
- **Test Mocks:** [test/mocks/database_mock.go](../../../test/mocks/database_mock.go)

---

## Getting Started

1. Start with **US-1.1**: [Load Monster Database](./US-1.1-load-monster-database.md)
2. Follow TDD workflow (tests first!)
3. Use test builders and mocks from test infrastructure
4. Run tests frequently: `go test ./internal/database/...`
5. Check coverage: `go test -cover ./internal/database/...`
6. Verify thread safety: `go test -race ./internal/database/...`
