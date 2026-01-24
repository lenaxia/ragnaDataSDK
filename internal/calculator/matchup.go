package calculator

import (
	"fmt"
	"math"

	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

const (
	// DefaultMonsterASPD is the default monster attack speed (conservative estimate)
	DefaultMonsterASPD = 1.5 // attacks per second

	// SurvivalSafeThreshold is the survival rate threshold for "safe" matchups
	SurvivalSafeThreshold = 0.80 // 80%
)

// CalculateTimeToKill calculates how long it takes to kill a monster
func (c *Calculator) CalculateTimeToKill(
	playerStats *CombatStats,
	monsterStats *MonsterStats,
	normalDamage *DamageRange,
	critDamage *DamageRange,
	hitRate float64,
	critRate float64,
	mode FormulaMode,
) (*TimeToKillResult, error) {
	// Validate inputs
	if err := c.validateTimeToKillInputs(playerStats, monsterStats, normalDamage, critDamage, hitRate); err != nil {
		return nil, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	// Calculate effective damage (weighted average of normal and crit)
	effectiveDamage := c.calculateEffectiveDamage(normalDamage, critDamage, critRate)

	// Calculate theoretical hits needed (perfect accuracy)
	hitsNeeded := int(math.Ceil(float64(monsterStats.HP) / effectiveDamage))

	// Account for misses
	actualHits := float64(hitsNeeded) / hitRate

	// Calculate time per hit
	timePerHit := 1.0 / playerStats.ASPD

	// Calculate total time to kill
	timeToKill := actualHits * timePerHit

	return &TimeToKillResult{
		TimeToKill:      timeToKill,
		HitsNeeded:      hitsNeeded,
		ActualHits:      actualHits,
		EffectiveDamage: effectiveDamage,
	}, nil
}

// calculateEffectiveDamage calculates weighted average damage including crits
func (c *Calculator) calculateEffectiveDamage(normalDamage, critDamage *DamageRange, critRate float64) float64 {
	// Weighted average: normal * (1-critRate) + crit * critRate
	normalWeight := 1.0 - critRate
	critWeight := critRate

	effectiveDamage := (normalDamage.Average * normalWeight) + (critDamage.Average * critWeight)

	return effectiveDamage
}

// validateTimeToKillInputs validates inputs for TTK calculation
func (c *Calculator) validateTimeToKillInputs(
	playerStats *CombatStats,
	monsterStats *MonsterStats,
	normalDamage *DamageRange,
	critDamage *DamageRange,
	hitRate float64,
) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if normalDamage == nil {
		return fmt.Errorf("normalDamage cannot be nil")
	}
	if critDamage == nil {
		return fmt.Errorf("critDamage cannot be nil")
	}

	if playerStats.ASPD <= 0 {
		return fmt.Errorf("ASPD must be positive, got %.2f", playerStats.ASPD)
	}
	if monsterStats.HP <= 0 {
		return fmt.Errorf("monster HP must be positive, got %d", monsterStats.HP)
	}
	if normalDamage.Average <= 0 {
		return fmt.Errorf("damage must be positive, got %.2f", normalDamage.Average)
	}
	if hitRate <= 0 || hitRate > 1.0 {
		return fmt.Errorf("hit rate must be between 0 and 1, got %.2f", hitRate)
	}

	return nil
}

// CalculateSurvivalRate calculates the player's chance of surviving the fight
func (c *Calculator) CalculateSurvivalRate(
	playerHP int,
	monsterDamage *DamageRange,
	monsterHitRate float64,
	timeToKill float64,
	monsterASPD float64,
) (*SurvivalResult, error) {
	// Validate inputs
	if err := c.validateSurvivalInputs(playerHP, monsterDamage, monsterHitRate, timeToKill, monsterASPD); err != nil {
		return nil, err
	}

	// Calculate how many hits the player can take
	hitsPlayerCanTake := int(math.Floor(float64(playerHP) / monsterDamage.Average))
	if hitsPlayerCanTake < 1 {
		hitsPlayerCanTake = 1 // Always can take at least 1 hit
	}

	// Calculate total monster attacks during combat
	totalMonsterAttacks := monsterASPD * timeToKill

	// Calculate expected hits taken (accounting for misses)
	expectedHitsTaken := totalMonsterAttacks * monsterHitRate

	// Calculate survival rate
	var survivalRate float64
	if expectedHitsTaken == 0 {
		survivalRate = 1.0 // No hits taken = certain survival
	} else if expectedHitsTaken <= 0.5 {
		survivalRate = 1.0 // Very few hits = certain survival
	} else {
		survivalRate = float64(hitsPlayerCanTake) / expectedHitsTaken

		// Cap at 0.0-1.0
		if survivalRate > 1.0 {
			survivalRate = 1.0
		} else if survivalRate < 0.0 {
			survivalRate = 0.0
		}
	}

	// Calculate time until death
	var timeUntilDeath float64
	if monsterDamage.Average <= 0 || monsterHitRate <= 0 {
		timeUntilDeath = math.Inf(1) // Infinite time (never dies)
	} else {
		effectiveMonsterDPS := monsterASPD * monsterHitRate * monsterDamage.Average
		timeUntilDeath = float64(playerHP) / effectiveMonsterDPS
	}

	// Determine if matchup is safe
	isSafe := survivalRate >= SurvivalSafeThreshold

	return &SurvivalResult{
		SurvivalRate:      survivalRate,
		HitsPlayerCanTake: hitsPlayerCanTake,
		ExpectedHitsTaken: expectedHitsTaken,
		TimeUntilDeath:    timeUntilDeath,
		IsSafe:            isSafe,
	}, nil
}

// validateSurvivalInputs validates inputs for survival calculation
func (c *Calculator) validateSurvivalInputs(
	playerHP int,
	monsterDamage *DamageRange,
	monsterHitRate float64,
	timeToKill float64,
	monsterASPD float64,
) error {
	if playerHP <= 0 {
		return fmt.Errorf("player HP must be positive, got %d", playerHP)
	}
	if monsterDamage == nil {
		return fmt.Errorf("monsterDamage cannot be nil")
	}
	if monsterDamage.Average < 0 {
		return fmt.Errorf("monster damage cannot be negative, got %.2f", monsterDamage.Average)
	}
	if monsterHitRate < 0 || monsterHitRate > 1.0 {
		return fmt.Errorf("monster hit rate must be between 0 and 1, got %.2f", monsterHitRate)
	}
	if timeToKill < 0 {
		return fmt.Errorf("time to kill cannot be negative, got %.2f", timeToKill)
	}
	if monsterASPD < 0 {
		return fmt.Errorf("monster ASPD cannot be negative, got %.2f", monsterASPD)
	}

	return nil
}

// AnalyzeMatchup performs comprehensive combat analysis for a matchup
func (c *Calculator) AnalyzeMatchup(
	charInput CharacterInput,
	monster *database.Monster,
	mode FormulaMode,
) (*MatchupResult, error) {
	// Validate inputs
	if monster == nil {
		return nil, fmt.Errorf("monster cannot be nil")
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	// Step 1: Calculate player combat stats
	playerStats, err := c.CalculatePlayerStats(charInput, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player stats: %w", err)
	}

	// Step 2: Calculate monster combat stats
	monsterStats, err := c.CalculateMonsterStats(monster, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate monster stats: %w", err)
	}

	// Step 3: Calculate player damage to monster (normal)
	playerDamage, err := c.CalculatePlayerDamage(playerStats, monsterStats, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player damage: %w", err)
	}

	// Step 3b: Calculate player critical damage
	playerCritDamage, err := c.CalculatePlayerCriticalDamage(playerStats, monsterStats, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate player critical damage: %w", err)
	}

	// Step 4: Calculate monster damage to player
	monsterDamage, err := c.CalculateMonsterDamage(monsterStats, playerStats, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate monster damage: %w", err)
	}

	// Step 5: Calculate hit rates
	hitRates, err := c.CalculateHitRates(playerStats, monsterStats, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate hit rates: %w", err)
	}

	// Step 6: Calculate critical hit rate
	critRate, err := c.CalculateCritRate(playerStats, monsterStats, mode)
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
		mode,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate time-to-kill: %w", err)
	}

	// Step 8: Calculate survival rate
	survival, err := c.CalculateSurvivalRate(
		charInput.GetHP(),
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
	}

	return result, nil
}
