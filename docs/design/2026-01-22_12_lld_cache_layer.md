# Low-Level Design: Cache Layer

**Document:** 2026-01-22_12_lld_cache_layer.md  
**Domain:** Cache Layer (`internal/cache`)  
**Status:** Design - Authoritative  
**Related:**
- 2026-01-22_07_test_architecture_strategy.md (Test Strategy)
- 2026-01-22_09_lld_combat_calculator.md (Primary consumer)
- 2026-01-22_11_lld_sdk_api_layer.md (Public API)

---

## Purpose

The Cache Layer provides **optional performance optimization** through result caching. It:
1. **Caches expensive calculations** (matchup results, damage calculations)
2. **Reduces redundant computations** for repeated queries
3. **Implements LRU eviction** to manage memory
4. **Thread-safe** for concurrent access
5. **Optional** - SDK works without caching

This domain is **purely optimization** - correctness does not depend on it.

---

## Architecture

### Component Structure

```
internal/cache/
├── cache.go           # Cache interface and factory
├── lru_cache.go       # LRU implementation
├── keys.go            # Cache key generation
├── stats.go           # Cache statistics tracking
└── noop_cache.go      # No-op implementation (disabled)
```

### Package Visibility

```go
package cache // internal/cache - NOT exported
```

Cache is internal infrastructure. SDK layer controls enable/disable.

---

## Core Interface

### Cache Interface

```go
// Cache defines caching contract
type Cache interface {
    // Get retrieves cached value
    Get(key string) (interface{}, bool)
    
    // Set stores value in cache
    Set(key string, value interface{})
    
    // Delete removes value from cache
    Delete(key string)
    
    // Clear removes all cached values
    Clear()
    
    // Size returns number of cached items
    Size() int
    
    // Stats returns cache statistics
    Stats() CacheStats
}

// CacheStats tracks cache performance
type CacheStats struct {
    Hits       int64   // Successful Get calls
    Misses     int64   // Failed Get calls
    Sets       int64   // Set calls
    Evictions  int64   // LRU evictions
    HitRate    float64 // Hits / (Hits + Misses)
    Size       int     // Current items
    Capacity   int     // Max capacity
}
```

---

## LRU Cache Implementation

### LRU Cache Struct

```go
// LRUCache implements Cache with LRU eviction
type LRUCache struct {
    // Configuration
    capacity int
    
    // Storage
    items map[string]*lruItem
    list  *list.List // Doubly-linked list for LRU
    
    // Statistics
    hits      int64
    misses    int64
    sets      int64
    evictions int64
    
    // Thread safety
    mu sync.RWMutex
}

// lruItem wraps cached value with list element
type lruItem struct {
    key     string
    value   interface{}
    element *list.Element
}

// NewLRUCache creates LRU cache with capacity
func NewLRUCache(capacity int) *LRUCache {
    if capacity <= 0 {
        capacity = 1000 // Default
    }
    
    return &LRUCache{
        capacity: capacity,
        items:    make(map[string]*lruItem),
        list:     list.New(),
    }
}
```

### Get Operation

```go
// Get retrieves value and marks as recently used
func (c *LRUCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    item, exists := c.items[key]
    c.mu.RUnlock()
    
    if !exists {
        atomic.AddInt64(&c.misses, 1)
        return nil, false
    }
    
    // Move to front (most recently used)
    c.mu.Lock()
    c.list.MoveToFront(item.element)
    c.mu.Unlock()
    
    atomic.AddInt64(&c.hits, 1)
    return item.value, true
}
```

### Set Operation

```go
// Set stores value and evicts if needed
func (c *LRUCache) Set(key string, value interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    atomic.AddInt64(&c.sets, 1)
    
    // Update existing item
    if item, exists := c.items[key]; exists {
        item.value = value
        c.list.MoveToFront(item.element)
        return
    }
    
    // Add new item
    element := c.list.PushFront(key)
    c.items[key] = &lruItem{
        key:     key,
        value:   value,
        element: element,
    }
    
    // Evict if over capacity
    if c.list.Len() > c.capacity {
        c.evictOldest()
    }
}

// evictOldest removes least recently used item
func (c *LRUCache) evictOldest() {
    element := c.list.Back()
    if element == nil {
        return
    }
    
    key := element.Value.(string)
    c.list.Remove(element)
    delete(c.items, key)
    
    atomic.AddInt64(&c.evictions, 1)
}
```

### Delete & Clear

