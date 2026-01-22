# User Stories

## Purpose

This folder contains user stories organized by epic. Each epic has its own subfolder containing related user stories.

## Structure

```
user-stories/
├── epic-01-core-calculations/
│   ├── README.md
│   ├── story-01_damage_calculation.md
│   └── story-02_defense_formulas.md
├── epic-02-sdk-interface/
│   ├── README.md
│   └── story-01_public_api.md
└── ...
```

## Naming Conventions

### Epic Folders

Epic folders follow the pattern: `epic-NN-brief-name/`

- `epic-NN`: Sequential epic number (01, 02, 03, etc.)
- `brief-name`: Short descriptive name in kebab-case

**Examples:**
- `epic-01-core-calculations/`
- `epic-02-sdk-interface/`
- `epic-03-data-integration/`

### Story Files

User story files follow the pattern: `story-NN_brief_description.md`

- `story-NN`: Sequential story number within the epic (01, 02, 03, etc.)
- `brief_description`: Short descriptive name in snake_case

**Examples:**
- `story-01_damage_calculation.md`
- `story-02_defense_formulas.md`

## Rules

- Each epic has its own folder with a README.md
- Stories are numbered sequentially within their epic
- Epic README should list all stories and their status
- Use the provided story template for consistency
- Update story status as work progresses

## User Story Template

```markdown
# Story: [Brief Title]

**Epic:** [Epic Name]
**Story ID:** [Epic-NN]/[Story-NN]
**Status:** Not Started | In Progress | Complete
**Priority:** High | Medium | Low

## User Story

As a [role]
I want [feature/capability]
So that [benefit/value]

## Acceptance Criteria

- [ ] Criterion 1
- [ ] Criterion 2
- [ ] Criterion 3

## Technical Notes

Brief technical considerations or constraints.

## Tasks

- [ ] Task 1
- [ ] Task 2
- [ ] Task 3

## Related Documents

- Design: [Link to design doc]
- Worklog: [Link to worklog entries]

## Definition of Done

- [ ] All acceptance criteria met
- [ ] Tests written and passing
- [ ] Code reviewed
- [ ] Documentation updated
```

## Epic README Template

```markdown
# Epic: [Epic Name]

**Epic ID:** epic-NN
**Status:** Not Started | In Progress | Complete
**Priority:** High | Medium | Low

## Overview

Brief description of what this epic encompasses.

## Goals

- Goal 1
- Goal 2
- Goal 3

## Stories

| Story | Title | Status | Priority |
|-------|-------|--------|----------|
| 01 | [Title] | Not Started | High |
| 02 | [Title] | In Progress | Medium |
| 03 | [Title] | Complete | Low |

## Success Criteria

- Criterion 1
- Criterion 2

## Related Epics

- Epic NN: [Name] - [Relationship]
```

## Current Epics

See the subdirectories in this folder for existing epics and their user stories.
