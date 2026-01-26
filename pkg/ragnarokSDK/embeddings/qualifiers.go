package embeddings

import (
	"fmt"
	"strings"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
)

// =============================================================================
// Semantic Qualifier Functions
// These functions convert raw numeric values into semantic descriptions
// =============================================================================

// hpQualifier converts HP into semantic durability description
func hpQualifier(hp, level int) string {
	if level == 0 {
		level = 1 // Prevent division by zero
	}
	hpPerLevel := float64(hp) / float64(level)

	switch {
	case hpPerLevel < 50:
		return "(very low durability)"
	case hpPerLevel < 100:
		return "(low durability)"
	case hpPerLevel < 200:
		return "(moderate durability)"
	case hpPerLevel < 400:
		return "(high durability)"
	default:
		return "(very high durability - tanky)"
	}
}

// atkQualifier converts ATK into semantic threat description
func atkQualifier(atk, level int) string {
	if level == 0 {
		level = 1
	}
	atkPerLevel := float64(atk) / float64(level)

	switch {
	case atkPerLevel < 2:
		return "(minimal threat)"
	case atkPerLevel < 5:
		return "(low threat)"
	case atkPerLevel < 10:
		return "(moderate threat)"
	case atkPerLevel < 20:
		return "(high threat)"
	default:
		return "(very high threat - dangerous)"
	}
}

// defQualifier converts DEF into semantic defense description
func defQualifier(def int) string {
	switch {
	case def < 5:
		return "(soft target)"
	case def < 15:
		return "(low armor)"
	case def < 30:
		return "(moderate armor)"
	case def < 50:
		return "(high armor)"
	default:
		return "(very high armor - armored)"
	}
}

// expQualifier converts EXP into semantic value description
func expQualifier(exp, level int) string {
	if level == 0 {
		level = 1
	}
	expPerLevel := float64(exp) / float64(level)

	switch {
	case expPerLevel < 50:
		return "(low)"
	case expPerLevel < 150:
		return "(moderate)"
	case expPerLevel < 300:
		return "(high)"
	default:
		return "(very high)"
	}
}

// dropQualifier converts drop rate into semantic description
func dropQualifier(rate float64) string {
	switch {
	case rate >= 0.70:
		return "(common drop)"
	case rate >= 0.40:
		return "(frequent drop)"
	case rate >= 0.15:
		return "(uncommon drop)"
	case rate >= 0.05:
		return "(rare drop)"
	case rate >= 0.01:
		return "(very rare drop)"
	default:
		return "(collector item)"
	}
}

// =============================================================================
// Behavioral Description Functions
// =============================================================================

// aggroDescription generates description of monster aggression behavior
func aggroDescription(isAggressive bool) string {
	if isAggressive {
		return "Aggressive (will initiate combat)"
	}
	return "Non-aggressive (passive)"
}

// assistDescription generates description of monster assist behavior
func assistDescription(canAssist bool) string {
	if canAssist {
		return "Assists other monsters (will join nearby fights)"
	}
	return "Does not assist other monsters"
}

// elementWeakness provides semantic weakness information for an element
func elementWeakness(element string) string {
	weaknessMap := map[string]string{
		"Neutral": "Balanced against all elements",
		"Water":   "Weak to wind attacks, resistant to fire",
		"Earth":   "Weak to fire attacks, resistant to wind",
		"Fire":    "Weak to water attacks, resistant to earth",
		"Wind":    "Weak to earth attacks, resistant to water",
		"Poison":  "Weak to holy attacks, resistant to poison",
		"Holy":    "Weak to shadow/dark attacks, resistant to holy",
		"Shadow":  "Weak to holy attacks, resistant to shadow",
		"Ghost":   "Weak to ghost/holy attacks, resistant to physical",
		"Undead":  "Weak to holy/fire attacks, damaged by healing",
	}

	if weakness, ok := weaknessMap[element]; ok {
		return weakness
	}
	return "Unknown elemental interactions"
}

// =============================================================================
// Difficulty & Value Calculation Functions
// =============================================================================

