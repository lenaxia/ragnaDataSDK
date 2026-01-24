package cache

import (
	"sync"
	"testing"
	"time"
)

// US-5.1: Basic Operations Tests
func TestCache_GetSet_Success(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("key1", "value1")
	val, ok := cache.Get("key1")

	if !ok {
		t.Fatal("Expected cache hit, got miss")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}
}

func TestCache_Get_Miss(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	val, ok := cache.Get("nonexistent")

	if ok {
		t.Fatal("Expected cache miss, got hit")
	}
	if val != nil {
		t.Errorf("Expected nil value, got %v", val)
	}
}

func TestCache_SetMultipleValues(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", 123)
	cache.Set("key3", []int{1, 2, 3})

	val1, ok1 := cache.Get("key1")
	val2, ok2 := cache.Get("key2")
	val3, ok3 := cache.Get("key3")

	if !ok1 || !ok2 || !ok3 {
		t.Fatal("Expected all cache hits")
	}
	if val1 != "value1" {
		t.Errorf("Expected value1, got %v", val1)
	}
	if val2 != 123 {
		t.Errorf("Expected 123, got %v", val2)
	}
	slice, ok := val3.([]int)
	if !ok || len(slice) != 3 {
		t.Errorf("Expected []int{1,2,3}, got %v", val3)
	}
}

func TestCache_Update_ExistingKey(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key1", "value2")

	val, ok := cache.Get("key1")
	if !ok {
		t.Fatal("Expected cache hit")
	}
	if val != "value2" {
		t.Errorf("Expected updated value2, got %v", val)
	}

	if cache.Len() != 1 {
		t.Errorf("Expected 1 entry after update, got %d", cache.Len())
	}
}

func TestCache_Clear(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	if cache.Len() != 3 {
		t.Fatalf("Expected 3 entries before clear, got %d", cache.Len())
	}

	cache.Clear()

	if cache.Len() != 0 {
		t.Errorf("Expected 0 entries after clear, got %d", cache.Len())
	}

	val, ok := cache.Get("key1")
	if ok {
		t.Errorf("Expected cache miss after clear, got value: %v", val)
	}
}

func TestCache_Len(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	if cache.Len() != 0 {
		t.Errorf("Expected empty cache, got %d", cache.Len())
	}

	cache.Set("key1", "value1")
	if cache.Len() != 1 {
		t.Errorf("Expected 1 entry, got %d", cache.Len())
	}

	cache.Set("key2", "value2")
	if cache.Len() != 2 {
		t.Errorf("Expected 2 entries, got %d", cache.Len())
	}

	cache.Get("key1")
	if cache.Len() != 2 {
		t.Errorf("Expected 2 entries after get, got %d", cache.Len())
	}
}

// US-5.7: TTL Expiration Tests
func TestCache_TTL_Expiration(t *testing.T) {
	cache := NewLRUCache(10, 50*time.Millisecond)

	cache.Set("key1", "value1")

	val, ok := cache.Get("key1")
	if !ok {
		t.Fatal("Expected cache hit immediately after set")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}

	time.Sleep(100 * time.Millisecond)

	val, ok = cache.Get("key1")
	if ok {
		t.Errorf("Expected cache miss after TTL expiration, got value: %v", val)
	}
	if val != nil {
		t.Errorf("Expected nil value after expiration, got %v", val)
	}
}

func TestCache_SetWithTTL_CustomExpiration(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.SetWithTTL("short", "value1", 50*time.Millisecond)
	cache.SetWithTTL("long", "value2", 200*time.Millisecond)

	time.Sleep(100 * time.Millisecond)

	val1, ok1 := cache.Get("short")
	if ok1 {
		t.Errorf("Expected short-lived entry to expire, got value: %v", val1)
	}

	val2, ok2 := cache.Get("long")
	if !ok2 {
		t.Fatal("Expected long-lived entry to still exist")
	}
	if val2 != "value2" {
		t.Errorf("Expected value2, got %v", val2)
	}
}

func TestCache_TTL_UpdateExtendsExpiration(t *testing.T) {
	cache := NewLRUCache(10, 100*time.Millisecond)

	cache.Set("key1", "value1")
	time.Sleep(60 * time.Millisecond)

	cache.Set("key1", "value2")
	time.Sleep(60 * time.Millisecond)

	val, ok := cache.Get("key1")
	if !ok {
		t.Fatal("Expected entry to still exist after update extended TTL")
	}
	if val != "value2" {
		t.Errorf("Expected value2, got %v", val)
	}
}

func TestCache_TTL_ExpirationRemovesEntry(t *testing.T) {
	cache := NewLRUCache(10, 50*time.Millisecond)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	if cache.Len() != 2 {
		t.Fatalf("Expected 2 entries, got %d", cache.Len())
	}

	time.Sleep(100 * time.Millisecond)

	cache.Get("key1")
	cache.Get("key2")

	if cache.Len() != 0 {
		t.Errorf("Expected 0 entries after expiration, got %d", cache.Len())
	}
}

