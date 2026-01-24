package ragnarokSDK

import (
	"testing"
)

// =============================================================================
// US-6.5: Item Search Methods - Comprehensive Test Suite
// =============================================================================

// TestSearchItems_EmptyQuery tests searching with no filters (returns all items)
func TestSearchItems_EmptyQuery(t *testing.T) {
	sdk := setupTestSDK(t)

	results, err := sdk.SearchItems(ItemSearchQuery{}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected non-empty results for empty query")
	}
}

// TestSearchItems_ByType tests type filtering
func TestSearchItems_ByType(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		itemType string
		wantErr  bool
	}{
		{
			name:     "Weapon type",
			itemType: "Weapon",
			wantErr:  false,
		},
		{
			name:     "Armor type",
			itemType: "Armor",
			wantErr:  false,
		},
		{
			name:     "Card type",
			itemType: "Card",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type: tt.itemType,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			// Verify all results match the type
			for i, item := range results {
				if item.Type != tt.itemType {
					t.Errorf("Item %d (%s) has type %s, expected %s", i, item.Name, item.Type, tt.itemType)
				}
			}
		})
	}
}

// TestSearchItems_BySubType tests subtype filtering
func TestSearchItems_BySubType(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		subType string
		wantErr bool
	}{
		{
			name:    "Dagger subtype",
			subType: "Dagger",
			wantErr: false,
		},
		{
			name:    "Sword subtype",
			subType: "Sword",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:    "Weapon",
				SubType: tt.subType,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			// Verify all results match the subtype
			for i, item := range results {
				if item.SubType != tt.subType {
					t.Errorf("Item %d (%s) has subtype %s, expected %s", i, item.Name, item.SubType, tt.subType)
				}
			}
		})
	}
}

// TestSearchItems_DefenseRange tests defense filtering
func TestSearchItems_DefenseRange(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name       string
		minDefense int
		maxDefense int
		wantErr    bool
	}{
		{
			name:       "min defense only",
			minDefense: 5,
			maxDefense: 0,
			wantErr:    false,
		},
		{
			name:       "max defense only",
			minDefense: 0,
			maxDefense: 20,
			wantErr:    false,
		},
		{
			name:       "defense range",
			minDefense: 3,
			maxDefense: 10,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:       "Armor",
				MinDefense: tt.minDefense,
				MaxDefense: tt.maxDefense,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			// Verify all results match the defense range
			for i, item := range results {
				if tt.minDefense > 0 && item.DEF < tt.minDefense {
					t.Errorf("Item %d (%s) DEF %d below min %d", i, item.Name, item.DEF, tt.minDefense)
				}
				if tt.maxDefense > 0 && item.DEF > tt.maxDefense {
					t.Errorf("Item %d (%s) DEF %d above max %d", i, item.Name, item.DEF, tt.maxDefense)
				}
			}
		})
	}
}

