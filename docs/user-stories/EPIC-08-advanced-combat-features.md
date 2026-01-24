# Epic 8: Advanced Combat Features

**Status:** 📋 PLANNED  
**Priority:** Medium  
**Target Version:** v1.1.0  
**Dependencies:** Epic 1-7 (Complete)

---

## Overview

Enhance the combat calculation system with advanced features that account for equipment bonuses, card effects, and job-specific mechanics. This epic builds upon the solid foundation of v1.0.0 to add deeper simulation capabilities.

---

## Strategic Context

### Why This Epic?

The current v1.0.0 implementation provides accurate **base** combat calculations:
- ✅ Monster vs Player damage
- ✅ Hit rates and flee
- ✅ Basic equipment stats
- ✅ Success rates and TTK

However, experienced RO players know that **equipment combinations** and **card bonuses** are critical to combat effectiveness:
- Cards provide powerful race/element/size modifiers (+20-50% damage)
- Equipment sets grant substantial bonuses
- Job-specific mechanics affect ASPD and combat flow

This epic closes the gap between "basic simulation" and "realistic combat modeling."

---

## Goals

### Primary Goals
1. **Equipment Bonus System** - Extract and apply stat bonuses from equipped items
2. **Card Bonus System** - Model card effects (race, element, size modifiers)
3. **Job-Specific ASPD** - Implement per-job ASPD formulas for accurate attack speed
4. **Equipment Set Bonuses** - Handle multi-item set effects

### Secondary Goals
5. **Skill Damage Integration** - Basic skill damage calculations (future-proofing)
6. **Buff/Debuff System** - Model common buffs (Blessing, Agi Up, etc.)

---

## Success Criteria

- [ ] Equipment stat extraction working for all equipment types
- [ ] Card bonuses correctly applied to damage calculations
- [ ] Job-specific ASPD formulas implemented for all jobs
- [ ] Test coverage maintained at 85%+
- [ ] Performance targets met (calculations < 10µs)
- [ ] Backward compatible with v1.0.0 API
- [ ] All existing tests still passing

---

## User Stories

### US-8.01: Equipment Stat Extraction
**Priority:** High  
**Story Points:** 8  
**Dependencies:** Epic 6 complete

**As a** SDK user  
**I want** equipment bonuses automatically extracted and applied  
**So that** combat calculations reflect equipped gear stats

**Acceptance Criteria:**
- Extract ATK, MATK, DEF, MDEF from equipped items
- Extract stat bonuses (STR, AGI, VIT, INT, DEX, LUK)
- Extract special properties (critical rate, hit, flee)
- Handle equipment refinement levels (+1 to +10)
- Apply bonuses to character stats before calculations

**Technical Notes:**
- Modify `pkg/ragnarokSDK/sdk.go:601` (current TODO)
- Update `CharacterInput` to include equipment details
- Create equipment bonus calculator in `internal/calculator/equipment.go`

---

### US-8.02: Card Bonus System
**Priority:** High  
**Story Points:** 13  
**Dependencies:** US-8.01

**As a** combat analyst  
**I want** card bonuses applied to damage calculations  
**So that** matchup analysis reflects card effects

**Acceptance Criteria:**
- Parse card bonus descriptions from item database
- Extract race modifiers (e.g., "20% more damage vs Demon")
- Extract element modifiers (e.g., "15% more damage vs Fire")
- Extract size modifiers (e.g., "25% more damage vs Large")
- Apply card bonuses in damage formula chain
- Support multiple cards in equipment

**Card Types:**
- Weapon cards (damage modifiers)
- Armor cards (damage reduction)
- Accessory cards (utility modifiers)
- Shield/Garment/Footgear cards

**Technical Notes:**
- Implement in `internal/calculator/cards.go`
- Create `CardEffect` struct with modifier types
- Integrate with existing race/element modifier system
- Update tests in `internal/calculator/cards_test.go`

---

### US-8.03: Job-Specific ASPD Formulas
**Priority:** Medium  
**Story Points:** 8  
**Dependencies:** None

**As a** combat calculator  
**I want** accurate job-specific ASPD calculations  
**So that** time-to-kill estimates are precise

**Acceptance Criteria:**
- Implement ASPD formula for each job class
- Account for job-specific ASPD modifiers
- Handle weapon type ASPD differences
- Calculate attack delay correctly
- Update TTK calculations with accurate ASPD

**Jobs to Support:**
- Swordman/Knight/Crusader
- Mage/Wizard/Sage
- Archer/Hunter/Bard/Dancer
- Acolyte/Priest/Monk
- Thief/Assassin/Rogue
- Merchant/Blacksmith/Alchemist
- Taekwon/Soul Linker/Star Gladiator

**Technical Notes:**
- Modify `internal/formulas/iro/iro.go:162` (current TODO)
- Create job ASPD table in `internal/formulas/iro/aspd.go`
- Reference iRO Wiki ASPD formulas
- Add comprehensive tests for each job

---

### US-8.04: Equipment Set Bonuses
**Priority:** Medium  
**Story Points:** 8  
**Dependencies:** US-8.01

