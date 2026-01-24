package calculator

import (
	"fmt"
)

const (
	// Success rate component weights
	WeightOffensive = 0.40
	WeightDefensive = 0.30
	WeightHit       = 0.15
	WeightFlee      = 0.15

	// Normalization thresholds
	ReasonableKillTime   = 30.0 // 30 seconds
	MinAcceptableHitRate = 0.50 // 50%
	MaxIdealHitRate      = 0.95 // 95%
	MinFleeRate          = 0.05 // 5%
	MaxFleeRate          = 0.95 // 95%
)

// CalculateHitRates calculates hit and flee rates for player and monster
func (c *Calculator) CalculateHitRates(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) (*HitRates, error) {
	if err := c.validateHitRateInputs(playerStats, monsterStats); err != nil {
		return nil, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	provider := c.getProvider(mode)

	// Calculate player hit rate (player attacking monster)
	playerHitRate := provider.CalculateHitRate(playerStats.HIT, monsterStats.FLEE)

	// Calculate monster hit rate (monster attacking player)
	monsterHitRate := provider.CalculateHitRate(monsterStats.HIT, playerStats.FLEE)

	// Flee rates are inverse of hit rates
	playerFleeRate := 1.0 - monsterHitRate
	monsterFleeRate := 1.0 - playerHitRate

	return &HitRates{
		PlayerHitRate:   playerHitRate,
		PlayerFleeRate:  playerFleeRate,
		MonsterHitRate:  monsterHitRate,
		MonsterFleeRate: monsterFleeRate,
	}, nil
}

// CalculateCritRate calculates the player's critical hit rate vs monster
func (c *Calculator) CalculateCritRate(playerStats *CombatStats, monsterStats *MonsterStats, mode FormulaMode) (float64, error) {
	if err := c.validateCritRateInputs(playerStats, monsterStats); err != nil {
		return 0.0, err
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return 0.0, err
	}

	provider := c.getProvider(mode)

	// Get player CRIT value (already calculated in CombatStats)
	playerCRIT := playerStats.CRIT

	// Get monster LUK (reduces crit chance)
	monsterLUK := monsterStats.LUK

	// Calculate crit rate using formula provider
	critRate := provider.CalculateCritRate(float64(playerCRIT), monsterLUK)

	return critRate, nil
}

// CalculateSuccessRate calculates overall matchup success rate (heuristic)
func (c *Calculator) CalculateSuccessRate(
	playerDamage *DamageRange,
	monsterHP int,
	aspd float64,
	hitRates *HitRates,
	survival *SurvivalResult,
) (float64, error) {
	// Validate inputs
	if err := c.validateSuccessRateInputs(playerDamage, monsterHP, aspd, hitRates, survival); err != nil {
		return 0.0, err
	}

	// Component 1: Offensive Power (40%)
	offensivePower := c.calculateOffensivePower(playerDamage, monsterHP, aspd, hitRates.PlayerHitRate)

	// Component 2: Defensive Power (30%)
	defensivePower := survival.SurvivalRate

	// Component 3: Hit Advantage (15%)
	hitAdvantage := c.calculateHitAdvantage(hitRates.PlayerHitRate)

	// Component 4: Flee Advantage (15%)
	fleeAdvantage := c.calculateFleeAdvantage(hitRates.PlayerFleeRate)

	// Weighted sum
	successRate := (offensivePower * WeightOffensive) +
		(defensivePower * WeightDefensive) +
		(hitAdvantage * WeightHit) +
		(fleeAdvantage * WeightFlee)

	// Cap at 0.0-1.0
	if successRate > 1.0 {
		successRate = 1.0
	} else if successRate < 0.0 {
		successRate = 0.0
	}

	return successRate, nil
}

// calculateOffensivePower calculates offensive power component
func (c *Calculator) calculateOffensivePower(damage *DamageRange, monsterHP int, aspd, hitRate float64) float64 {
	// Calculate effective DPS (damage * attacks/sec * hit rate)
	effectiveDPS := damage.Average * aspd * hitRate

	// Compare to "reasonable kill time" (30 seconds)
	expectedDPS := float64(monsterHP) / ReasonableKillTime

	// Offensive power = actual DPS / expected DPS
	offensivePower := effectiveDPS / expectedDPS

	// Cap at 1.0
	if offensivePower > 1.0 {
		offensivePower = 1.0
	} else if offensivePower < 0.0 {
		offensivePower = 0.0
	}

	return offensivePower
}

// calculateHitAdvantage normalizes hit rate to 0.0-1.0 scale
func (c *Calculator) calculateHitAdvantage(hitRate float64) float64 {
	// Normalize: 50% hit rate = 0.0, 95% hit rate = 1.0
	hitAdvantage := (hitRate - MinAcceptableHitRate) / (MaxIdealHitRate - MinAcceptableHitRate)

	// Cap at 0.0-1.0
	if hitAdvantage > 1.0 {
		hitAdvantage = 1.0
	} else if hitAdvantage < 0.0 {
		hitAdvantage = 0.0
	}

	return hitAdvantage
}

// calculateFleeAdvantage normalizes flee rate to 0.0-1.0 scale
func (c *Calculator) calculateFleeAdvantage(fleeRate float64) float64 {
	// Normalize: 5% flee rate = 0.0, 95% flee rate = 1.0
	fleeAdvantage := (fleeRate - MinFleeRate) / (MaxFleeRate - MinFleeRate)

	// Cap at 0.0-1.0
	if fleeAdvantage > 1.0 {
		fleeAdvantage = 1.0
	} else if fleeAdvantage < 0.0 {
		fleeAdvantage = 0.0
	}

	return fleeAdvantage
}

// validateHitRateInputs validates inputs for hit rate calculation
func (c *Calculator) validateHitRateInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.HIT < 0 {
		return fmt.Errorf("player HIT cannot be negative, got %d", playerStats.HIT)
	}
	if playerStats.FLEE < 0 {
		return fmt.Errorf("player FLEE cannot be negative, got %d", playerStats.FLEE)
	}
	if monsterStats.HIT < 0 {
		return fmt.Errorf("monster HIT cannot be negative, got %d", monsterStats.HIT)
	}
	if monsterStats.FLEE < 0 {
		return fmt.Errorf("monster FLEE cannot be negative, got %d", monsterStats.FLEE)
	}

	return nil
}

// validateCritRateInputs validates inputs for crit rate calculation
func (c *Calculator) validateCritRateInputs(playerStats *CombatStats, monsterStats *MonsterStats) error {
	if playerStats == nil {
		return fmt.Errorf("playerStats cannot be nil")
	}
	if monsterStats == nil {
		return fmt.Errorf("monsterStats cannot be nil")
	}
	if playerStats.CRIT < 0 {
		return fmt.Errorf("player CRIT cannot be negative, got %d", playerStats.CRIT)
	}

	return nil
}

// validateSuccessRateInputs validates inputs for success rate calculation
func (c *Calculator) validateSuccessRateInputs(
	playerDamage *DamageRange,
	monsterHP int,
	aspd float64,
	hitRates *HitRates,
	survival *SurvivalResult,
) error {
	if playerDamage == nil {
		return fmt.Errorf("playerDamage cannot be nil")
	}
	if monsterHP <= 0 {
		return fmt.Errorf("monsterHP must be positive, got %d", monsterHP)
	}
	if aspd <= 0 {
		return fmt.Errorf("ASPD must be positive, got %.2f", aspd)
	}
	if hitRates == nil {
		return fmt.Errorf("hitRates cannot be nil")
	}
	if survival == nil {
		return fmt.Errorf("survival cannot be nil")
	}

	return nil
}