// TestSearchItems_SlotFilter tests slot filtering
func TestSearchItems_SlotFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	results, err := sdk.SearchItems(ItemSearchQuery{
		Type:     "Weapon",
		MinSlots: 2,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	// Verify all results have at least 2 slots
	for i, item := range results {
		if item.Slots < 2 {
			t.Errorf("Item %d (%s) has %d slots, expected >= 2", i, item.Name, item.Slots)
		}
	}
}

// TestSearchItems_RefineableFilter tests refineable filtering
func TestSearchItems_RefineableFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	results, err := sdk.SearchItems(ItemSearchQuery{
		Type:             "Weapon",
		MustBeRefineable: true,
		Limit:            10,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	// Verify all results are refineable
	for i, item := range results {
		if !item.Refineable {
			t.Errorf("Item %d (%s) is not refineable", i, item.Name)
		}
	}
}

// TestSearchItems_MaxRequiredLevel tests max required level filtering
func TestSearchItems_MaxRequiredLevel(t *testing.T) {
	sdk := setupTestSDK(t)

	results, err := sdk.SearchItems(ItemSearchQuery{
		Type:             "Weapon",
		MaxRequiredLevel: 25,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	// Verify all results have equip level <= 25
	for i, item := range results {
		if item.EquipLevelMin > 25 {
			t.Errorf("Item %d (%s) has equip level %d, expected <= 25", i, item.Name, item.EquipLevelMin)
		}
	}
}

// TestSearchItems_SortByDefense tests sorting by defense
func TestSearchItems_SortByDefense(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		sortOrder string
	}{
		{
			name:      "ascending",
			sortOrder: "asc",
		},
		{
			name:      "descending",
			sortOrder: "desc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:      "Armor",
				SortBy:    "defense",
				SortOrder: tt.sortOrder,
				Limit:     20,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			if len(results) < 2 {
				t.Skip("Need at least 2 results to verify sorting")
			}

			// Verify sorting
			for i := 0; i < len(results)-1; i++ {
				if tt.sortOrder == "asc" {
					if results[i].DEF > results[i+1].DEF {
						t.Errorf("Not sorted ascending by defense at index %d: %d > %d", i, results[i].DEF, results[i+1].DEF)
					}
				} else {
					if results[i].DEF < results[i+1].DEF {
						t.Errorf("Not sorted descending by defense at index %d: %d < %d", i, results[i].DEF, results[i+1].DEF)
					}
				}
			}
		})
	}
}

// TestSearchItems_AttackRange tests attack filtering
func TestSearchItems_AttackRange(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		minAttack int
		maxAttack int
		wantErr   bool
	}{
		{
			name:      "min attack only",
			minAttack: 50,
			maxAttack: 0,
			wantErr:   false,
		},
		{
			name:      "max attack only",
			minAttack: 0,
			maxAttack: 100,
			wantErr:   false,
		},
		{
			name:      "attack range",
			minAttack: 30,
			maxAttack: 60,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:      "Weapon",
				MinAttack: tt.minAttack,
				MaxAttack: tt.maxAttack,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			// Verify all results match the attack range
			for i, item := range results {
				if tt.minAttack > 0 && item.ATK < tt.minAttack {
					t.Errorf("Item %d (%s) ATK %d below min %d", i, item.Name, item.ATK, tt.minAttack)
				}
				if tt.maxAttack > 0 && item.ATK > tt.maxAttack {
					t.Errorf("Item %d (%s) ATK %d above max %d", i, item.Name, item.ATK, tt.maxAttack)
				}
			}
		})
	}
}

// TestSearchItems_NameContains tests name substring matching
func TestSearchItems_NameContains(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name         string
		searchName   string
		shouldMatch  bool
		expectedName string
	}{
		{
			name:         "exact match",
			searchName:   "Knife",
			shouldMatch:  true,
			expectedName: "Knife",
		},
		{
			name:        "partial match",
			searchName:  "Knif",
			shouldMatch: true,
		},
		{
			name:        "case insensitive",
			searchName:  "knife",
			shouldMatch: true,
		},
		{
			name:        "non-existent",
			searchName:  "ThisItemDoesNotExist12345",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				NameContains: tt.searchName,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			if tt.shouldMatch && len(results) == 0 {
				t.Errorf("Expected to find matches for '%s', got none", tt.searchName)
			}

			if !tt.shouldMatch && len(results) > 0 {
				t.Errorf("Expected no matches for '%s', got %d", tt.searchName, len(results))
			}

			// If expected name is specified, verify it's in results
			if tt.expectedName != "" {
				found := false
				for _, item := range results {
					if item.Name == tt.expectedName {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected to find item '%s' in results", tt.expectedName)
				}
			}
		})
	}
}

// TestSearchItems_Pagination tests pagination (offset and limit)
func TestSearchItems_Pagination(t *testing.T) {
	sdk := setupTestSDK(t)

	// Get total count first
	allResults, err := sdk.SearchItems(ItemSearchQuery{
		Type: "Weapon",
	}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}
	totalCount := len(allResults)

	tests := []struct {
		name       string
		offset     int
		limit      int
		wantCount  int
		checkOrder bool
	}{
		{
			name:       "first page - limit 5",
			offset:     0,
			limit:      5,
			wantCount:  5,
			checkOrder: true,
		},
		{
			name:       "second page - offset 5, limit 5",
			offset:     5,
			limit:      5,
			wantCount:  5,
			checkOrder: true,
		},
		{
			name:       "last page partial",
			offset:     totalCount - 3,
			limit:      10,
			wantCount:  3,
			checkOrder: false,
		},
		{
			name:       "offset beyond results",
			offset:     totalCount + 10,
			limit:      5,
			wantCount:  0,
			checkOrder: false,
		},
		{
			name:       "no limit (returns all)",
			offset:     0,
			limit:      0,
			wantCount:  totalCount,
			checkOrder: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:   "Weapon",
				Offset: tt.offset,
				Limit:  tt.limit,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			if len(results) != tt.wantCount {
				t.Errorf("Expected %d results, got %d", tt.wantCount, len(results))
			}

			// Verify pagination doesn't change order
			if tt.checkOrder && len(results) > 0 {
				for i := 0; i < len(results); i++ {
					if tt.offset+i < len(allResults) {
						if results[i].ID != allResults[tt.offset+i].ID {
							t.Errorf("Result %d ID mismatch: got %d, expected %d", i, results[i].ID, allResults[tt.offset+i].ID)
						}
					}
				}
			}
		})
	}
}

