package iro_test

import (
	"fmt"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/formulas/iro"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// US-2.7: Element Modifier Lookup Tests
// ============================================================================

func TestGetElementModifier_ValidCombinations(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name           string
		attackElement  string
		defenseElement string
		defenseLv      int
		expected       float64
	}{
		// Neutral element tests
		{
			name:           "Neutral vs Neutral Lv1 (neutral)",
			attackElement:  "Neutral",
			defenseElement: "Neutral",
			defenseLv:      1,
			expected:       1.0,
		},
		{
			name:           "Neutral vs Ghost Lv1 (immune)",
			attackElement:  "Neutral",
			defenseElement: "Ghost",
			defenseLv:      1,
			expected:       0.0,
		},
		{
			name:           "Neutral vs Ghost Lv4 (immune)",
			attackElement:  "Neutral",
			defenseElement: "Ghost",
			defenseLv:      4,
			expected:       0.0,
		},

		// Fire vs Earth (advantage)
		{
			name:           "Fire vs Earth Lv1 (strong advantage)",
			attackElement:  "Fire",
			defenseElement: "Earth",
			defenseLv:      1,
			expected:       1.5,
		},
		{
			name:           "Fire vs Earth Lv2 (stronger advantage)",
			attackElement:  "Fire",
			defenseElement: "Earth",
			defenseLv:      2,
			expected:       1.75,
		},
		{
			name:           "Fire vs Earth Lv3 (very strong advantage)",
			attackElement:  "Fire",
			defenseElement: "Earth",
			defenseLv:      3,
			expected:       2.0,
		},
		{
			name:           "Fire vs Earth Lv4 (maximum advantage)",
			attackElement:  "Fire",
			defenseElement: "Earth",
			defenseLv:      4,
			expected:       2.0,
		},

		// Fire vs Water (disadvantage)
		{
			name:           "Fire vs Water Lv1 (disadvantage)",
			attackElement:  "Fire",
			defenseElement: "Water",
			defenseLv:      1,
			expected:       0.5,
		},
		{
			name:           "Fire vs Water Lv2 (strong disadvantage)",
			attackElement:  "Fire",
			defenseElement: "Water",
			defenseLv:      2,
			expected:       0.25,
		},
		{
			name:           "Fire vs Water Lv3 (very strong disadvantage)",
			attackElement:  "Fire",
			defenseElement: "Water",
			defenseLv:      3,
			expected:       0.0,
		},
		{
			name:           "Fire vs Water Lv4 (immune)",
			attackElement:  "Fire",
			defenseElement: "Water",
			defenseLv:      4,
			expected:       0.0,
		},

		// Fire vs Fire (same element)
		{
			name:           "Fire vs Fire Lv1 (strong disadvantage)",
			attackElement:  "Fire",
			defenseElement: "Fire",
			defenseLv:      1,
			expected:       0.25,
		},
		{
			name:           "Fire vs Fire Lv2 (immune)",
			attackElement:  "Fire",
			defenseElement: "Fire",
			defenseLv:      2,
			expected:       0.0,
		},

		// Water vs Fire (advantage)
		{
			name:           "Water vs Fire Lv1 (strong advantage)",
			attackElement:  "Water",
			defenseElement: "Fire",
			defenseLv:      1,
			expected:       1.5,
		},
		{
			name:           "Water vs Fire Lv2 (stronger advantage)",
			attackElement:  "Water",
			defenseElement: "Fire",
			defenseLv:      2,
			expected:       1.75,
		},
		{
			name:           "Water vs Fire Lv3 (very strong advantage)",
			attackElement:  "Water",
			defenseElement: "Fire",
			defenseLv:      3,
			expected:       2.0,
		},

		// Water vs Wind (disadvantage)
		{
			name:           "Water vs Wind Lv1 (disadvantage)",
			attackElement:  "Water",
			defenseElement: "Wind",
			defenseLv:      1,
			expected:       0.5,
		},

		// Water vs Water (same element)
		{
			name:           "Water vs Water Lv1 (strong disadvantage)",
			attackElement:  "Water",
			defenseElement: "Water",
			defenseLv:      1,
			expected:       0.25,
		},

		// Earth vs Wind (advantage)
		{
			name:           "Earth vs Wind Lv1 (strong advantage)",
			attackElement:  "Earth",
			defenseElement: "Wind",
			defenseLv:      1,
			expected:       1.5,
		},
		{
			name:           "Earth vs Wind Lv3 (very strong advantage)",
			attackElement:  "Earth",
			defenseElement: "Wind",
			defenseLv:      3,
			expected:       2.0,
		},

		// Earth vs Water (disadvantage)
		{
			name:           "Earth vs Water Lv1 (disadvantage)",
			attackElement:  "Earth",
			defenseElement: "Water",
			defenseLv:      1,
			expected:       0.5,
		},

		// Wind vs Earth (disadvantage)
		{
			name:           "Wind vs Earth Lv1 (disadvantage)",
			attackElement:  "Wind",
			defenseElement: "Earth",
			defenseLv:      1,
			expected:       0.5,
		},

		// Holy vs Undead (advantage)
		{
			name:           "Holy vs Undead Lv1 (strong advantage)",
			attackElement:  "Holy",
			defenseElement: "Undead",
			defenseLv:      1,
			expected:       1.5,
		},
		{
			name:           "Holy vs Undead Lv2 (stronger advantage)",
			attackElement:  "Holy",
			defenseElement: "Undead",
			defenseLv:      2,
			expected:       1.75,
		},
		{
			name:           "Holy vs Undead Lv3 (very strong advantage)",
			attackElement:  "Holy",
			defenseElement: "Undead",
			defenseLv:      3,
			expected:       2.0,
		},

		// Holy vs Dark (advantage)
		{
			name:           "Holy vs Dark Lv1 (advantage)",
			attackElement:  "Holy",
			defenseElement: "Dark",
			defenseLv:      1,
			expected:       1.25,
		},

		// Dark vs Holy (advantage)
		{
			name:           "Dark vs Holy Lv1 (advantage)",
			attackElement:  "Dark",
			defenseElement: "Holy",
			defenseLv:      1,
			expected:       1.25,
		},

		// Poison special cases
		{
			name:           "Poison vs Poison Lv1 (immune)",
			attackElement:  "Poison",
			defenseElement: "Poison",
			defenseLv:      1,
			expected:       0.0,
		},
		{
			name:           "Poison vs Undead Lv1 (disadvantage)",
			attackElement:  "Poison",
			defenseElement: "Undead",
			defenseLv:      1,
			expected:       0.5,
		},

		// Ghost special cases
		{
			name:           "Ghost vs Holy Lv1 (disadvantage)",
			attackElement:  "Ghost",
			defenseElement: "Holy",
			defenseLv:      1,
			expected:       0.75,
		},
		{
			name:           "Ghost vs Ghost Lv1 (advantage)",
			attackElement:  "Ghost",
			defenseElement: "Ghost",
			defenseLv:      1,
			expected:       1.25,
		},

		// Undead special cases
		{
			name:           "Undead vs Holy Lv1 (immune)",
			attackElement:  "Undead",
			defenseElement: "Holy",
			defenseLv:      1,
			expected:       0.0,
		},
		{
			name:           "Undead vs Undead Lv1 (immune)",
			attackElement:  "Undead",
			defenseElement: "Undead",
			defenseLv:      1,
			expected:       0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifier := provider.GetElementModifier(tt.attackElement, tt.defenseElement, tt.defenseLv)
			assert.InDelta(t, tt.expected, modifier, 0.001,
				"Element modifier mismatch for %s vs %s Lv%d",
				tt.attackElement, tt.defenseElement, tt.defenseLv)
		})
	}
}

