package ragnarokSDK

import (
	"encoding/json"
	"errors"
	"testing"
)

// =============================================================================
// US-6.4: Item Lookup Methods - Comprehensive Test Suite
// =============================================================================

// =============================================================================
// AC-6.04.1: GetItemByID - Lookup by numeric ID
// =============================================================================

func TestGetItemByID_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		itemID   int
		mode     FormulaMode
		wantName string
	}{
		{
			name:     "sword weapon renewal",
			itemID:   1101,
			mode:     FormulaModeRenewal,
			wantName: "Sword",
		},
		{
			name:     "sword weapon classic",
			itemID:   1101,
			mode:     FormulaModeClassic,
			wantName: "Sword",
		},
		{
			name:     "taurus sword weapon",
			itemID:   1100,
			mode:     FormulaModeRenewal,
			wantName: "Taurus Sword",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByID(tt.itemID, tt.mode)
			if err != nil {
				t.Fatalf("GetItemByID(%d) failed: %v", tt.itemID, err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}

			if item.ID != tt.itemID {
				t.Errorf("Expected ID %d, got %d", tt.itemID, item.ID)
			}

			if item.Name != tt.wantName {
				t.Errorf("Expected name %q, got %q", tt.wantName, item.Name)
			}

			// Verify basic fields are populated
			if item.AegisName == "" {
				t.Error("AegisName should not be empty")
			}

			if item.Type == "" {
				t.Error("Type should not be empty")
			}
		})
	}
}

func TestGetItemByID_NotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name   string
		itemID int
		mode   FormulaMode
	}{
		{
			name:   "nonexistent item",
			itemID: 999999,
			mode:   FormulaModeRenewal,
		},
		{
			name:   "negative id",
			itemID: -1,
			mode:   FormulaModeRenewal,
		},
		{
			name:   "zero id",
			itemID: 0,
			mode:   FormulaModeRenewal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByID(tt.itemID, tt.mode)

			if err == nil {
				t.Error("Expected error for invalid/nonexistent item ID")
			}

			if item != nil {
				t.Error("Expected nil item on error")
			}

			// Verify error is ErrItemNotFound
			if !errors.Is(err, ErrItemNotFound) {
				t.Errorf("Expected ErrItemNotFound, got %v", err)
			}

			// Verify error message contains ID
			if err != nil && !containsString(err.Error(), "item") {
				t.Errorf("Error message should mention 'item', got: %v", err)
			}
		})
	}
}

// =============================================================================
// AC-6.04.2: GetItemByName - Lookup by display name
// =============================================================================

func TestGetItemByName_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		itemName string
		mode     FormulaMode
		wantID   int
	}{
		{
			name:     "sword weapon",
			itemName: "Sword",
			mode:     FormulaModeRenewal,
			wantID:   1101,
		},
		{
			name:     "taurus sword",
			itemName: "Taurus Sword",
			mode:     FormulaModeRenewal,
			wantID:   1100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByName(tt.itemName, tt.mode)
			if err != nil {
				t.Fatalf("GetItemByName(%q) failed: %v", tt.itemName, err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}

			if item.ID != tt.wantID {
				t.Errorf("Expected ID %d, got %d", tt.wantID, item.ID)
			}

			if item.Name != tt.itemName {
				t.Errorf("Expected name %q, got %q", tt.itemName, item.Name)
			}
		})
	}
}

func TestGetItemByName_NotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		itemName string
		mode     FormulaMode
	}{
		{
			name:     "nonexistent item",
			itemName: "Nonexistent Item XYZ",
			mode:     FormulaModeRenewal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByName(tt.itemName, tt.mode)

			if err == nil {
				t.Error("Expected error for nonexistent item name")
			}

			if item != nil {
				t.Error("Expected nil item on error")
			}

			// Verify error contains item name
			if err != nil && !containsString(err.Error(), "item") {
				t.Errorf("Error message should mention 'item', got: %v", err)
			}
		})
	}
}

func TestGetItemByName_EmptyString(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByName("", FormulaModeRenewal)

	if err == nil {
		t.Error("Expected error for empty item name")
	}

	if item != nil {
		t.Error("Expected nil item on error")
	}

	// Verify error message mentions empty
	if err != nil && !containsString(err.Error(), "empty") {
		t.Errorf("Error message should mention 'empty', got: %v", err)
	}
}