// TestSearchItems_Sorting tests sorting options
func TestSearchItems_Sorting(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		sortBy    string
		sortOrder string
		wantErr   bool
	}{
		{
			name:      "sort by attack ascending",
			sortBy:    "attack",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by attack descending",
			sortBy:    "attack",
			sortOrder: "desc",
			wantErr:   false,
		},
		{
			name:      "sort by defense ascending",
			sortBy:    "defense",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by weight ascending",
			sortBy:    "weight",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by required_level ascending",
			sortBy:    "required_level",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by name ascending",
			sortBy:    "name",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by name descending",
			sortBy:    "name",
			sortOrder: "desc",
			wantErr:   false,
		},
		{
			name:      "default sort (no sort specified)",
			sortBy:    "",
			sortOrder: "",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:      "Weapon",
				Limit:     20,
				SortBy:    tt.sortBy,
				SortOrder: tt.sortOrder,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			if len(results) < 2 {
				t.Skip("Need at least 2 results to verify sorting")
			}

			// Verify sorting
			for i := 0; i < len(results)-1; i++ {
				effectiveOrder := tt.sortOrder
				if effectiveOrder == "" {
					effectiveOrder = "asc"
				}

				if effectiveOrder == "asc" {
					switch tt.sortBy {
					case "attack", "":
						if results[i].ATK > results[i+1].ATK {
							t.Errorf("Not sorted ascending by attack at index %d: %d > %d", i, results[i].ATK, results[i+1].ATK)
						}
					case "defense":
						if results[i].DEF > results[i+1].DEF {
							t.Errorf("Not sorted ascending by defense at index %d: %d > %d", i, results[i].DEF, results[i+1].DEF)
						}
					case "weight":
						if results[i].Weight > results[i+1].Weight {
							t.Errorf("Not sorted ascending by weight at index %d: %d > %d", i, results[i].Weight, results[i+1].Weight)
						}
					case "required_level":
						if results[i].EquipLevelMin > results[i+1].EquipLevelMin {
							t.Errorf("Not sorted ascending by required_level at index %d: %d > %d", i, results[i].EquipLevelMin, results[i+1].EquipLevelMin)
						}
					case "name":
						if results[i].Name > results[i+1].Name {
							t.Errorf("Not sorted ascending by name at index %d: %s > %s", i, results[i].Name, results[i+1].Name)
						}
					}
				} else if effectiveOrder == "desc" {
					switch tt.sortBy {
					case "attack":
						if results[i].ATK < results[i+1].ATK {
							t.Errorf("Not sorted descending by attack at index %d: %d < %d", i, results[i].ATK, results[i+1].ATK)
						}
					case "defense":
						if results[i].DEF < results[i+1].DEF {
							t.Errorf("Not sorted descending by defense at index %d: %d < %d", i, results[i].DEF, results[i+1].DEF)
						}
					case "weight":
						if results[i].Weight < results[i+1].Weight {
							t.Errorf("Not sorted descending by weight at index %d: %d < %d", i, results[i].Weight, results[i+1].Weight)
						}
					case "required_level":
						if results[i].EquipLevelMin < results[i+1].EquipLevelMin {
							t.Errorf("Not sorted descending by required_level at index %d: %d < %d", i, results[i].EquipLevelMin, results[i+1].EquipLevelMin)
						}
					case "name":
						if results[i].Name < results[i+1].Name {
							t.Errorf("Not sorted descending by name at index %d: %s < %s", i, results[i].Name, results[i+1].Name)
						}
					}
				}
			}
		})
	}
}

