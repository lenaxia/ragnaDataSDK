# User Story 3.10: Analyze Complete Matchup

**Epic:** Epic 3 - Combat Calculator Engine  
**Story ID:** US-3.10  
**Status:** Not Started  
**Priority:** Critical  
**Effort:** 1.5 days

## Related Documents

- **Epic:** [EPIC-03-combat-calculator.md](../EPIC-03-combat-calculator.md)
- **LLD:** [Combat Calculator Domain](../../design/2026-01-22_09_lld_combat_calculator.md)
- **Previous Stories:** All US-3.1 through US-3.9

---

## User Story

**As a** SDK user  
**I want to** get comprehensive matchup analysis with one function call  
**So that** I have all information needed to make hunting decisions

---

## Context & Background

This is the main entry point for the Calculator domain. It orchestrates all the individual calculations from US-3.1 through US-3.9 and returns a complete `MatchupResult`.

The function should:
1. Accept minimal inputs (character data + monster data)
2. Perform all calculations in the correct order
3. Handle dependencies between calculations
4. Return a comprehensive result
5. Be the primary interface used by the SDK API layer

### Calculation Flow

```
Input: CharacterInput + Monster

Step 1: Calculate player stats (US-3.1)
  → CombatStats

Step 2: Calculate monster stats (US-3.2)
  → MonsterStats

Step 3: Calculate damages (US-3.3, US-3.4)
  → PlayerDamage, MonsterDamage, CritDamage

Step 4: Calculate rates (US-3.5, US-3.6)
  → HitRates, CritRate

Step 5: Calculate time-to-kill (US-3.7)
  → TimeToKillResult

Step 6: Calculate survival (US-3.8)
  → SurvivalResult

Step 7: Calculate success rate (US-3.9)
  → SuccessRate

Step 8: Package results
  → MatchupResult

Output: Complete MatchupResult
```

---

## Acceptance Criteria

### 1. Implement AnalyzeMatchup Function

- [ ] Create `func (c *Calculator) AnalyzeMatchup(char CharacterInput, monster *database.Monster) (*MatchupResult, error)`
- [ ] Orchestrate all calculation steps in correct order
- [ ] Pass results between steps as needed
- [ ] Handle errors at each step
- [ ] Return complete MatchupResult
- [ ] Add timestamp to result

### 2. MatchupResult Type (Already Defined in US-3.1)

Verify the type includes all necessary fields:

```go
type MatchupResult struct {
    // Damage
    PlayerDamage   DamageRange
    PlayerCritDamage DamageRange
    MonsterDamage  DamageRange
    
    // Rates
    PlayerHitRate  float64
    PlayerFleeRate float64
    PlayerCritRate float64
    MonsterHitRate float64
    MonsterFleeRate float64
    
    // Analysis
    TimeToKill     float64
    HitsToKill     int
    ActualHits     float64
    
    SurvivalRate   float64
    TimeUntilDeath float64
    HitsToTakeDeath int
    
    SuccessRate    float64
    
    // Stats (for reference)
    PlayerStats  CombatStats
    MonsterStats MonsterStats
    
    // Metadata
    MonsterName  string
    MonsterID    int
    Timestamp    time.Time
}
```

### 3. Input Validation

- [ ] Validate CharacterInput (defer to CalculatePlayerStats)
- [ ] Validate monster is not nil
- [ ] Return descriptive errors for invalid inputs

### 4. Error Handling

- [ ] Wrap errors with context at each step
- [ ] If any calculation fails, return error immediately
- [ ] Do not return partial results on error
- [ ] Errors should indicate which step failed

### 5. Calculation Order

- [ ] Player stats must be calculated first
- [ ] Monster stats must be calculated first
- [ ] Damages depend on both stat calculations
- [ ] Hit rates depend on both stat calculations
- [ ] TTK depends on damage, hit rate, crit rate, ASPD
- [ ] Survival depends on monster damage, hit rates, TTK
- [ ] Success rate depends on all previous calculations

### 6. Monster ASPD Handling

- [ ] Use DefaultMonsterASPD from US-3.8
- [ ] Document assumption in godoc
- [ ] Future: Could accept optional ASPD parameter

---

## Technical Implementation Guide

### Step 1: Implement AnalyzeMatchup

**File:** `internal/calculator/matchup.go` (append to existing file)

