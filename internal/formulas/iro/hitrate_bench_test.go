package iro

import "testing"

// BenchmarkCalculateHitRate benchmarks basic hit rate calculation
func BenchmarkCalculateHitRate(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 150
	defenderFLEE := 120

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateBase benchmarks base case (equal stats)
func BenchmarkCalculateHitRateBase(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 100
	defenderFLEE := 100

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateCapped benchmarks cap case (very high HIT)
func BenchmarkCalculateHitRateCapped(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 300
	defenderFLEE := 100

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateFloored benchmarks floor case (very high FLEE)
func BenchmarkCalculateHitRateFloored(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 50
	defenderFLEE := 300

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateZeroStats benchmarks edge case (zero stats)
func BenchmarkCalculateHitRateZeroStats(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 0
	defenderFLEE := 0

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateNegativeStats benchmarks edge case (negative stats)
func BenchmarkCalculateHitRateNegativeStats(b *testing.B) {
	provider := NewProvider()
	attackerHIT := -50
	defenderFLEE := 50

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateLowLevel benchmarks low level scenario
func BenchmarkCalculateHitRateLowLevel(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 30
	defenderFLEE := 25

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateHighLevel benchmarks high level scenario
func BenchmarkCalculateHitRateHighLevel(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 250
	defenderFLEE := 240

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
	}
}

// BenchmarkCalculateHitRateParallel benchmarks concurrent hit rate calculations
func BenchmarkCalculateHitRateParallel(b *testing.B) {
	provider := NewProvider()
	attackerHIT := 150
	defenderFLEE := 120

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = provider.CalculateHitRate(attackerHIT, defenderFLEE)
		}
	})
}

// BenchmarkHitRateVaryingDifferences benchmarks different HIT-FLEE scenarios
func BenchmarkHitRateVaryingDifferences(b *testing.B) {
	provider := NewProvider()
	scenarios := []struct {
		name         string
		attackerHIT  int
		defenderFLEE int
	}{
		{"LargeAdvantage", 200, 100},
		{"SmallAdvantage", 110, 100},
		{"Equal", 100, 100},
		{"SmallDisadvantage", 100, 110},
		{"LargeDisadvantage", 100, 200},
	}

	for _, scenario := range scenarios {
		b.Run(scenario.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = provider.CalculateHitRate(scenario.attackerHIT, scenario.defenderFLEE)
			}
		})
	}
}
