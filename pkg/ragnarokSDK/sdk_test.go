package ragnarokSDK

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

var (
	testSDKInstance *SDK
	testSDKOnce     sync.Once
	testSDKError    error
)

// getTestDBPath returns the path to the test database
func getTestDBPath() string {
	// Try to find the rAthena database from current directory
	if dbPath := os.Getenv("RATHENA_DB_PATH"); dbPath != "" {
		return dbPath
	}
	// Default to the standard location relative to the project root
	return filepath.Join("..", "..", "test", "fixtures")
}

// =============================================================================
// US-6.1: SDK Initialization
// =============================================================================

func TestNewSDK_Success(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := Config{
		RathenaDBPath: dbPath,
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}

	if sdk == nil {
		t.Fatal("Expected non-nil SDK")
	}

	// Cleanup
	if err := sdk.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestNewSDK_InvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name:   "empty path",
			config: Config{RathenaDBPath: ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSDK(tt.config)
			if err == nil {
				t.Error("Expected error for invalid config")
			}
		})
	}
}

// =============================================================================
// US-6.2: Monster Lookup Methods
// =============================================================================

func TestGetMonsterByID(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		id      int
		mode    FormulaMode
		wantErr bool
	}{
		{
			name:    "valid monster renewal",
			id:      1002, // Poring
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name:    "valid monster classic",
			id:      1002,
			mode:    FormulaModeClassic,
			wantErr: false,
		},
		{
			name:    "invalid monster",
			id:      999999,
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster, err := sdk.GetMonsterByID(tt.id, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetMonsterByID failed: %v", err)
			}

			if monster == nil {
				t.Fatal("Expected non-nil monster")
			}

			if monster.ID != tt.id {
				t.Errorf("Expected ID %d, got %d", tt.id, monster.ID)
			}
		})
	}
}

func TestGetMonsterByName(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		monName   string
		mode      FormulaMode
		wantErr   bool
		wantMonID int
	}{
		{
			name:      "valid monster renewal",
			monName:   "Poring",
			mode:      FormulaModeRenewal,
			wantErr:   false,
			wantMonID: 1002,
		},
		{
			name:      "case insensitive - lowercase works",
			monName:   "poring",
			mode:      FormulaModeRenewal,
			wantErr:   false,
			wantMonID: 1002,
		},
		{
			name:    "empty name",
			monName: "",
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
		{
			name:    "non-existent monster",
			monName: "NonExistentMonster",
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster, err := sdk.GetMonsterByName(tt.monName, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetMonsterByName failed: %v", err)
			}

			if monster.ID != tt.wantMonID {
				t.Errorf("Expected ID %d, got %d", tt.wantMonID, monster.ID)
			}
		})
	}
}

func TestGetMonsterByAegisName(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		aegis     string
		mode      FormulaMode
		wantErr   bool
		wantMonID int
	}{
		{
			name:      "valid aegis name",
			aegis:     "PORING",
			mode:      FormulaModeRenewal,
			wantErr:   false,
			wantMonID: 1002,
		},
		{
			name:    "empty aegis name",
			aegis:   "",
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
		{
			name:    "non-existent aegis name",
			aegis:   "NONEXISTENT_MONSTER",
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster, err := sdk.GetMonsterByAegisName(tt.aegis, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetMonsterByAegisName failed: %v", err)
			}

			if monster.ID != tt.wantMonID {
				t.Errorf("Expected ID %d, got %d", tt.wantMonID, monster.ID)
			}
		})
	}
}

// =============================================================================
// US-6.3: Monster Search Methods
// =============================================================================

func TestSearchMonsters(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		query     MonsterSearchQuery
		mode      FormulaMode
		wantEmpty bool
		wantErr   bool
	}{
		{
			name: "search by level range",
			query: MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 10,
				Limit:    5,
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name: "search by name",
			query: MonsterSearchQuery{
				NameContains: "Poring",
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name: "search with pagination",
			query: MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 50,
				Limit:    10,
				Offset:   5,
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name: "search with sorting",
			query: MonsterSearchQuery{
				MinLevel:  1,
				MaxLevel:  20,
				SortBy:    "level",
				SortOrder: "asc",
				Limit:     5,
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(tt.query, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.wantEmpty && len(results) > 0 {
				t.Errorf("Expected empty results, got %d", len(results))
			}

			if !tt.wantEmpty && len(results) == 0 {
				t.Error("Expected non-empty results")
			}

			// Verify limit is respected
			if tt.query.Limit > 0 && len(results) > tt.query.Limit {
				t.Errorf("Expected at most %d results, got %d", tt.query.Limit, len(results))
			}

			// Verify sorting
			if tt.query.SortBy == "level" && len(results) > 1 {
				for i := 0; i < len(results)-1; i++ {
					if tt.query.SortOrder == "asc" {
						if results[i].Level > results[i+1].Level {
							t.Errorf("Results not sorted ascending by level at index %d", i)
						}
					} else if tt.query.SortOrder == "desc" {
						if results[i].Level < results[i+1].Level {
							t.Errorf("Results not sorted descending by level at index %d", i)
						}
					}
				}
			}
		})
	}
}

// =============================================================================
// US-6.4: Item Lookup Methods
// =============================================================================

func TestGetItemByID(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		id      int
		mode    FormulaMode
		wantErr bool
	}{
		{
			name:    "valid item renewal",
			id:      1101, // Sword
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name:    "invalid item",
			id:      999999,
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByID(tt.id, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetItemByID failed: %v", err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}

			if item.ID != tt.id {
				t.Errorf("Expected ID %d, got %d", tt.id, item.ID)
			}
		})
	}
}