```go
// AnalyzeMatchup performs comprehensive combat analysis for a matchup
func (c *Calculator) AnalyzeMatchup(
	charInput CharacterInput,
	monster *database.Monster,
) (*MatchupResult, error) {
	// Validate inputs
	if monster == nil {
		return nil, fmt.Errorf("monster cannot be nil")
	}
	
	// Step 1: Calculate player combat stats
	playerStats, err := c.CalculatePlayerStats(charInput)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player stats: %w", err)
	}
	
	// Step 2: Calculate monster combat stats
	monsterStats, err := c.CalculateMonsterStats(monster)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate monster stats: %w", err)
	}
	
	// Step 3: Calculate player damage to monster (normal)
	playerDamage, err := c.CalculatePlayerDamage(playerStats, monsterStats)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player damage: %w", err)
	}
	
	// Step 3b: Calculate player critical damage
	playerCritDamage, err := c.CalculatePlayerCriticalDamage(playerStats, monsterStats)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player critical damage: %w", err)
	}
	
	// Step 4: Calculate monster damage to player
	monsterDamage, err := c.CalculateMonsterDamage(monsterStats, playerStats)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate monster damage: %w", err)
	}
	
	// Step 5: Calculate hit rates
	hitRates, err := c.CalculateHitRates(playerStats, monsterStats)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate hit rates: %w", err)
	}
	
	// Step 6: Calculate critical hit rate
	critRate, err := c.CalculateCritRate(playerStats, monsterStats)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate crit rate: %w", err)
	}
	
	// Step 7: Calculate time-to-kill
	ttk, err := c.CalculateTimeToKill(
		playerStats,
		monsterStats,
		playerDamage,
		playerCritDamage,
		hitRates.PlayerHitRate,
		critRate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate time-to-kill: %w", err)
	}
	
	// Step 8: Calculate survival rate
	survival, err := c.CalculateSurvivalRate(
		charInput.GetHP(), // Assume CharacterInput has HP field or method
		monsterDamage,
		hitRates.MonsterHitRate,
		ttk.TimeToKill,
		DefaultMonsterASPD,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate survival rate: %w", err)
	}
	
	// Step 9: Calculate success rate
	successRate, err := c.CalculateSuccessRate(
		playerDamage,
		monsterStats.HP,
		playerStats.ASPD,
		hitRates,
		survival,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate success rate: %w", err)
	}
	
	// Package results
	result := &MatchupResult{
		// Damage
		PlayerDamage:     *playerDamage,
		PlayerCritDamage: *playerCritDamage,
		MonsterDamage:    *monsterDamage,
		
		// Rates
		PlayerHitRate:   hitRates.PlayerHitRate,
		PlayerFleeRate:  hitRates.PlayerFleeRate,
		PlayerCritRate:  critRate,
		MonsterHitRate:  hitRates.MonsterHitRate,
		MonsterFleeRate: hitRates.MonsterFleeRate,
		
		// Time-to-kill
		TimeToKill:      ttk.TimeToKill,
		HitsToKill:      ttk.HitsNeeded,
		ActualHits:      ttk.ActualHits,
		EffectiveDamage: ttk.EffectiveDamage,
		
		// Survival
		SurvivalRate:      survival.SurvivalRate,
		TimeUntilDeath:    survival.TimeUntilDeath,
		HitsToTakeDeath:   survival.HitsPlayerCanTake,
		ExpectedHitsTaken: survival.ExpectedHitsTaken,
		
		// Success rate
		SuccessRate: successRate,
		
		// Stats (for reference)
		PlayerStats:  *playerStats,
		MonsterStats: *monsterStats,
		
		// Metadata
		MonsterName: monster.Name,
		MonsterID:   monster.ID,
		Timestamp:   time.Now(),
	}
	
	return result, nil
}
```

### Step 2: Update CharacterInput to Include HP

**File:** `internal/calculator/types.go` (update CharacterInput)

```go
type CharacterInput struct {
	BaseLevel int
	JobLevel  int
	JobClass  string
	
	STR int
	AGI int
	VIT int
	INT int
	DEX int
	LUK int
	
	MaxHP int  // Add HP field
	
	Equipment EquipmentSet
}

// GetHP returns the player's maximum HP
func (ci *CharacterInput) GetHP() int {
	return ci.MaxHP
}
```

### Step 3: Update MatchupResult Type

**File:** `internal/calculator/types.go` (update MatchupResult if needed)

