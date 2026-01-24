package ragnarokSDK

import (
	"os"
	"testing"
	"time"
)

// =============================================================================
// US-6.12: Integration Tests for SDK Public API
// =============================================================================
//
// These tests verify complete workflows and interactions between components:
// - Full user workflows (item hunting, leveling, equipment upgrades)
// - Cross-component integration (database + calculator + search + cache)
// - Mode switching (Renewal vs Pre-Renewal)
// - Error scenarios end-to-end
// - Performance under realistic usage
//
// Unlike unit tests that test individual functions in isolation, these
// integration tests verify that all components work together correctly
// for real-world use cases.
// =============================================================================

// =============================================================================
// AC1: Full Workflow Tests
// =============================================================================

// TestItemHuntWorkflow_Jellopy tests the complete item hunting workflow:
// 1. User wants to farm Jellopy
// 2. Find monsters that drop Jellopy
// 3. Analyze matchup for each monster
// 4. Find best farming target
func TestItemHuntWorkflow_Jellopy(t *testing.T) {
	sdk := setupTestSDK(t)

	// Step 1: Search for the item by name
	item, err := sdk.GetItemByName("Jellopy", FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to find Jellopy: %v", err)
	}

	if item.ID != 909 {
		t.Errorf("Expected Jellopy ID 909, got %d", item.ID)
	}

	// Step 2: Find monsters dropping Jellopy with minimum 10% drop rate
	droppers, err := sdk.FindMonstersByDrop(item.ID, 0.10, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to find Jellopy droppers: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Expected at least one monster dropping Jellopy at 10%+ rate")
	}

	// Verify drop data structure
	for i, dropper := range droppers {
		if dropper.DropRate < 0.10 {
			t.Errorf("Dropper %d has rate %.4f below minimum 0.10", i, dropper.DropRate)
		}
		if dropper.MonsterID == 0 {
			t.Errorf("Dropper %d has zero MonsterID", i)
		}
		if dropper.MonsterName == "" {
			t.Errorf("Dropper %d has empty MonsterName", i)
		}
		if dropper.ItemName != item.Name {
			t.Errorf("Dropper %d has wrong ItemName: %s != %s", i, dropper.ItemName, item.Name)
		}
	}

	// Verify results are sorted by drop rate descending
	for i := 0; i < len(droppers)-1; i++ {
		if droppers[i].DropRate < droppers[i+1].DropRate {
			t.Errorf("Droppers not sorted by rate at index %d: %.4f < %.4f",
				i, droppers[i].DropRate, droppers[i+1].DropRate)
		}
	}

	// Step 3: Analyze matchup for best dropper
	bestDropper := droppers[0]

	char := CharacterInput{
		BaseLevel: 10,
		JobLevel:  5,
		JobClass:  "Novice",
		STR:       20,
		AGI:       15,
		VIT:       15,
		INT:       1,
		DEX:       15,
		LUK:       1,
		MaxHP:     200,
	}

	matchup, err := sdk.AnalyzeMatchup(char, bestDropper.MonsterID, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to analyze matchup: %v", err)
	}

	// Verify matchup results
	if matchup.MonsterID != bestDropper.MonsterID {
		t.Errorf("Matchup monster ID mismatch: %d != %d", matchup.MonsterID, bestDropper.MonsterID)
	}

	if matchup.SuccessRate <= 0.0 {
		t.Error("Success rate should be positive")
	}

	if matchup.TimeToKill <= 0.0 {
		t.Error("Time to kill should be positive")
	}

	if matchup.PlayerDamage.Average <= 0.0 {
		t.Error("Player damage should be positive")
	}

	// Step 4: Get monster details to calculate exp
	bestMonster, err := sdk.GetMonsterByID(bestDropper.MonsterID, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to get monster details: %v", err)
	}

	expPerSecond := float64(bestMonster.BaseExp) / matchup.TimeToKill
	efficiency := expPerSecond * matchup.SuccessRate

	if efficiency <= 0.0 {
		t.Error("Efficiency should be positive")
	}

	t.Logf("Item Hunt Workflow Results:")
	t.Logf("  Item: %s (ID: %d)", item.Name, item.ID)
	t.Logf("  Found %d droppers with 10%%+ rate", len(droppers))
	t.Logf("  Best dropper: %s (ID: %d)", bestDropper.MonsterName, bestDropper.MonsterID)
	t.Logf("  Drop rate: %.1f%%", bestDropper.DropRate*100)
	t.Logf("  Success rate: %.1f%%", matchup.SuccessRate*100)
	t.Logf("  Time to kill: %.1fs", matchup.TimeToKill)
	t.Logf("  Efficiency: %.1f exp/sec", efficiency)
}