func TestGetItemByName(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		itemName string
		mode     FormulaMode
		wantErr  bool
	}{
		{
			name:     "valid item renewal",
			itemName: "Sword",
			mode:     FormulaModeRenewal,
			wantErr:  false,
		},
		{
			name:     "empty name",
			itemName: "",
			mode:     FormulaModeRenewal,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByName(tt.itemName, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetItemByName failed: %v", err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}
		})
	}
}

func TestGetItemByAegisName(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		aegis   string
		mode    FormulaMode
		wantErr bool
	}{
		{
			name:    "valid aegis name",
			aegis:   "Sword",
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name:    "empty aegis name",
			aegis:   "",
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := sdk.GetItemByAegisName(tt.aegis, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetItemByAegisName failed: %v", err)
			}

			if item == nil {
				t.Fatal("Expected non-nil item")
			}
		})
	}
}

// =============================================================================
// US-6.5: Item Search Methods
// =============================================================================

func TestSearchItems(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		query     ItemSearchQuery
		mode      FormulaMode
		wantEmpty bool
		wantErr   bool
	}{
		{
			name: "search by type",
			query: ItemSearchQuery{
				Type:  "Weapon",
				Limit: 5,
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name: "search by name",
			query: ItemSearchQuery{
				NameContains: "Sword",
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
		{
			name: "search with pagination",
			query: ItemSearchQuery{
				Type:   "Weapon",
				Limit:  10,
				Offset: 5,
			},
			mode:      FormulaModeRenewal,
			wantEmpty: false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(tt.query, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			if tt.wantEmpty && len(results) > 0 {
				t.Errorf("Expected empty results, got %d", len(results))
			}

			// Verify limit is respected
			if tt.query.Limit > 0 && len(results) > tt.query.Limit {
				t.Errorf("Expected at most %d results, got %d", tt.query.Limit, len(results))
			}
		})
	}
}

// =============================================================================
// US-6.6: Drop Source Search
// =============================================================================

func TestFindMonstersByDrop(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		itemID  int
		minRate float64
		mode    FormulaMode
		wantErr bool
	}{
		{
			name:    "valid item with drops",
			itemID:  909, // Jellopy
			minRate: 0.0,
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name:    "invalid item",
			itemID:  999999,
			minRate: 0.0,
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
		{
			name:    "high min rate filters results",
			itemID:  909,
			minRate: 0.5,
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources, err := sdk.FindMonstersByDrop(tt.itemID, tt.minRate, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("FindMonstersByDrop failed: %v", err)
			}

			// Verify all results meet min rate
			for i, source := range sources {
				if source.DropRate < tt.minRate {
					t.Errorf("Result %d has drop rate %.4f below min %.4f", i, source.DropRate, tt.minRate)
				}
			}

			// Verify results are sorted by drop rate descending
			for i := 0; i < len(sources)-1; i++ {
				if sources[i].DropRate < sources[i+1].DropRate {
					t.Errorf("Results not sorted by drop rate at index %d", i)
				}
			}
		})
	}
}

// =============================================================================
// US-6.7: Matchup Analysis Method
// =============================================================================

func TestAnalyzeMatchup(t *testing.T) {
	sdk := setupTestSDK(t)

	validChar := CharacterInput{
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

	tests := []struct {
		name      string
		char      CharacterInput
		monsterID int
		mode      FormulaMode
		wantErr   bool
	}{
		{
			name:      "valid matchup renewal",
			char:      validChar,
			monsterID: 1002, // Poring
			mode:      FormulaModeRenewal,
			wantErr:   false,
		},
		{
			name:      "valid matchup classic",
			char:      validChar,
			monsterID: 1002,
			mode:      FormulaModeClassic,
			wantErr:   false,
		},
		{
			name: "invalid character",
			char: CharacterInput{
				BaseLevel: 0, // Invalid
			},
			monsterID: 1002,
			mode:      FormulaModeRenewal,
			wantErr:   true,
		},
		{
			name:      "invalid monster",
			char:      validChar,
			monsterID: 999999,
			mode:      FormulaModeRenewal,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := sdk.AnalyzeMatchup(tt.char, tt.monsterID, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("AnalyzeMatchup failed: %v", err)
			}

			if result == nil {
				t.Fatal("Expected non-nil result")
			}

			// Verify result fields
			if result.MonsterID != tt.monsterID {
				t.Errorf("Expected monster ID %d, got %d", tt.monsterID, result.MonsterID)
			}

			if result.TimeToKill <= 0 {
				t.Error("Expected positive time to kill")
			}

			if result.PlayerHitRate < 0 || result.PlayerHitRate > 1 {
				t.Errorf("Invalid player hit rate: %.2f", result.PlayerHitRate)
			}

			if result.SurvivalRate < 0 || result.SurvivalRate > 1 {
				t.Errorf("Invalid survival rate: %.2f", result.SurvivalRate)
			}
		})
	}
}

// =============================================================================
// US-6.8: Find Suitable Monsters
// =============================================================================

func TestFindSuitableMonsters(t *testing.T) {
	sdk := setupTestSDK(t)

	validChar := CharacterInput{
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

	tests := []struct {
		name     string
		char     CharacterInput
		criteria SuitabilityCriteria
		mode     FormulaMode
		wantErr  bool
	}{
		{
			name: "basic criteria",
			char: validChar,
			criteria: SuitabilityCriteria{
				LevelMin:   1,
				LevelMax:   20,
				MaxResults: 5,
			},
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name: "with success rate filter",
			char: validChar,
			criteria: SuitabilityCriteria{
				LevelMin:       1,
				LevelMax:       30,
				MinSuccessRate: 0.5,
				MaxResults:     10,
			},
			mode:    FormulaModeRenewal,
			wantErr: false,
		},
		{
			name: "invalid character",
			char: CharacterInput{
				BaseLevel: 0, // Invalid
			},
			criteria: SuitabilityCriteria{
				LevelMin:   1,
				LevelMax:   10,
				MaxResults: 10,
			},
			mode:    FormulaModeRenewal,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.FindSuitableMonsters(tt.char, tt.criteria, tt.mode)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("FindSuitableMonsters failed: %v", err)
			}

			// Verify limit is respected
			if tt.criteria.MaxResults > 0 && len(results) > tt.criteria.MaxResults {
				t.Errorf("Expected at most %d results, got %d", tt.criteria.MaxResults, len(results))
			}

			// Verify results meet criteria
			for i, result := range results {
				if tt.criteria.MinSuccessRate > 0 && result.Matchup.SuccessRate < tt.criteria.MinSuccessRate {
					t.Errorf("Result %d has success rate %.2f below min %.2f", i, result.Matchup.SuccessRate, tt.criteria.MinSuccessRate)
				}

				if tt.criteria.MaxTimeToKill > 0 && result.Matchup.TimeToKill > tt.criteria.MaxTimeToKill {
					t.Errorf("Result %d has TTK %.2f above max %.2f", i, result.Matchup.TimeToKill, tt.criteria.MaxTimeToKill)
				}

				if result.Efficiency <= 0 {
					t.Errorf("Result %d has non-positive efficiency", i)
				}
			}

			// Verify results are sorted by efficiency descending
			for i := 0; i < len(results)-1; i++ {
				if results[i].Efficiency < results[i+1].Efficiency {
					t.Errorf("Results not sorted by efficiency at index %d", i)
				}
			}
		})
	}
}

