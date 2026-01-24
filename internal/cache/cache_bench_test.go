package cache

import (
	"fmt"
	"testing"
	"time"
)

// US-5.10: Cache Performance Benchmarks

func BenchmarkCache_Set(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.Set(fmt.Sprintf("key%d", i%1000), i)
	}
}

func BenchmarkCache_Get_Hit(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(fmt.Sprintf("key%d", i%100))
	}
}

func BenchmarkCache_Get_Miss(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(fmt.Sprintf("miss%d", i))
	}
}

func BenchmarkCache_Set_WithEviction(b *testing.B) {
	cache := NewLRUCache(100, 1*time.Minute)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}
}

func BenchmarkCache_Get_WithUpdate(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key%d", i%100)
		if val, ok := cache.Get(key); ok {
			cache.Set(key, val)
		}
	}
}

func BenchmarkCache_SetWithTTL(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.SetWithTTL(fmt.Sprintf("key%d", i%1000), i, 5*time.Minute)
	}
}

func BenchmarkCache_Clear(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		cache := NewLRUCache(1000, 1*time.Minute)
		for j := 0; j < 1000; j++ {
			cache.Set(fmt.Sprintf("key%d", j), j)
		}
		b.StartTimer()

		cache.Clear()
	}
}

func BenchmarkCache_Len(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = cache.Len()
	}
}

func BenchmarkCache_Concurrent_Reads(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			cache.Get(fmt.Sprintf("key%d", i%100))
			i++
		}
	})
}

func BenchmarkCache_Concurrent_Writes(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			cache.Set(fmt.Sprintf("key%d", i%1000), i)
			i++
		}
	})
}

func BenchmarkCache_Concurrent_Mixed(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%2 == 0 {
				cache.Get(fmt.Sprintf("key%d", i%100))
			} else {
				cache.Set(fmt.Sprintf("key%d", i%1000), i)
			}
			i++
		}
	})
}

// Comparison benchmarks to demonstrate speedup

type mockCalculation struct {
	result int
}

func expensiveCalculation(input int) mockCalculation {
	sum := 0
	for i := 0; i < 10000; i++ {
		sum += i * input
	}
	return mockCalculation{result: sum}
}

func BenchmarkCalculation_NoCache(b *testing.B) {
	inputs := []int{1, 2, 3, 4, 5}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = expensiveCalculation(inputs[i%len(inputs)])
	}
}

func BenchmarkCalculation_WithCache(b *testing.B) {
	cache := NewLRUCache(100, 1*time.Minute)
	inputs := []int{1, 2, 3, 4, 5}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("calc:%d", inputs[i%len(inputs)])
		if val, ok := cache.Get(key); ok {
			_ = val.(mockCalculation)
		} else {
			result := expensiveCalculation(inputs[i%len(inputs)])
			cache.Set(key, result)
		}
	}
}

// Memory allocation benchmarks
func BenchmarkCache_Set_Allocations(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.Set(fmt.Sprintf("key%d", i%1000), i)
	}
}

func BenchmarkCache_Get_Allocations(b *testing.B) {
	cache := NewLRUCache(1000, 1*time.Minute)

	for i := 0; i < 100; i++ {
		cache.Set(fmt.Sprintf("key%d", i), i)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cache.Get(fmt.Sprintf("key%d", i%100))
	}
}
