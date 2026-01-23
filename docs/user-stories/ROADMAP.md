# goKoreCalcSDK Project Roadmap

**Project:** goKoreCalcSDK - Ragnarok Online Damage Calculator SDK  
**Version:** 1.0.0  
**Timeline:** 8-10 weeks  
**Status:** Planning Complete, Ready to Build

---

## Quick Links

- 📋 **Epics:** [Epic 1](#epic-1) | [Epic 2](#epic-2) | [Epic 3](#epic-3) | [Epic 4](#epic-4) | [Epic 5](#epic-5) | [Epic 6](#epic-6)
- 📖 **Design Docs:** [../design/](../design/)
- 🧪 **Test Docs:** [../../test/README.md](../../test/README.md)
- 📅 **Timeline:** [Development Timeline](#development-timeline)

---

## Project Overview

goKoreCalcSDK is a pure data SDK for Ragnarok Online combat analysis. It provides accurate damage calculations, monster matchups, and farming efficiency analysis while maintaining strict data-only philosophy (no recommendations or gameplay advice).

### Key Features
- ✅ **Pure Data Philosophy**: Facts only, no gameplay recommendations
- ✅ **Regional Support**: iRO, kRO, jRO formula variations
- ✅ **Mode Support**: Renewal and Pre-Renewal
- ✅ **Type-Safe API**: Strongly-typed Go with JSON serialization
- ✅ **High Performance**: <100µs matchup analysis, <10ms searches
- ✅ **Comprehensive Testing**: 85%+ coverage, TDD methodology

---

## Project Status

| Phase | Status | Progress |
|-------|--------|----------|
| **Planning & Design** | ✅ Complete | 100% |
| **Test Infrastructure** | ✅ Complete | 100% |
| **Implementation** | ⏳ Not Started | 0% |
| **Testing** | ⏳ Pending | 0% |
| **Documentation** | ⏳ Pending | 0% |
| **Release** | ⏳ Pending | 0% |

### Completed Deliverables
- ✅ 14 Design documents (HLDS + 5 LLDs + Test Strategy + Alignment + Errata)
- ✅ Test infrastructure (mocks, builders, assertions, fixtures)
- ✅ Validation data (formula scenarios, real rAthena DB)
- ✅ 6 Epic documents with 70+ user stories
- ✅ Project roadmap

---

## Epic Overview

### Critical Path

```
Epic 1 (Database) → Epic 2 (Formulas) → Epic 3 (Calculator) → Epic 6 (SDK API)
                                              ↓
                                          Epic 4 (Search)
                                              ↓
                                          Epic 5 (Cache)
```

| Epic | Priority | Effort | Dependencies | Status |
|------|----------|--------|--------------|--------|
| [Epic 1: Database Loader](#epic-1-database-loader-foundation) | 🔴 Critical | 2 weeks | Test infra | Not Started |
| [Epic 2: Formula Abstraction](#epic-2-formula-abstraction-layer) | 🔴 Critical | 1.5 weeks | Epic 1 | Not Started |
| [Epic 3: Combat Calculator](#epic-3-combat-calculator-engine) | 🟠 High | 2 weeks | Epic 1, 2 | Not Started |
| [Epic 4: Search & Query](#epic-4-search--query-engine) | 🟡 Medium | 1 week | Epic 1, 3 | Not Started |
| [Epic 5: Caching Layer](#epic-5-caching-layer) | 🟢 Low | 3 days | Epic 1, 3 | Not Started |
| [Epic 6: SDK API Layer](#epic-6-sdk-api-layer) | 🔴 Critical | 1 week | Epic 1-5 | Not Started |

**Total Effort:** 8-10 weeks (with parallel work and testing)

---

## <a name="epic-1"></a>Epic 1: Database Loader Foundation

**Priority:** 🔴 Critical | **Effort:** 2 weeks | **Status:** Not Started

Load and parse rAthena YAML database files into strongly-typed Go structures with fast indices.

### Key Deliverables
- Monster database loader (4,056 monsters)
- Item database loader (8,867 items)
- Element/size modifier tables
- Drop table generation (item → monsters)
- Thread-safe database access

### Success Metrics
- ✅ Parse all rAthena files without errors
- ✅ <100ms load time, <200MB memory
- ✅ 85%+ test coverage, no race conditions

### Documents
- 📄 [EPIC-01-database-loader.md](./EPIC-01-database-loader.md) (8 user stories)
- 📄 [LLD: Database/Loader Domain](../design/2026-01-22_08_lld_database_loader.md)

---

## <a name="epic-2"></a>Epic 2: Formula Abstraction Layer

**Priority:** 🔴 Critical | **Effort:** 1.5 weeks | **Status:** Not Started

Implement FormulaProvider interface with iRO Renewal formulas for all stat calculations and damage formulas.

### Key Deliverables
- FormulaProvider interface
- iRO Renewal formula implementation
- Stat calculations (ATK, DEF, HIT, FLEE, CRIT, ASPD)
- Damage calculations with modifiers
- Formula validation against game data

### Success Metrics
- ✅ All formulas match validation data (±2% tolerance)
- ✅ <1µs per calculation
- ✅ 90%+ test coverage
- ✅ Ready for kRO/jRO implementations

### Documents
- 📄 [EPIC-02-formula-abstraction.md](./EPIC-02-formula-abstraction.md) (12 user stories)
- 📄 [LLD: Formula Abstraction Design](../design/2026-01-22_06_formula_abstraction_design.md)

---

## <a name="epic-3"></a>Epic 3: Combat Calculator Engine

**Priority:** 🟠 High | **Effort:** 2 weeks | **Status:** Not Started

Build calculator that combines database + formulas to analyze combat matchups and predict outcomes.

### Key Deliverables
- Player/monster stat calculation
- Damage calculation (bidirectional)
- Hit/flee/crit rate calculation
- Time-to-kill and survival estimation
- Success rate heuristics
- Complete matchup analysis

### Success Metrics
- ✅ Matchup analysis matches validation scenarios (±10%)
- ✅ <100µs per matchup analysis
- ✅ 85%+ test coverage
- ✅ Success rate heuristics are sensible

### Documents
- 📄 [EPIC-03-combat-calculator.md](./EPIC-03-combat-calculator.md) (12 user stories)
- 📄 [LLD: Combat Calculator Domain](../design/2026-01-22_09_lld_combat_calculator.md)

---

## <a name="epic-4"></a>Epic 4: Search & Query Engine

**Priority:** 🟡 Medium | **Effort:** 1 week | **Status:** Not Started

Flexible search with filtering, sorting, and matchup-aware queries for monsters and items.

### Key Deliverables
- Monster search (by name, level, element, race, size)
- Item search (by name, type, stats, job)
- Drop source search (find monsters that drop item)
- Matchup-aware search (find suitable monsters)
- Advanced filtering and sorting

### Success Metrics
- ✅ <10ms for complex searches
- ✅ Matchup-aware search finds efficient targets
- ✅ 80%+ test coverage
- ✅ Intuitive query API

### Documents
- 📄 [EPIC-04-search-query.md](./EPIC-04-search-query.md) (12 user stories)
- 📄 [LLD: Search/Query Domain](../design/2026-01-22_10_lld_search_query.md)

---

## <a name="epic-5"></a>Epic 5: Caching Layer

**Priority:** 🟢 Low (Optional) | **Effort:** 3 days | **Status:** Not Started

Optional in-memory cache to speed up repeated queries and expensive calculations.

### Key Deliverables
- In-memory LRU cache
- Configurable size and TTL
- Cache matchup results
- Cache search results
- Performance statistics

### Success Metrics
- ✅ 10x+ speedup on cache hits
- ✅ 80%+ hit rate for common queries
- ✅ No race conditions
- ✅ 75%+ test coverage

### Documents
- 📄 [EPIC-05-caching-layer.md](./EPIC-05-caching-layer.md) (12 user stories)
- 📄 [LLD: Cache Layer Domain](../design/2026-01-22_12_lld_cache_layer.md)

---

## <a name="epic-6"></a>Epic 6: SDK API Layer

**Priority:** 🔴 Critical | **Effort:** 1 week | **Status:** Not Started

Public-facing SDK API that coordinates all internal domains and provides clean, stable interface.

### Key Deliverables
- SDK initialization and configuration
- Monster lookup and search API
- Item lookup and search API
- Matchup analysis API
- Public data types (JSON-serializable)
- Comprehensive documentation

### Success Metrics
- ✅ Clean, intuitive API
- ✅ 90%+ test coverage
- ✅ Complete documentation with examples
- ✅ Ready for v1.0.0 release

### Documents
- 📄 [EPIC-06-sdk-api-layer.md](./EPIC-06-sdk-api-layer.md) (12 user stories)
- 📄 [LLD: SDK API Layer](../design/2026-01-22_11_lld_sdk_api_layer.md)

---

## Development Timeline

### Phase 1: Core Foundation (Weeks 1-4)

**Weeks 1-2:** Epic 1 - Database Loader
- Parse YAML files
- Build indices
- Generate drop tables
- Performance optimization

**Weeks 3-4:** Epic 2 - Formula Abstraction
- Define FormulaProvider interface
- Implement iRO Renewal formulas
- Validation testing
- Performance benchmarking

### Phase 2: Business Logic (Weeks 5-7)

**Weeks 5-6:** Epic 3 - Combat Calculator
- Stat calculations
- Damage calculations
- Matchup analysis
- Success rate heuristics

**Week 7:** Epic 4 - Search & Query
- Monster search
- Item search
- Matchup-aware search
- Performance optimization

### Phase 3: Polish & Release (Weeks 8-10)

**Week 8:** Epic 5 - Caching (Optional, 3 days)
- In-memory cache
- Performance testing
- Statistics

**Week 8-9:** Epic 6 - SDK API Layer
- Public API design
- Integration
- Documentation

**Week 10:** Testing & Release
- Integration testing
- Performance testing
- Documentation review
- v1.0.0 release

---

## Testing Strategy

### Test Coverage Goals
- **Unit Tests:** 85-90% coverage
- **Integration Tests:** All critical paths
- **Validation Tests:** All formulas verified
- **Performance Tests:** All targets met

### Testing Approach
1. **TDD Methodology:** Write tests first
2. **Validation-Driven:** Test against known RO data
3. **Benchmark Early:** Profile and optimize
4. **Continuous Testing:** Run tests on every commit

### Test Infrastructure (✅ Complete)
- Mock implementations (Database, Formula, Cache)
- Test builders (Monster, Item, Character)
- Custom assertions (Damage, Stat, Rate, Matchup, Modifier)
- Validation fixtures (491 formula scenarios)
- Real rAthena data (4K monsters, 9K items)

---

## Success Criteria

### Technical Goals
- [ ] All 70+ user stories completed
- [ ] 85%+ overall test coverage
- [ ] All validation tests pass
- [ ] All performance benchmarks met
- [ ] Zero race conditions
- [ ] Clean architecture (no circular dependencies)

### Quality Goals
- [ ] Comprehensive documentation
- [ ] Clear error messages
- [ ] Intuitive API design
- [ ] Code reviewed and approved
- [ ] No critical/high bugs

### Performance Goals
- [ ] Database load: <100ms
- [ ] Formula calculation: <1µs
- [ ] Matchup analysis: <100µs
- [ ] Search query: <10ms
- [ ] Cache hit: <100ns

---

## Post-V1 Roadmap

### Future Enhancements
1. **Regional Variations**
   - kRO formula implementation
   - jRO formula implementation
   - Pre-Renewal mode support

2. **Advanced Features**
   - Skill damage calculations
   - Multi-hit skills and combos
   - Party/group calculations
   - Boss mechanics

3. **Platform Extensions**
   - CLI tool for SDK
   - REST/GraphQL API wrapper
   - Web dashboard
   - Language bindings (Python, JS)

4. **Integration**
   - GoKore web app integration
   - Plugin system for custom formulas
   - Data export/import

---

## Resources

### Documentation
- **Design Docs:** [docs/design/](../design/)
- **User Stories:** [docs/user-stories/](.)
- **Test Docs:** [test/README.md](../../test/README.md)

### Test Infrastructure
- **Mocks:** [test/mocks/](../../test/mocks/)
- **Builders:** [test/helpers/builders/](../../test/helpers/builders/)
- **Assertions:** [test/helpers/assertions/](../../test/helpers/assertions/)
- **Fixtures:** [test/fixtures/](../../test/fixtures/)
- **Examples:** [test/example_test.go](../../test/example_test.go)

### External References
- **rAthena:** https://github.com/rathena/rathena
- **iROwiki:** https://irowiki.org/
- **Go Standards:** https://go.dev/doc/effective_go

---

## Getting Started

### For Developers

1. **Review Design Documents**
   ```bash
   ls -l docs/design/
   cat docs/design/2026-01-22_01_sdk_pure_data_design.md
   ```

2. **Explore Test Infrastructure**
   ```bash
   cat test/README.md
   cat test/example_test.go
   ```

3. **Start with Epic 1**
   ```bash
   cat docs/user-stories/EPIC-01-database-loader.md
   ```

4. **Follow TDD Workflow**
   - Write test first (using mocks/builders)
   - Run test (should fail)
   - Implement minimal code
   - Run test (should pass)
   - Refactor and repeat

---

**Last Updated:** January 22, 2026  
**Next Review:** Upon completion of Epic 1