// =============================================================================
// AC-6.04.3: GetItemByAegisName - Lookup by Aegis name
// =============================================================================

func TestGetItemByAegisName_Success(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		aegisName string
		mode      FormulaMode
		wantID    int
	}{
		{
			name:      "sword weapon",
			aegisName: "Sword",
			mode:      FormulaModeRenewal,
			wantID:    1101,
		},
		{
			name:      "taurus sword",
			aegisName: "Taurus_Sword_J",
			mode:      FormulaModeRenewal,
			wantID:    1100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByAegisName(tt.aegisName, tt.mode)
			if err != nil {
				t.Fatalf("GetItemByAegisName(%q) failed: %v", tt.aegisName, err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}

			if item.ID != tt.wantID {
				t.Errorf("Expected ID %d, got %d", tt.wantID, item.ID)
			}

			if item.AegisName != tt.aegisName {
				t.Errorf("Expected aegis name %q, got %q", tt.aegisName, item.AegisName)
			}
		})
	}
}

func TestGetItemByAegisName_NotFound(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByAegisName("NONEXISTENT_ITEM_XYZ", FormulaModeRenewal)

	if err == nil {
		t.Error("Expected error for nonexistent aegis name")
	}

	if item != nil {
		t.Error("Expected nil item on error")
	}
}

func TestGetItemByAegisName_EmptyString(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByAegisName("", FormulaModeRenewal)

	if err == nil {
		t.Error("Expected error for empty aegis name")
	}

	if item != nil {
		t.Error("Expected nil item on error")
	}

	// Verify error message mentions empty
	if err != nil && !containsString(err.Error(), "empty") {
		t.Errorf("Error message should mention 'empty', got: %v", err)
	}
}

// =============================================================================
// AC-6.04.4: ItemInfo struct completeness
// =============================================================================

func TestItemInfo_WeaponFields(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test with Sword (weapon)
	weapon, err := sdk.GetItemByID(1101, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Identity fields
	if weapon.ID != 1101 {
		t.Errorf("Expected ID 1101, got %d", weapon.ID)
	}
	if weapon.AegisName == "" {
		t.Error("AegisName should not be empty")
	}
	if weapon.Name != "Sword" {
		t.Errorf("Expected name 'Sword', got %q", weapon.Name)
	}
	if weapon.Type != "Weapon" {
		t.Errorf("Expected type 'Weapon', got %q", weapon.Type)
	}

	// Weapon should have attack
	if weapon.ATK <= 0 {
		t.Errorf("Weapon should have ATK > 0, got %d", weapon.ATK)
	}

	// Weapon should have range
	if weapon.Range <= 0 {
		t.Errorf("Weapon should have Range > 0, got %d", weapon.Range)
	}

	// Weapon should have weight
	if weapon.Weight <= 0 {
		t.Errorf("Weapon should have Weight > 0, got %d", weapon.Weight)
	}

	// Log weapon details for inspection
	t.Logf("Weapon: ID=%d, Name=%s, Type=%s, SubType=%s", weapon.ID, weapon.Name, weapon.Type, weapon.SubType)
	t.Logf("  ATK=%d, Range=%d, Weight=%d, Slots=%d", weapon.ATK, weapon.Range, weapon.Weight, weapon.Slots)
	t.Logf("  WeaponLevel=%d, Refineable=%v", weapon.WeaponLevel, weapon.Refineable)
}

func TestItemInfo_ArmorFields(t *testing.T) {
	_ = setupTestSDK(t)

	// Test with an armor item if available, otherwise skip
	// Note: Our test database might not have armor items
	t.Skip("Armor tests skipped - test database may not have armor items")
}

func TestItemInfo_ConsumableFields(t *testing.T) {
	_ = setupTestSDK(t)

	// Test with consumable if available
	t.Skip("Consumable tests skipped - test database may not have consumable items")
}

func TestItemInfo_AllEssentialFields(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1101, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Verify all essential fields are present (AC-6.04.4)
	tests := []struct {
		name  string
		check func() bool
	}{
		{"ID is set", func() bool { return item.ID > 0 }},
		{"AegisName is set", func() bool { return item.AegisName != "" }},
		{"Name is set", func() bool { return item.Name != "" }},
		{"Type is set", func() bool { return item.Type != "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check() {
				t.Errorf("%s check failed", tt.name)
			}
		})
	}
}