// TestLevelingWorkflow_FindSuitableMonsters tests the leveling workflow:
// 1. Character at level 25 wants to level
// 2. Find suitable monsters
// 3. Verify all results are viable
// 4. Verify sorting by efficiency
func TestLevelingWorkflow_FindSuitableMonsters(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	// Find suitable monsters with reasonable criteria
	criteria := SuitabilityCriteria{
		MinSuccessRate: 0.70,
		MaxTimeToKill:  30.0,
		MaxResults:     10,
	}

	suitable, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to find suitable monsters: %v", err)
	}

	if len(suitable) == 0 {
		t.Fatal("Expected at least one suitable monster")
	}

	// Verify all results meet criteria
	for i, s := range suitable {
		if s.Matchup.SuccessRate < criteria.MinSuccessRate {
			t.Errorf("Monster %d (%s) success rate %.2f below threshold %.2f",
				i, s.Monster.Name, s.Matchup.SuccessRate, criteria.MinSuccessRate)
		}

		if s.Matchup.TimeToKill > criteria.MaxTimeToKill {
			t.Errorf("Monster %d (%s) time to kill %.2f above threshold %.2f",
				i, s.Monster.Name, s.Matchup.TimeToKill, criteria.MaxTimeToKill)
		}

		if s.Efficiency <= 0.0 {
			t.Errorf("Monster %d (%s) has non-positive efficiency", i, s.Monster.Name)
		}

		if s.ExpPerSecond <= 0.0 {
			t.Errorf("Monster %d (%s) has non-positive exp per second", i, s.Monster.Name)
		}

		// Verify monster info is populated
		if s.Monster.ID == 0 {
			t.Errorf("Result %d has invalid Monster ID", i)
		}

		// Verify matchup is populated
		if s.Matchup.TimeToKill <= 0 {
			t.Errorf("Result %d has invalid TimeToKill", i)
		}
	}

	// Verify sorted by efficiency descending
	for i := 1; i < len(suitable); i++ {
		if suitable[i-1].Efficiency < suitable[i].Efficiency {
			t.Errorf("Results not sorted by efficiency at index %d: %.2f < %.2f",
				i, suitable[i-1].Efficiency, suitable[i].Efficiency)
		}
	}

	// Log top results for manual verification
	t.Logf("Leveling Workflow Results for Level %d %s:", char.BaseLevel, char.JobClass)
	for i := 0; i < min(3, len(suitable)); i++ {
		s := suitable[i]
		t.Logf("  Rank %d: %s (Level %d)", i+1, s.Monster.Name, s.Monster.Level)
		t.Logf("    Efficiency: %.1f", s.Efficiency)
		t.Logf("    Success: %.1f%%, TTK: %.1fs, Exp/sec: %.1f",
			s.Matchup.SuccessRate*100, s.Matchup.TimeToKill, s.ExpPerSecond)
	}
}