func TestGetElementModifier_DefenseLevelScaling(t *testing.T) {
	provider := iro.NewProvider()

	// Test that defense level increases advantage/disadvantage
	t.Run("Fire vs Earth (advantage scales up)", func(t *testing.T) {
		lv1 := provider.GetElementModifier("Fire", "Earth", 1)
		lv2 := provider.GetElementModifier("Fire", "Earth", 2)
		lv3 := provider.GetElementModifier("Fire", "Earth", 3)
		lv4 := provider.GetElementModifier("Fire", "Earth", 4)

		// Each level should increase or maintain advantage
		assert.LessOrEqual(t, lv1, lv2, "Lv2 should be >= Lv1")
		assert.LessOrEqual(t, lv2, lv3, "Lv3 should be >= Lv2")
		assert.LessOrEqual(t, lv3, lv4, "Lv4 should be >= Lv3")
	})

	t.Run("Fire vs Water (disadvantage scales down)", func(t *testing.T) {
		lv1 := provider.GetElementModifier("Fire", "Water", 1)
		lv2 := provider.GetElementModifier("Fire", "Water", 2)
		lv3 := provider.GetElementModifier("Fire", "Water", 3)
		lv4 := provider.GetElementModifier("Fire", "Water", 4)

		// Each level should decrease disadvantage (lower damage)
		assert.GreaterOrEqual(t, lv1, lv2, "Lv2 should be <= Lv1")
		assert.GreaterOrEqual(t, lv2, lv3, "Lv3 should be <= Lv2")
		assert.GreaterOrEqual(t, lv3, lv4, "Lv4 should be <= Lv3")
	})
}