// =============================================================================
// Helper functions
// =============================================================================

func setupTestSDK(t *testing.T) *SDK {
	t.Helper()

	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	// Use sync.Once to load database only once across all tests
	testSDKOnce.Do(func() {
		config := Config{
			RathenaDBPath: dbPath,
		}

		testSDKInstance, testSDKError = NewSDK(config)
	})

	if testSDKError != nil {
		t.Fatalf("Failed to create SDK: %v", testSDKError)
	}

	return testSDKInstance
}

// Test that drop rates are normalized to 0.0-1.0
func TestMonsterInfo_DropRatesNormalized(t *testing.T) {
	sdk := setupTestSDK(t)

	monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal) // Poring
	if err != nil {
		t.Fatalf("GetMonsterByID failed: %v", err)
	}

	if len(monster.Drops) == 0 {
		t.Fatal("Expected Poring to have drops")
	}

	// Verify all drop rates are between 0.0 and 1.0
	for i, drop := range monster.Drops {
		if drop.Rate < 0.0 || drop.Rate > 1.0 {
			t.Errorf("Drop %d (%s) has invalid rate %.4f (expected 0.0-1.0)", i, drop.ItemName, drop.Rate)
		}
	}

	// Jellopy should have 70% drop rate (7000/10000)
	found := false
	for _, drop := range monster.Drops {
		if drop.ItemName == "Jellopy" {
			found = true
			expected := 0.70
			if drop.Rate < expected-0.01 || drop.Rate > expected+0.01 {
				t.Errorf("Jellopy drop rate is %.4f, expected %.2f", drop.Rate, expected)
			}
		}
	}
	if !found {
		t.Error("Jellopy not found in Poring drops")
	}
}