```go
// Delete removes specific item
func (c *LRUCache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    if item, exists := c.items[key]; exists {
        c.list.Remove(item.element)
        delete(c.items, key)
    }
}

// Clear removes all items
func (c *LRUCache) Clear() {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    c.items = make(map[string]*lruItem)
    c.list = list.New()
}

// Size returns current item count
func (c *LRUCache) Size() int {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    return len(c.items)
}
```

### Statistics

```go
// Stats returns cache performance metrics
func (c *LRUCache) Stats() CacheStats {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    hits := atomic.LoadInt64(&c.hits)
    misses := atomic.LoadInt64(&c.misses)
    total := hits + misses
    
    hitRate := 0.0
    if total > 0 {
        hitRate = float64(hits) / float64(total)
    }
    
    return CacheStats{
        Hits:      hits,
        Misses:    misses,
        Sets:      atomic.LoadInt64(&c.sets),
        Evictions: atomic.LoadInt64(&c.evictions),
        HitRate:   hitRate,
        Size:      len(c.items),
        Capacity:  c.capacity,
    }
}
```

---

## Cache Key Generation

### Key Strategies

```go
// keys.go

// GenerateMatchupKey creates cache key for matchup calculation
func GenerateMatchupKey(req *calculator.MatchupRequest) string {
    // Hash character state + monster identifier
    charHash := hashCharacterState(&req.Character)
    monsterID := req.MonsterName
    if req.MonsterID > 0 {
        monsterID = strconv.Itoa(req.MonsterID)
    }
    
    return fmt.Sprintf("matchup:%s:%s", monsterID, charHash)
}

// hashCharacterState creates deterministic hash of character
func hashCharacterState(char *calculator.CharacterState) string {
    // Create consistent string representation
    parts := []string{
        strconv.Itoa(char.BaseLevel),
        strconv.Itoa(char.JobLevel),
        char.JobClass,
        fmt.Sprintf("%d,%d,%d,%d,%d,%d",
            char.STR, char.AGI, char.VIT,
            char.INT, char.DEX, char.LUK),
        char.Weapon,
        char.Armor,
        // ... other equipment
    }
    
    combined := strings.Join(parts, "|")
    
    // Hash for compact key
    h := sha256.Sum256([]byte(combined))
    return hex.EncodeToString(h[:8]) // Use first 8 bytes
}

// GenerateMonsterKey creates cache key for monster lookup
func GenerateMonsterKey(identifier string) string {
    return fmt.Sprintf("monster:%s", identifier)
}

// GenerateItemKey creates cache key for item lookup
func GenerateItemKey(identifier string) string {
    return fmt.Sprintf("item:%s", identifier)
}

// GenerateSearchKey creates cache key for search query
func GenerateSearchKey(queryType string, query interface{}) string {
    // Serialize query to JSON
    jsonBytes, _ := json.Marshal(query)
    
    // Hash for compact key
    h := sha256.Sum256(jsonBytes)
    hash := hex.EncodeToString(h[:8])
    
    return fmt.Sprintf("search:%s:%s", queryType, hash)
}
```

---

## No-Op Cache

### Disabled Cache Implementation

```go
// NoOpCache implements Cache interface but does nothing
type NoOpCache struct{}

func NewNoOpCache() *NoOpCache {
    return &NoOpCache{}
}

func (c *NoOpCache) Get(key string) (interface{}, bool) {
    return nil, false // Always miss
}

func (c *NoOpCache) Set(key string, value interface{}) {
    // Do nothing
}

func (c *NoOpCache) Delete(key string) {
    // Do nothing
}

func (c *NoOpCache) Clear() {
    // Do nothing
}

func (c *NoOpCache) Size() int {
    return 0
}

func (c *NoOpCache) Stats() CacheStats {
    return CacheStats{} // All zeros
}
```

---

## Cache Factory

### Factory Function

```go
// NewCache creates cache based on configuration
func NewCache(config CacheConfig) Cache {
    if !config.Enabled {
        return NewNoOpCache()
    }
    
    switch config.Type {
    case "lru":
        return NewLRUCache(config.Capacity)
    case "noop":
        return NewNoOpCache()
    default:
        return NewLRUCache(config.Capacity)
    }
}

// CacheConfig specifies cache settings
type CacheConfig struct {
    Enabled  bool
    Type     string // "lru", "noop"
    Capacity int
    TTL      time.Duration // Future: expiration
}
```