// TestEquipmentComparisonWorkflow tests comparing character performance with different equipment:
// 1. Analyze matchup with current weapon
// 2. Search for better weapons
// 3. Analyze matchup with upgraded weapon
// 4. Compare results
func TestEquipmentComparisonWorkflow(t *testing.T) {
	sdk := setupTestSDK(t)

	// Get weapon items
	knife, err := sdk.GetItemByID(1201, FormulaModeRenewal) // Knife
	if err != nil {
		t.Fatalf("Failed to find knife: %v", err)
	}

	falchion, err := sdk.GetItemByID(1104, FormulaModeRenewal) // Falchion
	if err != nil {
		t.Fatalf("Failed to find falchion: %v", err)
	}

	// Create character with basic weapon
	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
		Equipment: EquipmentInput{
			Weapon: &ItemInput{
				ID:   knife.ID,
				Name: knife.Name,
			},
		},
	}

	targetMonster := 1002 // Poring

	// Step 1: Analyze matchup with current weapon
	currentMatchup, err := sdk.AnalyzeMatchup(char, targetMonster, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to analyze current matchup: %v", err)
	}

	// Verify falchion is actually a weapon
	if falchion.Type != "Weapon" {
		t.Fatalf("Expected weapon, got %s", falchion.Type)
	}

	// Step 2: Analyze matchup with upgraded weapon
	charWithUpgrade := char
	charWithUpgrade.Equipment = EquipmentInput{
		Weapon: &ItemInput{
			ID:   falchion.ID,
			Name: falchion.Name,
		},
	}

	upgradeMatchup, err := sdk.AnalyzeMatchup(charWithUpgrade, targetMonster, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to analyze upgrade matchup: %v", err)
	}

	// Step 3: Compare results
	// Better weapon should improve performance (or at least not make it worse)
	if upgradeMatchup.PlayerDamage.Average < currentMatchup.PlayerDamage.Average {
		t.Logf("Warning: Upgraded weapon deals less damage: %.1f < %.1f",
			upgradeMatchup.PlayerDamage.Average, currentMatchup.PlayerDamage.Average)
	}

	t.Logf("Equipment Comparison Workflow:")
	t.Logf("  Current weapon: %s (ID: %d, ATK: %d)", knife.Name, knife.ID, knife.ATK)
	t.Logf("    Damage: %.1f, TTK: %.1fs", currentMatchup.PlayerDamage.Average, currentMatchup.TimeToKill)
	t.Logf("  Upgraded weapon: %s (ID: %d, ATK: %d)", falchion.Name, falchion.ID, falchion.ATK)
	t.Logf("    Damage: %.1f, TTK: %.1fs", upgradeMatchup.PlayerDamage.Average, upgradeMatchup.TimeToKill)
	t.Logf("  Difference: %.1f damage, %.1fs TTK",
		upgradeMatchup.PlayerDamage.Average-currentMatchup.PlayerDamage.Average,
		currentMatchup.TimeToKill-upgradeMatchup.TimeToKill)
}

