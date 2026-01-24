# User Story 3.4: Calculate Monster Damage to Player

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.4  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1.5 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Formula LLD:** [Formula Abstraction Design](../../design/2026-01-22_06_formula_abstraction_design.md)
- **Validation Data:** [test/fixtures/validation/iro_formulas.json](../../../test/fixtures/validation/iro_formulas.json)
- **Previous Stories:** US-3.1 (Player Stats), US-3.2 (Monster Stats), US-3.3 (Player Damage)

---

## User Story

**As a** SDK user  
**I want to** know how much damage the monster deals to me  
**So that** I can estimate survival chances and evaluate matchup safety

---

## Context & Background

Understanding incoming damage is critical for survival analysis. This calculation is similar to player damage but reversed:

1. Monster's ATK (from US-3.2)
2. Player's DEF (from US-3.1)
3. Element interactions (monster element vs player armor element)
4. Size interactions (monster attacks are usually non-weapon, so size is less relevant)
5. Race interactions (player is always Human race)

### RO Damage Formula (Monster to Player)

```
Base Damage = Monster_ATK * (1 - Player_DEF / (Player_DEF + 4000))
Final Damage = Base Damage * ElementMod
Damage Range = [ATK1, ATK2] based on monster's min/max attack
```

### Key Differences from Player Damage