func TestGetElementModifier_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Invalid defense level (clamp to 1-4)", func(t *testing.T) {
		// Level 0 should clamp to 1
		modifier0 := provider.GetElementModifier("Fire", "Earth", 0)
		modifier1 := provider.GetElementModifier("Fire", "Earth", 1)
		assert.Equal(t, modifier1, modifier0,
			"Defense level 0 should clamp to 1")

		// Negative level should clamp to 1
		modifierNeg := provider.GetElementModifier("Fire", "Earth", -5)
		assert.Equal(t, modifier1, modifierNeg,
			"Negative defense level should clamp to 1")

		// Level 5+ should clamp to 4
		modifier5 := provider.GetElementModifier("Fire", "Earth", 5)
		modifier4 := provider.GetElementModifier("Fire", "Earth", 4)
		assert.Equal(t, modifier4, modifier5,
			"Defense level 5 should clamp to 4")

		modifier100 := provider.GetElementModifier("Fire", "Earth", 100)
		assert.Equal(t, modifier4, modifier100,
			"Defense level 100 should clamp to 4")
	})

	t.Run("Unknown attack element (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetElementModifier("Unknown", "Fire", 1)
		assert.Equal(t, 1.0, modifier,
			"Unknown attack element should return neutral modifier")
	})

	t.Run("Unknown defense element (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetElementModifier("Fire", "Unknown", 1)
		assert.Equal(t, 1.0, modifier,
			"Unknown defense element should return neutral modifier")
	})

	t.Run("Both elements unknown (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetElementModifier("Unknown", "Unknown", 1)
		assert.Equal(t, 1.0, modifier,
			"Unknown elements should return neutral modifier")
	})

	t.Run("Empty strings (default to 1.0)", func(t *testing.T) {
		modifier1 := provider.GetElementModifier("", "Fire", 1)
		assert.Equal(t, 1.0, modifier1,
			"Empty attack element should return neutral modifier")

		modifier2 := provider.GetElementModifier("Fire", "", 1)
		assert.Equal(t, 1.0, modifier2,
			"Empty defense element should return neutral modifier")
	})

	t.Run("Case sensitivity", func(t *testing.T) {
		// Test that element names are case-sensitive (standard is capitalized)
		modifier1 := provider.GetElementModifier("Fire", "Earth", 1)
		modifier2 := provider.GetElementModifier("fire", "earth", 1)

		// fire/earth should default to 1.0 (unknown), Fire/Earth should be 1.5
		assert.Equal(t, 1.5, modifier1, "Proper case should work")
		assert.Equal(t, 1.0, modifier2, "Lowercase should default to 1.0")
	})
}

func TestGetElementModifier_AllElements(t *testing.T) {
	provider := iro.NewProvider()

	elements := []string{
		"Neutral", "Water", "Earth", "Fire", "Wind",
		"Poison", "Holy", "Dark", "Ghost", "Undead",
	}

	// Test that all elements can be used as both attack and defense
	for _, attack := range elements {
		for _, defense := range elements {
			t.Run(fmt.Sprintf("%s vs %s", attack, defense), func(t *testing.T) {
				modifier := provider.GetElementModifier(attack, defense, 1)
				// Should return a valid modifier (0.0 to 2.0 range)
				assert.GreaterOrEqual(t, modifier, 0.0,
					"Modifier should be >= 0.0")
				assert.LessOrEqual(t, modifier, 2.5,
					"Modifier should be <= 2.5")
			})
		}
	}
}

func TestGetElementModifier_NeutralMatchups(t *testing.T) {
	provider := iro.NewProvider()

	// Neutral vs all elements (except Ghost) should be 1.0
	elements := []string{"Neutral", "Water", "Earth", "Fire", "Wind", "Poison", "Holy", "Dark", "Undead"}

	for _, defense := range elements {
		if defense == "Ghost" {
			continue
		}
		t.Run(fmt.Sprintf("Neutral vs %s", defense), func(t *testing.T) {
			modifier := provider.GetElementModifier("Neutral", defense, 1)
			assert.Equal(t, 1.0, modifier,
				"Neutral vs %s should be 1.0", defense)
		})
	}

	// All elements vs Neutral should be 1.0
	for _, attack := range elements {
		if attack == "Neutral" {
			continue
		}
		t.Run(fmt.Sprintf("%s vs Neutral", attack), func(t *testing.T) {
			modifier := provider.GetElementModifier(attack, "Neutral", 1)
			assert.Equal(t, 1.0, modifier,
				"%s vs Neutral should be 1.0", attack)
		})
	}
}

