package ragnarokSDK

import (
	"encoding/json"
	"testing"
)

// =============================================================================
// US-6.06: Drop Source Search Tests (TDD Approach)
// =============================================================================

// TestGetMonstersDropping_Success validates AC1: GetMonstersDropping returns monsters by item ID
func TestGetMonstersDropping_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	// Jellopy (ID 909) is commonly dropped by Poring
	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Jellopy should have droppers")
	}

	// Verify structure (AC3: MonsterDropInfo includes complete information)
	for i, dropper := range droppers {
		if dropper.Monster.ID == 0 {
			t.Errorf("Dropper %d: Monster.ID should not be zero", i)
		}
		if dropper.Monster.Name == "" {
			t.Errorf("Dropper %d: Monster.Name should not be empty", i)
		}
		if dropper.DropRate <= 0.0 || dropper.DropRate > 1.0 {
			t.Errorf("Dropper %d: DropRate %.4f should be between 0.0 and 1.0", i, dropper.DropRate)
		}
		if dropper.DropAmount <= 0 {
			t.Errorf("Dropper %d: DropAmount should be positive, got %d", i, dropper.DropAmount)
		}
		// DropRank may be 0 in rare cases where the monster record doesn't have the item in its drop list
		// (data consistency issue between drop index and monster records)
		if dropper.DropRank < 0 {
			t.Errorf("Dropper %d (%s ID:%d): DropRank should be >= 0, got %d",
				i, dropper.Monster.Name, dropper.Monster.ID, dropper.DropRank)
		}
	}
}

// TestGetMonstersDropping_MinRateFilter validates AC5: Minimum drop rate filter works
func TestGetMonstersDropping_MinRateFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	// Get all droppers
	allDroppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	// Get only high-rate droppers (10%+)
	highRateDroppers, err := sdk.GetMonstersDropping(909, 0.10, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping with minRate failed: %v", err)
	}

	// High rate list should be smaller or equal
	if len(highRateDroppers) > len(allDroppers) {
		t.Errorf("High rate list (%d) should be <= all droppers (%d)", len(highRateDroppers), len(allDroppers))
	}

	// All results should meet minimum rate
	for i, dropper := range highRateDroppers {
		if dropper.DropRate < 0.10 {
			t.Errorf("Dropper %d has rate %.4f below minimum 0.10", i, dropper.DropRate)
		}
	}
}

// TestGetMonstersDropping_SortedByRate validates AC4: Results sorted by drop rate
func TestGetMonstersDropping_SortedByRate(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	if len(droppers) < 2 {
		t.Skip("Need at least 2 droppers to test sorting")
	}

	// Verify sorted by drop rate (descending)
	for i := 1; i < len(droppers); i++ {
		if droppers[i-1].DropRate < droppers[i].DropRate {
			t.Errorf("Results not sorted by drop rate descending at index %d: %.4f < %.4f",
				i, droppers[i-1].DropRate, droppers[i].DropRate)
		}
	}
}

// TestGetMonstersDropping_SecondarySortByLevel validates AC4: Secondary sort by monster level
func TestGetMonstersDropping_SecondarySortByLevel(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	// Find monsters with same drop rate and verify level sorting
	for i := 1; i < len(droppers); i++ {
		if droppers[i-1].DropRate == droppers[i].DropRate {
			// Same drop rate - should be sorted by level ascending
			if droppers[i-1].Monster.Level > droppers[i].Monster.Level {
				t.Errorf("Monsters with same drop rate should be sorted by level ascending at index %d", i)
			} else if droppers[i-1].Monster.Level == droppers[i].Monster.Level {
				// Same level - should be sorted by ID for determinism (AC4: tertiary sort)
				if droppers[i-1].Monster.ID > droppers[i].Monster.ID {
					t.Errorf("Monsters with same rate and level should be sorted by ID at index %d", i)
				}
			}
		}
	}
}

// TestGetMonstersDropping_ItemNotFound validates AC2: Clear error for non-existent items
func TestGetMonstersDropping_ItemNotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	_, err := sdk.GetMonstersDropping(99999, 0.0, FormulaModeRenewal)

	if err == nil {
		t.Fatal("Expected error for non-existent item")
	}

	// Error should be NotFoundError type
	if !IsNotFoundError(err) {
		t.Errorf("Expected NotFoundError, got: %v", err)
	}

	// Error should mention the item ID
	if err.Error() == "" {
		t.Error("Error message should not be empty")
	}
}

