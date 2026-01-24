# User Story 6.1: SDK Initialization

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.1  
**Status:** Not Started  
**Priority:** Critical (P0)  
**Effort Estimate:** 1 day  
**Dependencies:** None (foundational story)

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)
- **Test Strategy:** [Test Architecture](../../design/2026-01-22_07_test_architecture_strategy.md)

---

## User Story Statement

**As a** SDK consumer (developer)  
**I want to** initialize the goKoreCalcSDK with configuration options  
**So that** I can load the rAthena database and start using combat analysis features

---

## Context & Background

SDK initialization is the foundational entry point for all SDK functionality. It must:

1. **Load rAthena database** from the specified path
2. **Validate configuration** before initialization
3. **Support FormulaMode** (Renewal vs Pre-Renewal)
4. **Support regional variants** (iRO, kRO, jRO formulas)
5. **Configure caching** (optional performance optimization)
6. **Fail gracefully** with clear error messages

**Key Design Considerations:**
- Configuration validation MUST happen before expensive operations (database loading)
- Config struct MUST be fully populated (no optional fields that break functionality)
- Thread-safe initialization (safe for concurrent use after initialization)
- Support both absolute and relative paths for `RathenaDBPath`
- No global state or singletons (allow multiple SDK instances)

**Validation Report Findings Addressed:**
- Config MUST have `Mode`, `Region`, and `Cache` fields (not optional)
- All fields must have sensible defaults
- Clear error messages for missing/invalid config values

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** SDK can be created with valid configuration
  - `NewSDK(Config)` returns initialized SDK instance
  - SDK is ready for use immediately after creation
  
- [ ] **AC2:** Configuration includes all required fields
  - `RathenaDBPath` (string, required): Path to rAthena database
  - `Mode` (string, required): "re" (Renewal) or "pre-re" (Pre-Renewal)
  - `Region` (string, required): "iro", "kro", "jro"
  - `Cache` (CacheConfig, required): Cache settings with Enable, MaxSize, DefaultTTL
  
- [ ] **AC3:** Configuration validation catches invalid inputs
  - Empty `RathenaDBPath` returns error
  - Invalid `Mode` (not "re" or "pre-re") returns error
  - Invalid `Region` (not "iro", "kro", "jro") returns error
  - Negative cache sizes return error
  
- [ ] **AC4:** Database loading succeeds with valid path
  - SDK loads rAthena YAML files from specified path
  - Supports both RE and Pre-RE database structures
  - Returns error if database path doesn't exist or is invalid
  
- [ ] **AC5:** Default values are applied when appropriate
  - Region defaults to "iro" if not specified
  - Cache defaults to enabled with size 1000 if not specified
  - DamageVariance defaults to 0.05 (±5%)
  
- [ ] **AC6:** Thread-safe initialization
  - Multiple goroutines can safely read from initialized SDK
  - No race conditions in initialization process

### Quality Requirements

- [ ] **AC7:** Clear, actionable error messages
  - Config validation errors specify which field is invalid
  - Database loading errors include file path context
  - All errors follow Go error wrapping conventions
  
- [ ] **AC8:** Close() method properly cleans up resources
  - SDK provides Close() method for cleanup
  - Safe to call Close() multiple times
  
- [ ] **AC9:** Type-safe configuration
  - Config struct uses strongly-typed fields (no maps)
  - All fields have appropriate types (no interface{})
  
- [ ] **AC10:** JSON-serializable configuration
  - Config struct can be marshaled to JSON
  - Config can be loaded from JSON file

---

## Technical Implementation Guide

### Step 1: Define Configuration Types

**File:** `pkg/ragnarokSDK/config.go`