---

## Usage Patterns

### In Calculator

```go
// calculator/calculator.go

func (c *Calculator) CalculateMatchup(req MatchupRequest) (*MatchupResult, error) {
    // Check cache
    if c.cache != nil {
        key := cache.GenerateMatchupKey(&req)
        if cached, found := c.cache.Get(key); found {
            return cached.(*MatchupResult), nil
        }
    }
    
    // Calculate
    result := c.performCalculation(req)
    
    // Store in cache
    if c.cache != nil {
        key := cache.GenerateMatchupKey(&req)
        c.cache.Set(key, result)
    }
    
    return result, nil
}
```

### In SDK

```go
// sdk/sdk.go

func NewSDK(config Config) (*SDK, error) {
    var cacheInst cache.Cache
    
    if config.CacheEnabled {
        cacheInst = cache.NewLRUCache(config.CacheSize)
    } else {
        cacheInst = cache.NewNoOpCache()
    }
    
    return &SDK{
        cache: cacheInst,
        // ...
    }, nil
}

// GetCacheStats returns cache performance metrics
func (sdk *SDK) GetCacheStats() cache.CacheStats {
    if sdk.cache != nil {
        return sdk.cache.Stats()
    }
    return cache.CacheStats{}
}
```

---

## Testing Strategy

### Test Coverage Goals
- **Core operations:** 100% (Get, Set, Delete, Clear)
- **LRU eviction:** 100%
- **Thread safety:** 100%
- **Statistics:** 100%

### Unit Tests

```go
// lru_cache_test.go

func TestLRUCache_GetSet(t *testing.T) {
    cache := NewLRUCache(2)
    
    // Set values
    cache.Set("key1", "value1")
    cache.Set("key2", "value2")
    
    // Get values
    val, found := cache.Get("key1")
    assert.True(t, found)
    assert.Equal(t, "value1", val)
}

func TestLRUCache_Eviction(t *testing.T) {
    cache := NewLRUCache(2)
    
    // Fill cache
    cache.Set("key1", "value1")
    cache.Set("key2", "value2")
    
    // Add third item (should evict key1)
    cache.Set("key3", "value3")
    
    // Verify key1 evicted
    _, found := cache.Get("key1")
    assert.False(t, found)
    
    // Verify key2 and key3 exist
    _, found = cache.Get("key2")
    assert.True(t, found)
    _, found = cache.Get("key3")
    assert.True(t, found)
    
    // Verify eviction count
    stats := cache.Stats()
    assert.Equal(t, int64(1), stats.Evictions)
}

func TestLRUCache_LRUOrder(t *testing.T) {
    cache := NewLRUCache(2)
    
    cache.Set("key1", "value1")
    cache.Set("key2", "value2")
    
    // Access key1 (makes it most recent)
    cache.Get("key1")
    
    // Add key3 (should evict key2, not key1)
    cache.Set("key3", "value3")
    
    // Verify key1 still exists
    _, found := cache.Get("key1")
    assert.True(t, found)
    
    // Verify key2 evicted
    _, found = cache.Get("key2")
    assert.False(t, found)
}

func TestLRUCache_Stats(t *testing.T) {
    cache := NewLRUCache(10)
    
    cache.Set("key1", "value1")
    cache.Set("key2", "value2")
    
    cache.Get("key1") // Hit
    cache.Get("key1") // Hit
    cache.Get("key3") // Miss
    
    stats := cache.Stats()
    
    assert.Equal(t, int64(2), stats.Hits)
    assert.Equal(t, int64(1), stats.Misses)
    assert.Equal(t, int64(2), stats.Sets)
    assert.Equal(t, 0.666, stats.HitRate, 0.01)
}

func TestLRUCache_ThreadSafety(t *testing.T) {
    cache := NewLRUCache(100)
    
    var wg sync.WaitGroup
    
    // Concurrent writes
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < 100; j++ {
                key := fmt.Sprintf("key_%d_%d", id, j)
                cache.Set(key, j)
            }
        }(i)
    }
    
    // Concurrent reads
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < 100; j++ {
                key := fmt.Sprintf("key_%d_%d", id, j)
                cache.Get(key)
            }
        }(i)
    }
    
    wg.Wait()
    
    // Should not panic or race
    assert.LessOrEqual(t, cache.Size(), 100)
}

func TestNoOpCache_DoesNothing(t *testing.T) {
    cache := NewNoOpCache()
    
    cache.Set("key", "value")
    
    val, found := cache.Get("key")
    assert.False(t, found)
    assert.Nil(t, val)
    
    assert.Equal(t, 0, cache.Size())
}
```