// calculateDifficultyTier determines overall monster difficulty
func calculateDifficultyTier(monster *ragnarokSDK.MonsterInfo) string {
	score := 0

	// HP contribution
	if monster.HP < 100 {
		score += 0
	} else if monster.HP < 1000 {
		score += 1
	} else if monster.HP < 5000 {
		score += 2
	} else if monster.HP < 20000 {
		score += 3
	} else {
		score += 4
	}

	// ATK contribution
	if monster.ATK < 50 {
		score += 0
	} else if monster.ATK < 150 {
		score += 1
	} else if monster.ATK < 300 {
		score += 2
	} else if monster.ATK < 600 {
		score += 3
	} else {
		score += 4
	}

	// Defense contribution
	if monster.DEF >= 50 {
		score += 1
	}
	if monster.MDEF >= 50 {
		score += 1
	}

	// Behavioral modifiers
	if monster.IsAggressive {
		score += 1
	}
	if monster.CanAssist {
		score += 1
	}

	// Boss flag
	if monster.IsBoss {
		score += 3
	}

	switch {
	case score <= 1:
		return "Trivial"
	case score <= 3:
		return "Easy"
	case score <= 6:
		return "Medium"
	case score <= 9:
		return "Hard"
	case score <= 12:
		return "Very Hard"
	default:
		return "Boss-tier"
	}
}

// calculateFarmingValue determines farming value based on drops and spawn availability
func calculateFarmingValue(monster *ragnarokSDK.MonsterInfo) string {
	value := 0

	// Drop value (check for high-rate drops)
	highRateDrops := 0
	for _, drop := range monster.Drops {
		if drop.Rate >= 0.30 { // 30%+ drop rate
			highRateDrops++
		}
	}

	if highRateDrops >= 3 {
		value += 2
	} else if highRateDrops >= 1 {
		value += 1
	}

	// Total drops
	if len(monster.Drops) >= 8 {
		value += 1
	}

	// Experience efficiency (exp per HP)
	if monster.HP > 0 {
		expPerHP := float64(monster.BaseExp) / float64(monster.HP)
		if expPerHP >= 5.0 {
			value += 2
		} else if expPerHP >= 2.0 {
			value += 1
		}
	}

	// Difficulty penalty (harder = less farmable)
	difficulty := calculateDifficultyTier(monster)
	if difficulty == "Trivial" || difficulty == "Easy" {
		value += 1
	} else if difficulty == "Boss-tier" {
		value -= 2
	}

	switch {
	case value >= 5:
		return "Excellent"
	case value >= 3:
		return "High"
	case value >= 1:
		return "Moderate"
	case value >= -1:
		return "Low"
	default:
		return "Poor"
	}
}

// =============================================================================
// Context Generation Functions
// =============================================================================

// generateUsageContext creates strategic usage notes for a monster
func generateUsageContext(monster *ragnarokSDK.MonsterInfo, difficulty, farmingValue string) string {
	var notes []string

	// Difficulty-based notes
	if difficulty == "Trivial" || difficulty == "Easy" {
		notes = append(notes, "Beginner-friendly target.")
	}
	if difficulty == "Boss-tier" {
		notes = append(notes, "Boss encounter - requires party or high-level character.")
	}

	// HP-based notes
	if monster.HP < 100 {
		notes = append(notes, "Very low HP makes this an ideal first monster for new characters.")
	} else if monster.HP >= 50000 {
		notes = append(notes, "High HP requires sustained DPS or party cooperation.")
	}

	// Aggro warnings
	if monster.IsAggressive {
		notes = append(notes, "Will attack on sight - exercise caution in populated areas.")
	}

	// Assist warnings
	if monster.CanAssist {
		notes = append(notes, "Calls for help from nearby monsters - can be dangerous when grouped.")
	}

	// Element-based tactical notes
	if monster.Element == "Undead" {
		notes = append(notes, "Damaged by healing skills and items.")
	}
	if monster.Element == "Ghost" {
		notes = append(notes, "Resistant to physical attacks - use magic or ghost property.")
	}

	// Farming value notes
	if farmingValue == "Excellent" || farmingValue == "High" {
		notes = append(notes, "Popular farming target due to valuable drops and/or good experience.")
	}

	// Drop-based notes
	if len(monster.Drops) > 0 {
		for _, drop := range monster.Drops[:min(3, len(monster.Drops))] {
			if drop.Rate >= 0.50 {
				notes = append(notes, fmt.Sprintf("Reliable source of %s.", drop.ItemName))
				break
			}
		}
	}

	// Boss/MVP notes
	if monster.IsBoss {
		notes = append(notes, "Boss/MVP monster - drops rare cards and equipment.")
	}

	if len(notes) == 0 {
		return "Standard hunting target."
	}

	return strings.Join(notes, " ")
}

// =============================================================================
// Section Generators (for detailed/maximum verbosity)
// =============================================================================

