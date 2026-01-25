package ragnarokSDK

import (
	"testing"
)

// =============================================================================
// US-6.3: Monster Search Methods - Comprehensive Test Suite
// =============================================================================

// TestSearchMonsters_EmptyQuery tests searching with no filters (returns all monsters)
func TestSearchMonsters_EmptyQuery(t *testing.T) {
	sdk := setupTestSDK(t)

	results, err := sdk.SearchMonsters(MonsterSearchQuery{}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected non-empty results for empty query")
	}
}

// TestSearchMonsters_LevelRange tests level filtering
func TestSearchMonsters_LevelRange(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		minLevel int
		maxLevel int
		wantErr  bool
	}{
		{
			name:     "valid range 1-10",
			minLevel: 1,
			maxLevel: 10,
			wantErr:  false,
		},
		{
			name:     "valid range 20-30",
			minLevel: 20,
			maxLevel: 30,
			wantErr:  false,
		},
		{
			name:     "single level (min=max)",
			minLevel: 5,
			maxLevel: 5,
			wantErr:  false,
		},
		{
			name:     "only min level",
			minLevel: 10,
			maxLevel: 0,
			wantErr:  false,
		},
		{
			name:     "only max level",
			minLevel: 0,
			maxLevel: 20,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel: tt.minLevel,
				MaxLevel: tt.maxLevel,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results are within level range
			for i, monster := range results {
				if tt.minLevel > 0 && monster.Level < tt.minLevel {
					t.Errorf("Monster %d (%s) level %d below min %d", i, monster.Name, monster.Level, tt.minLevel)
				}
				if tt.maxLevel > 0 && monster.Level > tt.maxLevel {
					t.Errorf("Monster %d (%s) level %d above max %d", i, monster.Name, monster.Level, tt.maxLevel)
				}
			}
		})
	}
}

// TestSearchMonsters_ElementFilter tests element filtering
func TestSearchMonsters_ElementFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		elements []string
		wantErr  bool
	}{
		{
			name:     "single element - Fire",
			elements: []string{"Fire"},
			wantErr:  false,
		},
		{
			name:     "single element - Water",
			elements: []string{"Water"},
			wantErr:  false,
		},
		{
			name:     "multiple elements",
			elements: []string{"Fire", "Water", "Earth"},
			wantErr:  false,
		},
		{
			name:     "neutral element",
			elements: []string{"Neutral"},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				Elements: tt.elements,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results match one of the specified elements
			for i, monster := range results {
				found := false
				for _, elem := range tt.elements {
					if monster.Element == elem {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Monster %d (%s) has element %s, not in %v", i, monster.Name, monster.Element, tt.elements)
				}
			}
		})
	}
}

// TestSearchMonsters_RaceFilter tests race filtering
func TestSearchMonsters_RaceFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		races   []string
		wantErr bool
	}{
		{
			name:    "single race - Demon",
			races:   []string{"Demon"},
			wantErr: false,
		},
		{
			name:    "single race - Undead",
			races:   []string{"Undead"},
			wantErr: false,
		},
		{
			name:    "multiple races",
			races:   []string{"Demon", "Undead", "Dragon"},
			wantErr: false,
		},
		{
			name:    "plant race",
			races:   []string{"Plant"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				Races: tt.races,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results match one of the specified races
			for i, monster := range results {
				found := false
				for _, race := range tt.races {
					if monster.Race == race {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Monster %d (%s) has race %s, not in %v", i, monster.Name, monster.Race, tt.races)
				}
			}
		})
	}
}

// TestSearchMonsters_SizeFilter tests size filtering
func TestSearchMonsters_SizeFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		sizes   []string
		wantErr bool
	}{
		{
			name:    "small only",
			sizes:   []string{"Small"},
			wantErr: false,
		},
		{
			name:    "medium only",
			sizes:   []string{"Medium"},
			wantErr: false,
		},
		{
			name:    "large only",
			sizes:   []string{"Large"},
			wantErr: false,
		},
		{
			name:    "multiple sizes",
			sizes:   []string{"Small", "Medium"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				Sizes: tt.sizes,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results match one of the specified sizes
			for i, monster := range results {
				found := false
				for _, size := range tt.sizes {
					if monster.Size == size {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Monster %d (%s) has size %s, not in %v", i, monster.Name, monster.Size, tt.sizes)
				}
			}
		})
	}
}

