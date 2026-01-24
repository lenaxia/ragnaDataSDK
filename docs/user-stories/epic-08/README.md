# Epic 8: Advanced Combat Features - User Stories

This directory contains detailed user stories for Epic 8.

## User Stories Overview

| ID | Title | Priority | Points | Status |
|----|-------|----------|--------|--------|
| US-8.01 | Equipment Stat Extraction | High | 8 | 📋 Planned |
| US-8.02 | Card Bonus System | High | 13 | 📋 Planned |
| US-8.03 | Job-Specific ASPD Formulas | Medium | 8 | 📋 Planned |
| US-8.04 | Equipment Set Bonuses | Medium | 8 | 📋 Planned |
| US-8.05 | Skill Damage Framework | Low | 13 | 📋 Planned |
| US-8.06 | Buff/Debuff System | Low | 8 | 📋 Planned |

**Total Story Points:** 58

## Dependencies

```mermaid
graph TD
    US801[US-8.01: Equipment Stats] --> US802[US-8.02: Card Bonuses]
    US801 --> US804[US-8.04: Set Bonuses]
    US801 --> US806[US-8.06: Buffs]
    US801 --> US805[US-8.05: Skill Framework]
    US802 --> US805
    US803[US-8.03: Job ASPD]
```

## Implementation Order

### Phase 1: Equipment Foundation (Weeks 1-3)
1. **US-8.01: Equipment Stat Extraction** (2 weeks)
   - Foundation for all other stories
   - Critical path item

### Phase 2: Combat Enhancements (Weeks 3-6)
2. **US-8.02: Card Bonus System** (2-3 weeks)
   - High priority
   - Depends on US-8.01
3. **US-8.03: Job-Specific ASPD** (2 weeks, parallel)
   - Independent of equipment
   - Can run in parallel with US-8.02

### Phase 3: Advanced Features (Weeks 7-10)
4. **US-8.04: Equipment Set Bonuses** (1.5 weeks)
   - Depends on US-8.01
5. **US-8.06: Buff/Debuff System** (1.5 weeks)
   - Depends on US-8.01
6. **US-8.05: Skill Framework** (1 week, optional)
   - Future-proofing only

## Quick Links

- [Epic 8 Overview](../EPIC-08-advanced-combat-features.md)
- [US-8.01: Equipment Stat Extraction](US-8.01-equipment-stat-extraction.md)
- More user stories coming soon...

## Version Target

**Target Release:** v1.1.0  
**Estimated Timeline:** 9-13 weeks  
**Status:** 📋 PLANNED
