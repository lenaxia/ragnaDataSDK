# Epic 7: CLI Tools, Examples & Production Deployment

**Status:** Not Started  
**Priority:** Medium  
**Effort:** 2 weeks  
**Dependencies:** Epic 1 (Database), Epic 3 (Calculator), Epic 6 (SDK API)

## Related Documents

- **SDK API LLD:** [SDK API Layer](../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../design/2026-01-22_01_sdk_pure_data_design.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)

## Overview

Provide CLI tools for SDK usage, comprehensive examples, and production-ready deployment configurations. This epic bridges the SDK library with real-world usage through command-line interfaces, working examples, and deployment guides.

## Goals

- CLI tool for combat analysis and monster queries
- Comprehensive working examples for common use cases
- Docker deployment configuration
- Performance profiling and optimization tools
- Production monitoring and observability
- Achieve 85%+ test coverage for new tooling

## Success Criteria

- [ ] CLI tool works standalone for common queries
- [ ] Examples cover all major SDK features
- [ ] Docker container builds and runs successfully
- [ ] Performance profiling tools integrated
- [ ] Monitoring/logging ready for production
- [ ] Documentation for CLI and deployment
- [ ] 85%+ test coverage for CLI/tooling
- [ ] All examples run without errors

## User Stories

### US-7.1: Basic CLI Tool Structure
**As a** CLI user  
**I want to** use goKoreCalc from command line  
**So that** I can analyze monsters without writing code

**Acceptance Criteria:**
- CLI binary `gokorecalc` available after build
- Help text shows available commands
- Version flag shows SDK version
- Config file support (JSON/YAML)
- Proper exit codes (0=success, 1=error)
- Colored output for better readability
- Supports both interactive and non-interactive modes

**Commands:**
```bash
gokorecalc --help
gokorecalc --version
gokorecalc --config config.json
gokorecalc monster <name|id>
gokorecalc matchup <character.json> <monster>
gokorecalc find-monsters <criteria.json>
gokorecalc drops <item-name>
```

---

### US-7.2: Monster Query CLI Command
**As a** CLI user  
**I want to** query monster information  
**So that** I can inspect monster stats quickly

**Acceptance Criteria:**
- `gokorecalc monster <identifier>` shows monster details
- Supports ID, name, and Aegis name lookups
- Output includes stats, element, race, size, drops
- JSON output mode for scripting (`--json`)
- Formatted table output for humans
- Drop rates shown with percentages
- Search multiple monsters with wildcards

**Examples:**
```bash
# By name
gokorecalc monster Poring
# Output:
# Poring (ID: 1002)
# Level: 1 | HP: 55 | Element: Water 1
# Race: Plant | Size: Medium
# Drops:
#   - Jellopy (70.00%)
#   - Apple (1.00%)
#   ...

# By ID
gokorecalc monster 1002

# JSON output
gokorecalc monster Poring --json
# {"id": 1002, "name": "Poring", "level": 1, ...}

# Search pattern
gokorecalc monster "Orc*" --list
# Orc Warrior, Orc Skeleton, High Orc, Orc Lord
```

---

### US-7.3: Matchup Analysis CLI Command
**As a** CLI user  
**I want to** analyze combat matchups  
**So that** I can test character builds

**Acceptance Criteria:**
- `gokorecalc matchup <char> <monster>` shows analysis
- Character from JSON file or inline params
- Shows success rate, time to kill, damage ranges
- Supports equipment specification
- Shows survival rate and recommended strategy
- Comparison mode for multiple monsters
- Save results to file

**Character File Format:**
```json
{
  "base_level": 50,
  "job_level": 25,
  "str": 50,
  "agi": 40,
  "vit": 30,
  "int": 10,
  "dex": 30,
  "luk": 10,
  "weapon": {
    "id": 1101,
    "refine": 4
  }
}
```