```go
package ragnarokSDK

import "time"

// Config specifies SDK initialization parameters
type Config struct {
    // Database configuration
    RathenaDBPath string `json:"rathena_db_path"`
    
    // Formula configuration
    Mode   string `json:"mode"`   // "re" or "pre-re"
    Region string `json:"region"` // "iro", "kro", "jro"
    
    // Cache configuration
    Cache CacheConfig `json:"cache"`
    
    // Calculation options
    DamageVariance float64 `json:"damage_variance,omitempty"` // Default: 0.05
}

// CacheConfig specifies cache behavior
type CacheConfig struct {
    Enabled    bool          `json:"enabled"`
    MaxSize    int           `json:"max_size"`     // Default: 1000
    DefaultTTL time.Duration `json:"default_ttl"`  // Default: 5 minutes
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig(rathenaDBPath string) Config {
    return Config{
        RathenaDBPath: rathenaDBPath,
        Mode:          "re",
        Region:        "iro",
        Cache: CacheConfig{
            Enabled:    true,
            MaxSize:    1000,
            DefaultTTL: 5 * time.Minute,
        },
        DamageVariance: 0.05,
    }
}
```

### Step 2: Implement SDK Struct

**File:** `pkg/ragnarokSDK/sdk.go`

```go
package ragnarokSDK

import (
    "fmt"
    
    "github.com/lenaxia/goKoreCalcSDK/internal/cache"
    "github.com/lenaxia/goKoreCalcSDK/internal/calculator"
    "github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// SDK is the main entry point for goKoreCalcSDK
type SDK struct {
    config     Config
    db         *database.Database
    calculator *calculator.Calculator
    cache      *cache.Cache
    
    initialized bool
}

// NewSDK creates and initializes the SDK with the given configuration
func NewSDK(config Config) (*SDK, error) {
    // Validate configuration first (before expensive operations)
    if err := validateConfig(config); err != nil {
        return nil, fmt.Errorf("invalid configuration: %w", err)
    }
    
    // Apply defaults
    config = applyDefaults(config)
    
    // Load database
    db, err := database.LoadDatabase(config.RathenaDBPath, config.Mode)
    if err != nil {
        return nil, fmt.Errorf("failed to load database from %s: %w", 
            config.RathenaDBPath, err)
    }
    
    // Create calculator with formula configuration
    calc, err := calculator.NewCalculator(calculator.Config{
        Mode:           config.Mode,
        Region:         config.Region,
        DamageVariance: config.DamageVariance,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create calculator: %w", err)
    }
    
    // Initialize cache if enabled
    var cacheInstance *cache.Cache
    if config.Cache.Enabled {
        cacheInstance = cache.NewLRUCache(config.Cache.MaxSize, config.Cache.DefaultTTL)
    }
    
    sdk := &SDK{
        config:      config,
        db:          db,
        calculator:  calc,
        cache:       cacheInstance,
        initialized: true,
    }
    
    return sdk, nil
}

// Close cleans up SDK resources
func (sdk *SDK) Close() error {
    if sdk.cache != nil {
        sdk.cache.Clear()
    }
    sdk.initialized = false
    return nil
}

// Config returns the SDK's current configuration
func (sdk *SDK) Config() Config {
    return sdk.config
}
```

### Step 3: Implement Validation

**File:** `pkg/ragnarokSDK/validation.go`

```go
package ragnarokSDK

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
)

func validateConfig(config Config) error {
    // Validate RathenaDBPath
    if config.RathenaDBPath == "" {
        return errors.New("RathenaDBPath cannot be empty")
    }
    
    // Check if path exists
    absPath, err := filepath.Abs(config.RathenaDBPath)
    if err != nil {
        return fmt.Errorf("invalid RathenaDBPath: %w", err)
    }
    
    if _, err := os.Stat(absPath); os.IsNotExist(err) {
        return fmt.Errorf("RathenaDBPath does not exist: %s", absPath)
    }
    
    // Validate Mode
    if config.Mode != "re" && config.Mode != "pre-re" {
        return fmt.Errorf("invalid Mode: %s (must be 're' or 'pre-re')", config.Mode)
    }
    
    // Validate Region
    validRegions := map[string]bool{"iro": true, "kro": true, "jro": true}
    if config.Region != "" && !validRegions[config.Region] {
        return fmt.Errorf("invalid Region: %s (must be 'iro', 'kro', or 'jro')", 
            config.Region)
    }
    
    // Validate cache configuration
    if config.Cache.Enabled && config.Cache.MaxSize < 0 {
        return errors.New("Cache.MaxSize cannot be negative")
    }
    
    return nil
}

func applyDefaults(config Config) Config {
    // Apply region default
    if config.Region == "" {
        config.Region = "iro"
    }
    
    // Apply cache defaults
    if config.Cache.MaxSize == 0 {
        config.Cache.MaxSize = 1000
    }
    if config.Cache.DefaultTTL == 0 {
        config.Cache.DefaultTTL = 5 * time.Minute
    }
    
    // Apply damage variance default
    if config.DamageVariance == 0 {
        config.DamageVariance = 0.05
    }
    
    return config
}
```

