package iro_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
)

// ============================================================================
// US-2.7: Element Modifier Lookup Benchmarks
// ============================================================================

// BenchmarkGetElementModifier_SingleLookup tests performance of a single element lookup
func BenchmarkGetElementModifier_SingleLookup(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.GetElementModifier("Fire", "Earth", 1)
	}
}

// BenchmarkGetElementModifier_ValidCombinations tests various valid combinations
func BenchmarkGetElementModifier_ValidCombinations(b *testing.B) {
	provider := iro.NewProvider()

	combinations := []struct {
		attack  string
		defense string
		level   int
	}{
		{"Fire", "Earth", 1},
		{"Fire", "Water", 2},
		{"Water", "Fire", 3},
		{"Holy", "Undead", 4},
		{"Neutral", "Ghost", 1},
		{"Wind", "Earth", 2},
		{"Poison", "Poison", 1},
		{"Ghost", "Ghost", 3},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, combo := range combinations {
			_ = provider.GetElementModifier(combo.attack, combo.defense, combo.level)
		}
	}
}

// BenchmarkGetElementModifier_UnknownElement tests fallback performance
func BenchmarkGetElementModifier_UnknownElement(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.GetElementModifier("Unknown", "Fire", 1)
	}
}

// BenchmarkGetElementModifier_LevelClamping tests level validation performance
func BenchmarkGetElementModifier_LevelClamping(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.GetElementModifier("Fire", "Earth", 0)  // Clamp to 1
		_ = provider.GetElementModifier("Fire", "Earth", 10) // Clamp to 4
	}
}

// BenchmarkGetElementModifier_AllElements tests all 10x10 combinations
func BenchmarkGetElementModifier_AllElements(b *testing.B) {
	provider := iro.NewProvider()

	elements := []string{
		"Neutral", "Water", "Earth", "Fire", "Wind",
		"Poison", "Holy", "Dark", "Ghost", "Undead",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, attack := range elements {
			for _, defense := range elements {
				_ = provider.GetElementModifier(attack, defense, 1)
			}
		}
	}
}

// BenchmarkGetElementModifier_DifferentLevels tests all 4 levels
func BenchmarkGetElementModifier_DifferentLevels(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for lv := 1; lv <= 4; lv++ {
			_ = provider.GetElementModifier("Fire", "Earth", lv)
		}
	}
}

// BenchmarkGetElementModifier_Parallel tests concurrent lookups
func BenchmarkGetElementModifier_Parallel(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = provider.GetElementModifier("Fire", "Earth", 1)
		}
	})
}

// BenchmarkGetElementModifier_ComplexScenario simulates real combat scenario
func BenchmarkGetElementModifier_ComplexScenario(b *testing.B) {
	provider := iro.NewProvider()

	// Simulate a typical combat scenario with multiple damage calculations
	attacks := []struct {
		attack  string
		defense string
		level   int
	}{
		{"Fire", "Earth", 1},      // Attacker uses fire weapon
		{"Holy", "Undead", 2},     // Priest vs Undead
		{"Neutral", "Neutral", 1}, // Regular physical
		{"Water", "Fire", 3},      // Mage vs fire monster
		{"Wind", "Water", 1},      // Wind skill vs water
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, attack := range attacks {
			_ = provider.GetElementModifier(attack.attack, attack.defense, attack.level)
		}
	}
}

// ============================================================================
// US-2.8: Size Modifier Lookup Benchmarks
// ============================================================================

// BenchmarkGetSizeModifier_SingleLookup tests performance of a single size lookup
func BenchmarkGetSizeModifier_SingleLookup(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.GetSizeModifier("Sword", "Medium")
	}
}

// BenchmarkGetSizeModifier_ValidCombinations tests various valid combinations
func BenchmarkGetSizeModifier_ValidCombinations(b *testing.B) {
	provider := iro.NewProvider()

	combinations := []struct {
		weapon string
		size   string
	}{
		{"Dagger", "Small"},
		{"Sword", "Medium"},
		{"TwoHandSword", "Large"},
		{"Bow", "Small"},
		{"Axe", "Large"},
		{"Staff", "Medium"},
		{"Knuckle", "Large"},
		{"Katar", "Small"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, combo := range combinations {
			_ = provider.GetSizeModifier(combo.weapon, combo.size)
		}
	}
}

// BenchmarkGetSizeModifier_UnknownWeapon tests fallback performance
func BenchmarkGetSizeModifier_UnknownWeapon(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.GetSizeModifier("UnknownWeapon", "Medium")
	}
}

// BenchmarkGetSizeModifier_AllWeapons tests all weapon types
func BenchmarkGetSizeModifier_AllWeapons(b *testing.B) {
	provider := iro.NewProvider()

	weapons := []string{
		"Dagger", "Sword", "TwoHandSword", "Spear", "Bow",
		"Axe", "Mace", "Staff", "Knuckle", "Instrument",
		"Whip", "Book", "Katar",
	}
	sizes := []string{"Small", "Medium", "Large"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, weapon := range weapons {
			for _, size := range sizes {
				_ = provider.GetSizeModifier(weapon, size)
			}
		}
	}
}

// BenchmarkGetSizeModifier_Parallel tests concurrent lookups
func BenchmarkGetSizeModifier_Parallel(b *testing.B) {
	provider := iro.NewProvider()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = provider.GetSizeModifier("Sword", "Medium")
		}
	})
}

// BenchmarkGetSizeModifier_ComplexScenario simulates real combat scenario
func BenchmarkGetSizeModifier_ComplexScenario(b *testing.B) {
	provider := iro.NewProvider()

	// Simulate a typical combat scenario with various weapon/size combinations
	scenarios := []struct {
		weapon string
		size   string
	}{
		{"Dagger", "Small"},       // Assassin vs Poring
		{"Sword", "Medium"},       // Knight vs Orc Warrior
		{"TwoHandSword", "Large"}, // Lord Knight vs MVP
		{"Bow", "Medium"},         // Hunter vs regular mob
		{"Staff", "Large"},        // Wizard vs large monster (no penalty)
		{"Spear", "Large"},        // Crusader vs boss
		{"Axe", "Large"},          // Blacksmith vs large target
		{"Knuckle", "Medium"},     // Monk vs medium mob
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, scenario := range scenarios {
			_ = provider.GetSizeModifier(scenario.weapon, scenario.size)
		}
	}
}
