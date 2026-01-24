/*
Package ragnarokSDK provides a pure data API for Ragnarok Online combat analysis.

This SDK loads rAthena database files and performs combat calculations without
making recommendations or strategic decisions. It returns factual data for
LLM-based decision making.

# Overview

The SDK supports both Renewal (Re:Start) and Pre-Renewal (Classic) game modes
through runtime FormulaMode selection. All methods accept a FormulaMode parameter
to seamlessly switch between these two calculation systems.

# Core Principles

  - Pure Data: Returns only factual data, never recommendations
  - Type-Safe: No interface{} or map[string]interface{} in public API
  - JSON-Serializable: All types marshal/unmarshal cleanly
  - Thread-Safe: Safe for concurrent reads after initialization
  - Well-Documented: Godoc comments on all types and fields
  - Formula Modes: Runtime switching between Renewal and Classic formulas

# Features

  - Monster and Item Querying: Look up game entities by ID, name, or Aegis name
  - Advanced Search: Filter monsters and items by multiple criteria with pagination and sorting
  - Drop Source Analysis: Find monsters that drop specific items, sorted by drop rate
  - Combat Matchup Analysis: Calculate detailed fight statistics including damage, hit rates, time-to-kill, and survival probability
  - Hunting Optimization: Find suitable monsters based on character stats and efficiency criteria

# Quick Start

Initialize the SDK with configuration:

	sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
		RathenaDBPath: "/path/to/rathena/db",
		Mode:          "re",      // Renewal mode
		Region:        "iro",     // iRO formulas
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer sdk.Close()

# Monster Lookup

Look up monsters by ID, name, or Aegis name:

	monster, err := sdk.GetMonsterByID(1002, ragnarokSDK.FormulaModeRenewal) // Poring
	monster, err := sdk.GetMonsterByName("Poring", ragnarokSDK.FormulaModeRenewal)
	monster, err := sdk.GetMonsterByAegisName("PORING", ragnarokSDK.FormulaModeRenewal)

# Monster Search

Search monsters with filters:

	results, err := sdk.SearchMonsters(ragnarokSDK.MonsterSearchQuery{
		MinLevel: 10,
		MaxLevel: 20,
		Elements: []string{"Fire"},
		Races:    []string{"Demon"},
		SortBy:   "base_exp",
	}, ragnarokSDK.FormulaModeRenewal)

# Item Lookup

Look up items by ID, name, or Aegis name:

	item, err := sdk.GetItemByID(1201, ragnarokSDK.FormulaModeRenewal) // Knife
	item, err := sdk.GetItemByName("Knife", ragnarokSDK.FormulaModeRenewal)

# Item Search

Search items with filters:

	weapons, err := sdk.SearchItems(ragnarokSDK.ItemSearchQuery{
		Type:      "Weapon",
		SubType:   "Dagger",
		MinAttack: 30,
		SortBy:    "attack",
	}, ragnarokSDK.FormulaModeRenewal)

# Drop Source Search

Find monsters that drop a specific item:

	droppers, err := sdk.GetMonstersDropping(909, 0.10, ragnarokSDK.FormulaModeRenewal) // Jellopy, 10%+
	droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10, ragnarokSDK.FormulaModeRenewal)

# Matchup Analysis

Analyze combat between character and monster:

	char := ragnarokSDK.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		STR: 35, AGI: 20, VIT: 25,
		INT: 1,  DEX: 25, LUK: 1,
		JobClass:  "Swordman",
		MaxHP:     1200,
		Equipment: ragnarokSDK.EquipmentInput{
			Weapon: &ragnarokSDK.ItemInput{ID: 1104}, // Falchion
		},
	}

	result, err := sdk.AnalyzeMatchup(char, 1002, ragnarokSDK.FormulaModeRenewal) // vs Poring

	fmt.Printf("Success Rate: %.1f%%\n", result.SuccessRate*100)
	fmt.Printf("Time to Kill: %.1fs\n", result.TimeToKill)

# Find Suitable Monsters

Find monsters suitable for farming:

	suitable, err := sdk.FindSuitableMonsters(char, ragnarokSDK.SuitabilityCriteria{
		MinSuccessRate: 0.80,
		MaxTimeToKill:  20.0,
		MaxResults:     10,
	}, ragnarokSDK.FormulaModeRenewal)

	for _, s := range suitable {
		fmt.Printf("%s: %.1f exp/sec\n", s.Monster.Name, s.ExpPerSecond)
	}

# Formula Modes

The SDK supports both Renewal (RE) and Pre-Renewal (Pre-RE) formulas:

  - Renewal (RE): Post-Episode 13.1 mechanics
  - Pre-Renewal (Pre-RE): Classic RO mechanics

Configure via Config.Mode: "re" or "pre-re"

# Regional Variants

The SDK supports regional formula variations:

  - iRO: International Ragnarok Online
  - kRO: Korean Ragnarok Online
  - jRO: Japanese Ragnarok Online

Configure via Config.Region: "iro", "kro", or "jro"

# Error Handling

All methods return errors for invalid inputs:

	monster, err := sdk.GetMonsterByID(99999, ragnarokSDK.FormulaModeRenewal)
	if err != nil {
		if ragnarokSDK.IsNotFoundError(err) {
			// Handle not found
		}
		// Handle other errors
	}

# JSON Serialization

All public types are JSON-serializable:

	jsonData, err := json.Marshal(monster)

	var decoded ragnarokSDK.MonsterInfo
	err = json.Unmarshal(jsonData, &decoded)

# Thread Safety

The SDK is thread-safe for concurrent reads after initialization.
Multiple goroutines can safely call SDK methods simultaneously.

# Performance

Typical performance characteristics:
  - Monster/Item lookup: < 1ms
  - Search operations: < 100ms
  - Matchup analysis: < 5ms
  - Cached operations: < 1ms

# Pure Data Design

The SDK returns ONLY factual data, never recommendations:

	✓ "Success rate: 85%"
	✓ "Time to kill: 12.3 seconds"
	✓ "Drop rate: 0.45 (45%)"

	✗ "This is a good monster to hunt"
	✗ "You should farm here"
	✗ "This equipment is better"

Strategic decisions are left to the LLM consumer.
*/
package ragnarokSDK