func TestGetElementModifier_ElementalRock_Paper_Scissors(t *testing.T) {
	provider := iro.NewProvider()

	// Test the classic element triangle: Fire > Earth > Wind > Water > Fire
	t.Run("Fire > Earth", func(t *testing.T) {
		modifier := provider.GetElementModifier("Fire", "Earth", 1)
		assert.Greater(t, modifier, 1.0, "Fire should be strong vs Earth")
	})

	t.Run("Earth > Wind", func(t *testing.T) {
		modifier := provider.GetElementModifier("Earth", "Wind", 1)
		assert.Greater(t, modifier, 1.0, "Earth should be strong vs Wind")
	})

	t.Run("Wind > Water", func(t *testing.T) {
		modifier := provider.GetElementModifier("Wind", "Water", 1)
		assert.Greater(t, modifier, 1.0, "Wind should be strong vs Water")
	})

	t.Run("Water > Fire", func(t *testing.T) {
		modifier := provider.GetElementModifier("Water", "Fire", 1)
		assert.Greater(t, modifier, 1.0, "Water should be strong vs Fire")
	})

	// Test the reverse (disadvantages)
	t.Run("Fire < Water", func(t *testing.T) {
		modifier := provider.GetElementModifier("Fire", "Water", 1)
		assert.Less(t, modifier, 1.0, "Fire should be weak vs Water")
	})

	t.Run("Earth < Fire", func(t *testing.T) {
		modifier := provider.GetElementModifier("Earth", "Fire", 1)
		assert.Less(t, modifier, 1.0, "Earth should be weak vs Fire")
	})

	t.Run("Wind < Earth", func(t *testing.T) {
		modifier := provider.GetElementModifier("Wind", "Earth", 1)
		assert.Less(t, modifier, 1.0, "Wind should be weak vs Earth")
	})

	t.Run("Water < Wind", func(t *testing.T) {
		modifier := provider.GetElementModifier("Water", "Wind", 1)
		assert.Less(t, modifier, 1.0, "Water should be weak vs Wind")
	})
}

func TestGetElementModifier_SpecialMatchups(t *testing.T) {
	provider := iro.NewProvider()

	// Test immunity cases (0.0 modifier)
	immunities := []struct {
		attack  string
		defense string
	}{
		{"Neutral", "Ghost"},
		{"Poison", "Poison"},
		{"Undead", "Holy"},
		{"Undead", "Undead"},
	}

	for _, immunity := range immunities {
		t.Run(fmt.Sprintf("%s vs %s (immune)", immunity.attack, immunity.defense), func(t *testing.T) {
			modifier := provider.GetElementModifier(immunity.attack, immunity.defense, 1)
			assert.Equal(t, 0.0, modifier,
				"%s vs %s should be immune (0.0)", immunity.attack, immunity.defense)
		})
	}
}

// ============================================================================
// US-2.8: Size Modifier Lookup Tests
// ============================================================================