**Examples:**
```bash
# Analyze matchup
gokorecalc matchup char.json "Orc Warrior"
# Output:
# Character vs Orc Warrior
# ━━━━━━━━━━━━━━━━━━━━━━━━
# Success Rate: 85.2%
# Time to Kill: 12.3s
# Your Damage: 120-145 (avg: 132)
# Monster Damage: 45-60 (avg: 52)
# Survival Rate: 92.1%
# 
# Recommendation: Favorable matchup

# Inline character
gokorecalc matchup --level 50 --str 50 --agi 40 --weapon 1101 "Poring"

# Compare multiple monsters
gokorecalc matchup char.json "Orc*" --compare

# Save results
gokorecalc matchup char.json "Orc Warrior" --output results.json
```

---

### US-7.4: Find Suitable Monsters CLI Command
**As a** CLI user  
**I want to** find monsters suitable for my character  
**So that** I can identify good hunting targets

**Acceptance Criteria:**
- `gokorecalc find <char>` shows suitable monsters
- Filters by success rate, exp/hour, level range
- Sorted by efficiency (exp per second)
- Shows matchup summary for each monster
- Supports criteria file for complex filtering
- Interactive mode with prompts
- Export results to CSV/JSON

**Examples:**
```bash
# Find suitable monsters
gokorecalc find char.json
# Output:
# Suitable Monsters (Success Rate ≥ 70%)
# ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
# 1. Orc Warrior (Lv 44)
#    Success: 85.2% | TTK: 12.3s | Exp: 450/kill
#    Efficiency: 36.6 exp/sec | Map: Orc Dungeon
#
# 2. High Orc (Lv 52)
#    Success: 72.1% | TTK: 18.5s | Exp: 680/kill
#    Efficiency: 36.8 exp/sec | Map: Orc Dungeon B2

# With criteria
gokorecalc find char.json --min-success 80 --max-level 50

# Interactive mode
gokorecalc find char.json --interactive
# What minimum success rate? [70]: 85
# What level range? [±10]: ±5
# Include boss monsters? [no]: no

# Export
gokorecalc find char.json --format csv --output targets.csv
```

---

### US-7.5: Drop Source Search CLI Command
**As a** CLI user  
**I want to** find monsters that drop specific items  
**So that** I can farm items efficiently

**Acceptance Criteria:**
- `gokorecalc drops <item>` shows drop sources
- Sorted by drop rate (highest first)
- Shows monster level and location
- Filter by minimum drop rate
- Show matchup analysis for each source
- Support wildcards for item search

**Examples:**
```bash
# Find drop sources
gokorecalc drops "Jellopy"
# Output:
# Monsters Dropping: Jellopy
# ━━━━━━━━━━━━━━━━━━━━━━━━
# 1. Poring (ID: 1002, Lv 1)
#    Drop Rate: 70.00%
#    Map: Prontera Field
#
# 2. Drops (ID: 1113, Lv 3)
#    Drop Rate: 55.00%
#    Map: Prontera Field

# With minimum rate
gokorecalc drops "Card" --min-rate 1.0

# With matchup analysis
gokorecalc drops "Jellopy" --with-matchup char.json

# Search pattern
gokorecalc drops "*Card" --list
```

---

### US-7.6: Item Search CLI Command
**As a** CLI user  
**I want to** search for items  
**So that** I can find equipment and consumables

**Acceptance Criteria:**
- `gokorecalc item <query>` shows item details
- Search by name, ID, type, stats
- Filter by level requirement, slots
- Show where to obtain (drops, shops, quests)
- Compare multiple items
- Equipment recommendations based on character

**Examples:**
```bash
# Search by name
gokorecalc item "Sword"
# Output:
# Sword (ID: 1101)
# Type: Weapon (One-Handed Sword)
# ATK: 25 | Weight: 50
# Required Level: 1
# Equip: Swordsman classes
# Slots: 3
# Price: 100z

# Search by criteria
gokorecalc item --type Weapon --min-atk 100 --slots 2

# Compare items
gokorecalc item compare 1101 1104 1107

# Best for character
gokorecalc item recommend char.json --type Weapon
```

---

### US-7.7: Interactive Mode
**As a** CLI user  
**I want to** use interactive prompts  
**So that** I don't need to remember all commands