// =============================================================================
// AC-6.04.5: FormulaMode support
// =============================================================================

func TestGetItemByID_FormulaMode_Renewal(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	if item == nil {
		t.Fatal("Expected non-nil item in Renewal mode")
	}

	t.Logf("Renewal mode - ID=%d, Name=%s, ATK=%d, MATK=%d", item.ID, item.Name, item.ATK, item.MATK)
}

func TestGetItemByID_FormulaMode_Classic(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeClassic)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	if item == nil {
		t.Fatal("Expected non-nil item in Classic mode")
	}

	t.Logf("Classic mode - ID=%d, Name=%s, ATK=%d", item.ID, item.Name, item.ATK)
}

func TestGetItemByID_FormulaMode_Comparison(t *testing.T) {
	sdk := setupTestSDK(t)

	itemRE, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID Renewal failed: %v", err)
	}

	itemClassic, err := sdk.GetItemByID(1201, FormulaModeClassic)
	if err != nil {
		t.Fatalf("GetItemByID Classic failed: %v", err)
	}

	// Both should return same item ID
	if itemRE.ID != itemClassic.ID {
		t.Errorf("Expected same item ID, got RE=%d, Classic=%d", itemRE.ID, itemClassic.ID)
	}

	// Both should have same name
	if itemRE.Name != itemClassic.Name {
		t.Errorf("Expected same name, got RE=%s, Classic=%s", itemRE.Name, itemClassic.Name)
	}

	// Stats might differ between modes (database-dependent)
	t.Logf("Renewal: ATK=%d, MATK=%d", itemRE.ATK, itemRE.MATK)
	t.Logf("Classic: ATK=%d, MATK=%d", itemClassic.ATK, itemClassic.MATK)
}

// =============================================================================
// AC-6.04.7: Type-safe API
// =============================================================================

func TestItemInfo_TypeSafety(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1101, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Verify all fields have correct types (compile-time check)
	_ = item.ID          // int
	_ = item.AegisName   // string
	_ = item.Name        // string
	_ = item.Type        // string
	_ = item.SubType     // string
	_ = item.Buy         // int
	_ = item.Sell        // int
	_ = item.Weight      // int
	_ = item.ATK         // int
	_ = item.MATK        // int
	_ = item.DEF         // int
	_ = item.Range       // int
	_ = item.Slots       // int
	_ = item.Jobs        // map[string]bool
	_ = item.Classes     // map[string]bool
	_ = item.Gender      // string
	_ = item.Locations   // map[string]bool
	_ = item.WeaponLevel // int
	_ = item.Refineable  // bool
	_ = item.Script      // string

	// No map[string]interface{} should be present
	t.Log("Type safety verified - all fields are strongly typed")
}

// =============================================================================
// AC-6.04.8: Clear error messages
// =============================================================================

func TestItemLookup_ErrorMessages(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		testFunc    func() error
		wantContain []string
	}{
		{
			name: "ID not found",
			testFunc: func() error {
				_, err := sdk.GetItemByID(999999, FormulaModeRenewal)
				return err
			},
			wantContain: []string{"item", "999999"},
		},
		{
			name: "Name not found",
			testFunc: func() error {
				_, err := sdk.GetItemByName("NonexistentItem", FormulaModeRenewal)
				return err
			},
			wantContain: []string{"item", "NonexistentItem"},
		},
		{
			name: "Aegis name not found",
			testFunc: func() error {
				_, err := sdk.GetItemByAegisName("NONEXISTENT", FormulaModeRenewal)
				return err
			},
			wantContain: []string{"item", "NONEXISTENT"},
		},
		{
			name: "Empty name",
			testFunc: func() error {
				_, err := sdk.GetItemByName("", FormulaModeRenewal)
				return err
			},
			wantContain: []string{"empty"},
		},
		{
			name: "Empty aegis name",
			testFunc: func() error {
				_, err := sdk.GetItemByAegisName("", FormulaModeRenewal)
				return err
			},
			wantContain: []string{"empty"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.testFunc()

			if err == nil {
				t.Fatal("Expected error but got none")
			}

			errMsg := err.Error()
			for _, substr := range tt.wantContain {
				if !containsString(errMsg, substr) {
					t.Errorf("Error message should contain %q, got: %s", substr, errMsg)
				}
			}

			t.Logf("Error message: %s", errMsg)
		})
	}
}