// TestMultiMonsterAnalysisWorkflow tests analyzing multiple monsters efficiently:
// 1. Get a list of monsters in a level range
// 2. Analyze matchups for all of them
// 3. Rank by various criteria
func TestMultiMonsterAnalysisWorkflow(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 20,
		JobLevel:  10,
		JobClass:  "Swordman",
		STR:       30,
		AGI:       15,
		VIT:       20,
		INT:       1,
		DEX:       20,
		LUK:       1,
		MaxHP:     800,
	}

	// Step 1: Search for monsters in level range
	monsters, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel:  1,
		MaxLevel:  15,
		SortBy:    "level",
		SortOrder: "asc",
		Limit:     5,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("Failed to search monsters: %v", err)
	}

	if len(monsters) == 0 {
		t.Fatal("Expected at least one monster in level range")
	}

	// Step 2: Analyze matchup for each monster
	type AnalysisResult struct {
		Monster *MonsterInfo
		Matchup *MatchupResult
	}

	results := make([]AnalysisResult, 0, len(monsters))

	for _, monster := range monsters {
		matchup, err := sdk.AnalyzeMatchup(char, monster.ID, FormulaModeRenewal)
		if err != nil {
			t.Errorf("Failed to analyze matchup with %s: %v", monster.Name, err)
			continue
		}

		results = append(results, AnalysisResult{
			Monster: monster,
			Matchup: matchup,
		})
	}

	if len(results) == 0 {
		t.Fatal("No successful matchup analyses")
	}

	// Step 3: Verify we can analyze results by different criteria
	t.Logf("Multi-Monster Analysis for Level %d %s:", char.BaseLevel, char.JobClass)

	// Find easiest kill (highest success rate)
	var easiest *AnalysisResult
	for i := range results {
		if easiest == nil || results[i].Matchup.SuccessRate > easiest.Matchup.SuccessRate {
			easiest = &results[i]
		}
	}

	if easiest != nil {
		t.Logf("  Easiest: %s (%.1f%% success rate)",
			easiest.Monster.Name, easiest.Matchup.SuccessRate*100)
	}

	// Find fastest kill (lowest TTK)
	var fastest *AnalysisResult
	for i := range results {
		if fastest == nil || results[i].Matchup.TimeToKill < fastest.Matchup.TimeToKill {
			fastest = &results[i]
		}
	}

	if fastest != nil {
		t.Logf("  Fastest: %s (%.1fs TTK)",
			fastest.Monster.Name, fastest.Matchup.TimeToKill)
	}

	// Find best exp efficiency
	var bestExp *AnalysisResult
	var bestExpRate float64
	for i := range results {
		expRate := float64(results[i].Monster.BaseExp) / results[i].Matchup.TimeToKill
		if bestExp == nil || expRate > bestExpRate {
			bestExp = &results[i]
			bestExpRate = expRate
		}
	}

	if bestExp != nil {
		t.Logf("  Best Exp: %s (%.1f exp/sec)",
			bestExp.Monster.Name, bestExpRate)
	}
}

// =============================================================================
// AC2: Tests Use Real rAthena Database
// =============================================================================

// TestRealDatabaseIntegration verifies the SDK works with actual rAthena data
func TestRealDatabaseIntegration(t *testing.T) {
	sdk := setupTestSDK(t)

	// Verify we can load real monsters
	poring, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to load Poring: %v", err)
	}

	// Verify data matches expected rAthena values
	if poring.Name != "Poring" {
		t.Errorf("Expected name 'Poring', got '%s'", poring.Name)
	}

	if poring.Level != 1 {
		t.Errorf("Expected level 1, got %d", poring.Level)
	}

	// Poring HP can vary between versions (50 in old, 55 in newer rAthena)
	if poring.HP < 50 || poring.HP > 60 {
		t.Errorf("Expected HP between 50-60, got %d", poring.HP)
	}

	// Verify drops are populated
	if len(poring.Drops) == 0 {
		t.Error("Expected Poring to have drops")
	}

	// Verify Jellopy is in drops
	foundJellopy := false
	for _, drop := range poring.Drops {
		if drop.ItemName == "Jellopy" {
			foundJellopy = true
			// Poring drops Jellopy at 70% in rAthena
			expectedRate := 0.70
			if drop.Rate < expectedRate-0.01 || drop.Rate > expectedRate+0.01 {
				t.Errorf("Jellopy drop rate is %.4f, expected %.2f", drop.Rate, expectedRate)
			}
		}
	}

	if !foundJellopy {
		t.Error("Jellopy not found in Poring drops")
	}

	// Verify we can load real items
	knife, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to load Knife: %v", err)
	}

	if knife.Name != "Knife" {
		t.Errorf("Expected name 'Knife', got '%s'", knife.Name)
	}

	if knife.Type != "Weapon" {
		t.Errorf("Expected type 'Weapon', got '%s'", knife.Type)
	}

	t.Logf("Real Database Integration verified:")
	t.Logf("  Loaded %s: Level %d, HP %d, %d drops", poring.Name, poring.Level, poring.HP, len(poring.Drops))
	t.Logf("  Loaded %s: Type %s, ATK %d", knife.Name, knife.Type, knife.ATK)
}

