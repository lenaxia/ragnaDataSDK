# Epic 1: Database Loader Foundation

**Status:** Not Started  
**Priority:** Critical  
**Effort:** 2 weeks  
**Dependencies:** Test infrastructure (completed)

## Related Documents

- **LLD:** [Database/Loader Domain](../design/2026-01-22_08_lld_database_loader.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)
- **HLDS:** [SDK Pure Data Design](../design/2026-01-22_01_sdk_pure_data_design.md)

## Overview

Build the foundational Database/Loader domain that parses rAthena YAML files into strongly-typed Go structures with fast lookup indices.

## Goals

- Load and parse rAthena database files (monsters, items, combos, modifiers)
- Build efficient indices for lookups by ID, name, and AegisName
- Generate drop tables (item → monster mappings)
- Provide thread-safe read access to game data
- Achieve 85%+ test coverage

## Success Criteria

- [ ] All rAthena YAML files parse without errors
- [ ] Monster lookups by ID/name/AegisName work correctly
- [ ] Item lookups by ID/name/AegisName work correctly
- [ ] Drop tables correctly map items to monsters with rates
- [ ] Element and size modifier tables load correctly
- [ ] Thread-safe concurrent access verified
- [ ] Performance: <100ms to load full database
- [ ] Memory: <200MB for full database
- [ ] All tests pass with 85%+ coverage

## User Stories

### US-1.1: Load Monster Database
**As a** SDK developer  
**I want to** load monster data from rAthena YAML files  
**So that** the SDK has access to all monster information

**Acceptance Criteria:**
- Parse `mob_db.yml` from rAthena format
- Convert to strongly-typed Monster structs
- Support both RE and Pre-RE modes
- Handle all monster attributes (stats, element, size, race, drops)
- Validate data integrity during load
- Report clear errors for malformed data

**Technical Notes:**
- Use `gopkg.in/yaml.v3` for parsing
- Implement in `internal/database/monsters.go`
- Reference: test/fixtures/re/mob_db.yml (4,056 monsters)

---

### US-1.2: Build Monster Indices
**As a** SDK developer  
**I want to** fast lookups for monsters by various keys  
**So that** queries are performant

**Acceptance Criteria:**
- Index monsters by ID (O(1) lookup)
- Index monsters by AegisName (O(1) lookup)
- Index monsters by Name (O(1) lookup)
- Support case-insensitive name lookups
- Build indices during database initialization
- Indices are thread-safe for concurrent reads

**Technical Notes:**
- Use maps for O(1) lookups
- Normalize names for case-insensitive search
- Implement in `internal/database/indices.go`

---

### US-1.3: Load Item Database
**As a** SDK developer  
**I want to** load item data from rAthena YAML files  
**So that** the SDK has access to all item information

**Acceptance Criteria:**
- Parse item database YAML files (item_db_*.yml)
- Support weapons, armor, consumables, etc.
- Handle all item attributes (ATK, DEF, weight, scripts)
- Parse job/class restrictions
- Parse equip locations and requirements
- Load item combo definitions

**Technical Notes:**
- Handle multiple item DB files (equipment, etc, usable)
- Implement in `internal/database/items.go`
- Reference: test/fixtures/re/item_db.yml (8,867 items)

---

### US-1.4: Build Item Indices
**As a** SDK developer  
**I want to** fast lookups for items by various keys  
**So that** item queries are performant

**Acceptance Criteria:**
- Index items by ID (O(1) lookup)
- Index items by AegisName (O(1) lookup)
- Index items by Name (O(1) lookup)
- Filter by type (weapon, armor, consumable, etc.)
- Filter by subtype (dagger, sword, bow, etc.)
- Support case-insensitive name lookups

---

### US-1.5: Generate Drop Tables
**As a** SDK developer  
**I want to** reverse-index drops (item → monsters)  
**So that** users can find which monsters drop specific items

**Acceptance Criteria:**
- Build item → [monsters] mapping
- Include drop rates for each monster
- Include drop amounts
- Mark steal-protected drops
- Sort monsters by drop rate (highest first)
- Filter by minimum drop rate threshold

**Technical Notes:**
- Generate during database initialization
- Implement in `internal/database/drops.go`
- Memory-efficient: don't duplicate data

---

### US-1.6: Load Modifier Tables
**As a** SDK developer  
**I want to** load element and size modifier tables  
**So that** damage calculations have correct multipliers

**Acceptance Criteria:**
- Load element modifier table from `attr_fix.yml`
- Support all 10 elements and 4 levels
- Load size modifier table from `size_fix.yml`
- Support all weapon types and 3 sizes
- Validate table completeness
- Provide fast lookup (O(1))

**Technical Notes:**
- Modifiers are 2D/3D arrays/maps
- Implement in `internal/database/yaml_loader.go`
- Reference: test/fixtures/re/attr_fix.yml, size_fix.yml

---

### US-1.7: Database Error Handling
**As a** SDK developer  
**I want to** clear error messages when database loading fails  
**So that** users can diagnose configuration issues

**Acceptance Criteria:**
- File not found errors include path
- Parse errors include line number and context
- Missing required fields are reported
- Invalid enum values are reported
- Duplicate IDs are detected
- Errors implement standard error interface

**Technical Notes:**
- Use custom error types
- Implement in `internal/database/errors.go`
- Wrap errors with context using fmt.Errorf

---

### US-1.8: Database Thread Safety
**As a** SDK developer  
**I want to** safe concurrent access to database  
**So that** the SDK can be used in multi-threaded applications

**Acceptance Criteria:**
- Read operations are thread-safe
- No race conditions detected with `-race` flag
- RWMutex for read-heavy access pattern
- Concurrent lookups don't block each other
- Pass race detector tests

**Technical Notes:**
- Use sync.RWMutex for read-heavy workloads
- Lock during initialization only
- All reads use RLock

---

## Technical Specifications

### Key Files
- `internal/database/loader.go` - Main Database struct
- `internal/database/yaml_loader.go` - YAML parsing
- `internal/database/monsters.go` - Monster types
- `internal/database/items.go` - Item types
- `internal/database/indices.go` - Index building
- `internal/database/drops.go` - Drop table generation
- `internal/database/types.go` - Shared types
- `internal/database/errors.go` - Error types

### External Dependencies
- `gopkg.in/yaml.v3` - YAML parsing

### Test Coverage Requirements
- Unit tests for all parsers (85%+)
- Integration tests with real rAthena files
- Benchmark tests for large database loads
- Race condition tests

### Performance Targets
- Load time: <100ms for full database (cold)
- Memory: <200MB for full database
- Lookup time: <1µs for ID-based lookups
- Concurrent reads: 1M+ ops/sec

## Dependencies

- ✅ Test infrastructure (completed)
- ✅ Design documents (completed)
- ✅ Validation fixtures (completed)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| rAthena format changes | High | Version fixtures, document format |
| Memory usage too high | Medium | Profile and optimize, lazy loading |
| Parse errors in real data | Medium | Extensive validation, clear errors |
| Performance bottlenecks | Low | Benchmark early, optimize indices |

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 85%+ test coverage achieved
- [ ] All tests pass (unit, integration, race)
- [ ] Performance benchmarks meet targets
- [ ] Code reviewed and approved
- [ ] Documentation updated
- [ ] No critical/high priority bugs