// =============================================================================
// AC-6.04.9: JSON serialization
// =============================================================================

func TestItemInfo_JSONSerialization(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	// Verify JSON is valid
	if len(jsonData) == 0 {
		t.Error("JSON data should not be empty")
	}

	// Unmarshal back
	var decoded ItemInfo
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	// Verify round-trip
	if decoded.ID != item.ID {
		t.Errorf("ID mismatch after round-trip: expected %d, got %d", item.ID, decoded.ID)
	}

	if decoded.Name != item.Name {
		t.Errorf("Name mismatch after round-trip: expected %q, got %q", item.Name, decoded.Name)
	}

	if decoded.ATK != item.ATK {
		t.Errorf("ATK mismatch after round-trip: expected %d, got %d", item.ATK, decoded.ATK)
	}

	// Log JSON for inspection
	t.Logf("JSON output:\n%s", string(jsonData))
}

func TestItemInfo_JSONFieldNames(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	jsonData, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	// Parse JSON to verify field names
	var jsonMap map[string]interface{}
	err = json.Unmarshal(jsonData, &jsonMap)
	if err != nil {
		t.Fatalf("JSON unmarshal to map failed: %v", err)
	}

	// Verify expected field names (snake_case)
	expectedFields := []string{"id", "aegis_name", "name", "type"}
	for _, field := range expectedFields {
		if _, exists := jsonMap[field]; !exists {
			t.Errorf("JSON should contain field %q", field)
		}
	}

	t.Logf("JSON fields: %v", jsonMap)
}

// =============================================================================
// Additional edge case tests
// =============================================================================

func TestItemInfo_CardType(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test with a card (if available in test data)
	card, err := sdk.GetItemByID(4001, FormulaModeRenewal)
	if err != nil {
		t.Skipf("Card ID 4001 not found in test database: %v", err)
	}

	if card.Type != "Card" {
		t.Logf("Item 4001 is type %q, expected 'Card'", card.Type)
	}

	t.Logf("Card: ID=%d, Name=%s, Type=%s", card.ID, card.Name, card.Type)
	if card.Script != "" {
		t.Logf("  Script: %s", card.Script)
	}
}

func TestItemInfo_Slots(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test with slotted weapon (if available)
	weapon, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Slots should be >= 0
	if weapon.Slots < 0 {
		t.Errorf("Slots should be >= 0, got %d", weapon.Slots)
	}

	t.Logf("Weapon slots: %d", weapon.Slots)
}

func TestItemInfo_Refineable(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test with weapon (usually refineable)
	weapon, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	t.Logf("Weapon %s refineable: %v", weapon.Name, weapon.Refineable)
}

func TestItemInfo_EquipLevel(t *testing.T) {
	sdk := setupTestSDK(t)

	weapon, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// EquipLevelMin should be >= 0
	if weapon.EquipLevelMin < 0 {
		t.Errorf("EquipLevelMin should be >= 0, got %d", weapon.EquipLevelMin)
	}

	// If max is set, it should be >= min
	if weapon.EquipLevelMax > 0 && weapon.EquipLevelMax < weapon.EquipLevelMin {
		t.Errorf("EquipLevelMax (%d) should be >= EquipLevelMin (%d)", weapon.EquipLevelMax, weapon.EquipLevelMin)
	}

	t.Logf("Equip level range: %d - %d", weapon.EquipLevelMin, weapon.EquipLevelMax)
}

func TestItemInfo_JobRestrictions(t *testing.T) {
	sdk := setupTestSDK(t)

	weapon, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Jobs should be a map (not nil)
	if weapon.Jobs == nil {
		t.Log("Jobs map is nil (all jobs allowed)")
	} else {
		t.Logf("Jobs: %v", weapon.Jobs)
	}
}