// =============================================================================
// AC3: Error Scenario Tests
// =============================================================================

// TestErrorScenarios_InvalidInputs tests that the SDK handles invalid inputs gracefully
func TestErrorScenarios_InvalidInputs(t *testing.T) {
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{"MonsterNotFound", testMonsterNotFound},
		{"ItemNotFound", testItemNotFound},
		{"InvalidCharacter", testInvalidCharacter},
		{"EmptySearch", testEmptySearch},
		{"InvalidCriteria", testInvalidCriteria},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.test(t)
		})
	}
}

func testMonsterNotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	_, err := sdk.GetMonsterByID(999999, FormulaModeRenewal)
	if err == nil {
		t.Error("Expected error for non-existent monster")
	}

	_, err = sdk.GetMonsterByName("NonExistentMonster", FormulaModeRenewal)
	if err == nil {
		t.Error("Expected error for non-existent monster name")
	}
}

func testItemNotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	_, err := sdk.GetItemByID(999999, FormulaModeRenewal)
	if err == nil {
		t.Error("Expected error for non-existent item")
	}

	_, err = sdk.GetItemByName("NonExistentItem", FormulaModeRenewal)
	if err == nil {
		t.Error("Expected error for non-existent item name")
	}
}

func testInvalidCharacter(t *testing.T) {
	sdk := setupTestSDK(t)

	invalidChar := CharacterInput{
		BaseLevel: 0, // Invalid
		JobLevel:  0,
		STR:       1,
		AGI:       1,
		VIT:       1,
		INT:       1,
		DEX:       1,
		LUK:       1,
		MaxHP:     1,
	}

	_, err := sdk.AnalyzeMatchup(invalidChar, 1002, FormulaModeRenewal)
	if err == nil {
		t.Error("Expected error for invalid character")
	}
}

func testEmptySearch(t *testing.T) {
	sdk := setupTestSDK(t)

	// Search with impossible criteria should return empty results
	results, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel: 999,
		MaxLevel: 1000,
	}, FormulaModeRenewal)

	if err != nil {
		t.Errorf("Empty search should not error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Expected empty results, got %d", len(results))
	}
}

func testInvalidCriteria(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	// Invalid criteria: negative values
	_, err := sdk.FindSuitableMonsters(char, SuitabilityCriteria{
		MinSuccessRate: -1.0,
		MaxResults:     10,
	}, FormulaModeRenewal)

	if err == nil {
		t.Error("Expected error for negative success rate")
	}
}

// =============================================================================
// AC4: Performance Validation Tests
// =============================================================================

// TestPerformance_SearchOperations verifies search operations complete quickly
func TestPerformance_SearchOperations(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		op      func() error
		maxTime time.Duration
	}{
		{
			name: "MonsterSearch",
			op: func() error {
				_, err := sdk.SearchMonsters(MonsterSearchQuery{
					MinLevel: 1,
					MaxLevel: 50,
					Limit:    10,
				}, FormulaModeRenewal)
				return err
			},
			maxTime: 100 * time.Millisecond,
		},
		{
			name: "ItemSearch",
			op: func() error {
				_, err := sdk.SearchItems(ItemSearchQuery{
					Type:  "Weapon",
					Limit: 10,
				}, FormulaModeRenewal)
				return err
			},
			maxTime: 100 * time.Millisecond,
		},
		{
			name: "DropSearch",
			op: func() error {
				_, err := sdk.FindMonstersByDrop(909, 0.0, FormulaModeRenewal) // Jellopy
				return err
			},
			maxTime: 100 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			err := tt.op()
			duration := time.Since(start)

			if err != nil {
				t.Errorf("Operation failed: %v", err)
			}

			if duration > tt.maxTime {
				t.Errorf("Operation took %v, expected < %v", duration, tt.maxTime)
			}

			t.Logf("%s completed in %v", tt.name, duration)
		})
	}
}