// TestSearchMonsters_MultipleFilters tests combining multiple filters (AND logic)
func TestSearchMonsters_MultipleFilters(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		query   MonsterSearchQuery
		wantErr bool
	}{
		{
			name: "level + element",
			query: MonsterSearchQuery{
				MinLevel: 10,
				MaxLevel: 30,
				Elements: []string{"Fire"},
			},
			wantErr: false,
		},
		{
			name: "level + race + size",
			query: MonsterSearchQuery{
				MinLevel: 5,
				MaxLevel: 25,
				Races:    []string{"Demon", "Undead"},
				Sizes:    []string{"Medium", "Large"},
			},
			wantErr: false,
		},
		{
			name: "all filters combined",
			query: MonsterSearchQuery{
				MinLevel:   10,
				MaxLevel:   50,
				Elements:   []string{"Fire", "Water"},
				Races:      []string{"Demon"},
				Sizes:      []string{"Large"},
				MinBaseExp: 100,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(tt.query, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results meet ALL criteria (AND logic)
			for i, monster := range results {
				// Check level
				if tt.query.MinLevel > 0 && monster.Level < tt.query.MinLevel {
					t.Errorf("Monster %d (%s) level %d below min %d", i, monster.Name, monster.Level, tt.query.MinLevel)
				}
				if tt.query.MaxLevel > 0 && monster.Level > tt.query.MaxLevel {
					t.Errorf("Monster %d (%s) level %d above max %d", i, monster.Name, monster.Level, tt.query.MaxLevel)
				}

				// Check element
				if len(tt.query.Elements) > 0 {
					found := false
					for _, elem := range tt.query.Elements {
						if monster.Element == elem {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Monster %d (%s) element %s not in %v", i, monster.Name, monster.Element, tt.query.Elements)
					}
				}

				// Check race
				if len(tt.query.Races) > 0 {
					found := false
					for _, race := range tt.query.Races {
						if monster.Race == race {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Monster %d (%s) race %s not in %v", i, monster.Name, monster.Race, tt.query.Races)
					}
				}

				// Check size
				if len(tt.query.Sizes) > 0 {
					found := false
					for _, size := range tt.query.Sizes {
						if monster.Size == size {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Monster %d (%s) size %s not in %v", i, monster.Name, monster.Size, tt.query.Sizes)
					}
				}

				// Check base exp
				if tt.query.MinBaseExp > 0 && monster.BaseExp < tt.query.MinBaseExp {
					t.Errorf("Monster %d (%s) base exp %d below min %d", i, monster.Name, monster.BaseExp, tt.query.MinBaseExp)
				}
			}
		})
	}
}

// TestSearchMonsters_Pagination tests pagination (offset and limit)
func TestSearchMonsters_Pagination(t *testing.T) {
	sdk := setupTestSDK(t)

	// Get total count first
	allResults, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel: 1,
		MaxLevel: 50,
	}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}
	totalCount := len(allResults)

	tests := []struct {
		name       string
		offset     int
		limit      int
		wantCount  int
		wantErr    bool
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
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 50,
				Offset:   tt.offset,
				Limit:    tt.limit,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if len(results) != tt.wantCount {
				t.Errorf("Expected %d results, got %d", tt.wantCount, len(results))
			}

			// Verify pagination doesn't change order
			if tt.checkOrder && len(results) > 0 {
				// Results should match the corresponding slice of allResults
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

// TestSearchMonsters_Sorting tests sorting options
func TestSearchMonsters_Sorting(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		sortBy    string
		sortOrder string
		wantErr   bool
	}{
		{
			name:      "sort by level ascending",
			sortBy:    "level",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by level descending",
			sortBy:    "level",
			sortOrder: "desc",
			wantErr:   false,
		},
		{
			name:      "sort by base_exp ascending",
			sortBy:    "base_exp",
			sortOrder: "asc",
			wantErr:   false,
		},
		{
			name:      "sort by base_exp descending",
			sortBy:    "base_exp",
			sortOrder: "desc",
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
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:  1,
				MaxLevel:  30,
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
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if len(results) < 2 {
				t.Skip("Need at least 2 results to verify sorting")
			}

			// Verify sorting
			for i := 0; i < len(results)-1; i++ {
				// For ascending: current should be <= next
				// For descending: current should be >= next
				if tt.sortOrder == "asc" {
					switch tt.sortBy {
					case "level", "":
						if results[i].Level > results[i+1].Level {
							t.Errorf("Not sorted ascending by level at index %d: %d > %d", i, results[i].Level, results[i+1].Level)
						}
					case "base_exp":
						if results[i].BaseExp > results[i+1].BaseExp {
							t.Errorf("Not sorted ascending by base_exp at index %d: %d > %d", i, results[i].BaseExp, results[i+1].BaseExp)
						}
					case "name":
						if results[i].Name > results[i+1].Name {
							t.Errorf("Not sorted ascending by name at index %d: %s > %s", i, results[i].Name, results[i+1].Name)
						}
					}
				} else if tt.sortOrder == "desc" {
					switch tt.sortBy {
					case "level", "":
						if results[i].Level < results[i+1].Level {
							t.Errorf("Not sorted descending by level at index %d: %d < %d", i, results[i].Level, results[i+1].Level)
						}
					case "base_exp":
						if results[i].BaseExp < results[i+1].BaseExp {
							t.Errorf("Not sorted descending by base_exp at index %d: %d < %d", i, results[i].BaseExp, results[i+1].BaseExp)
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

// TestSearchMonsters_FormulaModeSupport tests RE vs Pre-RE mode
func TestSearchMonsters_FormulaModeSupport(t *testing.T) {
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
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 10,
				Limit:    5,
			}, tt.mode)

			if err != nil {
				t.Fatalf("SearchMonsters failed for mode %s: %v", tt.mode, err)
			}

			if len(results) == 0 {
				t.Errorf("Expected results for mode %s", tt.mode)
			}
		})
	}
}

// TestSearchMonsters_NoMatches tests queries with no matching results
func TestSearchMonsters_NoMatches(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name  string
		query MonsterSearchQuery
	}{
		{
			name: "impossible level range",
			query: MonsterSearchQuery{
				MinLevel: 999,
				MaxLevel: 1000,
			},
		},
		{
			name: "impossible exp range",
			query: MonsterSearchQuery{
				MinBaseExp: 999999999,
			},
		},
		{
			name: "conflicting filters",
			query: MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 5,
				Races:    []string{"ThisRaceDoesNotExist"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(tt.query, FormulaModeRenewal)

			// No matches should NOT return an error - it should return empty slice
			if err != nil {
				t.Fatalf("SearchMonsters should not error on no matches: %v", err)
			}

			if len(results) != 0 {
				t.Errorf("Expected 0 results, got %d", len(results))
			}
		})
	}
}

// TestSearchMonsters_NamePartialMatch tests name substring matching
func TestSearchMonsters_NamePartialMatch(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		searchName  string
		shouldFind  []string // Names that should be in results
		shouldMatch bool     // Should find at least one match
	}{
		{
			name:        "exact name match",
			searchName:  "Poring",
			shouldFind:  []string{"Poring"},
			shouldMatch: true,
		},
		{
			name:        "partial name match",
			searchName:  "Por",
			shouldFind:  []string{"Poring"},
			shouldMatch: true,
		},
		{
			name:        "case insensitive",
			searchName:  "poring",
			shouldFind:  []string{"Poring"},
			shouldMatch: true,
		},
		{
			name:        "non-existent name",
			searchName:  "ThisMonsterDoesNotExist",
			shouldFind:  []string{},
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				NameContains: tt.searchName,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.shouldMatch && len(results) == 0 {
				t.Errorf("Expected to find matches for '%s', got none", tt.searchName)
			}

			if !tt.shouldMatch && len(results) > 0 {
				t.Errorf("Expected no matches for '%s', got %d", tt.searchName, len(results))
			}

			// Check that expected names are in results
			for _, expectedName := range tt.shouldFind {
				found := false
				for _, result := range results {
					if result.Name == expectedName {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected to find '%s' in results", expectedName)
				}
			}
		})
	}
}

// TestSearchMonsters_BaseExpRange tests base exp filtering
func TestSearchMonsters_BaseExpRange(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name       string
		minBaseExp int
		maxBaseExp int
	}{
		{
			name:       "low exp range",
			minBaseExp: 1,
			maxBaseExp: 100,
		},
		{
			name:       "medium exp range",
			minBaseExp: 100,
			maxBaseExp: 1000,
		},
		{
			name:       "only min exp",
			minBaseExp: 500,
			maxBaseExp: 0,
		},
		{
			name:       "only max exp",
			minBaseExp: 0,
			maxBaseExp: 500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinBaseExp: tt.minBaseExp,
				MaxBaseExp: tt.maxBaseExp,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results are within exp range
			for i, monster := range results {
				if tt.minBaseExp > 0 && monster.BaseExp < tt.minBaseExp {
					t.Errorf("Monster %d (%s) base exp %d below min %d", i, monster.Name, monster.BaseExp, tt.minBaseExp)
				}
				if tt.maxBaseExp > 0 && monster.BaseExp > tt.maxBaseExp {
					t.Errorf("Monster %d (%s) base exp %d above max %d", i, monster.Name, monster.BaseExp, tt.maxBaseExp)
				}
			}
		})
	}
}

// TestSearchMonsters_PaginationDeterministic tests that pagination is deterministic
func TestSearchMonsters_PaginationDeterministic(t *testing.T) {
	sdk := setupTestSDK(t)

	query := MonsterSearchQuery{
		MinLevel:  1,
		MaxLevel:  30,
		SortBy:    "level",
		SortOrder: "asc",
	}

	// Run the same query multiple times
	var previousResults []*MonsterInfo
	for i := 0; i < 3; i++ {
		results, err := sdk.SearchMonsters(query, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("SearchMonsters failed on iteration %d: %v", i, err)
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

// TestSearchMonsters_InvalidQuery tests query validation
// This tests the validation requirements from US-6.03 spec lines 195-238
func TestSearchMonsters_InvalidQuery(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		query       MonsterSearchQuery
		expectError string
	}{
		{
			name: "negative Limit",
			query: MonsterSearchQuery{
				Limit: -1,
			},
			expectError: "Limit cannot be negative",
		},
		{
			name: "negative Offset",
			query: MonsterSearchQuery{
				Offset: -5,
			},
			expectError: "Offset cannot be negative",
		},
		{
			name: "invalid SortBy",
			query: MonsterSearchQuery{
				SortBy: "invalid_field",
			},
			expectError: "invalid SortBy",
		},
		{
			name: "invalid SortOrder",
			query: MonsterSearchQuery{
				SortOrder: "invalid_order",
			},
			expectError: "invalid SortOrder",
		},
		{
			name: "multiple validation errors - negative Limit",
			query: MonsterSearchQuery{
				Limit:     -10,
				SortBy:    "hp",
				SortOrder: "asc",
			},
			expectError: "Limit cannot be negative",
		},
		{
			name: "negative MinLevel",
			query: MonsterSearchQuery{
				MinLevel: -1,
			},
			expectError: "MinLevel cannot be negative",
		},
		{
			name: "negative MaxLevel",
			query: MonsterSearchQuery{
				MaxLevel: -5,
			},
			expectError: "MaxLevel cannot be negative",
		},
		{
			name: "MinLevel greater than MaxLevel",
			query: MonsterSearchQuery{
				MinLevel: 50,
				MaxLevel: 20,
			},
			expectError: "MinLevel cannot be greater than MaxLevel",
		},
		{
			name: "MinBaseExp greater than MaxBaseExp",
			query: MonsterSearchQuery{
				MinBaseExp: 1000,
				MaxBaseExp: 500,
			},
			expectError: "MinBaseExp cannot be greater than MaxBaseExp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.SearchMonsters(tt.query, FormulaModeRenewal)

			if err == nil {
				t.Fatal("Expected error but got none")
			}

			if tt.expectError != "" {
				errMsg := err.Error()
				if len(errMsg) == 0 || len(tt.expectError) == 0 {
					t.Fatalf("Error message is empty: got %q, want to contain %q", errMsg, tt.expectError)
				}
				// Check if error message contains expected text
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

// TestSearchMonsters_ValidQueryEdgeCases tests valid edge cases
func TestSearchMonsters_ValidQueryEdgeCases(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name  string
		query MonsterSearchQuery
	}{
		{
			name: "zero Limit is valid (means no limit)",
			query: MonsterSearchQuery{
				Limit: 0,
			},
		},
		{
			name: "zero Offset is valid",
			query: MonsterSearchQuery{
				Offset: 0,
			},
		},
		{
			name: "empty SortBy is valid (uses default)",
			query: MonsterSearchQuery{
				SortBy:    "",
				SortOrder: "asc",
			},
		},
		{
			name: "empty SortOrder is valid (applies default 'asc')",
			query: MonsterSearchQuery{
				SortBy:    "level",
				SortOrder: "",
			},
		},
		{
			name: "all valid sort options",
			query: MonsterSearchQuery{
				SortBy:    "level",
				SortOrder: "asc",
			},
		},
		{
			name: "valid sort by hp",
			query: MonsterSearchQuery{
				SortBy:    "hp",
				SortOrder: "desc",
			},
		},
		{
			name: "valid sort by base_exp",
			query: MonsterSearchQuery{
				SortBy:    "base_exp",
				SortOrder: "asc",
			},
		},
		{
			name: "valid sort by job_exp",
			query: MonsterSearchQuery{
				SortBy:    "job_exp",
				SortOrder: "desc",
			},
		},
		{
			name: "valid sort by name",
			query: MonsterSearchQuery{
				SortBy:    "name",
				SortOrder: "asc",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := sdk.SearchMonsters(tt.query, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("Expected no error for valid query, got: %v", err)
			}
		})
	}
}

// TestSearchMonsters_DefaultsApplication tests that defaults are applied correctly
func TestSearchMonsters_DefaultsApplication(t *testing.T) {
	sdk := setupTestSDK(t)

	// Query with empty SortOrder should apply default "asc"
	results1, err := sdk.SearchMonsters(MonsterSearchQuery{
		SortBy:    "level",
		SortOrder: "", // Empty - should default to "asc"
		Limit:     10,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Query with explicit "asc" should produce same results
	results2, err := sdk.SearchMonsters(MonsterSearchQuery{
		SortBy:    "level",
		SortOrder: "asc",
		Limit:     10,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Results should be identical
	if len(results1) != len(results2) {
		t.Errorf("Default sort order not applied correctly: got %d results with empty sort order, %d with explicit asc",
			len(results1), len(results2))
	}

	// Check that monsters are in same order
	for i := range results1 {
		if results1[i].ID != results2[i].ID {
			t.Errorf("Monster order differs at index %d: empty sort order gave %s, explicit asc gave %s",
				i, results1[i].Name, results2[i].Name)
		}
	}
}

// TestSearchMonsters_PaginationWithoutSortBy tests that pagination is deterministic
// even when SortBy is not specified (AC-6.03.4)
func TestSearchMonsters_PaginationWithoutSortBy(t *testing.T) {
	sdk := setupTestSDK(t)

	query := MonsterSearchQuery{
		MinLevel: 1,
		MaxLevel: 50,
		Offset:   0,
		Limit:    10,
		// NO SortBy specified - should still be deterministic
	}

	// Run the query twice
	results1, err := sdk.SearchMonsters(query, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed on first run: %v", err)
	}

	results2, err := sdk.SearchMonsters(query, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed on second run: %v", err)
	}

	// Verify results are deterministic (same order, same monsters)
	if len(results1) != len(results2) {
		t.Errorf("Result count differs: first run=%d, second run=%d", len(results1), len(results2))
	}

	// Compare that both runs return identical monster IDs in same order
	for i := 0; i < len(results1) && i < len(results2); i++ {
		if results1[i].ID != results2[i].ID {
			t.Errorf("Result %d differs: first run ID=%d (%s), second run ID=%d (%s)",
				i, results1[i].ID, results1[i].Name, results2[i].ID, results2[i].Name)
		}
	}

	// Test pagination consistency across multiple pages
	page1, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel: 1,
		MaxLevel: 50,
		Offset:   0,
		Limit:    5,
	}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed for page 1: %v", err)
	}

	page2, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel: 1,
		MaxLevel: 50,
		Offset:   5,
		Limit:    5,
	}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed for page 2: %v", err)
	}

	// Get all results at once
	allResults, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel: 1,
		MaxLevel: 50,
		Offset:   0,
		Limit:    10,
	}, FormulaModeRenewal)
	if err != nil {
		t.Fatalf("SearchMonsters failed for all results: %v", err)
	}

	// Verify paginated results match the all-at-once results
	if len(allResults) != len(page1)+len(page2) {
		t.Errorf("Paginated results don't match full results: page1=%d, page2=%d, all=%d",
			len(page1), len(page2), len(allResults))
	}

	// Verify page 1 matches first 5 of allResults
	for i := 0; i < len(page1) && i < len(allResults); i++ {
		if page1[i].ID != allResults[i].ID {
			t.Errorf("Page 1 result %d differs: page1 ID=%d, all ID=%d", i, page1[i].ID, allResults[i].ID)
		}
	}

	// Verify page 2 matches next 5 of allResults
	for i := 0; i < len(page2) && i+5 < len(allResults); i++ {
		if page2[i].ID != allResults[i+5].ID {
			t.Errorf("Page 2 result %d differs: page2 ID=%d, all ID=%d", i, page2[i].ID, allResults[i+5].ID)
		}
	}
}

// TestSearchMonsters_Performance tests search performance
func TestSearchMonsters_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	sdk := setupTestSDK(t)

	// Typical query with moderate filters
	query := MonsterSearchQuery{
		MinLevel:  10,
		MaxLevel:  50,
		Elements:  []string{"Fire", "Water"},
		Limit:     100,
		SortBy:    "level",
		SortOrder: "asc",
	}

	// Run multiple times and measure
	iterations := 100
	for i := 0; i < iterations; i++ {
		_, err := sdk.SearchMonsters(query, FormulaModeRenewal)
		if err != nil {
			t.Fatalf("SearchMonsters failed: %v", err)
		}
	}

	// Test should complete in reasonable time
	// Actual performance check is implicit - test will timeout if too slow
}

// BenchmarkSearchMonsters_SimpleQuery benchmarks a simple query
func BenchmarkSearchMonsters_SimpleQuery(b *testing.B) {
	config := Config{
		RathenaDBPath: getTestDBPath(),
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	query := MonsterSearchQuery{
		MinLevel: 10,
		MaxLevel: 30,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.SearchMonsters(query, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSearchMonsters_ComplexQuery benchmarks a complex query with multiple filters
func BenchmarkSearchMonsters_ComplexQuery(b *testing.B) {
	config := Config{
		RathenaDBPath: getTestDBPath(),
	}
	sdk, err := NewSDK(config)
	if err != nil {
		b.Fatalf("Failed to create SDK: %v", err)
	}
	defer sdk.Close()

	query := MonsterSearchQuery{
		MinLevel:   10,
		MaxLevel:   50,
		Elements:   []string{"Fire", "Water", "Earth"},
		Races:      []string{"Demon", "Undead"},
		Sizes:      []string{"Medium", "Large"},
		MinBaseExp: 100,
		SortBy:     "base_exp",
		SortOrder:  "desc",
		Limit:      50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := sdk.SearchMonsters(query, FormulaModeRenewal)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// =============================================================================
// Spawn Location Filtering Tests
// =============================================================================

// TestSearchMonsters_SpawnCountFilter tests filtering by minimum spawn count
func TestSearchMonsters_SpawnCountFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name          string
		minSpawnCount int
		wantErr       bool
	}{
		{
			name:          "at least 100 spawns",
			minSpawnCount: 100,
			wantErr:       false,
		},
		{
			name:          "at least 500 spawns",
			minSpawnCount: 500,
			wantErr:       false,
		},
		{
			name:          "at least 1000 spawns",
			minSpawnCount: 1000,
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinSpawnCount: tt.minSpawnCount,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results meet minimum spawn count
			for _, monster := range results {
				if monster.TotalSpawnCount < tt.minSpawnCount {
					t.Errorf("Monster %s has %d spawns, expected at least %d",
						monster.Name, monster.TotalSpawnCount, tt.minSpawnCount)
				}
			}
		})
	}
}

// TestSearchMonsters_MapCountFilter tests filtering by minimum map count
func TestSearchMonsters_MapCountFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name        string
		minMapCount int
		wantErr     bool
	}{
		{
			name:        "at least 5 maps",
			minMapCount: 5,
			wantErr:     false,
		},
		{
			name:        "at least 10 maps",
			minMapCount: 10,
			wantErr:     false,
		},
		{
			name:        "at least 20 maps",
			minMapCount: 20,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinMapCount: tt.minMapCount,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results meet minimum map count
			for _, monster := range results {
				if monster.SpawnMapCount < tt.minMapCount {
					t.Errorf("Monster %s spawns on %d maps, expected at least %d",
						monster.Name, monster.SpawnMapCount, tt.minMapCount)
				}
			}
		})
	}
}

// TestSearchMonsters_SpawnMapFilter tests filtering by specific map
func TestSearchMonsters_SpawnMapFilter(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name     string
		spawnMap string
		wantErr  bool
	}{
		{
			name:     "prt_fild08",
			spawnMap: "prt_fild08",
			wantErr:  false,
		},
		{
			name:     "gef_fild00",
			spawnMap: "gef_fild00",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				SpawnMap: tt.spawnMap,
			}, FormulaModeRenewal)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results spawn on the specified map
			for _, monster := range results {
				found := false
				for _, spawn := range monster.SpawnLocations {
					if spawn.Map == tt.spawnMap {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Monster %s does not spawn on map %s",
						monster.Name, tt.spawnMap)
				}
			}
		})
	}
}

