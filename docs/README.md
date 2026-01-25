# ragnaDataSDK Documentation

## Core Documentation

### 1. [SDK_PURE_DATA_DESIGN.md](SDK_PURE_DATA_DESIGN.md) ⭐ PRIMARY
**The authoritative API specification**
- Complete API reference
- Data structures
- Combat formula specifications
- Usage patterns
- This is THE design document - read this first for implementation details

### 2. [INTEGRATION_SUMMARY.md](INTEGRATION_SUMMARY.md)
**Quick reference guide**
- High-level overview
- Key concepts
- Quick API examples
- Best for getting started

### 3. [ARCHITECTURE_DIAGRAMS.md](ARCHITECTURE_DIAGRAMS.md)
**Visual architecture guide**
- System diagrams
- Data flow
- Component interactions
- Module relationships

### 4. [RAGNADATA_INTEGRATION_DESIGN.md](RAGNADATA_INTEGRATION_DESIGN.md)
**Integration with goKore bot framework**
- How SDK connects to goKore
- Cognitive module design
- Bot decision-making workflow
- Item hunting implementation

### 5. [COGNITIVE_ANALYSIS_DESIGN.md](COGNITIVE_ANALYSIS_DESIGN.md)
**LLM-based analysis system**
- How LLM uses SDK data for decisions
- Strategic reasoning patterns
- Item hunting workflow
- Multi-monster scenario analysis

## Project Documentation

- **[../README-LLM.md](../README-LLM.md)** - LLM implementation guide (mandatory reading)
- **[../QUICKSTART.md](../QUICKSTART.md)** - Quick start guide
- **[../worklog/SESSION_1.md](../worklog/SESSION_1.md)** - Implementation log

## Reading Order for New Contributors

1. **QUICKSTART.md** - Get oriented
2. **README-LLM.md** - Understand hard rules and standards
3. **SDK_PURE_DATA_DESIGN.md** - Learn the API
4. **ARCHITECTURE_DIAGRAMS.md** - See the big picture
5. **INTEGRATION_SUMMARY.md** - Quick reference
6. **RAGNADATA_INTEGRATION_DESIGN.md** - How it connects to the bot
7. **COGNITIVE_ANALYSIS_DESIGN.md** - How LLM uses the data

## Key Principles

1. **Pure Data Only** - SDK returns facts, not recommendations
2. **Type Safety** - Strong typing everywhere, no `interface{}`
3. **Test-Driven** - Write tests before code
4. **No Stubs** - Complete implementations only
5. **Formula Accuracy** - ±5% tolerance vs official RO mechanics

## Examples

See `examples/` folder for usage examples (TODO: Phase 2)

## API Version

Current: **v1.0 (Phase 1 - Database Complete)**

Next: **v1.1 (Phase 2 - Combat Calculator)**
