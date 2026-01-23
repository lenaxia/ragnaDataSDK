package database

import (
	"fmt"
	"testing"
)

// setupLargeItemBenchmarkDB creates a database with many items for benchmarking
func setupLargeItemBenchmarkDB(b *testing.B) *Database {
	b.Helper()

	db := NewDatabase("re")

	// Create 10,000 test items (simulating real rAthena database)
	items := make([]Item, 10000)
	for i := 0; i < 10000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Item_%d", i),
			Name:      fmt.Sprintf("Item %d", i),
			Type:      "Etc",
			SubType:   "",
		}
	}

	db.items = items

	err := db.buildItemIndices()
	if err != nil {
		b.Fatalf("Failed to build item indices: %v", err)
	}

	return db
}

// Benchmark GetItemByID - should be <100ns
func BenchmarkGetItemByID(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByID(1201)
	}
}

// Benchmark GetItemByAegisName - should be <100ns
func BenchmarkGetItemByAegisName(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByAegisName("Item_100")
	}
}

// Benchmark GetItemByName - should be <100ns
func BenchmarkGetItemByName(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemByName("Item 100")
	}
}

// Benchmark GetItemCount - should be instant
func BenchmarkGetItemCount(b *testing.B) {
	db := setupLargeItemBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetItemCount()
	}
}

// Benchmark building indices - measures index construction time
func BenchmarkBuildItemIndices(b *testing.B) {
	// Create test data once
	items := make([]Item, 10000)
	for i := 0; i < 10000; i++ {
		items[i] = Item{
			ID:        i + 1,
			AegisName: fmt.Sprintf("Item_%d", i),
			Name:      fmt.Sprintf("Item %d", i),
			Type:      "Etc",
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db := NewDatabase("re")
		db.items = items
		db.buildItemIndices()
	}
}
