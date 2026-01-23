package iro_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
)

// ============================================================================
// US-2.9: Physical Damage Calculation Benchmarks
// ============================================================================

// BenchmarkCalculatePhysicalDamage_NoModifiers benchmarks basic damage calculation
// with no modifiers (fastest case).
func BenchmarkCalculatePhysicalDamage_NoModifiers(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def)
	}
}

// BenchmarkCalculatePhysicalDamage_SingleModifier benchmarks damage calculation
// with one modifier (e.g., element modifier).
func BenchmarkCalculatePhysicalDamage_SingleModifier(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	elementMod := 1.5

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod)
	}
}

// BenchmarkCalculatePhysicalDamage_TwoModifiers benchmarks damage calculation
// with two modifiers (e.g., element + size).
func BenchmarkCalculatePhysicalDamage_TwoModifiers(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	elementMod := 1.5
	sizeMod := 0.75

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod, sizeMod)
	}
}

// BenchmarkCalculatePhysicalDamage_ThreeModifiers benchmarks damage calculation
// with three modifiers (e.g., element + size + race).
func BenchmarkCalculatePhysicalDamage_ThreeModifiers(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	elementMod := 1.5
	sizeMod := 0.75
	raceMod := 1.2

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod, sizeMod, raceMod)
	}
}

// BenchmarkCalculatePhysicalDamage_ManyModifiers benchmarks damage calculation
// with many modifiers (worst case for modifier loop).
func BenchmarkCalculatePhysicalDamage_ManyModifiers(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	modifiers := []float64{1.5, 0.75, 1.2, 1.1, 0.95, 1.05, 1.0, 0.9}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, modifiers...)
	}
}

// BenchmarkCalculatePhysicalDamage_MinimumDamage benchmarks the minimum damage
// case where ATK < DEF (edge case with clamping).
func BenchmarkCalculatePhysicalDamage_MinimumDamage(b *testing.B) {
	provider := iro.NewProvider()
	atk := 10
	def := 50

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def)
	}
}

// BenchmarkCalculatePhysicalDamage_HighDamage benchmarks high damage numbers
// (realistic end-game scenario).
func BenchmarkCalculatePhysicalDamage_HighDamage(b *testing.B) {
	provider := iro.NewProvider()
	atk := 5000
	def := 200
	elementMod := 2.0
	sizeMod := 1.0
	raceMod := 1.25

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod, sizeMod, raceMod)
	}
}

// BenchmarkCalculatePhysicalDamage_RealWorldScenario benchmarks a typical
// real-world combat scenario (moderate ATK, modifiers).
func BenchmarkCalculatePhysicalDamage_RealWorldScenario(b *testing.B) {
	provider := iro.NewProvider()
	atk := 250
	def := 45
	elementMod := 1.5 // Fire vs Earth
	sizeMod := 0.75   // Sword vs Large
	raceMod := 1.0    // Neutral race
	cardMod := 1.2    // Card bonus

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod, sizeMod, raceMod, cardMod)
	}
}

// BenchmarkCalculatePhysicalDamage_ZeroModifier benchmarks damage with a
// zero modifier (immunity case).
func BenchmarkCalculatePhysicalDamage_ZeroModifier(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	elementMod := 0.0 // Ghost immunity to Neutral

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculatePhysicalDamage(atk, def, elementMod)
	}
}

// BenchmarkCalculatePhysicalDamage_Parallel benchmarks parallel execution
// (tests thread-safety and concurrent performance).
func BenchmarkCalculatePhysicalDamage_Parallel(b *testing.B) {
	provider := iro.NewProvider()
	atk := 100
	def := 20
	elementMod := 1.5
	sizeMod := 0.75

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = provider.CalculatePhysicalDamage(atk, def, elementMod, sizeMod)
		}
	})
}
