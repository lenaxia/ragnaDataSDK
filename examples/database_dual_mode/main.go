package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
	"github.com/lenaxia/goKoreCalcSDK/internal/types"
)

// This example demonstrates the DatabaseManager's dual-mode capability,
// allowing runtime selection between Renewal (RE) and Pre-Renewal (Pre-RE) data.

func main() {
	fmt.Println("=== Database Dual-Mode Example ===")
	fmt.Println()

	// Load both RE and Pre-RE databases at once
	// Note: This requires both re/ and pre-re/ subdirectories in your rAthena db path
	dbPath := filepath.Join("test", "fixtures")

	// For this example, we'll use single-mode since test fixtures only have RE data
	// In production with full rAthena data, you'd use NewDatabaseManager(dbPath)
	dm, err := database.NewDatabaseManagerSingleMode(dbPath, "re")
	if err != nil {
		log.Fatalf("Failed to load database: %v", err)
	}

	fmt.Println("✓ Database loaded successfully")
	fmt.Printf("  Renewal monsters: %d\n", dm.GetMonsterCount(types.FormulaModeRenewal))
	fmt.Printf("  Renewal items: %d\n\n", dm.GetItemCount(types.FormulaModeRenewal))

	// Example 1: Query same monster in different modes
	fmt.Println("--- Example 1: Monster Data Comparison ---")

	poringRE, err := dm.GetMonster("Poring", types.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Failed to get Poring (RE): %v", err)
	}

	fmt.Printf("Poring (Renewal):\n")
	fmt.Printf("  ID: %d\n", poringRE.ID)
	fmt.Printf("  Name: %s\n", poringRE.Name)
	fmt.Printf("  Level: %d\n", poringRE.Level)
	fmt.Printf("  HP: %d\n", poringRE.HP)
	fmt.Printf("  ATK: %d-%d\n", poringRE.Attack, poringRE.Attack2)
	fmt.Printf("  DEF: %d\n", poringRE.Defense)
	fmt.Printf("  MDEF: %d\n\n", poringRE.MagicDefense)

	// In production with Pre-RE data available:
	// poringClassic, err := dm.GetMonster("Poring", types.FormulaModeClassic)
	// fmt.Printf("Poring (Classic):\n")
	// fmt.Printf("  HP: %d (difference: %+d)\n", poringClassic.HP, poringClassic.HP-poringRE.HP)
	// fmt.Printf("  ATK: %d-%d\n", poringClassic.Attack, poringClassic.Attack2)

	// Example 2: Search monsters in specific mode
	fmt.Println("--- Example 2: Monster Search ---")

	query := database.MonsterSearchQuery{
		Name:     "Poring",
		MinLevel: 1,
		MaxLevel: 50,
		Limit:    5,
	}

	renewalResults, err := dm.SearchMonsters(query, types.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Search failed: %v", err)
	}

	fmt.Printf("Found %d monsters matching 'Poring' (Renewal):\n", len(renewalResults))
	for _, monster := range renewalResults {
		fmt.Printf("  - %s (ID: %d, Lv: %d)\n", monster.Name, monster.ID, monster.Level)
	}
	fmt.Println()

	// Example 3: Item queries with mode selection
	fmt.Println("--- Example 3: Item Lookup ---")

	knife, err := dm.GetItem("Knife", types.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Failed to get Knife: %v", err)
	}

	fmt.Printf("Knife (Renewal):\n")
	fmt.Printf("  ID: %d\n", knife.ID)
	fmt.Printf("  Type: %s\n", knife.Type)
	fmt.Printf("  ATK: %d\n", knife.Attack)
	fmt.Printf("  Weight: %d\n\n", knife.Weight)

	// Example 4: Element/Size modifiers by mode
	fmt.Println("--- Example 4: Combat Modifiers ---")

	fireWaterMod := dm.GetElementModifier("Fire", "Water", 1, types.FormulaModeRenewal)
	fmt.Printf("Fire vs Water (Lv1) modifier: %.0f%%\n", fireWaterMod*100)

	daggerMediumMod := dm.GetSizeModifier("Dagger", "Medium", types.FormulaModeRenewal)
	fmt.Printf("Dagger vs Medium size modifier: %.0f%%\n\n", daggerMediumMod*100)

	// Example 5: Drop queries
	fmt.Println("--- Example 5: Drop Queries ---")

	drops, exists := dm.GetMonstersDropping("Jellopy", types.FormulaModeRenewal)
	if exists {
		fmt.Printf("Monsters dropping Jellopy (Renewal): %d monsters\n", len(drops))
		for i, drop := range drops {
			if i >= 3 {
				fmt.Printf("  ... and %d more\n", len(drops)-3)
				break
			}
			fmt.Printf("  - %s (Rate: %.2f%%)\n", drop.MonsterName, drop.DropRate*100)
		}
	}
	fmt.Println()

	// Example 6: Integration with Calculator
	fmt.Println("--- Example 6: Calculator Integration ---")

	calc := calculator.NewCalculator()

	// Create a test character
	charInput := calculator.CharacterInput{
		BaseLevel: 50,
		JobLevel:  30,
		JobClass:  "Swordman",
		STR:       80,
		AGI:       40,
		VIT:       50,
		INT:       10,
		DEX:       40,
		LUK:       20,
		MaxHP:     5000,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name: "Knife",
				ATK:  knife.Attack,
			},
		},
	}

	// Calculate stats in Renewal mode
	renewalStats, err := calc.CalculatePlayerStats(charInput, calculator.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Failed to calculate stats: %v", err)
	}

	fmt.Printf("Player Stats (Renewal):\n")
	fmt.Printf("  ATK: %d\n", renewalStats.ATK)
	fmt.Printf("  HIT: %d\n", renewalStats.HIT)
	fmt.Printf("  DEF: %d\n", renewalStats.DEF)
	fmt.Printf("  FLEE: %d\n\n", renewalStats.FLEE)

	// Calculate damage against Poring
	monsterStats, err := calc.CalculateMonsterStats(poringRE, calculator.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Failed to calculate monster stats: %v", err)
	}

	damage, err := calc.CalculatePlayerDamage(renewalStats, monsterStats, calculator.FormulaModeRenewal)
	if err != nil {
		log.Fatalf("Failed to calculate damage: %v", err)
	}

	fmt.Printf("Damage vs Poring (Renewal):\n")
	fmt.Printf("  Range: %d - %d\n", damage.Min, damage.Max)
	fmt.Printf("  Average: %.1f\n\n", damage.Average)

	fmt.Println("=== Usage Notes ===")
	fmt.Println("✓ DatabaseManager loads both RE and Pre-RE data at initialization")
	fmt.Println("✓ Pass FormulaMode to any query method to select the database")
	fmt.Println("✓ RE and Pre-RE may have different monster stats, item properties, etc.")
	fmt.Println("✓ This design matches the Calculator's dual-mode formula system")
	fmt.Println("✓ Memory usage: ~2x single mode (acceptable for most use cases)")
}