**As a** player optimizer  
**I want** equipment set bonuses included in calculations  
**So that** I can evaluate set effectiveness

**Acceptance Criteria:**
- Detect equipped item sets (2-piece, 3-piece, etc.)
- Apply set bonuses when requirements met
- Handle overlapping set bonuses
- Include popular sets (Orleans, Orc Hero, etc.)
- Document set bonus data structure

**Common Sets:**
- Orleans Glove + Orleans Server (HP bonus)
- Orc Hero Helm + Orc Hero Card (STR bonus)
- Variant shoes + Immune Muffler (MDEF bonus)

**Technical Notes:**
- Create set definition database
- Implement set detection in `internal/calculator/equipment_sets.go`
- Add set bonus application logic
- Test with real equipment combinations

---

### US-8.05: Skill Damage Framework (Future-Proofing)
**Priority:** Low  
**Story Points:** 13  
**Dependencies:** US-8.01, US-8.02

**As a** future developer  
**I want** a framework for skill damage calculations  
**So that** active skill usage can be modeled later

**Acceptance Criteria:**
- Define `Skill` data structure
- Create skill damage calculation interface
- Implement 3-5 basic skills as examples
- Document skill integration points
- Design for future expansion

**Example Skills:**
- Bash (Swordman) - melee skill
- Fire Bolt (Mage) - magic skill
- Double Strafe (Archer) - ranged skill

**Technical Notes:**
- This is **framework only** - full skill system is Epic 9+
- Create `internal/calculator/skills.go` (stub)
- Define interfaces for future implementation
- Add minimal tests for framework structure

---

### US-8.06: Buff/Debuff System
**Priority:** Low  
**Story Points:** 8  
**Dependencies:** US-8.01

**As a** party combat analyzer  
**I want** to model common buffs  
**So that** party synergy can be evaluated

**Acceptance Criteria:**
- Model 5-10 common buffs
- Apply stat modifiers from buffs
- Handle buff duration (assume active)
- Stack compatible buffs correctly
- Document buff effect structure

**Common Buffs:**
- Blessing (+STR, +DEX, +LUK)
- Increase AGI (+AGI, +flee)
- Angelus (+DEF)
- Impositio Manus (+ATK)
- Gloria (+LUK)

**Technical Notes:**
- Create `internal/calculator/buffs.go`
- Define `Buff` struct with stat modifiers
- Apply buffs before combat calculations
- Test buff stacking rules

---

## Technical Architecture

### New Components

```
internal/calculator/
├── equipment.go           # Equipment stat extraction (US-8.01)
├── equipment_test.go
├── cards.go               # Card bonus system (US-8.02)
├── cards_test.go
├── equipment_sets.go      # Set bonuses (US-8.04)
├── equipment_sets_test.go
├── buffs.go               # Buff/debuff system (US-8.06)
├── buffs_test.go
└── skills.go              # Skill framework (US-8.05)

internal/formulas/iro/
├── aspd.go                # Job-specific ASPD (US-8.03)
└── aspd_test.go

pkg/ragnarokSDK/
├── types.go               # Update CharacterInput with equipment
└── equipment_types.go     # Equipment bonus types (new)
```

### Data Flow

```
Character Equipment
    ↓
Extract Stats & Bonuses (US-8.01)
    ↓
Detect Card Effects (US-8.02)
    ↓
Detect Set Bonuses (US-8.04)
    ↓
Apply Buffs (US-8.06)
    ↓
Calculate ASPD (US-8.03)
    ↓
Existing Combat Calculator
    ↓
Enhanced Matchup Results
```

---

## Testing Strategy

### Unit Tests
- 100% coverage on equipment extraction
- 100% coverage on card bonus logic
- All job ASPD formulas tested
- Set detection logic thoroughly tested

### Integration Tests
- End-to-end combat with full equipment
- Card combinations tested
- Set bonus activation tested
- Buff stacking tested

### Performance Tests
- Equipment extraction < 1µs
- Card bonus application < 2µs
- Total calculation overhead < 10µs
- Memory footprint remains minimal

### Validation Tests
- Compare with real game data
- Cross-reference with iRO calculators
- Validate against player combat logs

---

## Migration Strategy

### Backward Compatibility

**v1.0.0 Code Continues to Work:**
```go
// Existing v1.0.0 code - still works
result, _ := sdk.AnalyzeMatchup(character, monsterID, mode)
```

**v1.1.0 Enhanced Usage:**
```go
// Enhanced v1.1.0 with equipment
character.Equipment = EquipmentSet{
    Weapon: &Equipment{ID: 1104, Refinement: 10},
    Armor:  &Equipment{ID: 2301, Refinement: 7},
    // Cards automatically detected and applied
}
result, _ := sdk.AnalyzeMatchup(character, monsterID, mode)
```

### Feature Flags

Optional feature flags for gradual adoption:
- `EnableCardBonuses` (default: true in v1.1.0)
- `EnableSetBonuses` (default: true)
- `EnableBuffSystem` (default: false - opt-in)

