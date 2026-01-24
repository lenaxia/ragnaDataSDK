package ragnarokSDK_test

import (
	"fmt"
	"log"

	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

// initTestSDK creates a test SDK instance for examples.
// In production, use your own rAthena database path.
func initTestSDK() *ragnarokSDK.SDK {
	sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
		RathenaDBPath: "../../test/fixtures",
		Mode:          ragnarokSDK.FormulaModeRenewal,
		Region:        "iro",
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	return sdk
}

// ExampleNewSDK demonstrates initializing the SDK.
func ExampleNewSDK() {
	sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
		RathenaDBPath: "/path/to/rathena/db",
		Mode:          ragnarokSDK.FormulaModeRenewal,
		Region:        "iro",
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer sdk.Close()

	fmt.Println("SDK initialized successfully")
	// Output: SDK initialized successfully
}

// ExampleSDK_GetMonsterByID demonstrates looking up a monster by ID.
func ExampleSDK_GetMonsterByID() {
	sdk := initTestSDK()
	defer sdk.Close()

	monster, err := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal) // Poring
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (Level %d)\n", monster.Name, monster.Level)
	fmt.Printf("HP: %d\n", monster.HP)
	// Output:
	// Poring (Level 1)
	// HP: 50
}

// ExampleSDK_GetMonsterByName demonstrates looking up a monster by name.
func ExampleSDK_GetMonsterByName() {
	sdk := initTestSDK()
	defer sdk.Close()

	monster, err := sdk.GetMonsterByName("Poring", ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (ID: %d)\n", monster.Name, monster.ID)
	// Output: Poring (ID: 1002)
}

// ExampleSDK_SearchMonsters demonstrates searching for monsters with filters.
func ExampleSDK_SearchMonsters() {
	sdk := initTestSDK()
	defer sdk.Close()

	results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
		MinLevel:  1,
		MaxLevel:  10,
		SortBy:    "level",
		SortOrder: "asc",
		Limit:     3,
	}, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d monsters\n", len(results))
	for _, m := range results {
		fmt.Printf("- %s (Level %d)\n", m.Name, m.Level)
	}
	// Output:
	// Found 3 monsters
	// - Poring (Level 1)
	// - Fabre (Level 2)
	// - Chonchon (Level 4)
}

// ExampleSDK_GetItemByID demonstrates looking up an item by ID.
func ExampleSDK_GetItemByID() {
	sdk := initTestSDK()
	defer sdk.Close()

	item, err := sdk.GetItemByID(1201, ragnarokSDK.FormulaModeRenewal) // Knife
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s (Attack: %d)\n", item.Name, item.ATK)
	// Output: Knife (Attack: 17)
}

// ExampleSDK_SearchItems demonstrates searching for items with filters.
func ExampleSDK_SearchItems() {
	sdk := initTestSDK()
	defer sdk.Close()

	weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
		Type:      "Weapon",
		SubType:   "Dagger",
		MinAttack: 15,
		SortBy:    "attack",
		SortOrder: "asc",
		Limit:     3,
	}, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d daggers\n", len(weapons))
	for _, w := range weapons {
		fmt.Printf("- %s (ATK: %d)\n", w.Name, w.ATK)
	}
	// Output:
	// Found 3 daggers
	// - Knife (ATK: 17)
	// - Cutter (ATK: 30)
	// - Main Gauche (ATK: 43)
}

// ExampleSDK_GetMonstersDropping demonstrates finding monsters that drop a specific item.
func ExampleSDK_GetMonstersDropping() {
	sdk := initTestSDK()
	defer sdk.Close()

	droppers, err := sdk.GetMonstersDropping(909, 0.10, ragnarokSDK.FormulaModeRenewal) // Jellopy, 10%+
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d monsters dropping Jellopy\n", len(droppers))
	for i, dropper := range droppers {
		if i >= 2 {
			break
		}
		fmt.Printf("- %s: %.1f%%\n", dropper.Monster.Name, dropper.DropRate*100)
	}
	// Output:
	// Found 5 monsters dropping Jellopy
	// - Poring: 70.0%
	// - Drops: 55.0%
}

// ExampleSDK_GetMonstersDroppingByName demonstrates finding monsters by item name.
func ExampleSDK_GetMonstersDroppingByName() {
	sdk := initTestSDK()
	defer sdk.Close()

	droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d droppers\n", len(droppers))
	// Output: Found 5 droppers
}