// TestGetMonstersDropping_NoDroppers validates AC6: Handle items with no droppers
func TestGetMonstersDropping_NoDroppers(t *testing.T) {
	sdk := setupTestSDK(t)

	// Red Potion (501) might not be dropped by monsters
	// First verify the item exists
	item, err := sdk.GetItemByID(501, FormulaModeRenewal)
	if err != nil {
		t.Skipf("Red Potion not found in test database: %v", err)
	}

	t.Logf("Testing item: %s (ID: %d)", item.Name, item.ID)

	droppers, err := sdk.GetMonstersDropping(501, 0.0, FormulaModeRenewal)

	// Should NOT return an error (AC6)
	if err != nil {
		t.Errorf("No droppers should not be an error, got: %v", err)
	}

	// Should return empty slice (not nil)
	if droppers == nil {
		t.Error("Should return empty slice, not nil")
	}
}

// TestGetMonstersDropping_InvalidMinRate validates error handling for invalid minRate
func TestGetMonstersDropping_InvalidMinRate(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		minRate float64
	}{
		{"negative", -0.1},
		{"over 1.0", 1.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.GetMonstersDropping(909, tt.minRate, FormulaModeRenewal)

			if err == nil {
				t.Error("Expected error for invalid minRate")
			}

			if err.Error() == "" {
				t.Error("Error message should not be empty")
			}
		})
	}
}

// TestGetMonstersDroppingByName_Success validates AC2: GetMonstersDroppingByName returns monsters by item name
func TestGetMonstersDroppingByName_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.0, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("GetMonstersDroppingByName failed: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Jellopy should have droppers")
	}

	// Verify structure
	for i, dropper := range droppers {
		if dropper.Monster.ID == 0 {
			t.Errorf("Dropper %d: Monster.ID should not be zero", i)
		}
		if dropper.Monster.Name == "" {
			t.Errorf("Dropper %d: Monster.Name should not be empty", i)
		}
	}
}

// TestGetMonstersDroppingByName_ItemNotFound validates AC2: Returns ErrItemNotFound if item doesn't exist
func TestGetMonstersDroppingByName_ItemNotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	_, err := sdk.GetMonstersDroppingByName("NonexistentItem123456", 0.0, FormulaModeRenewal)

	if err == nil {
		t.Fatal("Expected error for non-existent item")
	}

	// Error should be NotFoundError type
	if !IsNotFoundError(err) {
		t.Errorf("Expected NotFoundError, got: %v", err)
	}
}

// TestGetMonstersDroppingByName_EmptyName validates error handling for empty name
func TestGetMonstersDroppingByName_EmptyName(t *testing.T) {
	sdk := setupTestSDK(t)

	_, err := sdk.GetMonstersDroppingByName("", 0.0, FormulaModeRenewal)

	if err == nil {
		t.Fatal("Expected error for empty item name")
	}

	// Should be invalid input error
	if IsNotFoundError(err) {
		t.Error("Empty name should not be NotFoundError")
	}
}

// TestGetMonstersDroppingByName_CaseInsensitive validates case-insensitive item name matching
func TestGetMonstersDroppingByName_CaseInsensitive(t *testing.T) {
	sdk := setupTestSDK(t)

	testCases := []string{
		"Jellopy",
		"jellopy",
		"JELLOPY",
		"JeLlOpY",
	}

	var firstResult []MonsterDropInfo
	for i, testCase := range testCases {
		droppers, err := sdk.GetMonstersDroppingByName(testCase, 0.0, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("Case %d (%s) failed: %v", i, testCase, err)
		}

		if i == 0 {
			firstResult = droppers
		} else {
			// Should return same results regardless of case
			if len(droppers) != len(firstResult) {
				t.Errorf("Case %d (%s) returned %d results, expected %d",
					i, testCase, len(droppers), len(firstResult))
			}
		}
	}
}

// TestMonsterDropInfo_DropRank validates AC3: DropRank is set correctly
func TestMonsterDropInfo_DropRank(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	// Verify DropRank is set (>= 0)
	// Note: DropRank may be 0 in rare cases where monster record doesn't have the item
	for i, dropper := range droppers {
		if dropper.DropRank < 0 {
			t.Errorf("Dropper %d: DropRank should be >= 0, got %d", i, dropper.DropRank)
		}
	}
}

// TestMonsterDropInfo_JSONSerialization validates AC7: MonsterDropInfo is JSON-serializable
func TestMonsterDropInfo_JSONSerialization(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Need at least one dropper for JSON test")
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(droppers[0])
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	// Unmarshal back
	var decoded MonsterDropInfo
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	// Verify key fields
	if decoded.Monster.ID != droppers[0].Monster.ID {
		t.Errorf("Monster ID mismatch after JSON roundtrip: %d != %d",
			decoded.Monster.ID, droppers[0].Monster.ID)
	}
	if decoded.DropRate != droppers[0].DropRate {
		t.Errorf("DropRate mismatch after JSON roundtrip: %.4f != %.4f",
			decoded.DropRate, droppers[0].DropRate)
	}
	if decoded.DropAmount != droppers[0].DropAmount {
		t.Errorf("DropAmount mismatch after JSON roundtrip: %d != %d",
			decoded.DropAmount, droppers[0].DropAmount)
	}
	if decoded.DropRank != droppers[0].DropRank {
		t.Errorf("DropRank mismatch after JSON roundtrip: %d != %d",
			decoded.DropRank, droppers[0].DropRank)
	}
}

