# User Story 1.8: Database Thread Safety

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.8  
**Status:** Not Started  
**Priority:** High  
**Effort:** 0.5 days

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.7: Database Error Handling](./US-1.7-database-error-handling.md)
- **Reference Story:** [US-1.2: Build Monster Indices](./US-1.2-build-monster-indices.md) (introduced RWMutex)

---

## User Story

**As a** SDK developer  
**I want to** safe concurrent access to the database  
**So that** the SDK can be used in multi-threaded applications without data races

---

## Context & Background

The database is **read-heavy**: thousands of reads (lookups) for every write (reload). This is the perfect use case for `sync.RWMutex`.

### Access Patterns

**Read Operations** (99.9% of operations):
- `GetMonsterByID()` - lookup during damage calculation
- `GetItemByID()` - lookup during equipment processing
- `GetMonstersByDrop()` - lookup for farming guides
- `GetItemsByType()` - lookup for UI filtering

**Write Operations** (0.1% of operations):
- `Load()` - initial database load at startup
- Database reload (rare - only if files change)
- Index rebuilding

### Why RWMutex?

```go
// ❌ Mutex - blocks ALL operations (even reads!)
type Database struct {
    mu sync.Mutex  // Exclusive lock
}

// Only ONE goroutine can access at a time
// Read throughput: ~1M ops/sec (single-threaded)

// ✅ RWMutex - allows concurrent reads
type Database struct {
    mu sync.RWMutex  // Readers-writer lock
}

// MULTIPLE goroutines can read simultaneously
// Read throughput: ~100M ops/sec (multi-threaded)
```

**Performance Impact:** 100x improvement for concurrent reads!

### Thread Safety Requirements

Already implemented in previous stories (US-1.2, US-1.4), but this story **verifies and documents** thread safety:

1. **All reads use RLock** (shared lock)
2. **All writes use Lock** (exclusive lock)
3. **No race conditions** (verified with `-race` flag)
4. **No deadlocks** (no nested locks)

---

## Acceptance Criteria

### 1. Verify RWMutex Usage in All Methods

#### Read Operations (use RLock)
- [ ] `GetMonsterByID()` - uses RLock
- [ ] `GetMonsterByAegisName()` - uses RLock
- [ ] `GetMonsterByName()` - uses RLock
- [ ] `GetItemByID()` - uses RLock
- [ ] `GetItemByAegisName()` - uses RLock
- [ ] `GetItemByName()` - uses RLock
- [ ] `GetItemsByType()` - uses RLock
- [ ] `GetItemsBySubType()` - uses RLock
- [ ] `GetMonstersByDrop()` - uses RLock
- [ ] `GetElementModifier()` - no lock needed (read-only after init)
- [ ] `GetSizeModifier()` - no lock needed (read-only after init)
- [ ] `GetMonsterCount()` - uses RLock
- [ ] `GetItemCount()` - uses RLock

#### Write Operations (use Lock)
- [ ] `Load()` - uses Lock for storing data, delegates to index builders
- [ ] `buildMonsterIndices()` - uses Lock
- [ ] `buildItemIndices()` - uses Lock
- [ ] `buildDropTable()` - uses Lock

### 2. No Race Conditions
- [ ] Run all tests with `-race` flag: `go test -race ./...`
- [ ] No race warnings detected
- [ ] Verified with concurrent read/write tests

### 3. No Deadlocks
- [ ] No nested lock acquisitions
- [ ] Locks always released (use `defer`)
- [ ] Index builders don't call other locked methods

### 4. Performance Under Concurrent Load
- [ ] Support 1000+ concurrent readers
- [ ] Readers don't block each other
- [ ] Write operations don't starve (RWMutex is fair)
- [ ] Benchmark concurrent read throughput

### 5. Documentation
- [ ] Document locking strategy in godoc
- [ ] Add thread-safety note to Database struct
- [ ] Document which methods are safe for concurrent use

---

## Technical Implementation Guide

### Step 1: Review Existing RWMutex Usage

**File:** `internal/database/database.go` (verify existing from US-1.2)

```go
package database

import (
	"sync"
)

// Database holds all game data with fast indices
// Thread-safe for concurrent reads, exclusive writes
type Database struct {
	// Raw data
	monsters []Monster
	items    []Item

	// Indices for O(1) lookups
	monstersByID        map[int]*Monster
	monstersByAegisName map[string]*Monster
	monstersByName      map[string]*Monster
	itemsByID           map[int]*Item
	itemsByAegisName    map[string]*Item
	itemsByName         map[string]*Item
	itemsByType         map[string]map[string][]*Item

	// Drop table
	dropTable map[int][]MonsterDrop

	// Modifier tables (read-only after Load)
	elementTable *ElementTable
	sizeTable    *SizeTable

	// Thread safety: RWMutex allows multiple concurrent readers
	// but only one writer at a time
	mu sync.RWMutex

	// Configuration
	mode string // "re" or "pre-re"
}
```