// TestSearchItems_MultipleFilters tests combining multiple filters (AND logic)
func TestSearchItems_MultipleFilters(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		query   ItemSearchQuery
		wantErr bool
	}{
		{
			name: "type + attack range",
			query: ItemSearchQuery{
				Type:      "Weapon",
				MinAttack: 20,
				MaxAttack: 100,
			},
			wantErr: false,
		},
		{
			name: "type + subtype + attack",
			query: ItemSearchQuery{
				Type:      "Weapon",
				SubType:   "Dagger",
				MinAttack: 10,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(tt.query, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchItems failed: %v", err)
			}

			// Verify all results meet ALL criteria (AND logic)
			for i, item := range results {
				if tt.query.Type != "" && item.Type != tt.query.Type {
					t.Errorf("Item %d (%s) type %s doesn't match %s", i, item.Name, item.Type, tt.query.Type)
				}
				if tt.query.SubType != "" && item.SubType != tt.query.SubType {
					t.Errorf("Item %d (%s) subtype %s doesn't match %s", i, item.Name, item.SubType, tt.query.SubType)
				}
				if tt.query.MinAttack > 0 && item.ATK < tt.query.MinAttack {
					t.Errorf("Item %d (%s) ATK %d below min %d", i, item.Name, item.ATK, tt.query.MinAttack)
				}
				if tt.query.MaxAttack > 0 && item.ATK > tt.query.MaxAttack {
					t.Errorf("Item %d (%s) ATK %d above max %d", i, item.Name, item.ATK, tt.query.MaxAttack)
				}
			}
		})
	}
}

// TestSearchItems_FormulaModeSupport tests RE vs Pre-RE mode
func TestSearchItems_FormulaModeSupport(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name string
		mode FormulaMode
	}{
		{
			name: "renewal mode",
			mode: FormulaModeRenewal,
		},
		{
			name: "classic mode",
			mode: FormulaModeClassic,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(ItemSearchQuery{
				Type:  "Weapon",
				Limit: 5,
			}, tt.mode)

			if err != nil {
				t.Fatalf("SearchItems failed for mode %s: %v", tt.mode, err)
			}

			if len(results) == 0 {
				t.Errorf("Expected results for mode %s", tt.mode)
			}
		})
	}
}

// TestSearchItems_NoMatches tests queries with no matching results
func TestSearchItems_NoMatches(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name  string
		query ItemSearchQuery
	}{
		{
			name: "impossible attack range",
			query: ItemSearchQuery{
				Type:      "Weapon",
				MinAttack: 9999,
			},
		},
		{
			name: "conflicting filters",
			query: ItemSearchQuery{
				Type:    "Weapon",
				SubType: "ThisSubTypeDoesNotExist",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchItems(tt.query, FormulaModeRenewal)

			// No matches should NOT return an error
			if err != nil {
				t.Fatalf("SearchItems should not error on no matches: %v", err)
			}

			if len(results) != 0 {
				t.Errorf("Expected 0 results, got %d", len(results))
			}
		})
	}
}

// TestSearchItems_InvalidQuery tests query validation
func TestSearchItems_InvalidQuery(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		query       ItemSearchQuery
		expectError string
	}{
		{
			name: "negative Limit",
			query: ItemSearchQuery{
				Limit: -1,
			},
			expectError: "Limit cannot be negative",
		},
		{
			name: "negative Offset",
			query: ItemSearchQuery{
				Offset: -5,
			},
			expectError: "Offset cannot be negative",
		},
		{
			name: "invalid SortBy",
			query: ItemSearchQuery{
				SortBy: "invalid_field",
			},
			expectError: "invalid SortBy",
		},
		{
			name: "invalid SortOrder",
			query: ItemSearchQuery{
				SortOrder: "invalid_order",
			},
			expectError: "invalid SortOrder",
		},
		{
			name: "negative MinAttack",
			query: ItemSearchQuery{
				MinAttack: -1,
			},
			expectError: "MinAttack cannot be negative",
		},
		{
			name: "MinAttack greater than MaxAttack",
			query: ItemSearchQuery{
				MinAttack: 100,
				MaxAttack: 50,
			},
			expectError: "MinAttack cannot be greater than MaxAttack",
		},
		{
			name: "negative MinDefense",
			query: ItemSearchQuery{
				MinDefense: -1,
			},
			expectError: "MinDefense cannot be negative",
		},
		{
			name: "MinDefense greater than MaxDefense",
			query: ItemSearchQuery{
				MinDefense: 50,
				MaxDefense: 20,
			},
			expectError: "MinDefense cannot be greater than MaxDefense",
		},
		{
			name: "negative MinMATK",
			query: ItemSearchQuery{
				MinMATK: -1,
			},
			expectError: "MinMATK cannot be negative",
		},
		{
			name: "MinMATK greater than MaxMATK",
			query: ItemSearchQuery{
				MinMATK: 100,
				MaxMATK: 50,
			},
			expectError: "MinMATK cannot be greater than MaxMATK",
		},
		{
			name: "negative MaxWeight",
			query: ItemSearchQuery{
				MaxWeight: -1,
			},
			expectError: "MaxWeight cannot be negative",
		},
		{
			name: "negative MaxRequiredLevel",
			query: ItemSearchQuery{
				MaxRequiredLevel: -1,
			},
			expectError: "MaxRequiredLevel cannot be negative",
		},
		{
			name: "negative MinSlots",
			query: ItemSearchQuery{
				MinSlots: -1,
			},
			expectError: "MinSlots cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.SearchItems(tt.query, FormulaModeRenewal)

			if err == nil {
				t.Fatal("Expected error but got none")
			}

			if tt.expectError != "" {
				errMsg := err.Error()
				found := false
				for i := 0; i <= len(errMsg)-len(tt.expectError); i++ {
					if errMsg[i:i+len(tt.expectError)] == tt.expectError {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Error message %q does not contain %q", errMsg, tt.expectError)
				}
			}
		})
	}
}

