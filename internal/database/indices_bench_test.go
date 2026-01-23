package database

import (
	"fmt"
	"testing"
)

// BenchmarkGetMonsterByID benchmarks O(1) ID lookup
func BenchmarkGetMonsterByID(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetMonsterByID(1002)
	}
}

// BenchmarkGetMonsterByName benchmarks O(1) case-insensitive name lookup
func BenchmarkGetMonsterByName(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetMonsterByName("Poring")
	}
}

// BenchmarkGetMonsterByAegisName benchmarks O(1) AegisName lookup
func BenchmarkGetMonsterByAegisName(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetMonsterByAegisName("PORING")
	}
}

// BenchmarkBuildIndices benchmarks index building for 2675 monsters
func BenchmarkBuildIndices(b *testing.B) {
	// Create database with 2675 monsters (realistic rAthena size)
	monsters := make([]Monster, 2675)
	for i := 0; i < 2675; i++ {
		monsters[i] = Monster{
			ID:        i + 1,
			AegisName: fmt.Sprintf("MOB_%d", i),
			Name:      fmt.Sprintf("Monster %d", i),
			Level:     1,
			HP:        100,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db := NewDatabase("re")
		db.monsters = monsters
		db.buildMonsterIndices()
	}
}

// BenchmarkBuildIndices_Large benchmarks with 5000 monsters
func BenchmarkBuildIndices_Large(b *testing.B) {
	monsters := make([]Monster, 5000)
	for i := 0; i < 5000; i++ {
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

// BenchmarkGetMonsterCount benchmarks count operation
func BenchmarkGetMonsterCount(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetMonsterCount()
	}
}

// BenchmarkGetAllMonsters benchmarks copying all monsters
func BenchmarkGetAllMonsters(b *testing.B) {
	db := setupBenchmarkDB(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		db.GetAllMonsters()
	}
}

// setupBenchmarkDB creates a database with realistic number of monsters
func setupBenchmarkDB(b *testing.B) *Database {
	b.Helper()

	db := NewDatabase("re")

	// Create 2675 test monsters (realistic rAthena size)
	monsters := make([]Monster, 2675)
	for i := 0; i < 2675; i++ {
		monsters[i] = Monster{
			ID:        i + 1,
			AegisName: fmt.Sprintf("MOB_%d", i),
			Name:      fmt.Sprintf("Monster %d", i),
			Level:     (i % 99) + 1,
			HP:        (i + 1) * 100,
		}
	}

	db.monsters = monsters
	err := db.buildMonsterIndices()
	if err != nil {
		b.Fatalf("Failed to build indices: %v", err)
	}

	return db
}