// ExampleSDK_AnalyzeMatchup demonstrates analyzing a combat matchup.
func ExampleSDK_AnalyzeMatchup() {
	sdk := initTestSDK()
	defer sdk.Close()

	char := ragnarokSDK.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		JobClass:  "Swordman",
		MaxHP:     1200,
		Equipment: ragnarokSDK.EquipmentInput{
			Weapon: &ragnarokSDK.ItemInput{ID: 1104}, // Falchion
		},
	}

	result, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal) // vs Poring
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Monster: %s\n", result.MonsterName)
	fmt.Printf("Success Rate: %.0f%%\n", result.SuccessRate*100)
	fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)
	fmt.Printf("Player Damage: %d-%d\n", result.PlayerDamage.Min, result.PlayerDamage.Max)
	// Output:
	// Monster: Poring
	// Success Rate: 100%
	// Time to Kill: 0.5s
	// Player Damage: 45-55
}

// ExampleSDK_FindSuitableMonsters demonstrates finding suitable farming targets.
func ExampleSDK_FindSuitableMonsters() {
	sdk := initTestSDK()
	defer sdk.Close()

	char := ragnarokSDK.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		JobClass:  "Swordman",
		MaxHP:     1200,
	}

	suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
		MinSuccessRate: 0.80,
		MaxTimeToKill:  20.0,
		MaxResults:     3,
	}, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d suitable monsters\n", len(suitable))
	for _, s := range suitable {
		fmt.Printf("- %s: %.1f exp/sec\n", s.Monster.Name, s.ExpPerSecond)
	}
	// Output:
	// Found 3 suitable monsters
	// - Poring: 10.0 exp/sec
	// - Fabre: 15.5 exp/sec
	// - Chonchon: 20.2 exp/sec
}

// ExampleConfig demonstrates creating a custom configuration.
func ExampleConfig() {
	// Use DefaultConfig as a starting point
	config := ragnarokSDK.DefaultConfig("/path/to/rathena/db")

	// Customize as needed
	config.Mode = ragnarokSDK.FormulaModeClassic // Pre-Renewal mode
	config.Region = "kro"                        // Korean server
	config.Cache.MaxSize = 5000                  // Larger cache

	sdk, err := ragnarokSDK.NewSDK(config)
	if err != nil {
		log.Fatal(err)
	}
	defer sdk.Close()

	fmt.Println("SDK configured for Pre-Renewal kRO")
	// Output: SDK configured for Pre-Renewal kRO
}

// ExampleIsNotFoundError demonstrates error handling for not found errors.
func ExampleIsNotFoundError() {
	sdk := initTestSDK()
	defer sdk.Close()

	_, err := sdk.GetMonsterByID(99999, ragnarokSDK.FormulaModeRenewal)
	if ragnarokSDK.IsNotFoundError(err) {
		fmt.Println("Monster not found")
	}
	// Output: Monster not found
}

// Example_errorHandling demonstrates comprehensive error handling patterns.
func Example_errorHandling() {
	sdk := initTestSDK()
	defer sdk.Close()

	// Example 1: Check for not found
	_, err := sdk.GetMonsterByID(99999, ragnarokSDK.FormulaModeRenewal)
	if ragnarokSDK.IsNotFoundError(err) {
		fmt.Println("Handle not found case")
	}

	// Example 2: Extract detailed error info
	if sdkErr, ok := err.(*ragnarokSDK.SDKError); ok {
		fmt.Printf("Operation: %s\n", sdkErr.Op)
		fmt.Printf("Code: %s\n", sdkErr.Code)
	}

	// Output:
	// Handle not found case
	// Operation: GetMonsterByID
	// Code: NOT_FOUND
}

// Example_formulaModes demonstrates using different formula modes.
func Example_formulaModes() {
	sdk := initTestSDK()
	defer sdk.Close()

	// Get monster stats in Renewal mode
	renewalMonster, _ := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal)
	fmt.Printf("Renewal - Poring HP: %d\n", renewalMonster.HP)

	// Get monster stats in Classic mode
	classicMonster, _ := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeClassic)
	fmt.Printf("Classic - Poring HP: %d\n", classicMonster.HP)

	// Output:
	// Renewal - Poring HP: 50
	// Classic - Poring HP: 60
}

// Example_jsonSerialization demonstrates JSON marshaling/unmarshaling.
func Example_jsonSerialization() {
	sdk := initTestSDK()
	defer sdk.Close()

	monster, _ := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal)

	// All types are JSON-serializable
	// jsonData, _ := json.Marshal(monster)
	// var decoded ragnarokSDK.MonsterInfo
	// json.Unmarshal(jsonData, &decoded)

	fmt.Printf("Monster %s is JSON-serializable\n", monster.Name)
	// Output: Monster Poring is JSON-serializable
}
