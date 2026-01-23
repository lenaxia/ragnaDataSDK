package iro_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
)

// ============================================================================
// US-2.3: DEF/MDEF Benchmarks
// ============================================================================

func BenchmarkCalculateDEF(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(10, 10, 5)
		}
	})

	b.Run("Mid VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(50, 50, 20)
		}
	})

	b.Run("High VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(99, 100, 50)
		}
	})

	b.Run("Max VIT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateDEF(200, 999, 99)
		}
	})
}

// ============================================================================
// US-2.6: ASPD Benchmarks
// ============================================================================

func BenchmarkCalculateASPD(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(140.0, 20, 15, "Novice")
		}
	})

	b.Run("Mid stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(140.0, 60, 40, "Swordman")
		}
	})

	b.Run("High AGI build", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(145.0, 99, 50, "Assassin")
		}
	})

	b.Run("Max stats", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateASPD(150.0, 999, 999, "TestJob")
		}
	})
}

func BenchmarkCalculateMDEF(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low INT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateMDEF(10, 10, 5)
		}
	})

	b.Run("High INT", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateMDEF(99, 100, 50)
		}
	})
}

// ============================================================================
// US-2.4: HIT/FLEE Benchmarks
// ============================================================================

func BenchmarkCalculateHIT(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(10, 20, 10, 5)
		}
	})

	b.Run("Mid level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(50, 60, 30, 15)
		}
	})

	b.Run("High level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateHIT(99, 99, 50, 25)
		}
	})
}

func BenchmarkCalculateFLEE(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateFLEE(10, 20, 10, 5)
		}
	})

	b.Run("High level", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateFLEE(99, 99, 50, 25)
		}
	})
}

// ============================================================================
// US-2.5: CRIT Benchmarks
// ============================================================================

func BenchmarkCalculateCRIT(b *testing.B) {
	provider := iro.NewProvider()

	b.Run("Low LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(20, 5)
		}
	})

	b.Run("Mid LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(50, 15)
		}
	})

	b.Run("High LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(100, 30)
		}
	})

	b.Run("Max LUK", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			provider.CalculateCRIT(999, 100)
		}
	})
}