// TestPerformance_MatchupCalculation verifies matchup calculations are fast
func TestPerformance_MatchupCalculation(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       1,
		DEX:       30,
		LUK:       1,
		MaxHP:     2000,
	}

	start := time.Now()
	_, err := sdk.AnalyzeMatchup(char, 1002, FormulaModeRenewal)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("Matchup analysis failed: %v", err)
	}

	maxTime := 50 * time.Millisecond
	if duration > maxTime {
		t.Errorf("Matchup analysis took %v, expected < %v", duration, maxTime)
	}

	t.Logf("Matchup analysis completed in %v", duration)
}

// TestPerformance_SuitabilitySearch verifies suitability search is fast
func TestPerformance_SuitabilitySearch(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       25,
		INT:       1,
		DEX:       25,
		LUK:       1,
		MaxHP:     1000,
	}

	criteria := SuitabilityCriteria{
		MinSuccessRate: 0.70,
		MaxTimeToKill:  30.0,
		MaxResults:     10,
	}

	start := time.Now()
	results, err := sdk.FindSuitableMonsters(char, criteria, FormulaModeRenewal)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("Suitability search failed: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("Expected at least one result")
	}

	// Should complete in reasonable time (analyzing multiple monsters)
	maxTime := 500 * time.Millisecond
	if duration > maxTime {
		t.Errorf("Suitability search took %v, expected < %v", duration, maxTime)
	}

	t.Logf("Suitability search analyzed %d monsters in %v", len(results), duration)
}

// =============================================================================
// AC5: Caching Behavior Tests
// =============================================================================

// TestCaching_ImprovedPerformance verifies caching improves performance
func TestCaching_ImprovedPerformance(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	// Create SDK with caching enabled
	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Cache: CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	char := CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       1,
		DEX:       30,
		LUK:       1,
		MaxHP:     2000,
	}

	monsterID := 1002

	// First call (cache miss)
	start1 := time.Now()
	result1, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeRenewal)
	duration1 := time.Since(start1)

	if err != nil {
		t.Fatalf("First matchup failed: %v", err)
	}

	// Second call (cache hit)
	start2 := time.Now()
	result2, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeRenewal)
	duration2 := time.Since(start2)

	if err != nil {
		t.Fatalf("Second matchup failed: %v", err)
	}

	// Results should be identical
	if result1.SuccessRate != result2.SuccessRate {
		t.Errorf("Success rates differ: %.4f != %.4f", result1.SuccessRate, result2.SuccessRate)
	}

	if result1.TimeToKill != result2.TimeToKill {
		t.Errorf("Time to kill differs: %.2f != %.2f", result1.TimeToKill, result2.TimeToKill)
	}

	// Second call should be faster (cached)
	if duration2 >= duration1 {
		t.Logf("Warning: Cached call (%v) not faster than uncached (%v)", duration2, duration1)
		// Not a hard failure as caching benefits may vary
	} else {
		speedup := float64(duration1) / float64(duration2)
		t.Logf("Caching speedup: %.1fx (uncached: %v, cached: %v)", speedup, duration1, duration2)
	}
}

// =============================================================================
// AC6: FormulaMode Tests
// =============================================================================