**Acceptance Criteria:**
- `gokorecalc interactive` starts REPL
- Tab completion for commands
- Command history (up/down arrows)
- Persistent character context
- Help for each command
- Exit cleanly with Ctrl+C or 'exit'

**Interactive Session:**
```bash
$ gokorecalc interactive

goKoreCalc v1.0.0 (Interactive Mode)
Type 'help' for commands, 'exit' to quit

> load character char.json
✓ Character loaded: Level 50 Swordsman

> monster Poring
Poring (ID: 1002)
Level: 1 | HP: 55 | Element: Water 1
...

> matchup "Orc Warrior"
Character vs Orc Warrior
Success Rate: 85.2%
...

> find
[Shows suitable monsters]

> exit
Goodbye!
```

---

### US-7.8: Configuration Management
**As a** CLI user  
**I want to** manage CLI configuration  
**So that** I don't repeat settings

**Acceptance Criteria:**
- Config file in `~/.gokorecalc/config.yaml`
- Store rAthena DB path, formula mode, region
- Store default character profile
- Store output preferences (color, format)
- CLI flags override config file
- `gokorecalc config` command to manage

**Config File:**
```yaml
database:
  path: ~/personal/rathena/db
  mode: re
  region: iro

defaults:
  character: ~/.gokorecalc/characters/main.json
  min_success_rate: 70
  max_results: 20

output:
  format: table  # table, json, csv
  color: true
  verbose: false
```

**Commands:**
```bash
# Show config
gokorecalc config show

# Set value
gokorecalc config set database.path ~/rathena/db

# Reset to defaults
gokorecalc config reset

# Validate config
gokorecalc config validate
```

---

### US-7.9: Comprehensive Usage Examples
**As a** SDK user  
**I want to** see working code examples  
**So that** I can learn SDK usage patterns

**Acceptance Criteria:**
- Example programs in `examples/` directory
- Each example is runnable standalone
- Examples cover all major features
- Includes comments and documentation
- README in examples/ explains each one
- Examples use realistic scenarios

**Examples to Create:**
1. **basic_usage** - Initialize SDK, query monster
2. **matchup_analysis** - Analyze combat matchup
3. **item_hunting** - Find monsters that drop item
4. **level_grinding** - Find best hunting spots
5. **equipment_comparison** - Compare weapon effectiveness
6. **batch_analysis** - Analyze multiple monsters
7. **json_config** - Load config from JSON
8. **concurrent_usage** - Thread-safe SDK usage
9. **custom_formulas** - Regional formula differences
10. **error_handling** - Proper error handling patterns

**Example Structure:**
```
examples/
├── README.md
├── basic_usage/
│   ├── main.go
│   ├── README.md
│   └── testdata/
├── matchup_analysis/
│   ├── main.go
│   ├── character.json
│   └── README.md
├── ...
```

---

### US-7.10: Docker Deployment Configuration
**As a** DevOps engineer  
**I want to** deploy SDK in Docker  
**So that** I can run it in containers

**Acceptance Criteria:**
- Dockerfile builds successfully
- Multi-stage build for small image
- Includes rAthena database
- Runs CLI tool as entrypoint
- Volume mounts for config and data
- Health check endpoint
- Docker Compose for full stack
- Image size < 50MB

**Dockerfile:**
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /build
COPY . .
RUN go build -o gokorecalc ./cmd/gokorecalc

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/gokorecalc .
COPY --from=builder /build/testdata/rathena-db /app/db

ENTRYPOINT ["/app/gokorecalc"]
CMD ["--help"]
```

**Docker Compose:**
```yaml
version: '3.8'
services:
  gokorecalc:
    build: .
    volumes:
      - ./config:/config
      - ./data:/data
    environment:
      - GOKORE_DB_PATH=/app/db
      - GOKORE_MODE=re
```

---

### US-7.11: Performance Profiling Tools
**As a** developer  
**I want to** profile SDK performance  
**So that** I can optimize bottlenecks

**Acceptance Criteria:**
- `gokorecalc profile <command>` profiles execution
- CPU profiling with pprof
- Memory profiling with pprof
- Benchmark mode for repeated operations
- Comparison between formula modes (RE vs Pre-RE)
- Generate flame graphs
- Export profiling data

**Commands:**
```bash
# CPU profile
gokorecalc profile --cpu cpu.prof matchup char.json "Orc Warrior"
go tool pprof cpu.prof