// US-5.6: LRU Eviction Tests
func TestCache_LRU_EvictOldest(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	if cache.Len() != 3 {
		t.Fatalf("Expected 3 entries, got %d", cache.Len())
	}

	cache.Set("key4", "value4")

	if cache.Len() != 3 {
		t.Errorf("Expected 3 entries after eviction, got %d", cache.Len())
	}

	_, ok1 := cache.Get("key1")
	if ok1 {
		t.Error("Expected key1 to be evicted (oldest)")
	}

	_, ok2 := cache.Get("key2")
	if !ok2 {
		t.Error("Expected key2 to still exist")
	}

	_, ok3 := cache.Get("key3")
	if !ok3 {
		t.Error("Expected key3 to still exist")
	}

	_, ok4 := cache.Get("key4")
	if !ok4 {
		t.Error("Expected key4 to exist (newest)")
	}
}

func TestCache_LRU_AccessUpdatesOrder(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	cache.Get("key1")

	cache.Set("key4", "value4")

	_, ok1 := cache.Get("key1")
	if !ok1 {
		t.Error("Expected key1 to still exist (recently accessed)")
	}

	_, ok2 := cache.Get("key2")
	if ok2 {
		t.Error("Expected key2 to be evicted (least recently used)")
	}

	_, ok3 := cache.Get("key3")
	if !ok3 {
		t.Error("Expected key3 to still exist")
	}

	_, ok4 := cache.Get("key4")
	if !ok4 {
		t.Error("Expected key4 to exist (newest)")
	}
}

func TestCache_LRU_UpdateDoesNotEvict(t *testing.T) {
	cache := NewLRUCache(2, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")

	cache.Set("key1", "updated1")

	if cache.Len() != 2 {
		t.Errorf("Expected 2 entries after update, got %d", cache.Len())
	}

	val1, ok1 := cache.Get("key1")
	if !ok1 {
		t.Fatal("Expected key1 to exist")
	}
	if val1 != "updated1" {
		t.Errorf("Expected updated1, got %v", val1)
	}

	_, ok2 := cache.Get("key2")
	if !ok2 {
		t.Error("Expected key2 to still exist")
	}
}

func TestCache_LRU_MultipleEvictions(t *testing.T) {
	cache := NewLRUCache(3, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")
	cache.Set("key4", "value4")
	cache.Set("key5", "value5")

	if cache.Len() != 3 {
		t.Errorf("Expected 3 entries after multiple evictions, got %d", cache.Len())
	}

	_, ok1 := cache.Get("key1")
	_, ok2 := cache.Get("key2")
	if ok1 || ok2 {
		t.Error("Expected key1 and key2 to be evicted")
	}

	_, ok3 := cache.Get("key3")
	_, ok4 := cache.Get("key4")
	_, ok5 := cache.Get("key5")
	if !ok3 || !ok4 || !ok5 {
		t.Error("Expected key3, key4, key5 to exist")
	}
}

// US-5.9: Thread Safety Tests
func TestCache_Concurrent_Reads(t *testing.T) {
	cache := NewLRUCache(100, 1*time.Minute)

	cache.Set("key1", "value1")
	cache.Set("key2", "value2")
	cache.Set("key3", "value3")

	var wg sync.WaitGroup
	iterations := 1000

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				cache.Get("key1")
				cache.Get("key2")
				cache.Get("key3")
			}
		}()
	}

	wg.Wait()
}

func TestCache_Concurrent_Writes(t *testing.T) {
	cache := NewLRUCache(100, 1*time.Minute)

	var wg sync.WaitGroup
	iterations := 100

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				key := string(rune('a' + (goroutineID*iterations+j)%26))
				cache.Set(key, goroutineID*iterations+j)
			}
		}(i)
	}

	wg.Wait()

	if cache.Len() > 100 {
		t.Errorf("Cache exceeded max size: %d", cache.Len())
	}
}

func TestCache_Concurrent_ReadWrite(t *testing.T) {
	cache := NewLRUCache(50, 1*time.Minute)

	var wg sync.WaitGroup
	stopChan := make(chan struct{})

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-stopChan:
					return
				default:
					cache.Set(string(rune('a'+id%26)), id)
				}
			}
		}(i)
	}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-stopChan:
					return
				default:
					cache.Get(string(rune('a' + id%26)))
				}
			}
		}(i)
	}

	time.Sleep(100 * time.Millisecond)
	close(stopChan)
	wg.Wait()
}

func TestCache_Concurrent_Clear(t *testing.T) {
	cache := NewLRUCache(100, 1*time.Minute)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			cache.Set(string(rune('a'+i%26)), i)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		cache.Clear()
	}()

	wg.Wait()

	if cache.Len() > 100 {
		t.Errorf("Cache size after concurrent operations: %d", cache.Len())
	}
}

// Edge Cases and Error Conditions
func TestCache_ZeroMaxSize(t *testing.T) {
	cache := NewLRUCache(0, 1*time.Minute)

	cache.Set("key1", "value1")

	if cache.Len() != 0 {
		t.Errorf("Expected 0 entries with maxSize=0, got %d", cache.Len())
	}

	_, ok := cache.Get("key1")
	if ok {
		t.Error("Expected cache miss with maxSize=0")
	}
}