### Cache Key Tests

```go
// keys_test.go

func TestGenerateMatchupKey_Consistency(t *testing.T) {
    req1 := &calculator.MatchupRequest{
        MonsterName: "Poring",
        Character: calculator.CharacterState{
            BaseLevel: 25,
            STR: 35,
            Weapon: "Falchion",
        },
    }
    
    req2 := &calculator.MatchupRequest{
        MonsterName: "Poring",
        Character: calculator.CharacterState{
            BaseLevel: 25,
            STR: 35,
            Weapon: "Falchion",
        },
    }
    
    key1 := GenerateMatchupKey(req1)
    key2 := GenerateMatchupKey(req2)
    
    // Same request should generate same key
    assert.Equal(t, key1, key2)
}

func TestGenerateMatchupKey_Different(t *testing.T) {
    req1 := &calculator.MatchupRequest{
        MonsterName: "Poring",
        Character: calculator.CharacterState{STR: 35},
    }
    
    req2 := &calculator.MatchupRequest{
        MonsterName: "Poring",
        Character: calculator.CharacterState{STR: 36}, // Different stat
    }
    
    key1 := GenerateMatchupKey(req1)
    key2 := GenerateMatchupKey(req2)
    
    // Different requests should generate different keys
    assert.NotEqual(t, key1, key2)
}
```

---

## Performance Considerations

### Memory Usage

- **LRU item overhead:** ~100 bytes per item
- **1000 item cache:** ~100 KB + cached objects
- **Matchup result:** ~500 bytes each
- **Total for 1000 results:** ~600 KB

### Performance Targets

- **Get operation:** <0.1ms
- **Set operation:** <0.1ms
- **Eviction:** <0.1ms
- **Thread contention:** Minimal with RWMutex

### Benchmarks

```go
func BenchmarkLRUCache_Get(b *testing.B) {
    cache := NewLRUCache(1000)
    cache.Set("key", "value")
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        cache.Get("key")
    }
}

func BenchmarkLRUCache_Set(b *testing.B) {
    cache := NewLRUCache(1000)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        key := fmt.Sprintf("key_%d", i%100)
        cache.Set(key, i)
    }
}

func BenchmarkLRUCache_Concurrent(b *testing.B) {
    cache := NewLRUCache(1000)
    
    b.RunParallel(func(pb *testing.PB) {
        i := 0
        for pb.Next() {
            key := fmt.Sprintf("key_%d", i%100)
            if i%2 == 0 {
                cache.Set(key, i)
            } else {
                cache.Get(key)
            }
            i++
        }
    })
}

// Expected results:
// Get: <50ns
// Set: <100ns
// Concurrent: <200ns
```

---

## Future Enhancements

### TTL Support

```go
// Future: Add expiration
type lruItem struct {
    key       string
    value     interface{}
    element   *list.Element
    expiresAt time.Time // TTL
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
    // ... existing logic ...
    
    // Check expiration
    if time.Now().After(item.expiresAt) {
        c.Delete(key)
        return nil, false
    }
    
    return item.value, true
}
```

### Cache Warming

```go
// Future: Pre-populate cache
func (sdk *SDK) WarmCache(commonMonsters []string, character CharacterState) error {
    for _, monster := range commonMonsters {
        _, err := sdk.CalculateMatchup(MatchupRequest{
            MonsterName: monster,
            Character:   character,
        })
        if err != nil {
            return err
        }
    }
    return nil
}
```

---

## Alignment with HLDS

### HLDS Requirements Met
✅ Optional caching (can be disabled)  
✅ LRU eviction policy  
✅ Thread-safe for concurrent access  
✅ Performance optimization (not correctness)  
✅ Statistics tracking  
✅ Minimal memory footprint  
✅ 100% test coverage for core operations  

### HLDS Deviations
None. Caching is optional optimization as specified.

---

## Summary

The Cache Layer provides:
- **Optional performance optimization** via LRU caching
- **Thread-safe** concurrent access with RWMutex
- **Efficient eviction** using doubly-linked list
- **Statistics tracking** for performance monitoring
- **Flexible implementation** (LRU or No-Op)
- **Minimal overhead** (<0.1ms per operation)
- **100% test coverage** including thread safety

**Status:** Ready for implementation.
