# Repository Restructure - Documentation Organization

**Date:** 2026-01-22
**Session:** 01
**Duration:** ~30 minutes

## Objective

Restructure the ragnaDataSDK repository to follow the TinyRSVP documentation pattern with organized docs, worklog, and user stories folders following consistent naming conventions.

## Work Completed

### 1. Created New Directory Structure
- `docs/design/` - For design documents with YYYY-MM-DD_NN_*.md naming
- `docs/worklog/` - For work logs with YYYY-MM-DD_NN_*.md naming
- `docs/user-stories/` - For user stories organized by epic folders
- `docs/references/iro-calc/` - Archive of original iRO Calculator implementation

### 2. Moved Existing Files
- Archived old JavaScript code to `docs/references/iro-calc/`
  - js/ directory (all calculation modules)
  - index.html (original calculator interface)
  - *.rb files (Ruby utility scripts)
  - build.sh, rathena_parser.pegjs
- Moved design documents to `docs/design/`
  - ARCHITECTURE_DIAGRAMS.md
  - COGNITIVE_ANALYSIS_DESIGN.md
  - RAGNADATA_INTEGRATION_DESIGN.md
  - INTEGRATION_SUMMARY.md
  - SDK_PURE_DATA_DESIGN.md
- Archived old documentation files to `docs/references/iro-calc/`
  - HANDOFF.md, QUICKSTART.md, README_NEW_SESSION.md

### 3. Created README Files
- `docs/design/README.md` - Explains design document conventions
- `docs/worklog/README.md` - Explains worklog entry conventions
- `docs/user-stories/README.md` - Explains epic and story organization
- `docs/references/README.md` - Explains reference materials purpose

### 4. Updated README-LLM.md
- Updated version to 1.1
- Changed project status to "Repository Restructure Complete"
- Updated Primary Source Documents section
- Updated Repository Structure with new folder organization
- Added comprehensive Documentation Standards section
- Updated Development Workflow to reference new structure
- Updated Additional Resources section

## Naming Conventions Established

### Design Documents & Worklogs
Pattern: `YYYY-MM-DD_NN_descriptive_name.md`
- YYYY-MM-DD: Date of creation
- NN: Document/entry number for that day (01, 02, 03, etc.)
- Resets to 01 each day
- Examples: 2026-01-22_01_initial_architecture.md

### User Stories
Epic folders: `epic-NN-brief-name/`
Story files: `story-NN_description.md`
- NN: Sequential numbers within scope
- Each epic has its own README.md

## Key Decisions

1. **Adopted TinyRSVP pattern** - Consistent documentation structure across projects
2. **Date-based naming** - Makes chronological ordering natural and automatic
3. **Reference archive** - Preserved original iRO Calculator code for formula validation
4. **Epic organization** - User stories grouped by epic for better context

## Repository Structure

```
ragnaDataSDK/
├── README.md                    # User-facing documentation
├── README-LLM.md               # LLM implementation guide
├── cmd/                        # CLI tools
├── pkg/                        # Public SDK API
├── internal/                   # Private implementation
├── test/                       # Integration tests
├── scripts/                    # Build scripts
└── docs/                       # Documentation
    ├── README.md               # Documentation index
    ├── design/                 # Design documents (YYYY-MM-DD_NN_*.md)
    ├── worklog/                # Work logs (YYYY-MM-DD_NN_*.md)
    ├── user-stories/           # User stories by epic
    │   └── epic-NN-name/       # Epic folders
    │       ├── README.md       # Epic overview
    │       └── story-NN_*.md   # Story files
    ├── examples/               # Code examples (empty currently)
    └── references/             # Reference materials
        └── iro-calc/           # Original iRO Calculator archive
```

## Files Archived

All original JavaScript implementation files preserved in `docs/references/iro-calc/`:
- index.html (562KB - full calculator interface)
- js/ directory (Heal.js, maps.js, item.js, card.js, etc.)
- Ruby scripts (add_item.rb, example.rb, utils.rb)
- Parser (rathena_parser.pegjs)
- Historical docs (HANDOFF.md, QUICKSTART.md, README_NEW_SESSION.md, SESSION_1.md)

## Next Steps

1. Create initial user stories organized by epic
2. Document existing design decisions with proper date-based naming
3. Continue development following new documentation standards
4. Create worklog entries after each significant work session

## Related Documents

- README-LLM.md (updated with new conventions)
- docs/design/README.md (design document guide)
- docs/worklog/README.md (worklog conventions)
- docs/user-stories/README.md (story organization)