```go
type MatchupResult struct {
	// Damage
	PlayerDamage     DamageRange
	PlayerCritDamage DamageRange
	MonsterDamage    DamageRange
	
	// Rates
	PlayerHitRate   float64
	PlayerFleeRate  float64
	PlayerCritRate  float64
	MonsterHitRate  float64
	MonsterFleeRate float64
	
	// Time-to-kill analysis
	TimeToKill      float64
	HitsToKill      int
	ActualHits      float64
	EffectiveDamage float64
	
	// Survival analysis
	SurvivalRate      float64
	TimeUntilDeath    float64
	HitsToTakeDeath   int
	ExpectedHitsTaken float64
	
	// Overall assessment
	SuccessRate float64
	
	// Stats (for reference)
	PlayerStats  CombatStats
	MonsterStats MonsterStats
	
	// Metadata
	MonsterName string
	MonsterID   int
	Timestamp   time.Time
}
```

### Step 4: Write Tests

**File:** `internal/calculator/matchup_test.go` (append to existing file)

```go
func TestAnalyzeMatchup_PoringVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman
	charInput := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		MaxHP:     500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name: "Bastard Sword",
				ATK:  50,
			},
		},
	}
	
	// Poring
	poring := &database.Monster{
		ID:      1002,
		Name:    "Poring",
		Level:   1,
		HP:      50,
		ATK1:    7,
		ATK2:    10,
		DEF:     0,
		MDEF:    5,
		STR:     1,
		AGI:     1,
		VIT:     1,
		INT:     1,
		DEX:     6,
		LUK:     30,
		Element: "Water 1",
		Size:    "Medium",
		Race:    "Plant",
	}
	
	result, err := calc.AnalyzeMatchup(charInput, poring)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// Verify metadata
	assert.Equal(t, "Poring", result.MonsterName)
	assert.Equal(t, 1002, result.MonsterID)
	assert.False(t, result.Timestamp.IsZero())
	
	// Verify damage (should one-shot)
	assert.Greater(t, result.PlayerDamage.Average, 50.0, "Should deal enough to one-shot")
	assert.Less(t, result.MonsterDamage.Average, 10.0, "Poring deals low damage")
	
	// Verify rates
	assert.Greater(t, result.PlayerHitRate, 0.90, "Should have high hit rate")
	assert.Greater(t, result.PlayerFleeRate, 0.75, "Should easily dodge Poring")
	assert.GreaterOrEqual(t, result.PlayerCritRate, 0.01, "Should have at least 1% crit")
	
	// Verify time-to-kill
	assert.Equal(t, 1, result.HitsToKill, "Should need 1 hit")
	assert.Less(t, result.TimeToKill, 1.0, "Should kill in under 1 second")
	
	// Verify survival
	assert.Greater(t, result.SurvivalRate, 0.95, "Should have very high survival rate")
	assert.Greater(t, result.HitsToTakeDeath, 50, "Can take many hits")
	
	// Verify success rate
	assert.Greater(t, result.SuccessRate, 0.90, "Should be very easy matchup")
	
	t.Logf("Poring matchup: %.0f%% success, %.1fs TTK, %.0f%% survival",
		result.SuccessRate*100, result.TimeToKill, result.SurvivalRate*100)
}

func TestAnalyzeMatchup_OrcWarriorVsSwordman(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Level 25 Swordman
	charInput := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		MaxHP:     500,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name: "Bastard Sword",
				ATK:  50,
			},
		},
	}
	
	// Orc Warrior
	orcWarrior := &database.Monster{
		ID:      1023,
		Name:    "Orc Warrior",
		Level:   44,
		HP:      1434,
		ATK1:    71,
		ATK2:    104,
		DEF:     52,
		MDEF:    15,
		STR:     58,
		AGI:     24,
		VIT:     25,
		INT:     10,
		DEX:     36,
		LUK:     35,
		Element: "Earth 1",
		Size:    "Medium",
		Race:    "Demi-Human",
	}
	
	result, err := calc.AnalyzeMatchup(charInput, orcWarrior)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// Verify metadata
	assert.Equal(t, "Orc Warrior", result.MonsterName)
	assert.Equal(t, 1023, result.MonsterID)
	
	// Verify damage
	assert.Greater(t, result.PlayerDamage.Average, 50.0, "Should deal damage despite DEF")
	assert.Less(t, result.PlayerDamage.Average, 100.0, "But reduced by high DEF")
	assert.Greater(t, result.MonsterDamage.Average, 60.0, "Orc deals significant damage")
	
	// Verify rates
	assert.Less(t, result.PlayerHitRate, 0.85, "Should have reduced hit rate")
	assert.Less(t, result.PlayerFleeRate, 0.25, "Should have low flee rate")
	
	// Verify time-to-kill
	assert.Greater(t, result.HitsToKill, 20, "Should need many hits")
	assert.Greater(t, result.TimeToKill, 10.0, "Should take over 10 seconds")
	assert.Less(t, result.TimeToKill, 20.0, "Should not take forever")
	
	// Verify survival
	assert.Less(t, result.SurvivalRate, 0.50, "Should have low survival rate")
	assert.Less(t, result.HitsToTakeDeath, 10, "Can only take a few hits")
	
	// Verify success rate
	assert.Less(t, result.SuccessRate, 0.50, "Should be challenging matchup")
	assert.Greater(t, result.SuccessRate, 0.20, "But not impossible")
	
	t.Logf("Orc Warrior matchup: %.0f%% success, %.1fs TTK, %.0f%% survival",
		result.SuccessRate*100, result.TimeToKill, result.SurvivalRate*100)
}

func TestAnalyzeMatchup_WithEquipment(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Character with full equipment
	charInput := calculator.CharacterInput{
		BaseLevel: 30,
		JobLevel:  20,
		JobClass:  "Swordman",
		STR:       40,
		AGI:       25,
		VIT:       35,
		INT:       10,
		DEX:       20,
		LUK:       15,
		MaxHP:     600,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name:       "Fire Sword",
				ATK:        60,
				Element:    "Fire",
				Refinement: 4,
			},
			Armor: &calculator.Item{
				Name: "Chain Mail",
				DEF:  30,
			},
			Helm: &calculator.Item{
				Name: "Circlet",
				DEF:  10,
			},
		},
	}
	
	monster := &database.Monster{
		ID:      1001,
		Name:    "Scorpion",
		Level:   24,
		HP:      400,
		ATK1:    35,
		ATK2:    50,
		DEF:     20,
		MDEF:    10,
		STR:     20,
		AGI:     15,
		VIT:     15,
		INT:     10,
		DEX:     20,
		LUK:     20,
		Element: "Fire 1",
		Size:    "Medium",
		Race:    "Insect",
	}
	
	result, err := calc.AnalyzeMatchup(charInput, monster)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// With equipment, stats should be higher
	assert.Greater(t, result.PlayerStats.ATK, 100, "Equipment should boost ATK")
	assert.Greater(t, result.PlayerStats.DEF, 50, "Armor should boost DEF")
	
	// Should be favorable matchup with equipment
	assert.Greater(t, result.SuccessRate, 0.70, "Equipment should make matchup easier")
}

func TestAnalyzeMatchup_InvalidInputs(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	validInput := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		MaxHP:     500,
	}
	
	tests := []struct {
		name    string
		input   calculator.CharacterInput
		monster *database.Monster
	}{
		{
			name:    "Nil monster",
			input:   validInput,
			monster: nil,
		},
		{
			name: "Invalid character",
			input: calculator.CharacterInput{
				BaseLevel: 0, // Invalid
				JobClass:  "Swordman",
				MaxHP:     500,
			},
			monster: &database.Monster{
				ID: 1, Name: "Test", Level: 10, HP: 100, Race: "Formless",
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.AnalyzeMatchup(tt.input, tt.monster)
			assert.Error(t, err)
		})
	}
}

func TestAnalyzeMatchup_AllFieldsPopulated(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		MaxHP:     500,
	}
	
	monster := &database.Monster{
		ID:      1002,
		Name:    "Poring",
		Level:   1,
		HP:      50,
		ATK1:    7,
		ATK2:    10,
		DEF:     0,
		MDEF:    5,
		STR:     1,
		AGI:     1,
		VIT:     1,
		INT:     1,
		DEX:     6,
		LUK:     30,
		Element: "Water 1",
		Size:    "Medium",
		Race:    "Plant",
	}
	
	result, err := calc.AnalyzeMatchup(charInput, monster)
	
	require.NoError(t, err)
	require.NotNil(t, result)
	
	// Verify all fields are populated (not zero/empty)
	assert.Greater(t, result.PlayerDamage.Average, 0.0)
	assert.Greater(t, result.PlayerCritDamage.Average, 0.0)
	assert.Greater(t, result.MonsterDamage.Average, 0.0)
	
	assert.Greater(t, result.PlayerHitRate, 0.0)
	assert.GreaterOrEqual(t, result.PlayerFleeRate, 0.0)
	assert.GreaterOrEqual(t, result.PlayerCritRate, 0.0)
	assert.Greater(t, result.MonsterHitRate, 0.0)
	assert.GreaterOrEqual(t, result.MonsterFleeRate, 0.0)
	
	assert.Greater(t, result.TimeToKill, 0.0)
	assert.Greater(t, result.HitsToKill, 0)
	assert.Greater(t, result.ActualHits, 0.0)
	assert.Greater(t, result.EffectiveDamage, 0.0)
	
	assert.GreaterOrEqual(t, result.SurvivalRate, 0.0)
	assert.Greater(t, result.TimeUntilDeath, 0.0)
	assert.Greater(t, result.HitsToTakeDeath, 0)
	assert.GreaterOrEqual(t, result.ExpectedHitsTaken, 0.0)
	
	assert.GreaterOrEqual(t, result.SuccessRate, 0.0)
	assert.LessOrEqual(t, result.SuccessRate, 1.0)
	
	assert.Greater(t, result.PlayerStats.ATK, 0)
	assert.Greater(t, result.MonsterStats.HP, 0)
	
	assert.NotEmpty(t, result.MonsterName)
	assert.NotZero(t, result.MonsterID)
	assert.False(t, result.Timestamp.IsZero())
}

func TestAnalyzeMatchup_ErrorPropagation(t *testing.T) {
	formulas := iro.NewProvider()
	calc := calculator.NewCalculator(formulas)
	
	// Invalid monster data that should cause error in stat calculation
	invalidMonster := &database.Monster{
		ID:      1,
		Name:    "Invalid",
		Level:   -1, // Invalid level
		HP:      100,
		Race:    "Formless",
	}
	
	charInput := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		MaxHP:     500,
	}
	
	_, err := calc.AnalyzeMatchup(charInput, invalidMonster)
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to calculate", "Error should indicate which step failed")
}
```