func TestGetSizeModifier_ValidCombinations(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name       string
		weaponType string
		targetSize string
		expected   float64
	}{
		// Dagger: 100% / 75% / 50%
		{
			name:       "Dagger vs Small (100%)",
			weaponType: "Dagger",
			targetSize: "Small",
			expected:   1.0,
		},
		{
			name:       "Dagger vs Medium (75%)",
			weaponType: "Dagger",
			targetSize: "Medium",
			expected:   0.75,
		},
		{
			name:       "Dagger vs Large (50%)",
			weaponType: "Dagger",
			targetSize: "Large",
			expected:   0.5,
		},

		// Sword: 75% / 100% / 75%
		{
			name:       "Sword vs Small (75%)",
			weaponType: "Sword",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Sword vs Medium (100%)",
			weaponType: "Sword",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Sword vs Large (75%)",
			weaponType: "Sword",
			targetSize: "Large",
			expected:   0.75,
		},

		// TwoHandSword: 75% / 75% / 100%
		{
			name:       "TwoHandSword vs Small (75%)",
			weaponType: "TwoHandSword",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "TwoHandSword vs Medium (75%)",
			weaponType: "TwoHandSword",
			targetSize: "Medium",
			expected:   0.75,
		},
		{
			name:       "TwoHandSword vs Large (100%)",
			weaponType: "TwoHandSword",
			targetSize: "Large",
			expected:   1.0,
		},

		// Spear: 75% / 100% / 100%
		{
			name:       "Spear vs Small (75%)",
			weaponType: "Spear",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Spear vs Medium (100%)",
			weaponType: "Spear",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Spear vs Large (100%)",
			weaponType: "Spear",
			targetSize: "Large",
			expected:   1.0,
		},

		// Bow: 100% / 100% / 75%
		{
			name:       "Bow vs Small (100%)",
			weaponType: "Bow",
			targetSize: "Small",
			expected:   1.0,
		},
		{
			name:       "Bow vs Medium (100%)",
			weaponType: "Bow",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Bow vs Large (75%)",
			weaponType: "Bow",
			targetSize: "Large",
			expected:   0.75,
		},

		// Axe: 50% / 75% / 100%
		{
			name:       "Axe vs Small (50%)",
			weaponType: "Axe",
			targetSize: "Small",
			expected:   0.5,
		},
		{
			name:       "Axe vs Medium (75%)",
			weaponType: "Axe",
			targetSize: "Medium",
			expected:   0.75,
		},
		{
			name:       "Axe vs Large (100%)",
			weaponType: "Axe",
			targetSize: "Large",
			expected:   1.0,
		},

		// Mace: 75% / 100% / 100%
		{
			name:       "Mace vs Small (75%)",
			weaponType: "Mace",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Mace vs Medium (100%)",
			weaponType: "Mace",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Mace vs Large (100%)",
			weaponType: "Mace",
			targetSize: "Large",
			expected:   1.0,
		},

		// Staff: 100% / 100% / 100%
		{
			name:       "Staff vs Small (100%)",
			weaponType: "Staff",
			targetSize: "Small",
			expected:   1.0,
		},
		{
			name:       "Staff vs Medium (100%)",
			weaponType: "Staff",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Staff vs Large (100%)",
			weaponType: "Staff",
			targetSize: "Large",
			expected:   1.0,
		},

		// Knuckle: 100% / 100% / 75%
		{
			name:       "Knuckle vs Small (100%)",
			weaponType: "Knuckle",
			targetSize: "Small",
			expected:   1.0,
		},
		{
			name:       "Knuckle vs Medium (100%)",
			weaponType: "Knuckle",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Knuckle vs Large (75%)",
			weaponType: "Knuckle",
			targetSize: "Large",
			expected:   0.75,
		},

		// Instrument: 75% / 100% / 75%
		{
			name:       "Instrument vs Small (75%)",
			weaponType: "Instrument",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Instrument vs Medium (100%)",
			weaponType: "Instrument",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Instrument vs Large (75%)",
			weaponType: "Instrument",
			targetSize: "Large",
			expected:   0.75,
		},

		// Whip: 75% / 100% / 75%
		{
			name:       "Whip vs Small (75%)",
			weaponType: "Whip",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Whip vs Medium (100%)",
			weaponType: "Whip",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Whip vs Large (75%)",
			weaponType: "Whip",
			targetSize: "Large",
			expected:   0.75,
		},

		// Book: 100% / 100% / 100%
		{
			name:       "Book vs Small (100%)",
			weaponType: "Book",
			targetSize: "Small",
			expected:   1.0,
		},
		{
			name:       "Book vs Medium (100%)",
			weaponType: "Book",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Book vs Large (100%)",
			weaponType: "Book",
			targetSize: "Large",
			expected:   1.0,
		},

		// Katar: 75% / 100% / 75%
		{
			name:       "Katar vs Small (75%)",
			weaponType: "Katar",
			targetSize: "Small",
			expected:   0.75,
		},
		{
			name:       "Katar vs Medium (100%)",
			weaponType: "Katar",
			targetSize: "Medium",
			expected:   1.0,
		},
		{
			name:       "Katar vs Large (75%)",
			weaponType: "Katar",
			targetSize: "Large",
			expected:   0.75,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifier := provider.GetSizeModifier(tt.weaponType, tt.targetSize)
			assert.InDelta(t, tt.expected, modifier, 0.001,
				"Size modifier mismatch for %s vs %s",
				tt.weaponType, tt.targetSize)
		})
	}
}