### Step 4: Integration Points

- **Database Package:** SDK calls `database.LoadDatabase(path, mode)` to load rAthena data
- **Calculator Package:** SDK calls `calculator.NewCalculator(config)` with formula settings
- **Cache Package:** SDK optionally creates cache instance for performance optimization

---

## Test Coverage Requirements

### Unit Tests (Target: 95%+ coverage)

**File:** `pkg/ragnarokSDK/sdk_test.go`

```go
func TestNewSDK_Success_WithAllFields(t *testing.T) {
    config := Config{
        RathenaDBPath: "../../test/fixtures/re",
        Mode:          "re",
        Region:        "iro",
        Cache: CacheConfig{
            Enabled:    true,
            MaxSize:    500,
            DefaultTTL: 10 * time.Minute,
        },
        DamageVariance: 0.05,
    }
    
    sdk, err := NewSDK(config)
    
    require.NoError(t, err)
    assert.NotNil(t, sdk)
    assert.True(t, sdk.initialized)
    assert.Equal(t, "re", sdk.config.Mode)
    assert.Equal(t, "iro", sdk.config.Region)
    assert.NotNil(t, sdk.db)
    assert.NotNil(t, sdk.calculator)
    assert.NotNil(t, sdk.cache)
}

func TestNewSDK_Success_WithDefaults(t *testing.T) {
    config := DefaultConfig("../../test/fixtures/re")
    
    sdk, err := NewSDK(config)
    
    require.NoError(t, err)
    assert.Equal(t, "iro", sdk.config.Region)
    assert.Equal(t, 1000, sdk.config.Cache.MaxSize)
    assert.Equal(t, 0.05, sdk.config.DamageVariance)
}

func TestNewSDK_Error_EmptyPath(t *testing.T) {
    config := Config{
        Mode:   "re",
        Region: "iro",
    }
    
    _, err := NewSDK(config)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "RathenaDBPath cannot be empty")
}

func TestNewSDK_Error_InvalidMode(t *testing.T) {
    config := Config{
        RathenaDBPath: "../../test/fixtures/re",
        Mode:          "invalid",
        Region:        "iro",
    }
    
    _, err := NewSDK(config)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "invalid Mode")
}

func TestNewSDK_Error_InvalidRegion(t *testing.T) {
    config := Config{
        RathenaDBPath: "../../test/fixtures/re",
        Mode:          "re",
        Region:        "unknown",
    }
    
    _, err := NewSDK(config)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "invalid Region")
}

func TestNewSDK_Error_NonexistentPath(t *testing.T) {
    config := Config{
        RathenaDBPath: "/nonexistent/path",
        Mode:          "re",
        Region:        "iro",
    }
    
    _, err := NewSDK(config)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "does not exist")
}

func TestSDK_Close(t *testing.T) {
    sdk := setupTestSDK(t)
    
    err := sdk.Close()
    
    assert.NoError(t, err)
    assert.False(t, sdk.initialized)
}

func TestSDK_Close_MultipleTimes(t *testing.T) {
    sdk := setupTestSDK(t)
    
    err1 := sdk.Close()
    err2 := sdk.Close()
    
    assert.NoError(t, err1)
    assert.NoError(t, err2)
}

func TestConfig_JSONSerialization(t *testing.T) {
    config := Config{
        RathenaDBPath: "/path/to/db",
        Mode:          "re",
        Region:        "kro",
        Cache: CacheConfig{
            Enabled:    true,
            MaxSize:    2000,
            DefaultTTL: 15 * time.Minute,
        },
    }
    
    // Marshal to JSON
    jsonData, err := json.Marshal(config)
    require.NoError(t, err)
    
    // Unmarshal from JSON
    var decoded Config
    err = json.Unmarshal(jsonData, &decoded)
    require.NoError(t, err)
    
    // Verify
    assert.Equal(t, config.Mode, decoded.Mode)
    assert.Equal(t, config.Region, decoded.Region)
    assert.Equal(t, config.Cache.MaxSize, decoded.Cache.MaxSize)
}
```