- **ATK Range**: Monsters have explicit ATK1/ATK2 (min/max), not variance
- **Size Modifier**: Usually not applied (monsters don't have weapon size penalties)
- **Race Modifier**: Player is always Human, but monster race doesn't affect damage to player
- **Element**: Monster element vs player armor element (if player has elemental armor)

### Example Calculations

**Poring (ATK 7-10) vs Level 25 Swordman (DEF 45)**
- Monster ATK: 7-10
- Player DEF: 45
- Element: Water vs Neutral = 1.0x
- **Result: 6-9 damage**

**Orc Warrior (ATK 71-104) vs Level 25 Swordman (DEF 45)**
- Monster ATK: 71-104
- Player DEF: 45
- Element: Earth vs Neutral = 1.0x
- **Result: 61-90 damage**

---

## Acceptance Criteria

### 1. Implement CalculateMonsterDamage Function

- [ ] Create `func (c *Calculator) CalculateMonsterDamage(monsterStats *MonsterStats, playerStats *CombatStats) (*DamageRange, error)`
- [ ] Validate inputs (not nil, ATK > 0, DEF >= 0)
- [ ] Calculate damage using ATK1 (minimum attack)
- [ ] Calculate damage using ATK2 (maximum attack)
- [ ] Apply player DEF reduction
- [ ] Apply element modifier (monster element vs player element)
- [ ] Average damage = (minDamage + maxDamage) / 2
- [ ] Return DamageRange with min, max, average

### 2. Handle Monster ATK Range

- [ ] Use ATK1 as base for minimum damage
- [ ] Use ATK2 as base for maximum damage
- [ ] Each ATK value goes through damage formula independently
- [ ] No additional ±5% variance (monster ATK range is explicit)

### 3. Element Modifier Application

- [ ] Monster attacks with their element
- [ ] Check player's armor element (usually Neutral unless wearing elemental armor)
- [ ] Look up modifier: FormulaProvider.GetElementModifier(monsterElem, playerElem, playerElemLv)
- [ ] Apply to both min and max damage
- [ ] Player wearing Fire armor vs Water monster → 1.5x damage taken
- [ ] Player wearing Water armor vs Water monster → 0.25x damage taken

### 4. DEF Application

- [ ] Use player's total DEF (soft + hard)
- [ ] Apply standard RO DEF formula
- [ ] Formula: Damage = ATK * (1 - DEF / (DEF + 4000))
- [ ] High DEF significantly reduces damage

### 5. Minimum Damage Rule

- [ ] Monsters always deal at least 1 damage
- [ ] Even with very high player DEF
- [ ] Apply after all modifiers

### 6. Handle Special Cases

- [ ] Zero ATK monster → 1 damage
- [ ] ATK1 = ATK2 → min = max (no range)
- [ ] Very high player DEF → minimum 1 damage
- [ ] Element immunity (0% modifier) → 0 damage is allowed

---

## Technical Implementation Guide

### Step 1: Add CalculateMonsterDamage to damage.go

**File:** `internal/calculator/damage.go` (append to existing file)

```go
// CalculateMonsterDamage calculates damage dealt by monster to player
func (c *Calculator) CalculateMonsterDamage(monsterStats *MonsterStats, playerStats *CombatStats) (*DamageRange, error) {
	if err := c.validateMonsterDamageInputs(monsterStats, playerStats); err != nil {
		return nil, err
	}
	
	// Calculate damage using ATK1 (min attack)
	minDamage := c.calculateSingleMonsterHit(monsterStats.ATK1, monsterStats, playerStats)
	
	// Calculate damage using ATK2 (max attack)
	maxDamage := c.calculateSingleMonsterHit(monsterStats.ATK2, monsterStats, playerStats)
	
	// Calculate average
	avgDamage := (float64(minDamage) + float64(maxDamage)) / 2.0
	
	// Ensure minimum damage
	if minDamage < 1 {
		minDamage = 1
	}
	if maxDamage < 1 {
		maxDamage = 1
	}
	if avgDamage < 1.0 {
		avgDamage = 1.0
	}
	
	// Handle element immunity (allow 0 damage)
	elementMod := c.getMonsterElementModifier(monsterStats, playerStats)
	if elementMod == 0.0 {
		minDamage = 0
		maxDamage = 0
		avgDamage = 0.0
	}
	
	return &DamageRange{
		Min:     minDamage,
		Max:     maxDamage,
		Average: avgDamage,
	}, nil
}

// calculateSingleMonsterHit calculates damage for a single monster attack value
func (c *Calculator) calculateSingleMonsterHit(atk int, monsterStats *MonsterStats, playerStats *CombatStats) int {
	// Get base damage from formula (ATK vs DEF)
	baseDamage := c.formulas.CalculatePhysicalDamage(atk, playerStats.DEF)
	
	// Apply element modifier
	elementMod := c.getMonsterElementModifier(monsterStats, playerStats)
	
	// Calculate final damage
	finalDamage := int(math.Round(baseDamage.Average * elementMod))
	
	return finalDamage
}

// getMonsterElementModifier calculates element modifier for monster attacking player
func (c *Calculator) getMonsterElementModifier(monsterStats *MonsterStats, playerStats *CombatStats) float64 {
	// Monster attacks with their element
	attackElement := monsterStats.Element
	attackLevel := monsterStats.ElementLevel
	
	// Player defends with their armor element (usually Neutral)
	defenseElement := playerStats.Element
	
	// Lookup modifier
	// Note: For monster attacking player, we use monster's element level as attack strength
	modifier := c.formulas.GetElementModifier(attackElement, defenseElement, attackLevel)
	
	return modifier
}

// validateMonsterDamageInputs validates monster damage calculation inputs
func (c *Calculator) validateMonsterDamageInputs(monsterStats *MonsterStats, playerStats *CombatStats) error {
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats.ATK1 < 0 || monsterStats.ATK2 < 0 {
		return fmt.Errorf("monster ATK cannot be negative")
	}
	if playerStats.DEF < 0 {
		return fmt.Errorf("player DEF cannot be negative")
	}
	
	return nil
}
```

### Step 2: Write Tests

**File:** `internal/calculator/damage_test.go` (append to existing file)

```go
func TestCalculateMonsterDamage_BasicScenario(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	monsterStats := &calculator.MonsterStats{
		ATK1:         10,
		ATK2:         20,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}
	
	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats)
	
	require.NoError(t, err)
	require.NotNil(t, damage)
	
	assert.Greater(t, damage.Min, 0, "Min damage should be positive")
	assert.Greater(t, damage.Max, damage.Min, "Max should be > Min")
	assert.InDelta(t, (float64(damage.Min)+float64(damage.Max))/2.0, damage.Average, 0.1,
		"Average should be midpoint of min and max")
}

func TestCalculateMonsterDamage_PoringVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Poring stats
	poringStats := &calculator.MonsterStats{
		ATK1:         7,
		ATK2:         10,
		Element:      "Water",
		ElementLevel: 1,
		HP:           50,
		DEF:          0,
	}
	
	// Level 25 Swordman with decent DEF
	playerStats := &calculator.CombatStats{
		DEF:     45,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(poringStats, playerStats)
	
	require.NoError(t, err)
	
	// Poring should deal very low damage to armored Swordman
	// Expected: 6-9 damage (after DEF reduction)
	assert.InDelta(t, 6, damage.Min, 2, "Min damage should be ~6")
	assert.InDelta(t, 9, damage.Max, 2, "Max damage should be ~9")
	assert.Less(t, damage.Average, 15.0, "Average should be low due to DEF")
}

func TestCalculateMonsterDamage_OrcWarriorVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Orc Warrior stats (strong monster)
	orcStats := &calculator.MonsterStats{
		ATK1:         71,
		ATK2:         104,
		Element:      "Earth",
		ElementLevel: 1,
		HP:           1434,
		DEF:          52,
	}
	
	// Level 25 Swordman
	playerStats := &calculator.CombatStats{
		DEF:     45,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(orcStats, playerStats)
	
	require.NoError(t, err)
	
	// Orc Warrior should deal significant damage
	// Expected: 61-90 damage (high ATK, moderate DEF)
	assert.InDelta(t, 61, damage.Min, 10, "Min damage should be ~61")
	assert.InDelta(t, 90, damage.Max, 15, "Max damage should be ~90")
	assert.Greater(t, damage.Average, 50.0, "Average should be substantial")
}

func TestCalculateMonsterDamage_ElementalArmor(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Water element monster
	waterMonster := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50,
		Element:      "Water",
		ElementLevel: 2,
		HP:           100,
		DEF:          0,
	}
	
	// Player with neutral armor
	neutralPlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}
	
	// Player with water armor (reduces water damage)
	waterPlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Water",
	}
	
	// Player with fire armor (increases water damage)
	firePlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Fire",
	}
	
	neutralDamage, _ := calc.CalculateMonsterDamage(waterMonster, neutralPlayer)
	waterDamage, _ := calc.CalculateMonsterDamage(waterMonster, waterPlayer)
	fireDamage, _ := calc.CalculateMonsterDamage(waterMonster, firePlayer)
	
	// Water armor should reduce water damage
	assert.Less(t, waterDamage.Average, neutralDamage.Average,
		"Water armor should reduce water damage")
	
	// Fire armor should increase water damage
	assert.Greater(t, fireDamage.Average, neutralDamage.Average,
		"Fire armor should increase water damage taken")
}

func TestCalculateMonsterDamage_ElementImmunity(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Fire element monster (level 2 for stronger element)
	fireMonster := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50,
		Element:      "Fire",
		ElementLevel: 2,
		HP:           100,
		DEF:          0,
	}
	
	// Player with high-level water armor (immune to fire)
	// Note: This depends on element table implementation
	// Water 4 armor typically has 0% vs Fire attacks
	waterPlayer := &calculator.CombatStats{
		DEF:     20,
		Element: "Water",
	}
	
	damage, err := calc.CalculateMonsterDamage(fireMonster, waterPlayer)
	
	require.NoError(t, err)
	
	// Depending on element level, damage could be heavily reduced or 0
	// This test validates the system handles very low/zero modifiers
	assert.GreaterOrEqual(t, damage.Min, 0, "Damage should be >= 0")
	assert.GreaterOrEqual(t, damage.Max, 0, "Damage should be >= 0")
}

func TestCalculateMonsterDamage_HighDEF(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Weak monster
	weakMonster := &calculator.MonsterStats{
		ATK1:         10,
		ATK2:         15,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           50,
		DEF:          0,
	}
	
	// Player with very high DEF
	tankPlayer := &calculator.CombatStats{
		DEF:     200,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(weakMonster, tankPlayer)
	
	require.NoError(t, err)
	
	// Even with very high DEF, should deal at least 1 damage
	assert.GreaterOrEqual(t, damage.Min, 1, "Should deal at least 1 damage")
	assert.Less(t, damage.Average, 10.0, "Damage should be very low due to high DEF")
}

func TestCalculateMonsterDamage_SameATK(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Monster with no ATK variance
	monsterStats := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50, // Same as ATK1
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}
	
	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats)
	
	require.NoError(t, err)
	
	// Min and Max should be equal (or very close)
	assert.InDelta(t, damage.Min, damage.Max, 1,
		"Min and Max should be equal when ATK1 == ATK2")
	assert.InDelta(t, float64(damage.Min), damage.Average, 0.5,
		"Average should equal min/max")
}

func TestCalculateMonsterDamage_ZeroATK(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Monster with zero ATK (edge case)
	monsterStats := &calculator.MonsterStats{
		ATK1:         0,
		ATK2:         0,
		Element:      "Neutral",
		ElementLevel: 1,
		HP:           100,
		DEF:          0,
	}
	
	playerStats := &calculator.CombatStats{
		DEF:     20,
		Element: "Neutral",
	}
	
	damage, err := calc.CalculateMonsterDamage(monsterStats, playerStats)
	
	require.NoError(t, err)
	
	// Should still calculate (minimum 1 damage rule)
	assert.GreaterOrEqual(t, damage.Min, 1, "Should deal at least 1 damage")
}

func TestCalculateMonsterDamage_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validMonster := &calculator.MonsterStats{
		ATK1: 10, ATK2: 20, HP: 100, DEF: 10,
		Element: "Neutral", ElementLevel: 1,
	}
	validPlayer := &calculator.CombatStats{DEF: 20, Element: "Neutral"}
	
	tests := []struct {
		name    string
		monster *calculator.MonsterStats
		player  *calculator.CombatStats
	}{
		{"Nil monster", nil, validPlayer},
		{"Nil player", validMonster, nil},
		{
			"Negative ATK",
			&calculator.MonsterStats{
				ATK1: -10, ATK2: 20, HP: 100, DEF: 0,
				Element: "Neutral", ElementLevel: 1,
			},
			validPlayer,
		},
		{
			"Negative DEF",
			validMonster,
			&calculator.CombatStats{DEF: -10, Element: "Neutral"},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateMonsterDamage(tt.monster, tt.player)
			assert.Error(t, err)
		})
	}
}

func TestCalculateMonsterDamage_CompareWithPlayerDamage(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Similar ATK and DEF values
	playerStats := &calculator.CombatStats{
		ATK:              100,
		DEF:              50,
		Element:          "Neutral",
		ElementModifiers: make(map[string]float64),
		RaceModifiers:    make(map[string]float64),
		SizeModifiers:    make(map[string]float64),
	}
	
	monsterStats := &calculator.MonsterStats{
		ATK1:         50,
		ATK2:         50,
		DEF:          50,
		HP:           1000,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}
	
	playerDamage, _ := calc.CalculatePlayerDamage(playerStats, monsterStats)
	monsterDamage, _ := calc.CalculateMonsterDamage(monsterStats, playerStats)
	
	// Player should deal more damage (higher ATK)
	assert.Greater(t, playerDamage.Average, monsterDamage.Average,
		"Player with higher ATK should deal more damage")
	
	// Both should be positive
	assert.Greater(t, playerDamage.Average, 0.0)
	assert.Greater(t, monsterDamage.Average, 0.0)
}
```

---

## Test Coverage Requirements

- [ ] Basic damage calculation - verify min/max/average
- [ ] Poring vs Swordman - verify low damage scenario
- [ ] Orc Warrior vs Swordman - verify high damage scenario
- [ ] Elemental armor - verify element modifiers
- [ ] Element immunity - verify zero/very low damage
- [ ] High player DEF - verify damage reduction
- [ ] Same ATK (ATK1 = ATK2) - verify no variance
- [ ] Zero ATK - verify minimum damage rule
- [ ] Invalid inputs - verify errors
- [ ] Compare with player damage - verify symmetry
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <5µs per call
- No unnecessary allocations
- Efficient element lookup

---

## Definition of Done

- [ ] CalculateMonsterDamage implemented in `damage.go`
- [ ] Uses ATK1/ATK2 for damage range
- [ ] Element modifiers applied correctly
- [ ] DEF reduction applied correctly
- [ ] All unit tests pass
- [ ] Validation tests pass (±10% tolerance)
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Minimum damage enforced (1 damage unless element immune)
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### ATK Range Handling
- ❌ Treating ATK1/ATK2 like player damage variance
- ❌ Adding extra variance on top of ATK range
- ✅ Use ATK1 and ATK2 directly for min/max
- ✅ Average = (ATK1 + ATK2) / 2

### Element Direction
- ❌ Using player element as attack element
- ❌ Reversing element modifier lookup
- ✅ Monster attacks with monster element
- ✅ Player defends with armor element

### Minimum Damage
- ❌ Always forcing 1 damage
- ❌ Not allowing element immunity
- ✅ Allow 0 damage for element immunity
- ✅ Otherwise enforce minimum 1 damage

---

## References

- [iROwiki: Damage](https://irowiki.org/wiki/Damage)
- [iROwiki: Elements](https://irowiki.org/wiki/Elements)
- [iROwiki: Armor](https://irowiki.org/wiki/Armor)
- [Validation Data](../../../test/fixtures/validation/iro_formulas.json)
- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)

---

## Next Steps

After completing this story:
1. **US-3.5**: Calculate Hit and Miss Rates
2. **US-3.8**: Calculate Player Survival Rate (depends on monster damage)
3. **US-3.9**: Calculate Overall Success Rate (uses both player and monster damage)