// Test that drops are sorted by rate descending
func TestMonsterInfo_DropsSortedByRate(t *testing.T) {
	sdk := setupTestSDK(t)

	monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal) // Poring
	if err != nil {
		t.Fatalf("GetMonsterByID failed: %v", err)
	}

	if len(monster.Drops) < 2 {
		t.Skip("Need at least 2 drops to test sorting")
	}

	// Verify drops are sorted by rate descending
	for i := 0; i < len(monster.Drops)-1; i++ {
		if monster.Drops[i].Rate < monster.Drops[i+1].Rate {
			t.Errorf("Drops not sorted: drops[%d].Rate (%.4f) < drops[%d].Rate (%.4f)",
				i, monster.Drops[i].Rate, i+1, monster.Drops[i+1].Rate)
		}
	}

	// First drop should be Jellopy (highest rate)
	if monster.Drops[0].ItemName != "Jellopy" {
		t.Errorf("First drop should be Jellopy (highest rate), got %s", monster.Drops[0].ItemName)
	}
}

// Test behavior boolean fields are extracted from Modes
func TestMonsterInfo_BehaviorFlags(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test Poring (Plant race monster)
	poring, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonsterByID failed: %v", err)
	}

	t.Logf("Poring behavior flags - Aggressive: %v, CanAssist: %v, IsBoss: %v, IsPlant: %v",
		poring.IsAggressive, poring.CanAssist, poring.IsBoss, poring.IsPlant)

	// Poring has Race: Plant in database, so IsPlant should be true
	if !poring.IsPlant {
		t.Error("Poring should be a plant (Race: Plant)")
	}

	// Poring is not aggressive or boss
	if poring.IsAggressive {
		t.Error("Poring should not be aggressive")
	}
	if poring.IsBoss {
		t.Error("Poring should not be a boss")
	}

	// Test a boss monster (Baphomet)
	baphomet, err := sdk.GetMonsterByID(1039, FormulaModeRenewal)
	if err != nil {
		t.Skipf("Baphomet not found in test database")
	}

	t.Logf("Baphomet behavior flags - Aggressive: %v, CanAssist: %v, IsBoss: %v, IsPlant: %v",
		baphomet.IsAggressive, baphomet.CanAssist, baphomet.IsBoss, baphomet.IsPlant)

	// Baphomet should be a boss (has Mvp mode)
	if !baphomet.IsBoss {
		t.Error("Baphomet should be a boss")
	}
}

// Test ItemDrop structure has all required fields
func TestMonsterInfo_ItemDropStructure(t *testing.T) {
	sdk := setupTestSDK(t)

	monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("GetMonsterByID failed: %v", err)
	}

	if len(monster.Drops) == 0 {
		t.Fatal("Expected Poring to have drops")
	}

	// Verify first drop has all required fields
	drop := monster.Drops[0]

	// ItemID should be present (-1 if unresolved, >=0 if resolved)
	if drop.ItemID < -1 {
		t.Errorf("ItemID should be >= -1, got %d", drop.ItemID)
	}

	// ItemName should be present
	if drop.ItemName == "" {
		t.Error("ItemName should not be empty")
	}

	// Rate should be between 0.0 and 1.0
	if drop.Rate < 0.0 || drop.Rate > 1.0 {
		t.Errorf("Rate should be between 0.0 and 1.0, got %.4f", drop.Rate)
	}

	// Amount should be positive
	if drop.Amount <= 0 {
		t.Errorf("Amount should be positive, got %d", drop.Amount)
	}

	t.Logf("Drop structure: ItemID=%d, ItemName=%s, Rate=%.4f, Amount=%d, StealProtected=%v",
		drop.ItemID, drop.ItemName, drop.Rate, drop.Amount, drop.StealProtected)
}