// TestSearchItems_ValidQueryEdgeCases tests valid edge cases
func TestSearchItems_ValidQueryEdgeCases(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name  string
		query ItemSearchQuery
	}{
		{
			name: "zero Limit is valid (means no limit)",
			query: ItemSearchQuery{
				Limit: 0,
			},
		},
		{
			name: "zero Offset is valid",
			query: ItemSearchQuery{
				Offset: 0,
			},
		},
		{
			name: "empty SortBy is valid (uses default)",
			query: ItemSearchQuery{
				SortBy:    "",
				SortOrder: "asc",
			},
		},
		{
			name: "empty SortOrder is valid (applies default 'asc')",
			query: ItemSearchQuery{
				SortBy:    "attack",
				SortOrder: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.SearchItems(tt.query, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("Expected no error for valid query, got: %v", err)
			}
		})
	}
}

// TestSearchItems_PaginationDeterministic tests that pagination is deterministic
func TestSearchItems_PaginationDeterministic(t *testing.T) {
	sdk := setupTestSDK(t)

	query := ItemSearchQuery{
		Type:      "Weapon",
		SortBy:    "attack",
		SortOrder: "asc",
	}

	// Run the same query multiple times
	var previousResults []*ItemInfo
	for i := 0; i < 3; i++ {
		results, err := sdk.SearchItems(query, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("SearchItems failed on iteration %d: %v", i, err)
		}

		if i > 0 {
			// Verify results are identical to previous run
			if len(results) != len(previousResults) {
				t.Errorf("Iteration %d: result count changed from %d to %d", i, len(previousResults), len(results))
			}

			for j := 0; j < len(results) && j < len(previousResults); j++ {
				if results[j].ID != previousResults[j].ID {
					t.Errorf("Iteration %d: result %d changed from ID %d to %d", i, j, previousResults[j].ID, results[j].ID)
				}
			}
		}

		previousResults = results
	}
}

// TestSearchItems_DefaultsApplication tests that defaults are applied correctly
func TestSearchItems_DefaultsApplication(t *testing.T) {
	sdk := setupTestSDK(t)

	// Query with empty SortOrder should apply default "asc"
	results1, err := sdk.SearchItems(ItemSearchQuery{
		Type:      "Weapon",
		SortBy:    "attack",
		SortOrder: "", // Empty - should default to "asc"
		Limit:     10,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	// Query with explicit "asc" should produce same results
	results2, err := sdk.SearchItems(ItemSearchQuery{
		Type:      "Weapon",
		SortBy:    "attack",
		SortOrder: "asc",
		Limit:     10,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchItems failed: %v", err)
	}

	// Results should be identical
	if len(results1) != len(results2) {
		t.Errorf("Default sort order not applied correctly: got %d results with empty sort order, %d with explicit asc",
			len(results1), len(results2))
	}

	// Check that items are in same order
	for i := range results1 {
		if i < len(results2) && results1[i].ID != results2[i].ID {
			t.Errorf("Item order differs at index %d: empty sort order gave %s, explicit asc gave %s",
				i, results1[i].Name, results2[i].Name)
		}
	}
}

// BenchmarkSearchItems_SimpleQuery benchmarks a simple query
func BenchmarkSearchItems_SimpleQuery(b *testing.B) {
	config := Config{
		RathenaDBPath: getTestDBPath(),
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	query := ItemSearchQuery{
		Type: "Weapon",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.SearchItems(query, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSearchItems_ComplexQuery benchmarks a complex query with multiple filters
func BenchmarkSearchItems_ComplexQuery(b *testing.B) {
	config := Config{
		RathenaDBPath: getTestDBPath(),
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	query := ItemSearchQuery{
		Type:      "Weapon",
		SubType:   "Dagger",
		MinAttack: 20,
		MaxAttack: 100,
		SortBy:    "attack",
		SortOrder: "desc",
		Limit:     50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.SearchItems(query, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}