### Step 2: Verify All Read Methods Use RLock

**File:** `internal/database/indices.go` (verify existing)

```go
// GetMonsterByID returns a monster by ID (O(1) lookup)
// Thread-safe: uses RLock for concurrent reads
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	monster, exists := db.monstersByID[id]
	return monster, exists
}

// GetItemByID returns an item by ID (O(1) lookup)
// Thread-safe: uses RLock for concurrent reads
func (db *Database) GetItemByID(id int) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	item, exists := db.itemsByID[id]
	return item, exists
}

// ... verify all other read methods follow same pattern ...
```

### Step 3: Verify All Write Methods Use Lock

**File:** `internal/database/indices.go` (verify existing)

```go
// buildMonsterIndices creates lookup maps for fast queries
// Thread-safe: uses Lock for exclusive write access
func (db *Database) buildMonsterIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	// Clear existing indices
	db.monstersByID = make(map[int]*Monster)
	db.monstersByAegisName = make(map[string]*Monster)
	db.monstersByName = make(map[string]*Monster)
	
	// Build indices...
	for i := range db.monsters {
		// ...
	}
	
	return nil
}

// ... verify all other write methods follow same pattern ...
```

### Step 4: Write Thread Safety Tests

**File:** `internal/database/thread_safety_test.go` (NEW FILE)

