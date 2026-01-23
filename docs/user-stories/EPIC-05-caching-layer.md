# Epic 5: Caching Layer

**Status:** Not Started  
**Priority:** Low  
**Effort:** 3 days  
**Dependencies:** Epic 1 (Database), Epic 3 (Calculator)

## Related Documents

- **LLD:** [Cache Layer Domain](../design/2026-01-22_12_lld_cache_layer.md)
- **Test Strategy:** [Test Architecture](../design/2026-01-22_07_test_architecture_strategy.md)
- **Test Mocks:** [test/mocks/cache_mock.go](../../test/mocks/cache_mock.go)

## Overview

Implement an optional caching layer to improve performance for repeated queries and expensive calculations.

## Goals

- Cache calculation results (matchup analysis)
- Cache search results (common queries)
- Configurable cache size and TTL
- Thread-safe cache operations
- Cache statistics for monitoring
- Achieve 75%+ test coverage

## Success Criteria

- [ ] Cache speeds up repeated calculations by 10x+
- [ ] Cache hit rate >80% for common queries
- [ ] Memory usage stays within configured limits
- [ ] Thread-safe concurrent access
- [ ] LRU eviction works correctly
- [ ] TTL expiration works correctly
- [ ] 75%+ test coverage
- [ ] Cache is optional (SDK works without it)

## User Stories

### US-5.1: In-Memory Cache Implementation
**As a** SDK developer  
**I want to** implement a basic in-memory cache  
**So that** repeated calculations are faster

**Acceptance Criteria:**
- Generic key-value cache
- Thread-safe operations (sync.RWMutex)
- Get, Set, Delete, Clear operations
- Size-based eviction (LRU)
- TTL-based expiration
- No external dependencies

**Technical Notes:**
- Implement in `internal/cache/memory.go`
- Use sync.Map or map with RWMutex
- LRU with doubly-linked list
- Background goroutine for TTL cleanup

---

### US-5.2: Cache Configuration
**As a** SDK user  
**I want to** configure cache behavior  
**So that** I can tune performance vs memory

**Acceptance Criteria:**
- Max cache size (number of entries)
- Default TTL (time-to-live)
- Enable/disable cache per SDK instance
- Per-entry TTL override
- Cache disabled by default

**Configuration:**
```go
type CacheConfig struct {
    Enabled bool
    MaxSize int           // Max entries (0 = unlimited)
    DefaultTTL time.Duration // Default expiration
    CleanupInterval time.Duration // TTL check interval
}
```

**Examples:**
```go
// Enable cache with 1000 entries, 5 min TTL
sdk.New(Config{
    Cache: CacheConfig{
        Enabled: true,
        MaxSize: 1000,
        DefaultTTL: 5 * time.Minute,
    },
})

// Disable cache
sdk.New(Config{
    Cache: CacheConfig{Enabled: false},
})
```

---

### US-5.3: Cache Matchup Results
**As a** SDK developer  
**I want to** cache matchup analysis results  
**So that** repeated queries are instant

**Acceptance Criteria:**
- Cache key from character + equipment + monster ID
- Store MatchupResult
- Check cache before calculating
- Invalidate on database reload
- TTL: 5 minutes (configurable)

**Cache Key:**
```
matchup:{charHash}:{monsterID}
```

**Flow:**
```go
func (c *Calculator) AnalyzeMatchup(char, equip, monster) {
    key := buildMatchupKey(char, equip, monster.ID)
    
    // Check cache
    if cached := cache.Get(key); cached != nil {
        return cached.(MatchupResult)
    }
    
    // Calculate
    result := c.calculate(char, equip, monster)
    
    // Store in cache
    cache.Set(key, result, 5*time.Minute)
    
    return result
}
```

---

### US-5.4: Cache Search Results
**As a** SDK developer  
**I want to** cache common search queries  
**So that** repeated searches are instant

**Acceptance Criteria:**
- Cache key from query struct hash
- Store search results
- TTL: 10 minutes (data rarely changes)
- Invalidate on database reload
- Don't cache empty results

**Cache Key:**
```
search:monsters:{queryHash}
search:items:{queryHash}
```

---

### US-5.5: Cache Statistics
**As a** SDK user  
**I want to** view cache performance stats  
**So that** I can monitor and tune caching

**Acceptance Criteria:**
- Track hits, misses, sets, deletes
- Track evictions (size-based and TTL)
- Calculate hit rate
- Track memory usage estimate
- Expose via SDK API

**Statistics:**
```go
type CacheStats struct {
    Hits int64
    Misses int64
    Sets int64
    Deletes int64
    Evictions int64
    Size int
    HitRate float64
    MemoryEstimate int64
}

stats := sdk.GetCacheStats()
fmt.Printf("Cache hit rate: %.2f%%\n", stats.HitRate * 100)
```

---

### US-5.6: LRU Eviction
**As a** SDK developer  
**I want to** evict least recently used entries  
**So that** cache stays within memory limits