func TestGetSizeModifier_AllWeaponTypes(t *testing.T) {
	provider := iro.NewProvider()

	weaponTypes := []string{
		"Dagger", "Sword", "TwoHandSword", "Spear", "Bow",
		"Axe", "Mace", "Staff", "Knuckle", "Instrument",
		"Whip", "Book", "Katar",
	}

	sizes := []string{"Small", "Medium", "Large"}

	// Test that all weapon types can be used against all sizes
	for _, weapon := range weaponTypes {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s vs %s", weapon, size), func(t *testing.T) {
				modifier := provider.GetSizeModifier(weapon, size)
				// Should return a valid modifier (0.5 to 1.0 range for iRO)
				assert.GreaterOrEqual(t, modifier, 0.5,
					"Modifier should be >= 0.5")
				assert.LessOrEqual(t, modifier, 1.0,
					"Modifier should be <= 1.0")
			})
		}
	}
}

func TestGetSizeModifier_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Unknown weapon type (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetSizeModifier("UnknownWeapon", "Small")
		assert.Equal(t, 1.0, modifier,
			"Unknown weapon type should return neutral modifier")
	})

	t.Run("Unknown target size (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetSizeModifier("Sword", "UnknownSize")
		assert.Equal(t, 1.0, modifier,
			"Unknown target size should return neutral modifier")
	})

	t.Run("Both unknown (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetSizeModifier("UnknownWeapon", "UnknownSize")
		assert.Equal(t, 1.0, modifier,
			"Unknown weapon and size should return neutral modifier")
	})

	t.Run("Empty weapon type (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetSizeModifier("", "Small")
		assert.Equal(t, 1.0, modifier,
			"Empty weapon type should return neutral modifier")
	})

	t.Run("Empty target size (default to 1.0)", func(t *testing.T) {
		modifier := provider.GetSizeModifier("Sword", "")
		assert.Equal(t, 1.0, modifier,
			"Empty target size should return neutral modifier")
	})

	t.Run("Case sensitivity", func(t *testing.T) {
		// Test that names are case-sensitive (standard is capitalized)
		modifier1 := provider.GetSizeModifier("Sword", "Small")
		modifier2 := provider.GetSizeModifier("sword", "small")

		// sword/small should default to 1.0 (unknown), Sword/Small should be 0.75
		assert.Equal(t, 0.75, modifier1, "Proper case should work")
		assert.Equal(t, 1.0, modifier2, "Lowercase should default to 1.0")
	})
}

func TestGetSizeModifier_ConsistentBehavior(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Staff and Book always 100%", func(t *testing.T) {
		sizes := []string{"Small", "Medium", "Large"}
		weapons := []string{"Staff", "Book"}

		for _, weapon := range weapons {
			for _, size := range sizes {
				modifier := provider.GetSizeModifier(weapon, size)
				assert.Equal(t, 1.0, modifier,
					"%s vs %s should always be 1.0", weapon, size)
			}
		}
	})

	t.Run("Spear and Mace same pattern", func(t *testing.T) {
		// Both are 75% / 100% / 100%
		for _, weapon := range []string{"Spear", "Mace"} {
			small := provider.GetSizeModifier(weapon, "Small")
			medium := provider.GetSizeModifier(weapon, "Medium")
			large := provider.GetSizeModifier(weapon, "Large")

			assert.Equal(t, 0.75, small, "%s vs Small should be 0.75", weapon)
			assert.Equal(t, 1.0, medium, "%s vs Medium should be 1.0", weapon)
			assert.Equal(t, 1.0, large, "%s vs Large should be 1.0", weapon)
		}
	})

	t.Run("Sword, Instrument, Whip, Katar same pattern", func(t *testing.T) {
		// All are 75% / 100% / 75%
		for _, weapon := range []string{"Sword", "Instrument", "Whip", "Katar"} {
			small := provider.GetSizeModifier(weapon, "Small")
			medium := provider.GetSizeModifier(weapon, "Medium")
			large := provider.GetSizeModifier(weapon, "Large")

			assert.Equal(t, 0.75, small, "%s vs Small should be 0.75", weapon)
			assert.Equal(t, 1.0, medium, "%s vs Medium should be 1.0", weapon)
			assert.Equal(t, 0.75, large, "%s vs Large should be 0.75", weapon)
		}
	})

	t.Run("Bow and Knuckle same pattern", func(t *testing.T) {
		// Both are 100% / 100% / 75%
		for _, weapon := range []string{"Bow", "Knuckle"} {
			small := provider.GetSizeModifier(weapon, "Small")
			medium := provider.GetSizeModifier(weapon, "Medium")
			large := provider.GetSizeModifier(weapon, "Large")

			assert.Equal(t, 1.0, small, "%s vs Small should be 1.0", weapon)
			assert.Equal(t, 1.0, medium, "%s vs Medium should be 1.0", weapon)
			assert.Equal(t, 0.75, large, "%s vs Large should be 0.75", weapon)
		}
	})
}