func TestCache_NegativeMaxSize(t *testing.T) {
	cache := NewLRUCache(-1, 1*time.Minute)

	cache.Set("key1", "value1")

	if cache.Len() != 0 {
		t.Errorf("Expected 0 entries with negative maxSize, got %d", cache.Len())
	}
}

func TestCache_EmptyKey(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("", "value1")
	val, ok := cache.Get("")

	if !ok {
		t.Error("Expected to retrieve empty key")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %v", val)
	}
}

func TestCache_NilValue(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	cache.Set("key1", nil)
	val, ok := cache.Get("key1")

	if !ok {
		t.Error("Expected cache hit for nil value")
	}
	if val != nil {
		t.Errorf("Expected nil value, got %v", val)
	}
}

func TestCache_LargeValues(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	largeSlice := make([]int, 10000)
	for i := range largeSlice {
		largeSlice[i] = i
	}

	cache.Set("large", largeSlice)
	val, ok := cache.Get("large")

	if !ok {
		t.Fatal("Expected cache hit for large value")
	}

	retrievedSlice, ok := val.([]int)
	if !ok {
		t.Fatal("Expected []int type")
	}
	if len(retrievedSlice) != 10000 {
		t.Errorf("Expected 10000 elements, got %d", len(retrievedSlice))
	}
}

func TestCache_ZeroTTL(t *testing.T) {
	cache := NewLRUCache(10, 0)

	cache.Set("key1", "value1")

	val, ok := cache.Get("key1")
	if ok {
		t.Errorf("Expected immediate expiration with zero TTL, got value: %v", val)
	}
}

func TestCache_NegativeTTL(t *testing.T) {
	cache := NewLRUCache(10, -1*time.Second)

	cache.Set("key1", "value1")

	val, ok := cache.Get("key1")
	if ok {
		t.Errorf("Expected immediate expiration with negative TTL, got value: %v", val)
	}
}

// Complex Scenarios
func TestCache_MixedOperations(t *testing.T) {
	cache := NewLRUCache(5, 1*time.Minute)

	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Set("c", 3)

	cache.Get("a")
	cache.Get("b")

	cache.Set("d", 4)
	cache.Set("e", 5)
	cache.Set("f", 6)

	_, okC := cache.Get("c")
	if okC {
		t.Error("Expected 'c' to be evicted")
	}

	_, okA := cache.Get("a")
	_, okB := cache.Get("b")
	if !okA || !okB {
		t.Error("Expected 'a' and 'b' to still exist (recently accessed)")
	}
}

func TestCache_EvictionWithExpiration(t *testing.T) {
	cache := NewLRUCache(2, 100*time.Millisecond)

	cache.Set("key1", "value1")
	time.Sleep(50 * time.Millisecond)
	cache.Set("key2", "value2")

	cache.Set("key3", "value3")

	_, ok1 := cache.Get("key1")
	if ok1 {
		t.Error("Expected key1 to be evicted (LRU)")
	}

	time.Sleep(100 * time.Millisecond)

	_, ok2 := cache.Get("key2")
	if ok2 {
		t.Error("Expected key2 to be expired")
	}

	_, ok3 := cache.Get("key3")
	if ok3 {
		t.Error("Expected key3 to be expired")
	}
}

func TestCache_RapidEvictions(t *testing.T) {
	cache := NewLRUCache(10, 1*time.Minute)

	for i := 0; i < 1000; i++ {
		cache.Set(string(rune('a'+i%26)), i)
	}

	if cache.Len() != 10 {
		t.Errorf("Expected 10 entries after rapid evictions, got %d", cache.Len())
	}
}

// Performance-related tests
func TestCache_AccessPatternPreservation(t *testing.T) {
	cache := NewLRUCache(5, 1*time.Minute)

	for i := 1; i <= 5; i++ {
		cache.Set(string(rune('a'+i-1)), i)
	}

	cache.Get("c")
	cache.Get("d")
	cache.Get("e")

	cache.Set("f", 6)
	cache.Set("g", 7)
	cache.Set("h", 8)

	keys := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	present := make(map[string]bool)
	for _, k := range keys {
		_, ok := cache.Get(k)
		present[k] = ok
	}

	if present["a"] || present["b"] || present["c"] {
		t.Errorf("Expected 'a', 'b', 'c' to be evicted (oldest). Present: a=%v, b=%v, c=%v", present["a"], present["b"], present["c"])
	}

	if !present["d"] || !present["e"] {
		t.Errorf("Expected 'd', 'e' to exist (recently accessed). Present: d=%v, e=%v", present["d"], present["e"])
	}

	if !present["f"] || !present["g"] || !present["h"] {
		t.Errorf("Expected 'f', 'g', 'h' to exist (newly added). Present: f=%v, g=%v, h=%v", present["f"], present["g"], present["h"])
	}
}