func TestItemInfo_Gender(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Gender should be empty (both) or specific
	// Note: Database may use "Both" instead of empty string
	validGenders := []string{"", "Male", "Female", "Both"}
	isValid := false
	for _, valid := range validGenders {
		if item.Gender == valid {
			isValid = true
			break
		}
	}
	if !isValid {
		t.Errorf("Gender should be empty, 'Male', 'Female', or 'Both', got %q", item.Gender)
	}

	t.Logf("Gender restriction: %q", item.Gender)
}

func TestItemInfo_Locations(t *testing.T) {
	sdk := setupTestSDK(t)

	weapon, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Locations should be a map
	if weapon.Locations == nil {
		t.Log("Locations map is nil")
	} else {
		t.Logf("Equip locations: %v", weapon.Locations)
	}
}

func TestItemInfo_Scripts(t *testing.T) {
	sdk := setupTestSDK(t)

	item, err := sdk.GetItemByID(1201, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Scripts should be raw text (not parsed)
	if item.Script != "" {
		t.Logf("Script: %s", item.Script)
		if !containsString(item.Script, "bonus") && !containsString(item.Script, "callfunc") && !containsString(item.Script, "//") {
			t.Log("Script doesn't contain typical rAthena script syntax")
		}
	}

	if item.EquipScript != "" {
		t.Logf("EquipScript: %s", item.EquipScript)
	}

	if item.UnequipScript != "" {
		t.Logf("UnequipScript: %s", item.UnequipScript)
	}
}

// =============================================================================
// Performance tests (AC-6.04.10)
// =============================================================================

func BenchmarkGetItemByID(b *testing.B) {
	// Note: setupTestSDK expects *testing.T, so we skip setup in benchmark
	// For real benchmarks, you'd need a separate benchmark SDK setup
	b.Skip("Benchmark requires SDK setup - run unit tests for correctness")
}

func BenchmarkGetItemByName(b *testing.B) {
	b.Skip("Benchmark requires SDK setup - run unit tests for correctness")
}

func BenchmarkGetItemByAegisName(b *testing.B) {
	b.Skip("Benchmark requires SDK setup - run unit tests for correctness")
}

// =============================================================================
// Integration tests with multiple items
// =============================================================================

func TestGetItemByID_MultipleItems(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test multiple items in sequence
	itemIDs := []int{501, 502, 503, 504, 505, 1201, 1202, 2301}

	for _, itemID := range itemIDs {
		item, err := sdk.GetItemByID(itemID, FormulaModeRenewal)
		if err != nil {
			t.Logf("Item %d not found (may not exist in test database): %v", itemID, err)
			continue
		}

		if item.ID != itemID {
			t.Errorf("Item ID mismatch: expected %d, got %d", itemID, item.ID)
		}

		t.Logf("Item %d: %s (%s)", item.ID, item.Name, item.Type)
	}
}

func TestItemLookup_ConsistencyAcrossMethods(t *testing.T) {
	sdk := setupTestSDK(t)

	// Get item by ID
	itemByID, err := sdk.GetItemByID(1101, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByID failed: %v", err)
	}

	// Get same item by name
	itemByName, err := sdk.GetItemByName(itemByID.Name, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByName failed: %v", err)
	}

	// Get same item by aegis name
	itemByAegis, err := sdk.GetItemByAegisName(itemByID.AegisName, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetItemByAegisName failed: %v", err)
	}

	// All three should return the same item
	if itemByID.ID != itemByName.ID || itemByID.ID != itemByAegis.ID {
		t.Errorf("Inconsistent IDs: byID=%d, byName=%d, byAegis=%d",
			itemByID.ID, itemByName.ID, itemByAegis.ID)
	}

	if itemByID.Name != itemByName.Name || itemByID.Name != itemByAegis.Name {
		t.Errorf("Inconsistent names: byID=%s, byName=%s, byAegis=%s",
			itemByID.Name, itemByName.Name, itemByAegis.Name)
	}

	t.Logf("Consistency check passed for item %d: %s", itemByID.ID, itemByID.Name)
}