// ============================================================================
// Epic 2: Race Modifier Tests (US-2.9)
// ============================================================================

func TestGetRaceModifier_NoBonuses(t *testing.T) {
	provider := iro.NewProvider()

	races := []string{
		"Formless", "Undead", "Brute", "Plant", "Insect",
		"Fish", "Demon", "DemiHuman", "Angel", "Dragon",
	}

	for _, race := range races {
		t.Run("No bonuses vs "+race, func(t *testing.T) {
			modifier := provider.GetRaceModifier(nil, race)
			assert.Equal(t, 1.0, modifier,
				"No bonuses should return 1.0 (neutral)")
		})

		t.Run("Empty map vs "+race, func(t *testing.T) {
			modifier := provider.GetRaceModifier(map[string]float64{}, race)
			assert.Equal(t, 1.0, modifier,
				"Empty bonuses map should return 1.0 (neutral)")
		})
	}
}

func TestGetRaceModifier_SingleBonus(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		raceBonuses  map[string]float64
		defenderRace string
		expected     float64
		description  string
	}{
		{
			name:         "+20% vs DemiHuman",
			raceBonuses:  map[string]float64{"DemiHuman": 0.20},
			defenderRace: "DemiHuman",
			expected:     1.20,
			description:  "20% bonus card/skill vs DemiHuman",
		},
		{
			name:         "+25% vs Brute",
			raceBonuses:  map[string]float64{"Brute": 0.25},
			defenderRace: "Brute",
			expected:     1.25,
			description:  "25% bonus from Beast Bane skill",
		},
		{
			name:         "+15% vs Undead",
			raceBonuses:  map[string]float64{"Undead": 0.15},
			defenderRace: "Undead",
			expected:     1.15,
			description:  "15% bonus card vs Undead",
		},
		{
			name:         "+30% vs Demon",
			raceBonuses:  map[string]float64{"Demon": 0.30},
			defenderRace: "Demon",
			expected:     1.30,
			description:  "30% bonus vs Demon",
		},
		{
			name:         "+10% vs Formless",
			raceBonuses:  map[string]float64{"Formless": 0.10},
			defenderRace: "Formless",
			expected:     1.10,
			description:  "10% bonus vs Formless",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifier := provider.GetRaceModifier(tt.raceBonuses, tt.defenderRace)
			assert.InDelta(t, tt.expected, modifier, 0.001,
				"Race modifier mismatch: %s", tt.description)
		})
	}
}

func TestGetRaceModifier_WrongRace(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Bonus vs DemiHuman, attacking Brute", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 0.20}
		modifier := provider.GetRaceModifier(raceBonuses, "Brute")
		assert.Equal(t, 1.0, modifier,
			"Race bonus should not apply to wrong race")
	})

	t.Run("Bonus vs Undead, attacking Plant", func(t *testing.T) {
		raceBonuses := map[string]float64{"Undead": 0.25}
		modifier := provider.GetRaceModifier(raceBonuses, "Plant")
		assert.Equal(t, 1.0, modifier,
			"Race bonus should not apply to wrong race")
	})
}

func TestGetRaceModifier_MultipleBonuses(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Multiple bonuses, attacking DemiHuman", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"DemiHuman": 0.20,
			"Brute":     0.15,
			"Undead":    0.10,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "DemiHuman")
		assert.InDelta(t, 1.20, modifier, 0.001,
			"Should apply only DemiHuman bonus")
	})

	t.Run("Multiple bonuses, attacking Brute", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"DemiHuman": 0.20,
			"Brute":     0.15,
			"Undead":    0.10,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "Brute")
		assert.InDelta(t, 1.15, modifier, 0.001,
			"Should apply only Brute bonus")
	})

	t.Run("Multiple bonuses, attacking Dragon (no bonus)", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"DemiHuman": 0.20,
			"Brute":     0.15,
			"Undead":    0.10,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "Dragon")
		assert.Equal(t, 1.0, modifier,
			"Should return 1.0 when no bonus applies")
	})
}

