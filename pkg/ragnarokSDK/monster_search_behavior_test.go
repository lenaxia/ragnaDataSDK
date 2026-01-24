package ragnarokSDK

import (
	"testing"
)

// =============================================================================
// US-6.3: Monster Search - Behavior Filtering Tests (AC2)
// =============================================================================

// TestSearchMonsters_BehaviorFilter_IsAggressive tests aggressive monster filtering
func TestSearchMonsters_BehaviorFilter_IsAggressive(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name         string
		isAggressive *bool
		wantAny      bool // Whether we expect results (false = may be empty)
	}{
		{
			name:         "aggressive only",
			isAggressive: boolPtr(true),
			wantAny:      false, // May have no aggressive monsters in test data
		},
		{
			name:         "non-aggressive only",
			isAggressive: boolPtr(false),
			wantAny:      true, // Should have non-aggressive monsters
		},
		{
			name:         "no filter (nil)",
			isAggressive: nil,
			wantAny:      true, // Should return all monsters
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:     1,
				MaxLevel:     50,
				IsAggressive: tt.isAggressive,
				Limit:        100,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.wantAny && len(results) == 0 {
				t.Error("Expected some results")
			}

			// Verify all results match the filter
			if tt.isAggressive != nil {
				for i, monster := range results {
					if monster.IsAggressive != *tt.isAggressive {
						t.Errorf("Monster %d (%s) IsAggressive=%v, expected %v",
							i, monster.Name, monster.IsAggressive, *tt.isAggressive)
					}
				}
			}
		})
	}
}

// TestSearchMonsters_BehaviorFilter_CanAssist tests assist behavior filtering
func TestSearchMonsters_BehaviorFilter_CanAssist(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		canAssist *bool
		wantAny   bool // Whether we expect results (false = may be empty)
	}{
		{
			name:      "can assist only",
			canAssist: boolPtr(true),
			wantAny:   false, // May have no assist monsters in test data
		},
		{
			name:      "cannot assist only",
			canAssist: boolPtr(false),
			wantAny:   true, // Should have non-assist monsters
		},
		{
			name:      "no filter (nil)",
			canAssist: nil,
			wantAny:   true, // Should return all monsters
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:  1,
				MaxLevel:  50,
				CanAssist: tt.canAssist,
				Limit:     100,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.wantAny && len(results) == 0 {
				t.Error("Expected some results")
			}

			// Verify all results match the filter
			if tt.canAssist != nil {
				for i, monster := range results {
					if monster.CanAssist != *tt.canAssist {
						t.Errorf("Monster %d (%s) CanAssist=%v, expected %v",
							i, monster.Name, monster.CanAssist, *tt.canAssist)
					}
				}
			}
		})
	}
}

// TestSearchMonsters_BehaviorFilter_IsBoss tests boss/MVP filtering
func TestSearchMonsters_BehaviorFilter_IsBoss(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		isBoss  *bool
		wantAny bool
	}{
		{
			name:    "boss only",
			isBoss:  boolPtr(true),
			wantAny: true,
		},
		{
			name:    "non-boss only",
			isBoss:  boolPtr(false),
			wantAny: true,
		},
		{
			name:    "no filter (nil)",
			isBoss:  nil,
			wantAny: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 99,
				IsBoss:   tt.isBoss,
				Limit:    100,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.wantAny && len(results) == 0 {
				t.Error("Expected some results")
			}

			// Verify all results match the filter
			if tt.isBoss != nil {
				for i, monster := range results {
					if monster.IsBoss != *tt.isBoss {
						t.Errorf("Monster %d (%s) IsBoss=%v, expected %v",
							i, monster.Name, monster.IsBoss, *tt.isBoss)
					}
				}
			}
		})
	}
}

// TestSearchMonsters_BehaviorFilter_IsPlant tests plant-type filtering
func TestSearchMonsters_BehaviorFilter_IsPlant(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name    string
		isPlant *bool
		wantAny bool
	}{
		{
			name:    "plant only",
			isPlant: boolPtr(true),
			wantAny: true,
		},
		{
			name:    "non-plant only",
			isPlant: boolPtr(false),
			wantAny: true,
		},
		{
			name:    "no filter (nil)",
			isPlant: nil,
			wantAny: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel: 1,
				MaxLevel: 50,
				IsPlant:  tt.isPlant,
				Limit:    100,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if tt.wantAny && len(results) == 0 {
				t.Error("Expected some results")
			}

			// Verify all results match the filter
			if tt.isPlant != nil {
				for i, monster := range results {
					if monster.IsPlant != *tt.isPlant {
						t.Errorf("Monster %d (%s) IsPlant=%v, expected %v",
							i, monster.Name, monster.IsPlant, *tt.isPlant)
					}
				}
			}
		})
	}
}