// TestSearchMonsters_CombinedSpawnFilters tests combining multiple spawn filters
func TestSearchMonsters_CombinedSpawnFilters(t *testing.T) {
	sdk := setupTestSDK(t)

	// Find monsters with at least 100 spawns on at least 5 maps
	results, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinSpawnCount: 100,
		MinMapCount:   5,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Verify all results meet both criteria
	for _, monster := range results {
		if monster.TotalSpawnCount < 100 {
			t.Errorf("Monster %s has %d spawns, expected at least 100",
				monster.Name, monster.TotalSpawnCount)
		}
		if monster.SpawnMapCount < 5 {
			t.Errorf("Monster %s spawns on %d maps, expected at least 5",
				monster.Name, monster.SpawnMapCount)
		}
	}
}

// TestSearchMonsters_SpawnFiltersWithOtherFilters tests spawn filters combined with other filters
func TestSearchMonsters_SpawnFiltersWithOtherFilters(t *testing.T) {
	sdk := setupTestSDK(t)

	// Find Fire element monsters with at least 50 spawns
	results, err := sdk.SearchMonsters(MonsterSearchQuery{
		Elements:      []string{"Fire"},
		MinSpawnCount: 50,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Verify all results meet both criteria
	for _, monster := range results {
		if monster.Element != "Fire" {
			t.Errorf("Monster %s has element %s, expected Fire",
				monster.Name, monster.Element)
		}
		if monster.TotalSpawnCount < 50 {
			t.Errorf("Monster %s has %d spawns, expected at least 50",
				monster.Name, monster.TotalSpawnCount)
		}
	}
}

// TestSearchMonsters_NoSpawnData tests filtering when some monsters have no spawn data
func TestSearchMonsters_NoSpawnData(t *testing.T) {
	sdk := setupTestSDK(t)

	// Search with spawn filters should exclude monsters with no spawn data
	results, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinSpawnCount: 1,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Verify all results have at least some spawn data
	for _, monster := range results {
		if monster.TotalSpawnCount == 0 {
			t.Errorf("Monster %s has no spawn data but passed MinSpawnCount=1 filter",
				monster.Name)
		}
	}
}