func TestGetRaceModifier_NegativeBonuses(t *testing.T) {
	provider := iro.NewProvider()

	tests := []struct {
		name         string
		raceBonuses  map[string]float64
		defenderRace string
		expected     float64
		description  string
	}{
		{
			name:         "-10% vs Undead",
			raceBonuses:  map[string]float64{"Undead": -0.10},
			defenderRace: "Undead",
			expected:     0.90,
			description:  "10% damage reduction vs Undead",
		},
		{
			name:         "-20% vs Demon",
			raceBonuses:  map[string]float64{"Demon": -0.20},
			defenderRace: "Demon",
			expected:     0.80,
			description:  "20% damage reduction vs Demon",
		},
		{
			name:         "-50% vs Angel",
			raceBonuses:  map[string]float64{"Angel": -0.50},
			defenderRace: "Angel",
			expected:     0.50,
			description:  "50% damage reduction vs Angel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modifier := provider.GetRaceModifier(tt.raceBonuses, tt.defenderRace)
			assert.InDelta(t, tt.expected, modifier, 0.001,
				"Negative race modifier mismatch: %s", tt.description)
		})
	}
}

func TestGetRaceModifier_LargeBonuses(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("+100% vs Brute (double damage)", func(t *testing.T) {
		raceBonuses := map[string]float64{"Brute": 1.0}
		modifier := provider.GetRaceModifier(raceBonuses, "Brute")
		assert.InDelta(t, 2.0, modifier, 0.001,
			"100% bonus should double damage")
	})

	t.Run("+150% vs DemiHuman", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 1.5}
		modifier := provider.GetRaceModifier(raceBonuses, "DemiHuman")
		assert.InDelta(t, 2.5, modifier, 0.001,
			"150% bonus should result in 2.5x damage")
	})
}

func TestGetRaceModifier_EdgeCases(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Unknown race (should return 1.0)", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 0.20}
		modifier := provider.GetRaceModifier(raceBonuses, "UnknownRace")
		assert.Equal(t, 1.0, modifier,
			"Unknown race should return 1.0")
	})

	t.Run("Empty race string (should return 1.0)", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 0.20}
		modifier := provider.GetRaceModifier(raceBonuses, "")
		assert.Equal(t, 1.0, modifier,
			"Empty race string should return 1.0")
	})

	t.Run("Zero bonus", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 0.0}
		modifier := provider.GetRaceModifier(raceBonuses, "DemiHuman")
		assert.Equal(t, 1.0, modifier,
			"Zero bonus should return 1.0")
	})

	t.Run("Case sensitivity", func(t *testing.T) {
		raceBonuses := map[string]float64{"DemiHuman": 0.20}

		modifier1 := provider.GetRaceModifier(raceBonuses, "DemiHuman")
		modifier2 := provider.GetRaceModifier(raceBonuses, "demihuman")
		modifier3 := provider.GetRaceModifier(raceBonuses, "DEMIHUMAN")

		assert.Equal(t, 1.20, modifier1, "Proper case should match")
		assert.Equal(t, 1.0, modifier2, "Lowercase should not match")
		assert.Equal(t, 1.0, modifier3, "Uppercase should not match")
	})
}

func TestGetRaceModifier_AllRaces(t *testing.T) {
	provider := iro.NewProvider()

	races := []string{
		"Formless", "Undead", "Brute", "Plant", "Insect",
		"Fish", "Demon", "DemiHuman", "Angel", "Dragon",
	}

	for _, race := range races {
		t.Run("20% bonus vs "+race, func(t *testing.T) {
			raceBonuses := map[string]float64{race: 0.20}
			modifier := provider.GetRaceModifier(raceBonuses, race)
			assert.InDelta(t, 1.20, modifier, 0.001,
				"20% bonus vs %s should return 1.20", race)
		})
	}
}

func TestGetRaceModifier_RealisticScenarios(t *testing.T) {
	provider := iro.NewProvider()

	t.Run("Swordsman with Beast Bane vs Brute", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"Brute": 0.04 * 10,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "Brute")
		assert.InDelta(t, 1.40, modifier, 0.001,
			"Beast Bane Lv10 (40% bonus) vs Brute")
	})

	t.Run("Hunter with multiple race cards", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"Brute": 0.20 + 0.15,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "Brute")
		assert.InDelta(t, 1.35, modifier, 0.001,
			"Multiple cards stacking (20% + 15% = 35%)")
	})

	t.Run("Assassin vs DemiHuman with multiple bonuses", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"DemiHuman": 0.20 + 0.10 + 0.05,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "DemiHuman")
		assert.InDelta(t, 1.35, modifier, 0.001,
			"Multiple DemiHuman bonuses (weapon + armor + accessory)")
	})

	t.Run("Priest with Holy weapon vs Undead", func(t *testing.T) {
		raceBonuses := map[string]float64{
			"Undead": 0.25,
		}
		modifier := provider.GetRaceModifier(raceBonuses, "Undead")
		assert.InDelta(t, 1.25, modifier, 0.001,
			"Anti-Undead equipment bonus")
	})
}