---

## Performance Targets

| Operation | v1.0.0 | v1.1.0 Target | Max Overhead |
|-----------|--------|---------------|--------------|
| Equipment extraction | N/A | < 1µs | +1µs |
| Card bonus calc | N/A | < 2µs | +2µs |
| ASPD calculation | 8ns | 50ns | +42ns |
| Full matchup | ~5µs | < 15µs | +10µs |

**Total overhead target: < 10µs per matchup calculation**

---

## Dependencies & Prerequisites

### Internal Dependencies
- ✅ Epic 1: Database loader (item database access)
- ✅ Epic 2: Formula system (modifier integration)
- ✅ Epic 3: Combat calculator (extension points)
- ✅ Epic 6: SDK API (CharacterInput structure)

### External Dependencies
- rAthena item database with card descriptions
- iRO Wiki ASPD formula documentation
- Equipment set bonus data

### Knowledge Requirements
- Understanding of RO card system
- Equipment refinement mechanics
- Job-specific ASPD tables
- Set bonus mechanics

---

## Risks & Mitigations

### Risk 1: Card Description Parsing Complexity
**Severity:** Medium  
**Mitigation:** 
- Start with structured card data (manual curation)
- Add parsing later as enhancement
- Focus on top 50 most-used cards first

### Risk 2: ASPD Formula Accuracy
**Severity:** Medium  
**Mitigation:**
- Cross-reference multiple sources (iRO Wiki, player data)
- Implement validation tests against known values
- Allow for per-job formula overrides

### Risk 3: Performance Degradation
**Severity:** Low  
**Mitigation:**
- Maintain aggressive performance targets
- Profile all new code paths
- Cache equipment bonus calculations
- Use benchmark tests in CI/CD

### Risk 4: API Complexity Growth
**Severity:** Low  
**Mitigation:**
- Keep equipment specification simple
- Provide helper functions for common setups
- Maintain backward compatibility
- Good documentation and examples

---

## Timeline Estimate

### Phase 1: Equipment & Cards (4-6 weeks)
- US-8.01: Equipment Stat Extraction (2 weeks)
- US-8.02: Card Bonus System (2-3 weeks)
- Testing and validation (1 week)

### Phase 2: Job Mechanics (2-3 weeks)
- US-8.03: Job-Specific ASPD (2 weeks)
- Testing and validation (1 week)

### Phase 3: Advanced Features (3-4 weeks)
- US-8.04: Equipment Set Bonuses (1.5 weeks)
- US-8.06: Buff/Debuff System (1.5 weeks)
- US-8.05: Skill Framework (1 week, optional)
- Integration testing (1 week)

**Total Estimated Timeline: 9-13 weeks**

---

## Success Metrics

### Quantitative Metrics
- [ ] 150+ new tests added
- [ ] Test coverage maintained at 85%+
- [ ] All benchmarks pass performance targets
- [ ] Zero performance regression in v1.0.0 code paths
- [ ] API documentation updated

### Qualitative Metrics
- [ ] Card bonuses match player expectations
- [ ] ASPD calculations validated against game
- [ ] Equipment system is intuitive to use
- [ ] Code remains maintainable and clean

---

## Documentation Requirements

### User Documentation
- Equipment specification guide
- Card bonus reference
- Job ASPD tables
- Set bonus catalog
- Migration guide from v1.0.0

### Technical Documentation
- Equipment extraction algorithm
- Card bonus application flow
- ASPD calculation details
- Set detection logic
- API reference updates

### Examples
- Equipment setup examples
- Card combination examples
- Job-specific builds
- Set bonus demonstrations

---

## Future Considerations (Beyond Epic 8)

### Epic 9: Skills & Active Abilities (Potential)
- Full skill damage calculations
- Skill cooldowns and SP costs
- Combo systems
- AoE skill targeting

### Epic 10: Party Combat Simulation (Potential)
- Multi-player scenarios
- Party buff synergies
- Tank/DPS/Support roles
- Boss fight simulations

### Epic 11: PvP Mechanics (Potential)
- Player vs Player combat
- Equipment breaking
- Status effects
- Skill counters

---

## References

- **iRO Wiki:** https://irowiki.org/wiki/ASPD
- **Divine Pride:** https://www.divine-pride.net/ (item/card database)
- **rAthena:** https://github.com/rathena/rathena (source data)
- **v1.0.0 TODOs:**
  - `pkg/ragnarokSDK/sdk.go:601` - Equipment conversion
  - `internal/calculator/damage.go:183` - Card extraction
  - `internal/formulas/iro/iro.go:162` - Job ASPD

---

## Approval & Sign-off

**Epic Owner:** TBD  
**Technical Lead:** TBD  
**Estimated Start Date:** TBD  
**Target Completion:** TBD  

**Status:** 📋 PLANNED - Awaiting approval for v1.1.0 development cycle

---

**Epic Created:** 2026-01-25  
**Last Updated:** 2026-01-25  
**Version:** 1.0 (Draft)