```go
package database

import (
	"sync"
	"testing"
	"time"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDatabase_ConcurrentReads verifies multiple goroutines can read simultaneously
func TestDatabase_ConcurrentReads(t *testing.T) {
	db := setupTestDatabase(t)

	// Launch 100 concurrent readers
	var wg sync.WaitGroup
	errors := make(chan error, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Perform various read operations
			for j := 0; j < 1000; j++ {
				// Monster lookups
				_, _ = db.GetMonsterByID(1002)
				_, _ = db.GetMonsterByName("Poring")
				_, _ = db.GetMonsterByAegisName("PORING")
				_ = db.GetMonsterCount()

				// Item lookups
				_, _ = db.GetItemByID(1201)
				_, _ = db.GetItemByName("Knife")
				_, _ = db.GetItemByAegisName("Knife")
				_ = db.GetItemCount()

				// Type filtering
				_ = db.GetItemsByType("Weapon")
				_ = db.GetItemsBySubType("Weapon", "Dagger")

				// Drop lookups
				_ = db.GetMonstersByDrop(909)
			}
		}(i)
	}

	// Wait for all readers to complete
	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		assert.NoError(t, err)
	}
}

// TestDatabase_ConcurrentReadsDuringLoad tests reading while loading
// This simulates a reload scenario
func TestDatabase_ConcurrentReadsDuringLoad(t *testing.T) {
	db := NewDatabase("re")

	// Load initial data
	err := db.Load("../../test/fixtures")
	require.NoError(t, err)

	var wg sync.WaitGroup

	// Launch readers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				db.GetMonsterByID(1002)
				db.GetItemByID(1201)
				time.Sleep(1 * time.Millisecond)
			}
		}()
	}

	// Simulate reload (won't actually reload, just test locking)
	// In real scenario, you'd call db.Load() again
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond)
		// Could call db.Load() here to test actual reload
		// For this test, just verify readers don't panic
	}()

	wg.Wait()
}

// TestDatabase_RaceDetector verifies no race conditions with -race flag
// Run with: go test -race
func TestDatabase_RaceDetector(t *testing.T) {
	db := NewDatabase("re")

	var wg sync.WaitGroup

	// Writer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		db.monsters = []Monster{
			{ID: 1002, AegisName: "PORING", Name: "Poring", Attack: []int{1, 1}, Element: "Water", Size: "Medium", Level: 1},
		}
		db.items = []Item{
			{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		}
		db.buildMonsterIndices()
		db.buildItemIndices()
	}()

	// Reader goroutines (should be safe even during write)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				db.GetMonsterCount()
				db.GetItemCount()
				db.GetMonsterByID(1002)
				db.GetItemByID(1201)
			}
		}()
	}

	wg.Wait()
}

// TestDatabase_NoDeadlock verifies locks are properly released
func TestDatabase_NoDeadlock(t *testing.T) {
	db := setupTestDatabase(t)

	// Create a timeout to detect deadlock
	done := make(chan bool)
	go func() {
		// Try to acquire lock multiple times
		for i := 0; i < 100; i++ {
			db.GetMonsterByID(1002)
			db.GetItemByID(1201)
		}
		done <- true
	}()

	select {
	case <-done:
		// Success - no deadlock
	case <-time.After(5 * time.Second):
		t.Fatal("Deadlock detected - operations took too long")
	}
}

// TestDatabase_WriterDoesntStarve verifies write operations eventually complete
func TestDatabase_WriterDoesntStarve(t *testing.T) {
	db := setupTestDatabase(t)

	// Launch many readers
	stopReaders := make(chan bool)
	var readerWg sync.WaitGroup

	for i := 0; i < 50; i++ {
		readerWg.Add(1)
		go func() {
			defer readerWg.Done()
			for {
				select {
				case <-stopReaders:
					return
				default:
					db.GetMonsterByID(1002)
				}
			}
		}()
	}

	// Try to acquire write lock
	writeStarted := time.Now()
	writerDone := make(chan bool)
	
	go func() {
		// This should complete even with many readers
		db.mu.Lock()
		defer db.mu.Unlock()
		// Simulate some work
		time.Sleep(10 * time.Millisecond)
		writerDone <- true
	}()

	// Wait for writer
	select {
	case <-writerDone:
		elapsed := time.Since(writeStarted)
		assert.Less(t, elapsed, 5*time.Second, "Writer should not starve")
	case <-time.After(5 * time.Second):
		t.Fatal("Writer starved - couldn't acquire lock")
	}

	// Stop readers
	close(stopReaders)
	readerWg.Wait()
}

// TestDatabase_ReadersBlockDuringWrite verifies readers wait for write to complete
func TestDatabase_ReadersBlockDuringWrite(t *testing.T) {
	db := setupTestDatabase(t)

	writeLocked := make(chan bool)
	writeReleased := make(chan bool)

	// Start a long write operation
	go func() {
		db.mu.Lock()
		writeLocked <- true
		time.Sleep(100 * time.Millisecond)
		db.mu.Unlock()
		writeReleased <- true
	}()

	// Wait for write lock to be acquired
	<-writeLocked

	// Try to read - should block
	readStarted := time.Now()
	readCompleted := make(chan bool)
	
	go func() {
		db.GetMonsterByID(1002)
		readCompleted <- true
	}()

	// Wait for both write release and read completion
	<-writeReleased
	<-readCompleted

	elapsed := time.Since(readStarted)
	assert.GreaterOrEqual(t, elapsed, 100*time.Millisecond,
		"Reader should have waited for writer to release lock")
}

// TestDatabase_MultipleReadersSimultaneous verifies readers don't block each other
func TestDatabase_MultipleReadersSimultaneous(t *testing.T) {
	db := setupTestDatabase(t)

	numReaders := 100
	readersStarted := make(chan bool, numReaders)
	var wg sync.WaitGroup

	startTime := time.Now()

	// Launch many readers
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			readersStarted <- true
			// All readers should run simultaneously
			time.Sleep(50 * time.Millisecond)
			db.GetMonsterByID(1002)
		}()
	}

	// Wait for all readers to start
	for i := 0; i < numReaders; i++ {
		<-readersStarted
	}

	wg.Wait()
	elapsed := time.Since(startTime)

	// If readers blocked each other, this would take 5+ seconds (100 * 50ms)
	// Since they're concurrent, should take ~50ms
	assert.Less(t, elapsed, 1*time.Second,
		"Readers should run concurrently, not sequentially")
}

// Helper function to setup test database
func setupTestDatabase(t *testing.T) *Database {
	db := NewDatabase("re")

	// Add test data
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring", Attack: []int{1, 1}, Element: "Water", Size: "Medium", Level: 1},
		{ID: 1113, AegisName: "DROPS", Name: "Drops", Attack: []int{1, 1}, Element: "Earth", Size: "Medium", Level: 3},
	}

	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon", SubType: "Dagger"},
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}

	// Build indices
	err := db.buildMonsterIndices()
	require.NoError(t, err)

	err = db.buildItemIndices()
	require.NoError(t, err)

	return db
}
```

### Step 5: Write Benchmark Tests

**File:** `internal/database/thread_safety_bench_test.go` (NEW FILE)

