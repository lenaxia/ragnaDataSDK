package mocks

import (
	"sync"
	"time"
)

// CacheEntry represents a cached value with metadata
type CacheEntry struct {
	Value      interface{}
	ExpiresAt  time.Time
	AccessedAt time.Time
	HitCount   int
}

// MockCache provides an in-memory cache implementation for testing
type MockCache struct {
	mu sync.RWMutex

	// Storage
	data map[string]*CacheEntry

	// Configuration
	defaultTTL time.Duration
	maxSize    int

	// Statistics
	hits      int64
	misses    int64
	sets      int64
	deletes   int64
	evictions int64

	// Behavior controls
	simulateFailure bool
	failureRate     float64 // 0.0 to 1.0
	latency         time.Duration
}

// NewMockCache creates a new mock cache
func NewMockCache(defaultTTL time.Duration, maxSize int) *MockCache {
	return &MockCache{
		data:       make(map[string]*CacheEntry),
		defaultTTL: defaultTTL,
		maxSize:    maxSize,
	}
}

// Get retrieves a value from the cache
func (c *MockCache) Get(key string) (interface{}, bool) {
	c.simulateDelay()

	if c.shouldSimulateFailure() {
		c.mu.Lock()
		c.misses++
		c.mu.Unlock()
		return nil, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.data[key]
	if !exists {
		c.misses++
		return nil, false
	}

	// Check expiration
	if time.Now().After(entry.ExpiresAt) {
		delete(c.data, key)
		c.misses++
		c.evictions++
		return nil, false
	}

	// Update access metadata
	entry.AccessedAt = time.Now()
	entry.HitCount++
	c.hits++

	return entry.Value, true
}

// Set stores a value in the cache
func (c *MockCache) Set(key string, value interface{}, ttl time.Duration) error {
	c.simulateDelay()

	if c.shouldSimulateFailure() {
		return &CacheError{Op: "set", Key: key, Err: "simulated failure"}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.defaultTTL
	}

	// Evict if at max size and key doesn't exist
	if _, exists := c.data[key]; !exists && c.maxSize > 0 && len(c.data) >= c.maxSize {
		c.evictLRU()
	}

	// Calculate expiration time (0 TTL means no expiration)
	expiresAt := time.Now().Add(24 * 365 * 100 * time.Hour) // Far future default
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	c.data[key] = &CacheEntry{
		Value:      value,
		ExpiresAt:  expiresAt,
		AccessedAt: time.Now(),
		HitCount:   0,
	}
	c.sets++

	return nil
}

// Delete removes a value from the cache
func (c *MockCache) Delete(key string) error {
	c.simulateDelay()

	if c.shouldSimulateFailure() {
		return &CacheError{Op: "delete", Key: key, Err: "simulated failure"}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.data[key]; exists {
		delete(c.data, key)
		c.deletes++
	}

	return nil
}

// Clear removes all values from the cache
func (c *MockCache) Clear() error {
	c.simulateDelay()

	if c.shouldSimulateFailure() {
		return &CacheError{Op: "clear", Err: "simulated failure"}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]*CacheEntry)

	return nil
}

// Exists checks if a key exists in the cache
func (c *MockCache) Exists(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return false
	}

	// Check expiration
	if time.Now().After(entry.ExpiresAt) {
		return false
	}

	return true
}

// Size returns the number of items in the cache
func (c *MockCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// Keys returns all keys in the cache
func (c *MockCache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]string, 0, len(c.data))
	now := time.Now()

	for key, entry := range c.data {
		if now.Before(entry.ExpiresAt) {
			keys = append(keys, key)
		}
	}

	return keys
}

// GetStats returns cache statistics
func (c *MockCache) GetStats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	total := c.hits + c.misses
	hitRate := 0.0
	if total > 0 {
		hitRate = float64(c.hits) / float64(total)
	}

	return CacheStats{
		Hits:      c.hits,
		Misses:    c.misses,
		Sets:      c.sets,
		Deletes:   c.deletes,
		Evictions: c.evictions,
		Size:      len(c.data),
		HitRate:   hitRate,
	}
}

// ResetStats resets cache statistics
func (c *MockCache) ResetStats() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.hits = 0
	c.misses = 0
	c.sets = 0
	c.deletes = 0
	c.evictions = 0
}