**Acceptance Criteria:**
- Track access time for each entry
- Evict oldest when max size reached
- Update access time on Get
- Efficient eviction (O(1))
- Count evictions in statistics

**Technical Notes:**
- Use doubly-linked list for LRU order
- Map for O(1) lookups
- Move to front on access
- Remove from tail on eviction

---

### US-5.7: TTL Expiration
**As a** SDK developer  
**I want to** automatically expire old entries  
**So that** cache data stays fresh

**Acceptance Criteria:**
- Store expiration time with each entry
- Background goroutine checks TTL
- Configurable cleanup interval
- Delete expired entries
- Stop goroutine on SDK shutdown

**Technical Notes:**
- Run cleanup every 1 minute (configurable)
- Iterate through entries, delete expired
- Use context for clean shutdown

---

### US-5.8: Cache Invalidation
**As a** SDK user  
**I want to** manually clear cache  
**So that** I can force fresh data

**Acceptance Criteria:**
- Clear all cache entries
- Clear by key prefix (e.g., all matchups)
- Clear on database reload
- Thread-safe operation

**API:**
```go
sdk.ClearCache()                    // Clear all
sdk.InvalidateCachePrefix("matchup:") // Clear matchups
sdk.ReloadDatabase()                // Auto-clears cache
```

---

### US-5.9: Cache Thread Safety
**As a** SDK developer  
**I want to** ensure cache is thread-safe  
**So that** concurrent requests don't corrupt data

**Acceptance Criteria:**
- All operations use proper locking
- No race conditions with `-race` flag
- Read operations use RLock (non-blocking)
- Write operations use Lock
- Pass race detector tests

**Technical Notes:**
- Use sync.RWMutex
- Lock during eviction
- Minimal lock contention

---

### US-5.10: Cache Performance Benchmarks
**As a** performance engineer  
**I want to** verify cache improves performance  
**So that** caching is worthwhile

**Acceptance Criteria:**
- Benchmark cache hit (should be <100ns)
- Benchmark cache miss + calculation
- Benchmark with/without cache
- Target: 10x+ speedup on cache hits
- Minimal overhead on misses

**Benchmarks:**
```
BenchmarkMatchup_NoCache      10000  150000 ns/op
BenchmarkMatchup_CacheHit    1000000    100 ns/op
BenchmarkMatchup_CacheMiss    10000  150500 ns/op
```

---

### US-5.11: Optional Cache Dependency
**As a** SDK architect  
**I want to** make caching optional  
**So that** SDK works without cache

**Acceptance Criteria:**
- Cache disabled by default
- SDK fully functional without cache
- No panics if cache is nil
- Cache wrapper checks if enabled
- Tests pass with cache disabled

**Pattern:**
```go
func (c *Calculator) get(key string) interface{} {
    if c.cache != nil && c.cache.Enabled {
        return c.cache.Get(key)
    }
    return nil
}
```

---

### US-5.12: Cache Documentation
**As a** SDK user  
**I want to** understand cache behavior  
**So that** I can use it effectively

**Acceptance Criteria:**
- Document cache configuration
- Document cache keys and TTLs
- Document when to clear cache
- Document performance impact
- Provide tuning guide

---

## Technical Specifications

### Key Files
- `internal/cache/cache.go` - Cache interface
- `internal/cache/memory.go` - In-memory implementation
- `internal/cache/lru.go` - LRU eviction logic
- `internal/cache/stats.go` - Statistics tracking
- `internal/cache/types.go` - Cache types

### External Dependencies
- None (standard library only)

### Test Coverage Requirements
- Unit tests for all operations (75%+)
- Race condition tests
- Performance benchmarks
- Integration tests with calculator

### Performance Targets
- Cache hit: <100ns
- Cache miss: <500ns overhead
- Eviction: <1µs per entry
- Memory: <1MB overhead for 1000 entries

## Dependencies

- ✅ Test infrastructure (completed)
- ⏳ Epic 1: Database Loader (data to cache)
- ⏳ Epic 3: Calculator (calculations to cache)

## Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| Memory leaks | High | Careful cleanup, max size limits |
| Stale cache data | Medium | Reasonable TTLs, clear on reload |
| Lock contention | Low | Use RWMutex, minimize lock duration |
| Over-caching | Low | Cache only expensive operations |

## Future Extensions

After this epic, we can add:
- **Multi-tier cache**: L1 (memory) + L2 (Redis)
- **Cache warming**: Pre-populate common queries
- **Cache persistence**: Save/load cache on restart
- **Smart invalidation**: Fine-grained invalidation
- **Cache compression**: Reduce memory usage

## Definition of Done

- [ ] All user stories completed and tested
- [ ] 75%+ test coverage achieved
- [ ] Performance benchmarks show 10x+ speedup
- [ ] No race conditions detected
- [ ] Code reviewed and approved
- [ ] Cache documentation complete
- [ ] SDK works with and without cache
- [ ] No critical/high priority bugs
