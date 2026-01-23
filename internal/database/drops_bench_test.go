package database

import (
	"testing"
)

// BenchmarkBuildDropTables measures drop table build performance
func BenchmarkBuildDropTables(b *testing.B) {
	// Setup
	db := NewDatabase("re")
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 512, AegisName: "Apple", Name: "Apple", Type: "Healing"},
		{ID: 4001, AegisName: "Poring_Card", Name: "Poring Card", Type: "Card"},
	}
	_ = db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},
				{Item: "Apple", Rate: 1000},
				{Item: "Poring_Card", Rate: 1, StealProtected: true},
			},
		},
		{
			ID:        1113,
			AegisName: "DROPS",
			Name:      "Drops",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 3000},
				{Item: "Apple", Rate: 5000},
			},
		},
		{
			ID:        1063,
			AegisName: "LUNATIC",
			Name:      "Lunatic",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 1250},
			},
		},
	}
	_ = db.buildMonsterIndices()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = db.buildDropTables()
	}
}

// BenchmarkGetMonstersDropping measures drop lookup performance
func BenchmarkGetMonstersDropping(b *testing.B) {
	// Setup
	db := NewDatabase("re")
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
		{ID: 512, AegisName: "Apple", Name: "Apple", Type: "Healing"},
	}
	_ = db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},
				{Item: "Apple", Rate: 1000},
			},
		},
		{
			ID:        1113,
			AegisName: "DROPS",
			Name:      "Drops",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 3000},
				{Item: "Apple", Rate: 5000},
			},
		},
	}
	_ = db.buildMonsterIndices()
	_ = db.buildDropTables()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = db.GetMonstersDropping("Jellopy")
	}
}

// BenchmarkGetMonstersDropping_CaseInsensitive measures case-insensitive lookup performance
func BenchmarkGetMonstersDropping_CaseInsensitive(b *testing.B) {
	// Setup
	db := NewDatabase("re")
	db.items = []Item{
		{ID: 909, AegisName: "Jellopy", Name: "Jellopy", Type: "Etc"},
	}
	_ = db.buildItemIndices()

	db.monsters = []Monster{
		{
			ID:        1002,
			AegisName: "PORING",
			Name:      "Poring",
			Drops: []Drop{
				{Item: "Jellopy", Rate: 7000},
			},
		},
	}
	_ = db.buildMonsterIndices()
	_ = db.buildDropTables()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = db.GetMonstersDropping("jellopy") // lowercase
	}
}