# Memory profile
gokorecalc profile --mem mem.prof find char.json

# Benchmark mode
gokorecalc benchmark matchup char.json --iterations 1000
# Output:
# Benchmark: matchup (1000 iterations)
# Min: 142μs | Max: 289μs | Avg: 156μs
# p50: 152μs | p95: 189μs | p99: 245μs

# Compare modes
gokorecalc benchmark --compare-modes matchup char.json
# Renewal: avg 156μs
# Classic: avg 148μs
```

---

### US-7.12: Production Monitoring & Logging
**As a** production engineer  
**I want to** monitor SDK usage in production  
**So that** I can track performance and errors

**Acceptance Criteria:**
- Structured logging with levels (debug, info, warn, error)
- Metrics collection (request count, duration, errors)
- OpenTelemetry integration (optional)
- Log rotation and retention
- Prometheus metrics exporter
- Health check endpoint
- Graceful shutdown handling

**Logging:**
```go
// Structured logging
sdk.SetLogLevel(ragnarokSDK.LogInfo)
sdk.SetLogger(customLogger)

// Logs include:
// - Request ID
// - Operation name
// - Duration
// - Character/monster details
// - Errors with stack traces
```

**Metrics:**
```
# SDK metrics
gokore_requests_total{operation="matchup",mode="re"} 1523
gokore_request_duration_seconds{operation="matchup"} 0.000156
gokore_cache_hits_total 1245
gokore_cache_misses_total 278
gokore_errors_total{type="not_found"} 12
```

---

## Technical Specifications

### Key Files
- `cmd/gokorecalc/main.go` - CLI entry point
- `cmd/gokorecalc/commands/` - CLI command implementations
- `cmd/gokorecalc/config.go` - Config management
- `examples/*/main.go` - Example programs
- `Dockerfile` - Container image
- `docker-compose.yml` - Stack deployment

### External Dependencies
- **github.com/spf13/cobra** - CLI framework
- **github.com/spf13/viper** - Configuration management
- **github.com/olekukonko/tablewriter** - Table formatting
- **github.com/fatih/color** - Colored output
- **github.com/manifoldco/promptui** - Interactive prompts
- **go.opentelemetry.io/otel** - Observability (optional)

### Test Coverage Requirements
- Unit tests for CLI commands (85%+)
- Integration tests for end-to-end flows
- Example validation tests
- Docker build tests
- Performance regression tests

### Performance Targets
- CLI startup: <100ms
- Monster query: <10ms
- Matchup analysis: <50ms
- Find suitable: <200ms (for 1000 monsters)
- Memory usage: <50MB for CLI

## Dependencies

- ✅ Epic 1: Database Loader (required)
- ✅ Epic 3: Calculator (required)
- ✅ Epic 6: SDK API (required)
- ⏳ Epic 5: Caching (optional, improves performance)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| CLI complexity grows | Medium | Keep commands focused, use subcommands |
| Docker image size large | Low | Multi-stage builds, alpine base |
| Examples become outdated | Medium | Automated testing of examples |
| Config file format changes | Low | Version config file, migration scripts |

## Future Extensions

After this epic, we can add:
- **Web UI**: Browser-based interface
- **REST API**: HTTP service wrapper
- **gRPC API**: High-performance service
- **Slack/Discord bot**: Chat integration
- **CI/CD pipelines**: Automated testing and deployment
- **Helm charts**: Kubernetes deployment

## Definition of Done

- [ ] All 12 user stories completed and tested
- [ ] CLI tool builds and runs successfully
- [ ] All examples run without errors
- [ ] Docker image builds and deploys
- [ ] Performance profiling tools working
- [ ] Documentation complete (CLI, examples, deployment)
- [ ] 85%+ test coverage achieved
- [ ] Code reviewed and approved
- [ ] No critical/high priority bugs
- [ ] Production deployment guide written