### Edge Case Tests

```go
func TestNewSDK_PreRenewalMode(t *testing.T) {
    config := Config{
        RathenaDBPath: "../../test/fixtures/pre-re",
        Mode:          "pre-re",
        Region:        "iro",
    }
    
    sdk, err := NewSDK(config)
    
    require.NoError(t, err)
    assert.Equal(t, "pre-re", sdk.config.Mode)
}

func TestNewSDK_DifferentRegions(t *testing.T) {
    regions := []string{"iro", "kro", "jro"}
    
    for _, region := range regions {
        t.Run(region, func(t *testing.T) {
            config := Config{
                RathenaDBPath: "../../test/fixtures/re",
                Mode:          "re",
                Region:        region,
            }
            
            sdk, err := NewSDK(config)
            
            require.NoError(t, err)
            assert.Equal(t, region, sdk.config.Region)
        })
    }
}

func TestNewSDK_CacheDisabled(t *testing.T) {
    config := Config{
        RathenaDBPath: "../../test/fixtures/re",
        Mode:          "re",
        Region:        "iro",
        Cache: CacheConfig{
            Enabled: false,
        },
    }
    
    sdk, err := NewSDK(config)
    
    require.NoError(t, err)
    assert.Nil(t, sdk.cache)
}
```

### Integration Tests

```go
func TestSDK_FullInitialization_WithRealDatabase(t *testing.T) {
    config := Config{
        RathenaDBPath: os.Getenv("RATHENA_DB_PATH"),
        Mode:          "re",
        Region:        "iro",
    }
    
    if config.RathenaDBPath == "" {
        t.Skip("RATHENA_DB_PATH not set")
    }
    
    sdk, err := NewSDK(config)
    require.NoError(t, err)
    defer sdk.Close()
    
    // Verify SDK is functional
    assert.True(t, sdk.initialized)
    assert.NotNil(t, sdk.db)
}
```

---

## API Examples

### Example 1: Basic Initialization

```go
package main

import (
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Create SDK with explicit configuration
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/home/user/rathena/db/re",
        Mode:          "re",
        Region:        "iro",
        Cache: ragnarokSDK.CacheConfig{
            Enabled:    true,
            MaxSize:    1000,
            DefaultTTL: 5 * time.Minute,
        },
    })
    if err != nil {
        log.Fatalf("Failed to initialize SDK: %v", err)
    }
    defer sdk.Close()
    
    // SDK is ready to use
    log.Println("SDK initialized successfully")
}
```

### Example 2: Using Default Configuration

```go
package main

import (
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Use defaults (iRO formulas, Renewal, cache enabled)
    config := ragnarokSDK.DefaultConfig("/home/user/rathena/db/re")
    
    sdk, err := ragnarokSDK.NewSDK(config)
    if err != nil {
        log.Fatalf("Initialization failed: %v", err)
    }
    defer sdk.Close()
    
    log.Printf("SDK initialized with region: %s", sdk.Config().Region)
}
```

### Example 3: Pre-Renewal Mode

```go
package main

import (
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Initialize for Pre-Renewal mechanics
    sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
        RathenaDBPath: "/home/user/rathena/db/pre-re",
        Mode:          "pre-re",  // Pre-Renewal formulas
        Region:        "iro",
        Cache: ragnarokSDK.CacheConfig{
            Enabled: true,
            MaxSize: 500,
        },
    })
    if err != nil {
        log.Fatalf("Failed: %v", err)
    }
    defer sdk.Close()
    
    log.Println("Pre-Renewal SDK ready")
}
```