---

## Test Coverage Requirements

- [ ] Poring vs Swordman - verify all fields populated correctly
- [ ] Orc Warrior vs Swordman - verify realistic difficult matchup
- [ ] With equipment - verify equipment affects results
- [ ] Invalid inputs - verify errors returned
- [ ] All fields populated - verify no zero values
- [ ] Error propagation - verify errors indicate step
- [ ] Metadata - verify name, ID, timestamp
- [ ] Coverage: 85%+

---

## Performance Targets

- Calculation time: <100µs per matchup (sum of all steps)
- Minimal allocations (reuse intermediate results)
- No unnecessary recalculations

---

## Definition of Done

- [ ] AnalyzeMatchup implemented in `matchup.go`
- [ ] CharacterInput includes MaxHP field
- [ ] MatchupResult includes all necessary fields
- [ ] All calculations orchestrated in correct order
- [ ] All unit tests pass
- [ ] Test coverage ≥85%
- [ ] Handles invalid inputs gracefully
- [ ] Errors indicate which step failed
- [ ] Timestamp added to results
- [ ] Godoc comments added
- [ ] No compiler errors or warnings
- [ ] Code reviewed for correctness

---

## Common Pitfalls

### Calculation Order
- ❌ Calculating TTK before damage/hit rates
- ❌ Using uninitialized values
- ✅ Follow strict dependency order
- ✅ Each step uses only previous results

### Error Handling
- ❌ Continuing on error
- ❌ Returning partial results
- ✅ Return immediately on first error
- ✅ Wrap errors with context

### Result Packaging
- ❌ Forgetting to include metadata
- ❌ Not copying values (storing pointers to locals)
- ✅ Include all calculated values
- ✅ Dereference pointers when storing

---

## References

- [Combat Calculator LLD](../../design/2026-01-22_09_lld_combat_calculator.md)
- All previous US-3.x stories (US-3.1 through US-3.9)

---

## Next Steps

After completing this story:
1. **US-3.11**: Validation Against Known Scenarios (validates AnalyzeMatchup results)
2. **US-3.12**: Calculator Performance Optimization (benchmarks AnalyzeMatchup)
3. **Epic 06**: SDK API Layer will expose AnalyzeMatchup through public API
