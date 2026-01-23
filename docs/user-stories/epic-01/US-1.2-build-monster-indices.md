# User Story 1.2: Build Monster Indices

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.2  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.1: Load Monster Database](./US-1.1-load-monster-database.md)
- **Test Mocks:** [test/mocks/database_mock.go](../../../test/mocks/database_mock.go)

---

## User Story

**As a** SDK developer  
**I want to** fast lookups for monsters by various keys  
**So that** queries are performant (O(1) instead of O(n))

---

## Context & Background

After loading 2,675+ monsters from YAML (US-1.1), we need **fast lookups**. Without indices, finding a monster by name requires scanning all entries (O(n) = slow). With indices, we get instant lookups (O(1) = fast).

### Why We Need Indices

```go
// ❌ WITHOUT INDICES - O(n) linear search (SLOW)
func FindMonsterByID(monsters []Monster, id int) *Monster {
    for i := range monsters {
        if monsters[i].ID == id {
            return &monsters[i]  // Could check 2,675+ monsters
        }
    }
    return nil  // Takes ~1-5ms depending on position
}

// ✅ WITH INDICES - O(1) constant time (FAST)
func (db *Database) GetMonsterByID(id int) *Monster {
    return db.monstersByID[id]  // Takes ~100ns
}
```

**Performance Difference:** 10,000x - 50,000x faster!

### What We're Building

Three index maps for O(1) lookups:
1. **By ID**: `map[int]*Monster` - Most common lookup (for matchup analysis)
2. **By AegisName**: `map[string]*Monster` - For rAthena compatibility  
3. **By Name**: `map[string]*Monster` - For user-friendly searches

### Real-World Usage

```go
// Users will do thousands of lookups:
for _, monsterID := range targetList {
    monster := db.GetMonsterByID(monsterID)
    result := calculator.AnalyzeMatchup(character, monster)
    // ...
}

// Without indices: ~5ms × 1000 = 5 seconds
// With indices: ~100ns × 1000 = 0.1ms
```

---

## Acceptance Criteria

### 1. Index Monsters by ID
- [ ] Create `map[int]*Monster` index
- [ ] Map monster ID → monster pointer
- [ ] Handle duplicate IDs (should error - data corruption)
- [ ] O(1) lookup performance (<100ns)
- [ ] Store pointers to avoid copying large structs

### 2. Index Monsters by AegisName
- [ ] Create `map[string]*Monster` index
- [ ] Map AegisName → monster pointer
- [ ] **Case-sensitive** (AegisNames are always uppercase: PORING, ORC_WARRIOR)
- [ ] Handle duplicate AegisNames (should error)
- [ ] O(1) lookup performance