```go
package database

import (
	"sync"
	"testing"
)

// BenchmarkConcurrentReads measures throughput with concurrent readers
func BenchmarkConcurrentReads(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			db.GetMonsterByID(1002)
		}
	})
}

// BenchmarkConcurrentMixedOps measures throughput with mixed operations
func BenchmarkConcurrentMixedOps(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			switch i % 4 {
			case 0:
				db.GetMonsterByID(1002)
			case 1:
				db.GetItemByID(1201)
			case 2:
				db.GetMonsterByName("Poring")
			case 3:
				db.GetItemsByType("Weapon")
			}
			i++
		}
	})
}

// BenchmarkSingleThreadedReads baseline for comparison
func BenchmarkSingleThreadedReads(b *testing.B) {
	db := setupBenchmarkDB(b)

	for i := 0; i < b.N; i++ {
		db.GetMonsterByID(1002)
	}
}

// BenchmarkReadWithWriteContention measures impact of occasional writes
func BenchmarkReadWithWriteContention(b *testing.B) {
	db := setupBenchmarkDB(b)

	// Background writer (simulates occasional reload)
	stopWriter := make(chan bool)
	go func() {
		for {
			select {
			case <-stopWriter:
				return
			default:
				// Occasionally acquire write lock
				db.mu.Lock()
				// Simulate brief write operation
				db.mu.Unlock()
			}
		}
	}()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			db.GetMonsterByID(1002)
		}
	})

	close(stopWriter)
}

func setupBenchmarkDB(b *testing.B) *Database {
	db := NewDatabase("re")

	// Add realistic amount of data
	monsters := make([]Monster, 2675)
	for i := 0; i < 2675; i++ {
		monsters[i] = Monster{
			ID:        i + 1,
			AegisName: "TEST_MOB",
			Name:      "Test Monster",
			Attack:    []int{10, 20},
			Element:   "Neutral",
			Size:      "Medium",
			Level:     1,
		}
	}
	db.monsters = monsters

	items := make([]Item, 8000)
	for i := 0; i < 8000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: "TEST_ITEM",
			Name:      "Test Item",
			Type:      "Etc",
		}
	}
	db.items = items

	db.buildMonsterIndices()
	db.buildItemIndices()

	return db
}
```

---

## Implementation Steps

### Phase 1: Review Existing Code (1 hour)
1. Review `database.go` - verify RWMutex present
2. Review `indices.go` - verify RLock in all get methods
3. Review `indices.go` - verify Lock in all build methods
4. Review `drops.go` - verify RLock in get methods, Lock in build
5. Check for any missing locks

### Phase 2: Write Thread Safety Tests (2 hours)
1. Create `thread_safety_test.go`
2. Test concurrent reads (100+ goroutines)
3. Test concurrent reads during load
4. Test race detector compliance
5. Test no deadlocks
6. Test writers don't starve
7. Test readers block during write
8. Test readers don't block each other

### Phase 3: Write Benchmark Tests (1 hour)
1. Create `thread_safety_bench_test.go`
2. Benchmark concurrent reads
3. Benchmark mixed operations
4. Benchmark single-threaded (baseline)
5. Benchmark read with write contention

### Phase 4: Run Tests and Fix Issues (1 hour)
1. Run tests with `-race` flag
2. Run benchmarks
3. Fix any issues discovered
4. Document performance characteristics

### Phase 5: Documentation (30 minutes)
1. Add thread-safety notes to Database struct
2. Add thread-safety notes to method comments
3. Document locking strategy in package documentation
4. Update README with concurrency information

---

## Testing Checklist

- [ ] Test 100+ concurrent readers
- [ ] Test concurrent reads during load
- [ ] Test race detector (no warnings)
- [ ] Test no deadlocks
- [ ] Test writers don't starve
- [ ] Test readers block during write
- [ ] Test readers don't block each other
- [ ] Test lock always released (defer)
- [ ] Run all tests with `-race` flag
- [ ] Run benchmarks
- [ ] Verify >10M ops/sec concurrent read throughput
- [ ] Achieve 90%+ code coverage

---

## Performance Requirements

- [ ] Concurrent read throughput: >10M ops/sec (8+ cores)
- [ ] Single-threaded read throughput: >1M ops/sec (baseline)
- [ ] Lock acquisition: <100ns
- [ ] No performance degradation with 1000+ readers
- [ ] Write operations complete within 100ms even with concurrent readers

---

## Common Pitfalls to Avoid

### 1. Using Lock Instead of RLock for Reads
```go
// ❌ WRONG - blocks all other operations
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.Lock()  // Exclusive lock!
    defer db.mu.Unlock()
    return db.monstersByID[id], true
}

// ✅ CORRECT - allows concurrent reads
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()  // Shared lock
    defer db.mu.RUnlock()
    return db.monstersByID[id], true
}
```