### Example 4: Error Handling

```go
package main

import (
    "errors"
    "log"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func initializeSDK(dbPath string) (*ragnarokSDK.SDK, error) {
    config := ragnarokSDK.Config{
        RathenaDBPath: dbPath,
        Mode:          "re",
        Region:        "iro",
    }
    
    sdk, err := ragnarokSDK.NewSDK(config)
    if err != nil {
        // Provide context for the error
        return nil, fmt.Errorf("SDK initialization failed: %w", err)
    }
    
    return sdk, nil
}

func main() {
    sdk, err := initializeSDK("/path/to/db")
    if err != nil {
        if errors.Is(err, os.ErrNotExist) {
            log.Fatal("Database path does not exist")
        }
        log.Fatalf("Error: %v", err)
    }
    defer sdk.Close()
}
```

### Example 5: Loading Config from JSON

```go
package main

import (
    "encoding/json"
    "log"
    "os"
    
    "github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
    // Load config from JSON file
    configFile, err := os.ReadFile("sdk-config.json")
    if err != nil {
        log.Fatalf("Failed to read config: %v", err)
    }
    
    var config ragnarokSDK.Config
    if err := json.Unmarshal(configFile, &config); err != nil {
        log.Fatalf("Failed to parse config: %v", err)
    }
    
    // Initialize SDK
    sdk, err := ragnarokSDK.NewSDK(config)
    if err != nil {
        log.Fatalf("Failed to initialize SDK: %v", err)
    }
    defer sdk.Close()
    
    log.Println("SDK loaded from JSON config")
}
```

**Example sdk-config.json:**
```json
{
    "rathena_db_path": "/home/user/rathena/db/re",
    "mode": "re",
    "region": "iro",
    "cache": {
        "enabled": true,
        "max_size": 1000,
        "default_ttl": 300000000000
    },
    "damage_variance": 0.05
}
```

---

## Definition of Done

- [ ] All code implemented in `pkg/ragnarokSDK/`
- [ ] Config struct has all required fields (Mode, Region, Cache)
- [ ] Validation catches all invalid configurations
- [ ] Default values applied correctly
- [ ] Unit tests written and passing (95%+ coverage)
- [ ] Integration tests with real fixtures passing
- [ ] Error messages are clear and actionable
- [ ] Code reviewed and approved
- [ ] Godoc comments on all exported types and functions
- [ ] Examples documented and tested
- [ ] No race conditions (tested with `go test -race`)
- [ ] JSON serialization working correctly

---

## Common Pitfalls

### Pitfall 1: Missing Required Config Fields
**Problem:** Treating Mode/Region/Cache as optional leads to runtime panics  
**Solution:** Make all fields required in validation, provide defaults via `DefaultConfig()`

### Pitfall 2: Path Validation Too Late
**Problem:** Loading database before validating path wastes time on obvious errors  
**Solution:** Validate all config fields BEFORE any expensive operations

### Pitfall 3: Global State / Singletons
**Problem:** Using global SDK instance prevents multiple configurations  
**Solution:** Always create SDK instances explicitly, no package-level variables

### Pitfall 4: Incomplete Error Messages
**Problem:** Returning generic errors like "invalid config"  
**Solution:** Include specific field names and values in error messages

### Pitfall 5: Not Testing All Regions
**Problem:** Only testing with iRO config, missing bugs in kRO/jRO  
**Solution:** Parameterized tests for all three regions

### Pitfall 6: Forgetting to Close SDK
**Problem:** Resource leaks if Close() not called  
**Solution:** Always use `defer sdk.Close()` immediately after initialization

### Pitfall 7: Hardcoded Defaults
**Problem:** Default values scattered across codebase  
**Solution:** Centralize defaults in `applyDefaults()` function

---

## Notes

- This is the foundational story for Epic 6 - all other stories depend on this
- Configuration validation must be comprehensive to catch issues early
- FormulaMode support (RE vs Pre-RE) is critical for correct calculations
- Regional support (iRO, kRO, jRO) enables international users
- Cache configuration should be flexible for different use cases