### 3. Index Monsters by Name
- [ ] Create `map[string]*Monster` index
- [ ] Map normalized name → monster pointer
- [ ] **Case-insensitive** lookups (normalize to lowercase)
- [ ] Handle duplicate names (keep first occurrence, don't error)
- [ ] Example: "Poring", "poring", "PORING" all find same monster
- [ ] O(1) lookup performance

### 4. Build Indices During Initialization
- [ ] Build all three indices in single pass over monster array
- [ ] Build indices AFTER loading and validation (US-1.1)
- [ ] Indices built atomically (all or none - rollback on error)
- [ ] Return errors for invalid data (duplicate IDs/AegisNames)
- [ ] Clear old indices before rebuilding

### 5. Thread-Safe for Concurrent Reads
- [ ] Use `sync.RWMutex` for read/write locking
- [ ] **Lock** during index building (write operation)
- [ ] **RLock** during lookups (read operations)
- [ ] Multiple goroutines can read simultaneously (no blocking)
- [ ] No race conditions (verify with `-race` flag)
- [ ] Single writer, multiple readers pattern

### 6. Support Case-Insensitive Name Lookups
- [ ] Normalize names to lowercase for indexing
- [ ] Use `strings.ToLower()` for normalization
- [ ] Users can search "poring", "Poring", "PORING" → same result
- [ ] Handle unicode characters correctly
- [ ] Store normalized key, but preserve original name in Monster struct

---

## Technical Implementation Guide

### Step 1: Define Database Structure

**File:** `internal/database/database.go` (NEW FILE)

```go
package database

import (
    "fmt"
    "strings"
    "sync"
)

// Database holds all game data with fast indices
type Database struct {
    // Raw data (from US-1.1)
    monsters []Monster
    
    // Indices for O(1) lookups (NEW in US-1.2)
    monstersByID        map[int]*Monster
    monstersByAegisName map[string]*Monster
    monstersByName      map[string]*Monster
    
    // Thread safety
    mu sync.RWMutex
    
    // Configuration
    mode string // "re" or "pre-re"
}

// NewDatabase creates a new database instance
func NewDatabase(mode string) *Database {
    return &Database{
        mode:                mode,
        monsters:            make([]Monster, 0),
        monstersByID:        make(map[int]*Monster),
        monstersByAegisName: make(map[string]*Monster),
        monstersByName:      make(map[string]*Monster),
    }
}
```

**Key Design Decisions:**
- **Pointers in maps**: `*Monster` avoids copying large structs
- **RWMutex**: Allows concurrent reads, exclusive writes
- **Separate maps**: More memory, but faster lookups (no secondary index needed)

### Step 2: Build Monster Indices

**File:** `internal/database/indices.go` (NEW FILE)

```go
package database

import (
    "fmt"
    "strings"
)

// buildMonsterIndices creates lookup maps for fast queries
// This function should be called after LoadMonsters() (US-1.1)
func (db *Database) buildMonsterIndices() error {
    db.mu.Lock()
    defer db.mu.Unlock()
    
    // Clear existing indices (in case of reload)
    db.monstersByID = make(map[int]*Monster)
    db.monstersByAegisName = make(map[string]*Monster)
    db.monstersByName = make(map[string]*Monster)
    
    // Build all indices in single pass O(n)
    for i := range db.monsters {
        monster := &db.monsters[i]
        
        // Index by ID (primary key)
        if existing, exists := db.monstersByID[monster.ID]; exists {
            return fmt.Errorf("duplicate monster ID %d: '%s' and '%s'", 
                monster.ID, existing.Name, monster.Name)
        }
        db.monstersByID[monster.ID] = monster
        
        // Index by AegisName (case-sensitive)
        if existing, exists := db.monstersByAegisName[monster.AegisName]; exists {
            return fmt.Errorf("duplicate AegisName '%s': '%s' (ID:%d) and '%s' (ID:%d)",
                monster.AegisName, existing.Name, existing.ID, monster.Name, monster.ID)
        }
        db.monstersByAegisName[monster.AegisName] = monster
        
        // Index by Name (case-insensitive)
        normalizedName := strings.ToLower(monster.Name)
        if existing, exists := db.monstersByName[normalizedName]; exists {
            // WARNING: Some monster names ARE duplicated in rAthena
            // Example: "Poring" normal vs "Poring" event version
            // We keep the first one encountered and skip duplicates
            // This is acceptable because IDs are unique
            continue
        }
        db.monstersByName[normalizedName] = monster
    }
    
    return nil
}

// GetMonsterByID returns a monster by ID (O(1) lookup)
// Returns (monster, true) if found, (nil, false) if not found
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()
    defer db.mu.RUnlock()
    
    monster, exists := db.monstersByID[id]
    return monster, exists
}

// GetMonsterByAegisName returns a monster by AegisName (O(1) lookup)
// AegisName is case-sensitive: "PORING" works, "poring" doesn't
func (db *Database) GetMonsterByAegisName(aegisName string) (*Monster, bool) {
    db.mu.RLock()
    defer db.mu.RUnlock()
    
    monster, exists := db.monstersByAegisName[aegisName]
    return monster, exists
}

// GetMonsterByName returns a monster by name (O(1) case-insensitive lookup)
// "Poring", "poring", "PORING" all find the same monster
func (db *Database) GetMonsterByName(name string) (*Monster, bool) {
    db.mu.RLock()
    defer db.mu.RUnlock()
    
    normalizedName := strings.ToLower(name)
    monster, exists := db.monstersByName[normalizedName]
    return monster, exists
}

// GetMonsterCount returns the number of loaded monsters
func (db *Database) GetMonsterCount() int {
    db.mu.RLock()
    defer db.mu.RUnlock()
    
    return len(db.monsters)
}

// GetAllMonsters returns all monsters (for iteration)
// Returns a copy of the slice to prevent external modification
func (db *Database) GetAllMonsters() []Monster {
    db.mu.RLock()
    defer db.mu.RUnlock()
    
    // Return copy to maintain encapsulation
    result := make([]Monster, len(db.monsters))
    copy(result, db.monsters)
    return result
}
```

### Step 3: Integrate with Loader

**File:** `internal/database/loader.go` (NEW FILE)

```go
package database

import (
    "fmt"
    "path/filepath"
)

// Load loads the database from rAthena files
func (db *Database) Load(dbPath string) error {
    // Step 1: Load monsters from YAML (US-1.1)
    monsterFile := filepath.Join(dbPath, db.mode, "mob_db.yml")
    monsters, err := LoadMonsters(monsterFile)
    if err != nil {
        return fmt.Errorf("failed to load monsters: %w", err)
    }
    
    // Step 2: Store monsters in database
    db.mu.Lock()
    db.monsters = monsters
    db.mu.Unlock()
    
    // Step 3: Build indices (US-1.2)
    if err := db.buildMonsterIndices(); err != nil {
        return fmt.Errorf("failed to build monster indices: %w", err)
    }
    
    fmt.Printf("Loaded %d monsters with indices\n", len(monsters))
    return nil
}
```

### Step 4: Write Comprehensive Tests

**File:** `internal/database/indices_test.go` (NEW FILE)

```go
package database

import (
    "sync"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestBuildMonsterIndices_Success(t *testing.T) {
    db := NewDatabase("re")
    
    // Add test monsters
    db.monsters = []Monster{
        {ID: 1002, AegisName: "PORING", Name: "Poring"},
        {ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior"},
        {ID: 1120, AegisName: "GHOSTRING", Name: "Ghostring"},
    }
    
    err := db.buildMonsterIndices()
    require.NoError(t, err)
    
    // Verify all three indices built
    assert.Len(t, db.monstersByID, 3)
    assert.Len(t, db.monstersByAegisName, 3)
    assert.Len(t, db.monstersByName, 3)
}

func TestBuildMonsterIndices_DuplicateID(t *testing.T) {
    db := NewDatabase("re")
    
    // Add monsters with duplicate ID (data corruption)
    db.monsters = []Monster{
        {ID: 1002, AegisName: "PORING", Name: "Poring"},
        {ID: 1002, AegisName: "PORING2", Name: "Poring 2"},
    }
    
    err := db.buildMonsterIndices()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "duplicate monster ID 1002")
}

func TestBuildMonsterIndices_DuplicateAegisName(t *testing.T) {
    db := NewDatabase("re")
    
    // Add monsters with duplicate AegisName
    db.monsters = []Monster{
        {ID: 1002, AegisName: "PORING", Name: "Poring"},
        {ID: 1003, AegisName: "PORING", Name: "Poring Clone"},
    }
    
    err := db.buildMonsterIndices()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "duplicate AegisName")
}

func TestBuildMonsterIndices_DuplicateNameAllowed(t *testing.T) {
    db := NewDatabase("re")
    
    // Duplicate names are allowed (real scenario: event versions)
    db.monsters = []Monster{
        {ID: 1002, AegisName: "PORING", Name: "Poring"},
        {ID: 9001, AegisName: "PORING_XMAS", Name: "Poring"}, // Same name, different ID
    }
    
    err := db.buildMonsterIndices()
    require.NoError(t, err, "Duplicate names should be allowed")
    
    // First one wins
    monster, exists := db.GetMonsterByName("Poring")
    assert.True(t, exists)
    assert.Equal(t, 1002, monster.ID, "Should get first Poring")
}

func TestGetMonsterByID(t *testing.T) {
    db := setupTestDatabase(t)
    
    // Found
    monster, exists := db.GetMonsterByID(1002)
    assert.True(t, exists)
    assert.NotNil(t, monster)
    assert.Equal(t, "Poring", monster.Name)
    
    // Not found
    monster, exists = db.GetMonsterByID(99999)
    assert.False(t, exists)
    assert.Nil(t, monster)
}

func TestGetMonsterByAegisName(t *testing.T) {
    db := setupTestDatabase(t)
    
    // Found (correct case)
    monster, exists := db.GetMonsterByAegisName("PORING")
    assert.True(t, exists)
    assert.Equal(t, 1002, monster.ID)
    
    // Not found (case sensitive - lowercase doesn't work)
    monster, exists = db.GetMonsterByAegisName("poring")
    assert.False(t, exists, "AegisName is case-sensitive")
    
    // Not found (doesn't exist)
    monster, exists = db.GetMonsterByAegisName("NONEXISTENT")
    assert.False(t, exists)
}

func TestGetMonsterByName_CaseInsensitive(t *testing.T) {
    db := setupTestDatabase(t)
    
    testCases := []string{
        "Poring",      // Original case
        "poring",      // lowercase
        "PORING",      // uppercase
        "PoRiNg",      // mixed case
        "pOrInG",      // weird case
    }
    
    for _, name := range testCases {
        t.Run(name, func(t *testing.T) {
            monster, exists := db.GetMonsterByName(name)
            assert.True(t, exists, "Should find monster with name: %s", name)
            assert.NotNil(t, monster)
            assert.Equal(t, 1002, monster.ID)
            assert.Equal(t, "Poring", monster.Name, "Original name preserved")
        })
    }
}

func TestGetMonsterByName_NotFound(t *testing.T) {
    db := setupTestDatabase(t)
    
    monster, exists := db.GetMonsterByName("Nonexistent Monster")
    assert.False(t, exists)
    assert.Nil(t, monster)
}

func TestGetMonsterCount(t *testing.T) {
    db := setupTestDatabase(t)
    
    count := db.GetMonsterCount()
    assert.Equal(t, 3, count)
}

func TestGetAllMonsters(t *testing.T) {
    db := setupTestDatabase(t)
    
    monsters := db.GetAllMonsters()
    assert.Len(t, monsters, 3)
    
    // Verify it's a copy (modifications don't affect database)
    monsters[0].Name = "Modified"
    
    original, _ := db.GetMonsterByID(1002)
    assert.Equal(t, "Poring", original.Name, "Original should be unchanged")
}

func TestDatabase_ConcurrentReads(t *testing.T) {
    db := setupTestDatabase(t)
    
    // Launch 100 concurrent readers
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            
            // Perform various lookups
            db.GetMonsterByID(1002)
            db.GetMonsterByName("Poring")
            db.GetMonsterByAegisName("PORING")
            db.GetMonsterCount()
        }()
    }
    
    wg.Wait()
    // If we got here without deadlock or panic, thread safety works
}

func TestDatabase_RaceDetector(t *testing.T) {
    // Run with: go test -race
    db := NewDatabase("re")
    
    // Simulate concurrent access during/after loading
    var wg sync.WaitGroup
    
    // Writer goroutine
    wg.Add(1)
    go func() {
        defer wg.Done()
        db.monsters = []Monster{
            {ID: 1002, AegisName: "PORING", Name: "Poring"},
        }
        db.buildMonsterIndices()
    }()
    
    // Reader goroutines
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := 0; j < 100; j++ {
                db.GetMonsterCount()
                db.GetMonsterByID(1002)
            }
        }()
    }
    
    wg.Wait()
}

// Helper: setup test database with indexed monsters
func setupTestDatabase(t *testing.T) *Database {
    db := NewDatabase("re")
    db.monsters = []Monster{
        {ID: 1002, AegisName: "PORING", Name: "Poring", Level: 1},
        {ID: 1023, AegisName: "ORC_WARRIOR", Name: "Orc Warrior", Level: 24},
        {ID: 1120, AegisName: "GHOSTRING", Name: "Ghostring", Level: 85},
    }
    
    err := db.buildMonsterIndices()
    require.NoError(t, err)
    
    return db
}
```

### Step 5: Integration Test with Real Data

**File:** `internal/database/loader_test.go` (NEW FILE)

```go
package database

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestLoad_RealData(t *testing.T) {
    db := NewDatabase("re")
    
    err := db.Load("../../test/fixtures")
    require.NoError(t, err)
    
    count := db.GetMonsterCount()
    assert.Greater(t, count, 2000, "Should load 2000+ monsters")
    
    // Test ID lookup
    poring, exists := db.GetMonsterByID(1002)
    assert.True(t, exists)
    assert.Equal(t, "Poring", poring.Name)
    
    // Test AegisName lookup
    poring2, exists := db.GetMonsterByAegisName("PORING")
    assert.True(t, exists)
    assert.Equal(t, 1002, poring2.ID)
    
    // Test case-insensitive name lookup
    testCases := []string{"poring", "Poring", "PORING"}
    for _, name := range testCases {
        monster, exists := db.GetMonsterByName(name)
        assert.True(t, exists, "Should find with name: %s", name)
        assert.Equal(t, 1002, monster.ID)
    }
}
```

---

## Implementation Steps

### Phase 1: Create Database Structure (1 hour)
1. Create `internal/database/database.go`
2. Define `Database` struct with three index maps
3. Add `sync.RWMutex` for thread safety
4. Implement `NewDatabase()` constructor

### Phase 2: Implement Index Building (2 hours)
1. Create `internal/database/indices.go`
2. Implement `buildMonsterIndices()`
3. Handle duplicate ID detection (error)
4. Handle duplicate AegisName detection (error)
5. Implement name normalization (lowercase)
6. Handle duplicate names (skip, don't error)

### Phase 3: Implement Lookup Methods (1 hour)
1. Implement `GetMonsterByID()` with RLock
2. Implement `GetMonsterByAegisName()` with RLock
3. Implement `GetMonsterByName()` with normalization
4. Implement `GetMonsterCount()`
5. Implement `GetAllMonsters()`

### Phase 4: Integrate with Loader (1 hour)
1. Create `internal/database/loader.go`
2. Implement `Load()` method
3. Call `LoadMonsters()` from US-1.1
4. Call `buildMonsterIndices()` after loading
5. Handle errors appropriately

### Phase 5: Testing (3 hours)
1. Write unit tests for index building
2. Write tests for all lookup methods
3. Write case-insensitive tests
4. Write thread safety tests
5. Write integration test with real data
6. Run with `-race` flag to detect race conditions
7. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test building indices with valid monsters
- [ ] Test detecting duplicate IDs
- [ ] Test detecting duplicate AegisNames
- [ ] Test allowing duplicate names
- [ ] Test GetMonsterByID found and not found
- [ ] Test GetMonsterByAegisName case-sensitive
- [ ] Test GetMonsterByName case-insensitive (5 variations)
- [ ] Test GetMonsterCount
- [ ] Test GetAllMonsters returns copy
- [ ] Test thread safety with 100 concurrent readers
- [ ] Test with real rAthena data (2,675+ monsters)
- [ ] Run with `-race` flag (no race conditions)
- [ ] Achieve 90%+ code coverage
- [ ] All tests pass

---

## Performance Requirements

- [ ] Build indices in <10ms for 2,675 monsters
- [ ] Lookup by ID: <100ns (measured with benchmarks)
- [ ] Lookup by name: <100ns  
- [ ] Lookup by AegisName: <100ns
- [ ] Memory overhead: <500 bytes per monster for indices (3 pointers × 8 bytes × 2,675 = ~64KB)
- [ ] No race conditions under concurrent load
- [ ] Support 1000+ concurrent read operations

---

## Benchmark Tests

**File:** `internal/database/indices_bench_test.go` (NEW FILE)

```go
package database

import (
    "fmt"
    "testing"
)

func BenchmarkGetMonsterByID(b *testing.B) {
    db := setupLargeBenchmarkDB(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        db.GetMonsterByID(1002)
    }
}

func BenchmarkGetMonsterByName(b *testing.B) {
    db := setupLargeBenchmarkDB(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        db.GetMonsterByName("Poring")
    }
}

func BenchmarkGetMonsterByAegisName(b *testing.B) {
    db := setupLargeBenchmarkDB(b)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        db.GetMonsterByAegisName("PORING")
    }
}

func BenchmarkBuildIndices(b *testing.B) {
    // Create database with 2675 monsters
    monsters := make([]Monster, 2675)
    for i := 0; i < 2675; i++ {
        monsters[i] = Monster{
            ID:        i + 1,
            AegisName: fmt.Sprintf("MOB_%d", i),
            Name:      fmt.Sprintf("Monster %d", i),
        }
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        db := NewDatabase("re")
        db.monsters = monsters
        db.buildMonsterIndices()
    }
}

func setupLargeBenchmarkDB(b *testing.B) *Database {
    db := NewDatabase("re")
    
    // Create 2675 test monsters
    monsters := make([]Monster, 2675)
    for i := 0; i < 2675; i++ {
        monsters[i] = Monster{
            ID:        i + 1,
            AegisName: fmt.Sprintf("MOB_%d", i),
            Name:      fmt.Sprintf("Monster %d", i),
        }
    }
    
    db.monsters = monsters
    db.buildMonsterIndices()
    
    return db
}
```

**Expected Benchmark Results:**
```
BenchmarkGetMonsterByID-8           20000000     50-100 ns/op
BenchmarkGetMonsterByName-8         20000000     50-100 ns/op
BenchmarkGetMonsterByAegisName-8    20000000     50-100 ns/op
BenchmarkBuildIndices-8                 500      2-10 ms/op
```

---

## Common Pitfalls to Avoid

### 1. Forgetting to Lock
```go
// ❌ WRONG - race condition!
func (db *Database) GetMonsterByID(id int) *Monster {
    return db.monstersByID[id]  // Multiple readers/writers = CRASH
}

// ✅ CORRECT - thread safe
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()
    defer db.mu.RUnlock()
    monster, exists := db.monstersByID[id]
    return monster, exists
}
```

### 2. Returning Pointers to Slice Elements
```go
// ❌ WRONG - pointer can be invalidated if slice grows
func (db *Database) GetMonsterByID(id int) *Monster {
    for i := range db.monsters {
        if db.monsters[i].ID == id {
            return &db.monsters[i]  // DANGEROUS!
        }
    }
    return nil
}

// ✅ CORRECT - index stores stable pointers
// Pointers are created once during buildIndices and never change
```

### 3. Case-Sensitive Name Lookups
```go
// ❌ WRONG - users have to match exact case
db.monstersByName[monster.Name] = monster

// ✅ CORRECT - normalize for case-insensitive search
normalizedName := strings.ToLower(monster.Name)
db.monstersByName[normalizedName] = monster
```

### 4. Not Checking for Duplicates
```go
// ❌ WRONG - silently overwrites duplicates (data loss!)
db.monstersByID[monster.ID] = monster

// ✅ CORRECT - error on duplicates (detect corruption)
if _, exists := db.monstersByID[monster.ID]; exists {
    return fmt.Errorf("duplicate monster ID %d", monster.ID)
}
db.monstersByID[monster.ID] = monster
```

### 5. Using Lock Instead of RLock for Reads
```go
// ❌ WRONG - blocks all other readers (slow!)
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.Lock()  // Exclusive lock
    defer db.mu.Unlock()
    // ...
}

// ✅ CORRECT - allows concurrent reads (fast!)
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()  // Shared lock
    defer db.mu.RUnlock()
    // ...
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] Database struct defined with all three index maps
- [ ] buildMonsterIndices() implemented with duplicate detection
- [ ] All lookup methods implemented (ID, AegisName, Name)
- [ ] Thread-safe with RWMutex (Lock for writes, RLock for reads)
- [ ] Case-insensitive name lookups work correctly
- [ ] All unit tests written and passing (13+ tests)
- [ ] Thread safety tests pass (100 concurrent readers)
- [ ] Integration test with real data passes (2,675 monsters)
- [ ] Benchmark tests run and meet targets (<100ns lookups)
- [ ] No race conditions (verified with `-race` flag)
- [ ] Test coverage ≥90%
- [ ] Code reviewed
- [ ] No linting errors (`go vet`, `golangci-lint`)
- [ ] Documentation comments added (godoc)
- [ ] Performance requirements met

---

## Example Usage

```go
package main

import (
    "fmt"
    "log"
    "myproject/internal/database"
)

func main() {
    // Create and load database
    db := database.NewDatabase("re")
    if err := db.Load("~/rathena/db"); err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Loaded %d monsters with indices\n", db.GetMonsterCount())
    
    // Lookup by ID (most common - for matchup analysis)
    if monster, exists := db.GetMonsterByID(1002); exists {
        fmt.Printf("Found by ID: %s (Level %d)\n", monster.Name, monster.Level)
    }
    
    // Lookup by AegisName (for rAthena compatibility)
    if monster, exists := db.GetMonsterByAegisName("PORING"); exists {
        fmt.Printf("Found by AegisName: %s (ID: %d)\n", monster.Name, monster.ID)
    }
    
    // Lookup by Name (case-insensitive - for user searches)
    names := []string{"poring", "Poring", "PORING"}
    for _, name := range names {
        if monster, exists := db.GetMonsterByName(name); exists {
            fmt.Printf("'%s' -> %s (ID: %d)\n", name, monster.Name, monster.ID)
        }
    }
    
    // Output:
    // Loaded 2675 monsters with indices
    // Found by ID: Poring (Level 1)
    // Found by AegisName: Poring (ID: 1002)
    // 'poring' -> Poring (ID: 1002)
    // 'Poring' -> Poring (ID: 1002)
    // 'PORING' -> Poring (ID: 1002)
}
```

---

## Next Steps

After completing this story:
1. Verify all tests pass: `go test ./internal/database/...`
2. Check coverage: `go test -cover ./internal/database/...`
3. Run race detector: `go test -race ./internal/database/...`
4. Run benchmarks: `go test -bench=. ./internal/database/...`
5. Move to **US-1.3: Load Item Database** (apply same patterns for items)