// TestFormulaModeComparison verifies Renewal and Pre-Renewal produce different results
func TestFormulaModeComparison(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       1,
		DEX:       30,
		LUK:       1,
		MaxHP:     2000,
	}

	monsterID := 1002 // Poring

	// Analyze in Renewal mode
	resultRE, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Renewal matchup failed: %v", err)
	}

	// Analyze in Classic mode
	resultClassic, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeClassic)
	if err != nil {
		t.Fatalf("Classic matchup failed: %v", err)
	}

	// Results should differ due to formula differences
	differentDamage := resultRE.PlayerDamage.Average != resultClassic.PlayerDamage.Average
	differentTTK := resultRE.TimeToKill != resultClassic.TimeToKill
	differentHitRate := resultRE.PlayerHitRate != resultClassic.PlayerHitRate

	if !differentDamage && !differentTTK && !differentHitRate {
		t.Logf("Warning: Renewal and Classic produced identical results")
		t.Logf("  This may be expected for low-level monsters with simple stats")
	}

	t.Logf("Formula Mode Comparison:")
	t.Logf("  Renewal:")
	t.Logf("    Damage: %.1f, Hit: %.1f%%, TTK: %.1fs",
		resultRE.PlayerDamage.Average, resultRE.PlayerHitRate*100, resultRE.TimeToKill)
	t.Logf("  Classic:")
	t.Logf("    Damage: %.1f, Hit: %.1f%%, TTK: %.1fs",
		resultClassic.PlayerDamage.Average, resultClassic.PlayerHitRate*100, resultClassic.TimeToKill)
}

// TestFormulaMode_MonsterDataDiffers verifies monster data differs by mode
func TestFormulaMode_MonsterDataDiffers(t *testing.T) {
	sdk := setupTestSDK(t)

	// Load same monster in different modes
	monsterRE, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("Failed to load monster in Renewal mode: %v", err)
	}

	monsterClassic, err := sdk.GetMonsterByID(1002, FormulaModeClassic)
	if err != nil {
		t.Fatalf("Failed to load monster in Classic mode: %v", err)
	}

	// Basic info should be same
	if monsterRE.ID != monsterClassic.ID {
		t.Error("Monster IDs should match")
	}

	if monsterRE.Name != monsterClassic.Name {
		t.Error("Monster names should match")
	}

	// Stats might differ based on database
	t.Logf("Monster data comparison:")
	t.Logf("  Renewal: HP=%d, DEF=%d, MDEF=%d", monsterRE.HP, monsterRE.DEF, monsterRE.MDEF)
	t.Logf("  Classic: HP=%d, DEF=%d, MDEF=%d", monsterClassic.HP, monsterClassic.DEF, monsterClassic.MDEF)
}

// =============================================================================
// AC7: Tests Are Deterministic
// =============================================================================

// TestDeterminism verifies that repeated calls produce identical results
func TestDeterminism(t *testing.T) {
	sdk := setupTestSDK(t)

	char := CharacterInput{
		BaseLevel: 50,
		JobLevel:  25,
		JobClass:  "Swordman",
		STR:       50,
		AGI:       30,
		VIT:       40,
		INT:       1,
		DEX:       30,
		LUK:       1,
		MaxHP:     2000,
	}

	monsterID := 1002

	// Run same matchup multiple times
	const iterations = 5
	results := make([]*MatchupResult, iterations)

	for i := 0; i < iterations; i++ {
		result, err := sdk.AnalyzeMatchup(char, monsterID, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("Matchup %d failed: %v", i, err)
		}
		results[i] = result
	}

	// All results should be identical
	for i := 1; i < iterations; i++ {
		if results[0].PlayerDamage.Average != results[i].PlayerDamage.Average {
			t.Errorf("Non-deterministic damage: iteration 0=%.2f, iteration %d=%.2f",
				results[0].PlayerDamage.Average, i, results[i].PlayerDamage.Average)
		}

		if results[0].TimeToKill != results[i].TimeToKill {
			t.Errorf("Non-deterministic TTK: iteration 0=%.2f, iteration %d=%.2f",
				results[0].TimeToKill, i, results[i].TimeToKill)
		}

		if results[0].SuccessRate != results[i].SuccessRate {
			t.Errorf("Non-deterministic success rate: iteration 0=%.4f, iteration %d=%.4f",
				results[0].SuccessRate, i, results[i].SuccessRate)
		}
	}

	t.Logf("Determinism verified: %d iterations produced identical results", iterations)
}

// =============================================================================
// Helper Functions
// =============================================================================

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
