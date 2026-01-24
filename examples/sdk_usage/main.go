package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

func main() {
	// Initialize the SDK
	config := ragnarokSDK.Config{
		RathenaDBPath: "./test/fixtures",
	}

	sdk, err := ragnarokSDK.NewSDK(config)
	if err != nil {
		log.Fatalf("Failed to initialize SDK: %v", err)
	}
	defer sdk.Close()

	fmt.Println("=== Ragnarok Online SDK Example Usage ===")
	fmt.Println()

	// Example 1: Get Monster by ID
	fmt.Println("1. Get Monster by ID (Poring - 1002)")
	monster, err := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Printf("Error getting monster: %v", err)
	} else {
		fmt.Printf("   Name: %s (Level %d)\n", monster.Name, monster.Level)
		fmt.Printf("   HP: %d, ATK: %d-%d\n", monster.HP, monster.ATK, monster.ATK2)
		fmt.Printf("   Element: %s Level %d\n", monster.Element, monster.ElementLevel)
		fmt.Printf("   Base EXP: %d, Job EXP: %d\n\n", monster.BaseExp, monster.JobExp)
	}

	// Example 2: Search Monsters
	fmt.Println("2. Search Monsters (Level 1-10, limited to 5)")
	query := ragnarokSDK.MonsterSearchQuery{
		MinLevel:  1,
		MaxLevel:  10,
		SortBy:    "level",
		SortOrder: "asc",
		Limit:     5,
	}
	monsters, err := sdk.SearchMonsters(query, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Printf("Error searching monsters: %v", err)
	} else {
		for i, m := range monsters {
			fmt.Printf("   %d. %s (Level %d, HP: %d)\n", i+1, m.Name, m.Level, m.HP)
		}
		fmt.Println()
	}

	// Example 3: Find Monsters by Drop
	fmt.Println("3. Find Monsters dropping Jellopy (909)")
	dropSources, err := sdk.FindMonstersByDrop(909, 0.01, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Printf("Error finding drop sources: %v", err)
	} else {
		fmt.Printf("   Found %d monsters that drop this item\n", len(dropSources))
		for i, source := range dropSources {
			if i >= 3 {
				fmt.Printf("   ... and %d more\n", len(dropSources)-3)
				break
			}
			fmt.Printf("   %s: %.2f%%\n", source.MonsterName, source.DropRate*100)
		}
		fmt.Println()
	}

	// Example 4: Analyze Combat Matchup
	fmt.Println("4. Analyze Combat Matchup (Level 50 Swordman vs Poring)")
	char := ragnarokSDK.CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       40,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       25,
		LUK:       15,
		MaxHP:     2000,
	}

	matchup, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Printf("Error analyzing matchup: %v", err)
	} else {
		fmt.Printf("   Monster: %s\n", matchup.MonsterName)
		fmt.Printf("   Time to Kill: %.1f seconds\n", matchup.TimeToKill)
		fmt.Printf("   Player Hit Rate: %.1f%%\n", matchup.PlayerHitRate*100)
		fmt.Printf("   Player Damage: %d-%d (avg: %.1f)\n",
			matchup.PlayerDamage.Min, matchup.PlayerDamage.Max, matchup.PlayerDamage.Average)
		fmt.Printf("   Survival Rate: %.1f%%\n", matchup.SurvivalRate*100)
		fmt.Printf("   Success Rate: %.1f%%\n\n", matchup.SuccessRate*100)
	}

	// Example 5: Find Suitable Monsters
	fmt.Println("5. Find Suitable Monsters for Hunting (Top 5)")
	criteria := ragnarokSDK.SuitabilityCriteria{
		LevelMin:       1,
		LevelMax:       20,
		MinSuccessRate: 0.7,
		MaxTimeToKill:  30.0,
		MaxResults:     5,
	}

	suitable, err := sdk.FindSuitableMonsters(char, criteria, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Printf("Error finding suitable monsters: %v", err)
	} else {
		fmt.Printf("   Found %d suitable monsters:\n", len(suitable))
		for i, s := range suitable {
			fmt.Printf("   %d. %s (Level %d)\n", i+1, s.Monster.Name, s.Monster.Level)
			fmt.Printf("      Efficiency: %.1f, Exp/Sec: %.1f\n", s.Efficiency, s.ExpPerSecond)
			fmt.Printf("      Time to Kill: %.1fs, Success: %.1f%%\n",
				s.Matchup.TimeToKill, s.Matchup.SuccessRate*100)
		}
		fmt.Println()
	}

	// Example 6: JSON Serialization
	fmt.Println("6. JSON Serialization Example")
	jsonData, err := json.MarshalIndent(matchup, "", "  ")
	if err != nil {
		log.Printf("Error marshaling to JSON: %v", err)
	} else {
		fmt.Printf("   Matchup result as JSON (first 200 chars):\n   %s...\n\n", string(jsonData[:min(200, len(jsonData))]))
	}

	fmt.Println("=== Example Complete ===")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