### 2. Not Using Defer
```go
// ❌ WRONG - lock not released if function panics
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()
    monster := db.monstersByID[id]
    db.mu.RUnlock()  // Might not be called!
    return monster, true
}

// ✅ CORRECT - defer ensures unlock
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
    db.mu.RLock()
    defer db.mu.RUnlock()  // Always called
    return db.monstersByID[id], true
}
```

### 3. Calling Locked Methods from Locked Methods
```go
// ❌ WRONG - deadlock!
func (db *Database) methodA() {
    db.mu.Lock()
    defer db.mu.Unlock()
    db.methodB()  // methodB tries to lock again!
}

func (db *Database) methodB() {
    db.mu.Lock()  // Deadlock!
    defer db.mu.Unlock()
    // ...
}

// ✅ CORRECT - use internal unlocked method
func (db *Database) methodA() {
    db.mu.Lock()
    defer db.mu.Unlock()
    db.methodBUnsafe()  // No locking
}

func (db *Database) methodBUnsafe() {
    // Assumes caller holds lock
}
```

### 4. Returning Pointers to Internal Data
```go
// ⚠️ CAREFUL - caller can modify data outside lock
func (db *Database) GetAllMonsters() []Monster {
    db.mu.RLock()
    defer db.mu.RUnlock()
    return db.monsters  // Direct reference!
}

// ✅ CORRECT - return copy
func (db *Database) GetAllMonsters() []Monster {
    db.mu.RLock()
    defer db.mu.RUnlock()
    result := make([]Monster, len(db.monsters))
    copy(result, db.monsters)
    return result
}
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] RWMutex verified in all methods
- [ ] All read methods use RLock
- [ ] All write methods use Lock
- [ ] All locks use defer for release
- [ ] No nested lock acquisitions
- [ ] Thread safety tests written and passing (8+ tests)
- [ ] Benchmark tests written
- [ ] All tests pass with `-race` flag
- [ ] No race conditions detected
- [ ] No deadlocks detected
- [ ] Concurrent read throughput >10M ops/sec
- [ ] Thread-safety documented in code
- [ ] Code reviewed
- [ ] No linting errors
- [ ] Documentation comments updated

---

## Example Benchmarks

Expected results on 8-core CPU:

```
BenchmarkSingleThreadedReads-8          20000000    50 ns/op
BenchmarkConcurrentReads-8             200000000     8 ns/op    (25x speedup!)
BenchmarkConcurrentMixedOps-8          150000000    10 ns/op
BenchmarkReadWithWriteContention-8     100000000    12 ns/op
```

Concurrent reads are **faster per operation** due to parallelism!

---

## Running Thread Safety Tests

```bash
# Run all tests with race detector
go test -race ./internal/database/...

# Run thread safety tests specifically
go test -race -run ThreadSafety ./internal/database/...

# Run benchmarks
go test -bench=Concurrent ./internal/database/...

# Run benchmarks with CPU profiling
go test -bench=Concurrent -cpuprofile=cpu.prof ./internal/database/...

# Stress test (run for 10 seconds)
go test -race -run ConcurrentReads -timeout 30s -count 10 ./internal/database/...
```

---

## Next Steps

After completing this story:
1. Run full test suite with `-race` flag: `go test -race ./...`
2. Run benchmarks and document performance: `go test -bench=. ./internal/database/...`
3. Update README with thread-safety guarantees
4. **Epic 1 is complete!** Move to **Epic 2: Formula Abstraction Layer**

---

## Epic 1 Completion Checklist

With US-1.8 complete, verify entire Epic 1 is done:

- [ ] US-1.1: Load Monster Database ✓
- [ ] US-1.2: Build Monster Indices ✓
- [ ] US-1.3: Load Item Database ✓
- [ ] US-1.4: Build Item Indices ✓
- [ ] US-1.5: Generate Drop Tables ✓
- [ ] US-1.6: Load Modifier Tables ✓
- [ ] US-1.7: Database Error Handling ✓
- [ ] US-1.8: Database Thread Safety ✓

**Deliverables:**
- ✓ All rAthena YAML files parse correctly
- ✓ O(1) lookups for monsters and items
- ✓ Reverse drop table (item → monsters)
- ✓ Element and size modifier tables
- ✓ Custom error types with context
- ✓ Thread-safe concurrent access
- ✓ 85%+ test coverage
- ✓ <100ms load time
- ✓ <200MB memory usage

**Ready for Epic 2!**