// SetSimulateFailure enables/disables failure simulation
func (c *MockCache) SetSimulateFailure(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.simulateFailure = enabled
}

// SetFailureRate sets the rate at which operations should fail (0.0 to 1.0)
func (c *MockCache) SetFailureRate(rate float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}
	c.failureRate = rate
}

// SetLatency simulates network/disk latency
func (c *MockCache) SetLatency(latency time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.latency = latency
}

// GetEntry returns the cache entry for a key (for testing)
func (c *MockCache) GetEntry(key string) (*CacheEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, exists := c.data[key]
	return entry, exists
}

// SetDefaultTTL changes the default TTL
func (c *MockCache) SetDefaultTTL(ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.defaultTTL = ttl
}

// SetMaxSize changes the maximum cache size
func (c *MockCache) SetMaxSize(size int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maxSize = size
}

// evictLRU removes the least recently used entry
func (c *MockCache) evictLRU() {
	var oldestKey string
	var oldestTime time.Time
	first := true

	for key, entry := range c.data {
		if first || entry.AccessedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.AccessedAt
			first = false
		}
	}

	if oldestKey != "" {
		delete(c.data, oldestKey)
		c.evictions++
	}
}

// shouldSimulateFailure determines if this operation should fail
func (c *MockCache) shouldSimulateFailure() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.simulateFailure {
		return false
	}

	if c.failureRate == 0 {
		return false
	}

	// Simple random failure based on current nanosecond
	return float64(time.Now().Nanosecond()%100)/100.0 < c.failureRate
}

// simulateDelay adds artificial latency if configured
func (c *MockCache) simulateDelay() {
	c.mu.RLock()
	latency := c.latency
	c.mu.RUnlock()

	if latency > 0 {
		time.Sleep(latency)
	}
}

// CacheStats represents cache performance statistics
type CacheStats struct {
	Hits      int64
	Misses    int64
	Sets      int64
	Deletes   int64
	Evictions int64
	Size      int
	HitRate   float64
}

// CacheError represents a cache operation error
type CacheError struct {
	Op  string
	Key string
	Err string
}

func (e *CacheError) Error() string {
	if e.Key != "" {
		return "cache " + e.Op + " error for key '" + e.Key + "': " + e.Err
	}
	return "cache " + e.Op + " error: " + e.Err
}

// MultiLayerMockCache provides a two-tier cache (L1 = memory, L2 = "disk")
type MultiLayerMockCache struct {
	l1 *MockCache
	l2 *MockCache
	mu sync.RWMutex
}

// NewMultiLayerMockCache creates a two-tier cache
func NewMultiLayerMockCache(l1TTL, l2TTL time.Duration, l1Size, l2Size int) *MultiLayerMockCache {
	return &MultiLayerMockCache{
		l1: NewMockCache(l1TTL, l1Size),
		l2: NewMockCache(l2TTL, l2Size),
	}
}

// Get retrieves from L1, falls back to L2
func (c *MultiLayerMockCache) Get(key string) (interface{}, bool) {
	// Try L1 first
	if value, ok := c.l1.Get(key); ok {
		return value, true
	}

	// Try L2
	if value, ok := c.l2.Get(key); ok {
		// Promote to L1
		_ = c.l1.Set(key, value, 0)
		return value, true
	}

	return nil, false
}

// Set stores in both layers
func (c *MultiLayerMockCache) Set(key string, value interface{}, ttl time.Duration) error {
	// Set in both layers
	if err := c.l1.Set(key, value, ttl); err != nil {
		return err
	}
	return c.l2.Set(key, value, ttl)
}

// Delete removes from both layers
func (c *MultiLayerMockCache) Delete(key string) error {
	_ = c.l1.Delete(key)
	return c.l2.Delete(key)
}

// Clear removes all values from both layers
func (c *MultiLayerMockCache) Clear() error {
	_ = c.l1.Clear()
	return c.l2.Clear()
}

// GetL1Stats returns L1 cache statistics
func (c *MultiLayerMockCache) GetL1Stats() CacheStats {
	return c.l1.GetStats()
}

// GetL2Stats returns L2 cache statistics
func (c *MultiLayerMockCache) GetL2Stats() CacheStats {
	return c.l2.GetStats()
}