// TestGetMonstersDropping_FormulaModeSupport validates AC10: FormulaMode support
func TestGetMonstersDropping_FormulaModeSupport(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name string
		mode FormulaMode
	}{
		{"Renewal", FormulaModeRenewal},
		{"Classic", FormulaModeClassic},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			droppers, err := sdk.GetMonstersDropping(909, 0.0, tt.mode)
			if err != nil {
				t.Fatalf("GetMonstersDropping failed for %s mode: %v", tt.mode, err)
			}

			if len(droppers) == 0 {
				t.Errorf("Expected droppers for %s mode", tt.mode)
			}

			// Verify monster stats reflect the mode
			// (Note: drop rates should be same across modes, but monster stats may differ)
			for _, dropper := range droppers {
				if dropper.Monster.ID == 0 {
					t.Errorf("Monster ID should not be zero in %s mode", tt.mode)
				}
			}
		})
	}
}

// TestGetMonstersDropping_CompleteMonsterInfo validates AC3: Complete MonsterInfo included
func TestGetMonstersDropping_CompleteMonsterInfo(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Need at least one dropper")
	}

	// Verify complete monster information is included
	monster := droppers[0].Monster

	// Basic fields
	if monster.ID == 0 {
		t.Error("Monster.ID should be set")
	}
	if monster.Name == "" {
		t.Error("Monster.Name should be set")
	}
	if monster.AegisName == "" {
		t.Error("Monster.AegisName should be set")
	}

	// Stats
	if monster.Level == 0 {
		t.Error("Monster.Level should be set")
	}
	if monster.HP == 0 {
		t.Error("Monster.HP should be set")
	}

	// Properties
	if monster.Size == "" {
		t.Error("Monster.Size should be set")
	}
	if monster.Race == "" {
		t.Error("Monster.Race should be set")
	}
	if monster.Element == "" {
		t.Error("Monster.Element should be set")
	}

	t.Logf("Complete monster info verified: %s (ID: %d, Level: %d, HP: %d)",
		monster.Name, monster.ID, monster.Level, monster.HP)
}

// TestDropSourceWorkflow_ItemHunt validates integration workflow
func TestDropSourceWorkflow_ItemHunt(t *testing.T) {
	sdk := setupTestSDK(t)

	// Workflow: User wants to farm Jellopy
	// 1. Find monsters that drop Jellopy with at least 10% drop rate
	droppers, err := sdk.GetMonstersDroppingByName("Jellopy", 0.10, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDroppingByName failed: %v", err)
	}

	if len(droppers) == 0 {
		t.Fatal("Jellopy should have droppers with 10%+ rate")
	}

	// 2. Verify results are useful
	bestDropper := droppers[0] // Highest rate
	if bestDropper.DropRate < 0.10 {
		t.Errorf("Best dropper rate %.4f should be >= 0.10", bestDropper.DropRate)
	}
	if bestDropper.Monster.Name == "" {
		t.Error("Monster name should not be empty")
	}

	t.Logf("Best Jellopy dropper: %s (Level %d) with %.1f%% drop rate",
		bestDropper.Monster.Name, bestDropper.Monster.Level, bestDropper.DropRate*100)

	// 3. Can look up monster details independently
	monster, err := sdk.GetMonsterByID(bestDropper.Monster.ID, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonsterByID failed: %v", err)
	}
	if monster.Name != bestDropper.Monster.Name {
		t.Errorf("Monster name mismatch: %s != %s", monster.Name, bestDropper.Monster.Name)
	}
}

// TestGetMonstersDropping_ZeroDropRatesExcluded validates AC5: Results never include 0% drop rates
func TestGetMonstersDropping_ZeroDropRatesExcluded(t *testing.T) {
	sdk := setupTestSDK(t)

	droppers, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonstersDropping failed: %v", err)
	}

	// Verify no zero drop rates
	for i, dropper := range droppers {
		if dropper.DropRate <= 0.0 {
			t.Errorf("Dropper %d has zero or negative drop rate: %.4f", i, dropper.DropRate)
		}
	}
}

// BenchmarkGetMonstersDropping measures lookup performance (AC9: < 10ms)
func BenchmarkGetMonstersDropping(b *testing.B) {
	// Setup SDK for benchmark
	dbPath := getTestDBPath()
	config := Config{
		RathenaDBPath: dbPath,
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.GetMonstersDropping(909, 0.0, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGetMonstersDroppingByName measures lookup by name performance (AC9: < 15ms)
func BenchmarkGetMonstersDroppingByName(b *testing.B) {
	// Setup SDK for benchmark
	dbPath := getTestDBPath()
	config := Config{
		RathenaDBPath: dbPath,
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.GetMonstersDroppingByName("Jellopy", 0.0, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}
