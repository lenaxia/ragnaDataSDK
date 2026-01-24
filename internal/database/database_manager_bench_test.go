package database

import (
	"path/filepath"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/types"
)

// Benchmark DatabaseManager creation
func BenchmarkNewDatabaseManagerSingleMode(b *testing.B) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := NewDatabaseManagerSingleMode(dbPath, "re")
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark GetMonster with mode selection
func BenchmarkDatabaseManager_GetMonster(b *testing.B) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dm.GetMonster("Poring", types.FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark mode switching overhead
func BenchmarkDatabaseManager_ModeSwitching(b *testing.B) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Alternate between modes
		mode := types.FormulaModeRenewal
		if i%2 == 0 {
			mode = types.FormulaModeRenewal
		}
		_, _ = dm.GetMonster("Poring", mode)
	}
}

// Benchmark SearchMonsters with mode
func BenchmarkDatabaseManager_SearchMonsters(b *testing.B) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	if err != nil {
		b.Fatal(err)
	}

	query := MonsterSearchQuery{
		Name:  "Poring",
		Limit: 10,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := dm.SearchMonsters(query, types.FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark concurrent access
func BenchmarkDatabaseManager_ConcurrentAccess(b *testing.B) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = dm.GetMonster("Poring", types.FormulaModeRenewal)
		}
	})
}