// generateSpawnSection creates spawn location information
func (g *Generator) generateSpawnSection(monster *ragnarokSDK.MonsterInfo, maxSpawns int) string {
	// Note: Spawn data not currently in MonsterInfo
	// This is a placeholder for when spawn data is available
	return "\nSpawn Locations:\n(Spawn data not currently available)\n\n"
}

// generateBehavioralSection creates detailed behavioral analysis
func (g *Generator) generateBehavioralSection(monster *ragnarokSDK.MonsterInfo) string {
	var b strings.Builder

	b.WriteString("\nDetailed Behavior:\n")

	if monster.IsAggressive {
		b.WriteString("- Will engage players on sight within aggro range\n")
	} else {
		b.WriteString("- Remains passive unless attacked\n")
	}

	if monster.CanAssist {
		b.WriteString("- Will aid nearby monsters of the same species when they're attacked\n")
	}

	// Check if plant (immobile)
	if monster.IsPlant {
		b.WriteString("- Stationary - remains in fixed position (plant-type)\n")
	} else {
		b.WriteString("- Mobile - patrols its territory\n")
	}

	if monster.IsBoss {
		b.WriteString("- Boss/MVP with special abilities and loot\n")
	}

	b.WriteString("\n")
	return b.String()
}

// generateElementSection creates detailed elemental interaction information
func (g *Generator) generateElementSection(monster *ragnarokSDK.MonsterInfo) string {
	var b strings.Builder

	b.WriteString("\nElemental Interactions:\n")
	fmt.Fprintf(&b, "- Element: %s (Level %d)\n", monster.Element, monster.ElementLevel)
	fmt.Fprintf(&b, "- %s\n", elementWeakness(monster.Element))

	// Additional race-based weaknesses
	raceWeaknesses := map[string]string{
		"Demon":  "Vulnerable to holy property attacks and Angelus",
		"Undead": "Takes damage from healing items and skills",
		"Plant":  "Weak to fire property attacks",
		"Insect": "Weak to fire property attacks",
		"Dragon": "Resistant to most elements, weak to dragon-killer weapons",
	}

	if weakness, ok := raceWeaknesses[monster.Race]; ok {
		fmt.Fprintf(&b, "- Race %s: %s\n", monster.Race, weakness)
	}

	b.WriteString("\n")
	return b.String()
}

// generateAllDropsSection lists all drops beyond MaxDrops
func (g *Generator) generateAllDropsSection(monster *ragnarokSDK.MonsterInfo, alreadyShown int) string {
	if len(monster.Drops) <= alreadyShown {
		return ""
	}

	var b strings.Builder
	b.WriteString("\nAdditional Drops:\n")

	for i := alreadyShown; i < len(monster.Drops); i++ {
		drop := monster.Drops[i]
		fmt.Fprintf(&b, "- %s: %.2f%% %s\n",
			drop.ItemName,
			drop.Rate*100,
			dropQualifier(drop.Rate))
	}

	b.WriteString("\n")
	return b.String()
}

// generateStrategicSection provides high-level strategic recommendations
func (g *Generator) generateStrategicSection(monster *ragnarokSDK.MonsterInfo) string {
	var b strings.Builder

	b.WriteString("\nStrategic Notes:\n")

	// Suggest level range
	recommendedLevel := monster.Level
	fmt.Fprintf(&b, "- Recommended character level: %d-%d\n",
		max(1, recommendedLevel-5),
		recommendedLevel+10)

	// Suggest tactics based on stats
	if monster.DEF > 50 {
		b.WriteString("- High DEF - magic attacks or DEF-piercing skills recommended\n")
	}
	if monster.MDEF > 50 {
		b.WriteString("- High MDEF - physical attacks recommended\n")
	}

	// Speed considerations (WalkSpeed: lower = faster)
	if monster.WalkSpeed > 0 && monster.WalkSpeed <= 150 {
		b.WriteString("- Fast movement - difficult to kite or escape from\n")
	}

	b.WriteString("\n")
	return b.String()
}

// =============================================================================
// Utility Functions
// =============================================================================

// formatNumber formats a number with commas for readability
func formatNumber(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}

	str := fmt.Sprintf("%d", n)
	var result []string

	for i, digit := range reverse(str) {
		if i > 0 && i%3 == 0 {
			result = append(result, ",")
		}
		result = append(result, string(digit))
	}

	return reverse(strings.Join(result, ""))
}

// capitalizeFirst capitalizes the first letter of a string
func capitalizeFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

// reverse reverses a string
func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
