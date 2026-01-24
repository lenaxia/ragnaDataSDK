# User Story 3.12: Calculator Performance Optimization

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.12  
**Status:** Not Started  
**Priority:** Medium  
**Effort:** 1 day

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Previous Stories:** All US-3.1 through US-3.11

---

## User Story

**As a** performance engineer  
**I want to** ensure matchup analysis is fast  
**So that** the SDK can handle many requests efficiently

---

## Context & Background

The Calculator must perform well enough to support:
- **Interactive applications**: Real-time matchup previews (<100ms response)
- **Batch analysis**: Analyzing hundreds of monsters (<10s total)
- **LLM bot queries**: Low latency for decision-making

### Performance Targets (from Epic)

From EPIC-03-combat-calculator.md:
- **Matchup analysis**: <100µs (0.1ms) per analysis
- **Stat calculation**: <10µs per calculation
- **Damage calculation**: <5µs per calculation
- **Success rate**: <5µs per calculation

### Optimization Priorities

1. **Eliminate allocations** in hot paths
2. **Avoid redundant calculations**
3. **Use efficient data structures**
4. **Profile before optimizing** (measure, don't guess)

---

## Acceptance Criteria

### 1. Create Benchmark Tests

- [ ] Create `internal/calculator/benchmarks_test.go`
- [ ] Benchmark AnalyzeMatchup (complete flow)
- [ ] Benchmark individual functions:
  - CalculatePlayerStats
  - CalculateMonsterStats
  - CalculatePlayerDamage
  - CalculateHitRates
  - CalculateTimeToKill
  - CalculateSurvivalRate
  - CalculateSuccessRate
- [ ] Run with different scenarios (easy, moderate, hard)
- [ ] Measure allocations per operation

### 2. Performance Requirements

- [ ] AnalyzeMatchup: <100µs per call
- [ ] CalculatePlayerStats: <10µs per call
- [ ] CalculateMonsterStats: <5µs per call
- [ ] CalculatePlayerDamage: <5µs per call
- [ ] CalculateHitRates: <1µs per call
- [ ] CalculateSuccessRate: <1µs per call
- [ ] Total allocations: <10 per AnalyzeMatchup

### 3. Profile and Optimize

- [ ] Run CPU profiling: `go test -cpuprofile=cpu.prof -bench=.`
- [ ] Run memory profiling: `go test -memprofile=mem.prof -bench=.`
- [ ] Analyze with pprof: `go tool pprof cpu.prof`
- [ ] Identify hot paths (functions taking most time)
- [ ] Identify allocation sources
- [ ] Optimize identified bottlenecks
- [ ] Re-benchmark to verify improvements

### 4. Common Optimizations

- [ ] Reuse DamageRange structs (avoid allocations)
- [ ] Pre-calculate constants (ASPD base values, etc.)
- [ ] Avoid string operations in hot paths
- [ ] Use value receivers where possible
- [ ] Inline small functions (compiler hints)
- [ ] Avoid interface conversions in loops

### 5. Document Performance

- [ ] Document benchmark results in godoc
- [ ] Add performance requirements to README
- [ ] Note any trade-offs made
- [ ] Suggest future optimizations (if any)

---

## Technical Implementation Guide

### Step 1: Create Benchmark File

**File:** `internal/calculator/benchmarks_test.go`

```go
package calculator_test

import (
	"testing"
	
	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
)

func BenchmarkAnalyzeMatchup_Easy(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}
	
	poring := &database.Monster{
		ID: 1002, Name: "Poring", Level: 1, HP: 50,
		ATK1: 7, ATK2: 10, DEF: 0, MDEF: 5,
		STR: 1, AGI: 1, VIT: 1, INT: 1, DEX: 6, LUK: 30,
		Element: "Water 1", Size: "Medium", Race: "Plant",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.AnalyzeMatchup(charInput, poring)
	}
}

func BenchmarkAnalyzeMatchup_Moderate(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}
	
	orcWarrior := &database.Monster{
		ID: 1023, Name: "Orc Warrior", Level: 44, HP: 1434,
		ATK1: 71, ATK2: 104, DEF: 52, MDEF: 15,
		STR: 58, AGI: 24, VIT: 25, INT: 10, DEX: 36, LUK: 35,
		Element: "Earth 1", Size: "Medium", Race: "Demi-Human",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.AnalyzeMatchup(charInput, orcWarrior)
	}
}

func BenchmarkCalculatePlayerStats(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculatePlayerStats(charInput)
	}
}

func BenchmarkCalculateMonsterStats(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monster := &database.Monster{
		ID: 1002, Name: "Poring", Level: 1, HP: 50,
		ATK1: 7, ATK2: 10, DEF: 0, MDEF: 5,
		STR: 1, AGI: 1, VIT: 1, INT: 1, DEX: 6, LUK: 30,
		Element: "Water 1", Size: "Medium", Race: "Plant",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateMonsterStats(monster)
	}
}

func BenchmarkCalculatePlayerDamage(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		ATK: 100, Element: "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers: make(map[string]float64),
		SizeModifiers: make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		HP: 100, DEF: 10,
		Element: "Neutral", ElementLevel: 1,
		Size: "Medium", Race: "Plant",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculatePlayerDamage(playerStats, monsterStats)
	}
}

func BenchmarkCalculateHitRates(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{
		HIT: 100, FLEE: 80,
	}
	
	monsterStats := &calculator.MonsterStats{
		HIT: 90, FLEE: 70, HP: 100,
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateHitRates(playerStats, monsterStats)
	}
}

func BenchmarkCalculateTimeToKill(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerStats := &calculator.CombatStats{ASPD: 2.5}
	monsterStats := &calculator.MonsterStats{HP: 1000}
	normalDamage := &calculator.DamageRange{Min: 50, Max: 60, Average: 55.0}
	critDamage := &calculator.DamageRange{Min: 70, Max: 84, Average: 77.0}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateTimeToKill(playerStats, monsterStats, normalDamage, critDamage, 0.90, 0.05)
	}
}

func BenchmarkCalculateSurvivalRate(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monsterDamage := &calculator.DamageRange{Min: 50, Max: 70, Average: 60.0}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateSurvivalRate(500, monsterDamage, 0.80, 10.0, 1.5)
	}
}

func BenchmarkCalculateSuccessRate(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	playerDamage := &calculator.DamageRange{Average: 100.0}
	hitRates := &calculator.HitRates{
		PlayerHitRate: 0.80, PlayerFleeRate: 0.50,
	}
	survival := &calculator.SurvivalResult{SurvivalRate: 0.80}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = calc.CalculateSuccessRate(playerDamage, 1000, 2.0, hitRates, survival)
	}
}

// Benchmark batch analysis (multiple monsters)
func BenchmarkBatchAnalysis(b *testing.B) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		MaxHP: 500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{Name: "Bastard Sword", ATK: 50},
		},
	}
	
	monsters := []*database.Monster{
		{ID: 1001, Name: "Scorpion", Level: 24, HP: 400, ATK1: 35, ATK2: 50,
			DEF: 20, MDEF: 10, STR: 20, AGI: 15, VIT: 15, INT: 10, DEX: 20, LUK: 20,
			Element: "Fire 1", Size: "Medium", Race: "Insect"},
		{ID: 1002, Name: "Poring", Level: 1, HP: 50, ATK1: 7, ATK2: 10,
			DEF: 0, MDEF: 5, STR: 1, AGI: 1, VIT: 1, INT: 1, DEX: 6, LUK: 30,
			Element: "Water 1", Size: "Medium", Race: "Plant"},
		{ID: 1023, Name: "Orc Warrior", Level: 44, HP: 1434, ATK1: 71, ATK2: 104,
			DEF: 52, MDEF: 15, STR: 58, AGI: 24, VIT: 25, INT: 10, DEX: 36, LUK: 35,
			Element: "Earth 1", Size: "Medium", Race: "Demi-Human"},
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, monster := range monsters {
			_, _ = calc.AnalyzeMatchup(charInput, monster)
		}
	}
}
```

### Step 2: Run Benchmarks

```bash
# Run all benchmarks
go test -bench=. -benchmem ./internal/calculator

# Run with CPU profiling
go test -bench=BenchmarkAnalyzeMatchup -cpuprofile=cpu.prof ./internal/calculator

# Analyze CPU profile
go tool pprof cpu.prof
# Commands in pprof:
#   top10    - Show top 10 functions by CPU time
#   list FunctionName - Show source code with timing
#   web      - Generate call graph (requires graphviz)

# Run with memory profiling
go test -bench=BenchmarkAnalyzeMatchup -memprofile=mem.prof -memprofilerate=1 ./internal/calculator

# Analyze memory profile
go tool pprof mem.prof
# Commands in pprof:
#   top10    - Show top 10 allocation sources
#   list FunctionName - Show source with allocations
```

### Step 3: Optimization Checklist

- [ ] **Eliminate map allocations**: Pre-allocate modifier maps
- [ ] **Reduce struct copying**: Use pointers where appropriate
- [ ] **Avoid string operations**: Cache parsed element/size values
- [ ] **Inline small functions**: Add `//go:inline` hints (if needed)
- [ ] **Reuse intermediate results**: Cache frequently accessed values
- [ ] **Minimize interface conversions**: Use concrete types in hot paths

### Step 4: Document Results

Add performance results to godoc comments:

```go
// AnalyzeMatchup performs comprehensive combat analysis for a matchup.
//
// Performance: <100µs per matchup analysis (measured with Go 1.21)
// Allocations: ~8-10 allocations per call
//
// For batch analysis of N monsters, expect ~100µs * N total time.
func (c *Calculator) AnalyzeMatchup(...)
```

---

## Test Coverage Requirements

- [ ] Benchmark for AnalyzeMatchup (main function)
- [ ] Benchmarks for each sub-function
- [ ] Benchmark for batch analysis (multiple monsters)
- [ ] Measure allocations per operation
- [ ] Compare before/after optimization
- [ ] Verify optimizations don't break tests

---

## Performance Targets

- AnalyzeMatchup: <100µs (0.1ms)
- Total allocations: <10 per AnalyzeMatchup
- Batch of 100 monsters: <10ms

---

## Definition of Done

- [ ] Benchmark tests created
- [ ] Benchmarks run and pass performance targets
- [ ] CPU and memory profiling completed
- [ ] Hot paths identified
- [ ] Optimizations implemented (if needed)
- [ ] Re-benchmarked to verify improvements
- [ ] Performance documented in godoc
- [ ] No regressions in functionality tests
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Premature Optimization
- ❌ Optimizing without measuring
- ❌ Making code unreadable for micro-optimizations
- ✅ Profile first, optimize hot paths only
- ✅ Keep code readable

### Breaking Functionality
- ❌ Optimizations that change behavior
- ❌ Not running tests after optimization
- ✅ Run all tests after each change
- ✅ Validate results still match

### Over-Optimization
- ❌ Spending days for 1% improvement
- ❌ Trading readability for minimal gains
- ✅ Focus on significant bottlenecks (>10% improvement)
- ✅ Balance performance with maintainability

---

## References

- [Go Performance](https://go.dev/doc/effective_go#performance)
- [Profiling Go Programs](https://go.dev/blog/pprof)
- [Go Benchmark Guide](https://dave.cheney.net/2013/06/30/how-to-write-benchmarks-in-go)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Success Metrics

Benchmark results should show:
```
BenchmarkAnalyzeMatchup_Easy-8        20000    80000 ns/op    8 allocs/op
BenchmarkAnalyzeMatchup_Moderate-8    15000    95000 ns/op    10 allocs/op
BenchmarkCalculatePlayerStats-8      200000     8000 ns/op    2 allocs/op
BenchmarkCalculateMonsterStats-8     500000     3000 ns/op    1 allocs/op
BenchmarkCalculatePlayerDamage-8     500000     4000 ns/op    1 allocs/op
BenchmarkCalculateHitRates-8        2000000      600 ns/op    1 allocs/op
BenchmarkCalculateSuccessRate-8     2000000      500 ns/op    0 allocs/op
```

---

## Next Steps

After completing this story:
1. Epic 03 is complete
2. Move to Epic 04 (Search & Query) or Epic 06 (SDK API Layer)
3. Monitor performance in production
4. Consider additional optimizations based on real usage patterns