// TestSearchMonsters_BehaviorFilter_Combined tests combining multiple behavior filters
func TestSearchMonsters_BehaviorFilter_Combined(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name         string
		isAggressive *bool
		canAssist    *bool
		isBoss       *bool
		isPlant      *bool
	}{
		{
			name:         "aggressive + can assist",
			isAggressive: boolPtr(true),
			canAssist:    boolPtr(true),
		},
		{
			name:         "non-aggressive + non-plant",
			isAggressive: boolPtr(false),
			isPlant:      boolPtr(false),
		},
		{
			name:         "boss + aggressive",
			isBoss:       boolPtr(true),
			isAggressive: boolPtr(true),
		},
		{
			name:         "plant + non-aggressive",
			isPlant:      boolPtr(true),
			isAggressive: boolPtr(false),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:     1,
				MaxLevel:     99,
				IsAggressive: tt.isAggressive,
				CanAssist:    tt.canAssist,
				IsBoss:       tt.isBoss,
				IsPlant:      tt.isPlant,
				Limit:        100,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			// Verify all results match ALL filters (AND logic)
			for i, monster := range results {
				if tt.isAggressive != nil && monster.IsAggressive != *tt.isAggressive {
					t.Errorf("Monster %d (%s) IsAggressive=%v, expected %v",
						i, monster.Name, monster.IsAggressive, *tt.isAggressive)
				}
				if tt.canAssist != nil && monster.CanAssist != *tt.canAssist {
					t.Errorf("Monster %d (%s) CanAssist=%v, expected %v",
						i, monster.Name, monster.CanAssist, *tt.canAssist)
				}
				if tt.isBoss != nil && monster.IsBoss != *tt.isBoss {
					t.Errorf("Monster %d (%s) IsBoss=%v, expected %v",
						i, monster.Name, monster.IsBoss, *tt.isBoss)
				}
				if tt.isPlant != nil && monster.IsPlant != *tt.isPlant {
					t.Errorf("Monster %d (%s) IsPlant=%v, expected %v",
						i, monster.Name, monster.IsPlant, *tt.isPlant)
				}
			}
		})
	}
}

// TestSearchMonsters_BehaviorFilter_WithOtherFilters tests behavior filters combined with other filters
func TestSearchMonsters_BehaviorFilter_WithOtherFilters(t *testing.T) {
	sdk := setupTestSDK(t)

	// Test: Level + Element + Behavior
	isAggressive := true
	results, err := sdk.SearchMonsters(MonsterSearchQuery{
		MinLevel:     10,
		MaxLevel:     30,
		Elements:     []string{"Fire", "Water"},
		IsAggressive: &isAggressive,
		Limit:        50,
	}, FormulaModeRenewal)

	if err != nil {
		t.Fatalf("SearchMonsters failed: %v", err)
	}

	// Verify all filters are applied
	for i, monster := range results {
		// Level check
		if monster.Level < 10 || monster.Level > 30 {
			t.Errorf("Monster %d (%s) level %d out of range", i, monster.Name, monster.Level)
		}

		// Element check
		if monster.Element != "Fire" && monster.Element != "Water" {
			t.Errorf("Monster %d (%s) has element %s, not Fire or Water", i, monster.Name, monster.Element)
		}

		// Behavior check
		if !monster.IsAggressive {
			t.Errorf("Monster %d (%s) is not aggressive", i, monster.Name)
		}
	}
}

// TestSearchMonsters_Sorting_HP tests sorting by HP (AC5)
func TestSearchMonsters_Sorting_HP(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		sortOrder string
	}{
		{
			name:      "sort by HP ascending",
			sortOrder: "asc",
		},
		{
			name:      "sort by HP descending",
			sortOrder: "desc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:  1,
				MaxLevel:  50,
				Limit:     20,
				SortBy:    "hp",
				SortOrder: tt.sortOrder,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if len(results) < 2 {
				t.Skip("Need at least 2 results to verify sorting")
			}

			// Verify HP sorting
			for i := 0; i < len(results)-1; i++ {
				if tt.sortOrder == "asc" {
					if results[i].HP > results[i+1].HP {
						t.Errorf("Not sorted ascending by HP at index %d: %d > %d", i, results[i].HP, results[i+1].HP)
					}
				} else {
					if results[i].HP < results[i+1].HP {
						t.Errorf("Not sorted descending by HP at index %d: %d < %d", i, results[i].HP, results[i+1].HP)
					}
				}
			}
		})
	}
}

// TestSearchMonsters_Sorting_JobExp tests sorting by job exp (AC5)
func TestSearchMonsters_Sorting_JobExp(t *testing.T) {
	sdk := setupTestSDK(t)

	tests := []struct {
		name      string
		sortOrder string
	}{
		{
			name:      "sort by job_exp ascending",
			sortOrder: "asc",
		},
		{
			name:      "sort by job_exp descending",
			sortOrder: "desc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := sdk.SearchMonsters(MonsterSearchQuery{
				MinLevel:  1,
				MaxLevel:  50,
				Limit:     20,
				SortBy:    "job_exp",
				SortOrder: tt.sortOrder,
			}, FormulaModeRenewal)

			if err != nil {
				t.Fatalf("SearchMonsters failed: %v", err)
			}

			if len(results) < 2 {
				t.Skip("Need at least 2 results to verify sorting")
			}

			// Verify job_exp sorting
			for i := 0; i < len(results)-1; i++ {
				if tt.sortOrder == "asc" {
					if results[i].JobExp > results[i+1].JobExp {
						t.Errorf("Not sorted ascending by job_exp at index %d: %d > %d", i, results[i].JobExp, results[i+1].JobExp)
					}
				} else {
					if results[i].JobExp < results[i+1].JobExp {
						t.Errorf("Not sorted descending by job_exp at index %d: %d < %d", i, results[i].JobExp, results[i+1].JobExp)
					}
				}
			}
		})
	}
}

// boolPtr is a helper to create bool pointers
func boolPtr(b bool) *bool {
	return &b
}
