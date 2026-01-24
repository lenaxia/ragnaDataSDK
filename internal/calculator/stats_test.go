package calculator_test

import (
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/calculator"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculatePlayerStats_BasicCharacter(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Greater(t, stats.ATK, 0, "ATK should be positive")
	assert.Greater(t, stats.MATK, 0, "MATK should be positive")
	assert.Greater(t, stats.DEF, 0, "DEF should be positive")
	assert.Greater(t, stats.MDEF, 0, "MDEF should be positive")
	assert.Greater(t, stats.HIT, 0, "HIT should be positive")
	assert.Greater(t, stats.FLEE, 0, "FLEE should be positive")
	assert.GreaterOrEqual(t, stats.CRIT, 0, "CRIT should be non-negative")
	assert.Greater(t, stats.ASPD, 0.0, "ASPD should be positive")

	assert.Equal(t, "Neutral", stats.Element)
	assert.Equal(t, "Human", stats.Race)
	assert.Equal(t, "Medium", stats.Size)
}

func TestCalculatePlayerStats_WithWeapon(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name:       "Bastard Sword",
		ATK:        50,
		Refinement: 4,
		Bonuses:    map[string]int{"HIT": 5},
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	// ATK should include weapon (50) + refinement (4*2=8)
	assert.Greater(t, stats.ATK, 58, "ATK should include weapon and refinement")

	// HIT should include weapon bonus (+5)
	inputNoWeapon := calculator.CharacterInput{
		BaseLevel: 25, JobLevel: 15, JobClass: "Swordman",
		STR: 35, AGI: 20, VIT: 30, INT: 10, DEX: 15, LUK: 10,
		Equipment: calculator.EquipmentSet{},
	}
	statsNoWeapon, _ := calc.CalculatePlayerStats(inputNoWeapon, calculator.FormulaModeRenewal)

	assert.Equal(t, statsNoWeapon.HIT+5, stats.HIT, "HIT should include weapon bonus")
}

func TestCalculatePlayerStats_WithCards(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name: "Fire Sword",
		ATK:  50,
		CardEffects: []calculator.CardEffect{
			{Type: "element_mod", Target: "Fire", Value: 0.20},
			{Type: "race_mod", Target: "Demon", Value: 0.30},
		},
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 0.20, stats.ElementModifiers["Fire"], "Should have Fire modifier")
	assert.Equal(t, 0.30, stats.RaceModifiers["Demon"], "Should have Demon modifier")
}

func TestCalculatePlayerStats_WithMultipleCards(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name: "Multi Card Weapon",
		ATK:  50,
		CardEffects: []calculator.CardEffect{
			{Type: "element_mod", Target: "Fire", Value: 0.20},
		},
	}

	accessory := &calculator.Item{
		Name: "Fire Ring",
		CardEffects: []calculator.CardEffect{
			{Type: "element_mod", Target: "Fire", Value: 0.10},
		},
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon:     weapon,
			Accessory1: accessory,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.InDelta(t, 0.30, stats.ElementModifiers["Fire"], 0.0001, "Should sum Fire modifiers from multiple items")
}

func TestCalculatePlayerStats_WithElementArmor(t *testing.T) {
	
	calc := calculator.NewCalculator()

	armor := &calculator.Item{
		Name:    "Fire Armor",
		DEF:     20,
		Element: "Fire",
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Armor: armor,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, "Fire", stats.Element, "Player element should match armor")
}

func TestCalculatePlayerStats_WithFullEquipment(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 50,
		JobLevel:  30,
		JobClass:  "Swordman",
		STR:       60,
		AGI:       40,
		VIT:       50,
		INT:       20,
		DEX:       30,
		LUK:       20,
		Equipment: calculator.EquipmentSet{
			Weapon: &calculator.Item{
				Name:       "Bastard Sword",
				ATK:        80,
				Refinement: 7,
				Bonuses:    map[string]int{"HIT": 10},
			},
			Shield: &calculator.Item{
				Name:       "Steel Shield",
				DEF:        30,
				Refinement: 5,
			},
			Helm: &calculator.Item{
				Name: "Helm",
				DEF:  20,
			},
			Armor: &calculator.Item{
				Name:    "Chain Mail",
				DEF:     40,
				Element: "Neutral",
			},
			Garment: &calculator.Item{
				Name: "Manteau",
				DEF:  15,
			},
			Boots: &calculator.Item{
				Name:    "Boots",
				DEF:     10,
				Bonuses: map[string]int{"FLEE": 5},
			},
			Accessory1: &calculator.Item{
				Name:    "Ring",
				Bonuses: map[string]int{"CRIT": 3},
			},
			Accessory2: &calculator.Item{
				Name:    "Ring",
				Bonuses: map[string]int{"CRIT": 3},
			},
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Greater(t, stats.ATK, 80, "ATK should include weapon")
	assert.Greater(t, stats.DEF, 100, "DEF should include all armor pieces")
	assert.NotEmpty(t, stats.Element)
}

func TestCalculatePlayerStats_WithSizeModifiers(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name: "Giant Slayer",
		ATK:  50,
		CardEffects: []calculator.CardEffect{
			{Type: "size_mod", Target: "Large", Value: 0.25},
		},
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 0.25, stats.SizeModifiers["Large"], "Should have Large size modifier")
}

func TestCalculatePlayerStats_InvalidInput_ZeroLevel(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 0,
		JobLevel:  0,
		JobClass:  "Novice",
		STR:       10, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
	}

	_, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for zero level")
	assert.Contains(t, err.Error(), "base level")
}

func TestCalculatePlayerStats_InvalidInput_NegativeLevel(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: -5,
		JobLevel:  10,
		JobClass:  "Novice",
		STR:       10, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
	}

	_, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for negative level")
}

func TestCalculatePlayerStats_InvalidInput_EmptyJobClass(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 10,
		JobLevel:  5,
		JobClass:  "",
		STR:       10, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
	}

	_, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for empty job class")
	assert.Contains(t, err.Error(), "job class")
}

func TestCalculatePlayerStats_InvalidInput_ZeroStat(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 10,
		JobLevel:  5,
		JobClass:  "Novice",
		STR:       0, AGI: 10, VIT: 10, INT: 10, DEX: 10, LUK: 10,
	}

	_, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for zero stat")
	assert.Contains(t, err.Error(), "stats must be")
}

func TestCalculatePlayerStats_InvalidInput_NegativeStat(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 10,
		JobLevel:  5,
		JobClass:  "Novice",
		STR:       10, AGI: -5, VIT: 10, INT: 10, DEX: 10, LUK: 10,
	}

	_, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)
	assert.Error(t, err, "Should return error for negative stat")
}

func TestCalculatePlayerStats_EdgeCase_Level1(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 1,
		JobLevel:  1,
		JobClass:  "Novice",
		STR:       1, AGI: 1, VIT: 1, INT: 1, DEX: 1, LUK: 1,
		Equipment: calculator.EquipmentSet{},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)
	assert.Greater(t, stats.ATK, 0, "Level 1 should have positive ATK")
}

func TestCalculatePlayerStats_EdgeCase_MaxStats(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 99,
		JobLevel:  50,
		JobClass:  "Swordman",
		STR:       99, AGI: 99, VIT: 99, INT: 99, DEX: 99, LUK: 99,
		Equipment: calculator.EquipmentSet{},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)
	assert.Greater(t, stats.ATK, 100, "Max stats should have high ATK")
}

func TestCalculatePlayerStats_DifferentJobClasses(t *testing.T) {
	
	calc := calculator.NewCalculator()

	jobClasses := []string{"Novice", "Swordman", "Mage", "Archer", "Acolyte", "Merchant", "Thief"}

	for _, jobClass := range jobClasses {
		t.Run(jobClass, func(t *testing.T) {
			input := calculator.CharacterInput{
				BaseLevel: 25,
				JobLevel:  15,
				JobClass:  jobClass,
				STR:       30, AGI: 30, VIT: 30, INT: 30, DEX: 30, LUK: 30,
				Equipment: calculator.EquipmentSet{},
			}

			stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

			require.NoError(t, err)
			require.NotNil(t, stats)
			assert.Greater(t, stats.ASPD, 0.0, "ASPD should be positive for "+jobClass)
		})
	}
}

func TestCalculatePlayerStats_NilWeapon(t *testing.T) {
	
	calc := calculator.NewCalculator()

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Swordman",
		STR:       35,
		AGI:       20,
		VIT:       30,
		INT:       10,
		DEX:       15,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: nil,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)
	assert.Greater(t, stats.ATK, 0, "Should calculate ATK without weapon")
}

func TestCalculatePlayerStats_WithMATKBonus(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name:    "Staff of Wisdom",
		MATK:    100,
		Bonuses: map[string]int{"MATK": 20},
	}

	input := calculator.CharacterInput{
		BaseLevel: 30,
		JobLevel:  20,
		JobClass:  "Mage",
		STR:       10,
		AGI:       10,
		VIT:       20,
		INT:       50,
		DEX:       30,
		LUK:       10,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	inputNoWeapon := calculator.CharacterInput{
		BaseLevel: 30, JobLevel: 20, JobClass: "Mage",
		STR: 10, AGI: 10, VIT: 20, INT: 50, DEX: 30, LUK: 10,
		Equipment: calculator.EquipmentSet{},
	}
	statsNoWeapon, _ := calc.CalculatePlayerStats(inputNoWeapon, calculator.FormulaModeRenewal)

	assert.Greater(t, stats.MATK, statsNoWeapon.MATK, "MATK should include weapon bonuses")
	assert.GreaterOrEqual(t, stats.MATK-statsNoWeapon.MATK, 120, "MATK bonus should be at least 120")
}

func TestCalculatePlayerStats_WeaponWithNoATK(t *testing.T) {
	
	calc := calculator.NewCalculator()

	weapon := &calculator.Item{
		Name: "Decorative Stick",
		ATK:  0,
	}

	input := calculator.CharacterInput{
		BaseLevel: 25,
		JobLevel:  15,
		JobClass:  "Novice",
		STR:       20,
		AGI:       20,
		VIT:       20,
		INT:       20,
		DEX:       20,
		LUK:       20,
		Equipment: calculator.EquipmentSet{
			Weapon: weapon,
		},
	}

	stats, err := calc.CalculatePlayerStats(input, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)
	assert.Greater(t, stats.ATK, 0, "Should use base ATK when weapon has 0 ATK")
}


func TestCalculateMonsterStats_BasicMonster(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monster := &database.Monster{
		ID:           1002,
		AegisName:    "PORING",
		Name:         "Poring",
		Level:        1,
		HP:           50,
		Attack:       7,
		Attack2:      10,
		Defense:      0,
		MagicDefense: 5,
		Str:          1,
		Agi:          1,
		Vit:          1,
		Int:          1,
		Dex:          6,
		Luk:          30,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Plant",
	}

	stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 7, stats.ATK1)
	assert.Equal(t, 10, stats.ATK2)
	assert.Equal(t, 0, stats.DEF)
	assert.Equal(t, 5, stats.MDEF)
	assert.Equal(t, 50, stats.HP)
	assert.Equal(t, 7, stats.HIT)
	assert.Equal(t, 2, stats.FLEE)
	assert.Equal(t, "Water", stats.Element)
	assert.Equal(t, 1, stats.ElementLevel)
	assert.Equal(t, "Medium", stats.Size)
	assert.Equal(t, "Plant", stats.Race)
}

func TestCalculateMonsterStats_HighLevelMonster(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monster := &database.Monster{
		ID:           1023,
		AegisName:    "ORC_WARRIOR",
		Name:         "Orc Warrior",
		Level:        44,
		HP:           1434,
		Attack:       71,
		Attack2:      104,
		Defense:      52,
		MagicDefense: 15,
		Str:          58,
		Agi:          24,
		Vit:          25,
		Int:          10,
		Dex:          36,
		Luk:          35,
		Element:      "Earth",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Demi-Human",
	}

	stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 71, stats.ATK1)
	assert.Equal(t, 104, stats.ATK2)
	assert.Equal(t, 52, stats.DEF)
	assert.Equal(t, 15, stats.MDEF)
	assert.Equal(t, 1434, stats.HP)
	assert.Equal(t, 80, stats.HIT)
	assert.Equal(t, 68, stats.FLEE)
	assert.Equal(t, "Earth", stats.Element)
	assert.Equal(t, 1, stats.ElementLevel)
	assert.Equal(t, "Medium", stats.Size)
	assert.Equal(t, "Demi-Human", stats.Race)
}

func TestCalculateMonsterStats_ElementParsing(t *testing.T) {
	
	calc := calculator.NewCalculator()

	tests := []struct {
		name         string
		element      string
		elementLevel int
		wantElement  string
		wantLevel    int
	}{
		{"Fire level 2", "Fire", 2, "Fire", 2},
		{"Water level 3", "Water", 3, "Water", 3},
		{"Earth level 4", "Earth", 4, "Earth", 4},
		{"Wind level 1", "Wind", 1, "Wind", 1},
		{"Empty string", "", 0, "Neutral", 1},
		{"Invalid element", "Invalid", 2, "Neutral", 1},
		{"Neutral default", "Neutral", 1, "Neutral", 1},
		{"Holy level 2", "Holy", 2, "Holy", 2},
		{"Dark level 3", "Dark", 3, "Dark", 3},
		{"Ghost level 1", "Ghost", 1, "Ghost", 1},
		{"Undead level 2", "Undead", 2, "Undead", 2},
		{"Poison level 4", "Poison", 4, "Poison", 4},
		// Case-insensitive tests
		{"fire lowercase", "fire", 1, "Fire", 1},
		{"FIRE uppercase", "FIRE", 2, "Fire", 2},
		{"water lowercase", "water", 3, "Water", 3},
		{"EARTH uppercase", "EARTH", 1, "Earth", 1},
		{"wInD mixed case", "wInD", 2, "Wind", 2},
		{"POISON uppercase", "POISON", 4, "Poison", 4},
		{"holy lowercase", "holy", 1, "Holy", 1},
		{"DARK uppercase", "DARK", 3, "Dark", 3},
		{"ghost lowercase", "ghost", 2, "Ghost", 2},
		{"UNDEAD uppercase", "UNDEAD", 1, "Undead", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster := &database.Monster{
				ID:           1,
				Name:         "Test",
				Level:        10,
				HP:           100,
				Dex:          10,
				Agi:          10,
				Element:      tt.element,
				ElementLevel: tt.elementLevel,
				Size:         "Medium",
				Race:         "Formless",
			}

			stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

			require.NoError(t, err)
			assert.Equal(t, tt.wantElement, stats.Element)
			assert.Equal(t, tt.wantLevel, stats.ElementLevel)
		})
	}
}

func TestCalculateMonsterStats_SizeNormalization(t *testing.T) {
	
	calc := calculator.NewCalculator()

	tests := []struct {
		name     string
		size     string
		wantSize string
	}{
		{"Small lowercase", "small", "Small"},
		{"Medium lowercase", "medium", "Medium"},
		{"Large lowercase", "large", "Large"},
		{"Small capitalized", "Small", "Small"},
		{"Medium capitalized", "Medium", "Medium"},
		{"Large capitalized", "Large", "Large"},
		{"Small abbreviation", "s", "Small"},
		{"Medium abbreviation", "m", "Medium"},
		{"Large abbreviation", "l", "Large"},
		{"Empty defaults to Medium", "", "Medium"},
		{"Invalid defaults to Medium", "huge", "Medium"},
		{"Whitespace only", "  ", "Medium"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster := &database.Monster{
				ID:           1,
				Name:         "Test",
				Level:        10,
				HP:           100,
				Dex:          10,
				Agi:          10,
				Element:      "Neutral",
				ElementLevel: 1,
				Size:         tt.size,
				Race:         "Formless",
			}

			stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

			require.NoError(t, err)
			assert.Equal(t, tt.wantSize, stats.Size)
		})
	}
}

func TestCalculateMonsterStats_InvalidInput(t *testing.T) {
	
	calc := calculator.NewCalculator()

	tests := []struct {
		name    string
		monster *database.Monster
		wantErr string
	}{
		{
			name:    "Nil monster",
			monster: nil,
			wantErr: "monster cannot be nil",
		},
		{
			name: "Zero HP",
			monster: &database.Monster{
				Level: 10, HP: 0, Race: "Formless",
			},
			wantErr: "HP must be > 0",
		},
		{
			name: "Negative HP",
			monster: &database.Monster{
				Level: 10, HP: -10, Race: "Formless",
			},
			wantErr: "HP must be > 0",
		},
		{
			name: "Zero level",
			monster: &database.Monster{
				Level: 0, HP: 100, Race: "Formless",
			},
			wantErr: "level must be >= 1",
		},
		{
			name: "Negative level",
			monster: &database.Monster{
				Level: -5, HP: 100, Race: "Formless",
			},
			wantErr: "level must be >= 1",
		},
		{
			name: "Missing race",
			monster: &database.Monster{
				Level: 10, HP: 100, Race: "",
			},
			wantErr: "race cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := calc.CalculateMonsterStats(tt.monster, calculator.FormulaModeRenewal)
			assert.Error(t, err, "Should return error for invalid input")
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestCalculateMonsterStats_InvertedATK(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monster := &database.Monster{
		ID:           1,
		Name:         "Buggy Monster",
		Level:        10,
		HP:           100,
		Attack:       50,
		Attack2:      30,
		Dex:          10,
		Agi:          10,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Medium",
		Race:         "Formless",
	}

	stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 30, stats.ATK1, "ATK1 should be minimum")
	assert.Equal(t, 50, stats.ATK2, "ATK2 should be maximum")
}

func TestCalculateMonsterStats_EdgeCase_ZeroStats(t *testing.T) {
	
	calc := calculator.NewCalculator()

	monster := &database.Monster{
		ID:           1,
		Name:         "Weak Monster",
		Level:        1,
		HP:           1,
		Attack:       0,
		Attack2:      0,
		Defense:      0,
		MagicDefense: 0,
		Str:          0,
		Agi:          0,
		Vit:          0,
		Int:          0,
		Dex:          0,
		Luk:          0,
		Element:      "Neutral",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Formless",
	}

	stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

	require.NoError(t, err)
	require.NotNil(t, stats)

	assert.Equal(t, 0, stats.ATK1)
	assert.Equal(t, 0, stats.ATK2)
	assert.Equal(t, 0, stats.DEF)
	assert.Equal(t, 0, stats.MDEF)
	assert.Equal(t, 1, stats.HIT)
	assert.Equal(t, 1, stats.FLEE)
}

func TestCalculateMonsterStats_AllValidElements(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validElements := []string{
		"Neutral", "Water", "Earth", "Fire", "Wind",
		"Poison", "Holy", "Dark", "Ghost", "Undead",
	}

	for _, element := range validElements {
		t.Run(element, func(t *testing.T) {
			for level := 1; level <= 4; level++ {
				monster := &database.Monster{
					ID:           1,
					Name:         "Test",
					Level:        10,
					HP:           100,
					Element:      element,
					ElementLevel: level,
					Size:         "Medium",
					Race:         "Formless",
				}

				stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

				require.NoError(t, err)
				assert.Equal(t, element, stats.Element, "Should preserve valid element")
				assert.Equal(t, level, stats.ElementLevel, "Should preserve element level")
			}
		})
	}
}

func TestCalculateMonsterStats_InvalidElementLevel(t *testing.T) {
	
	calc := calculator.NewCalculator()

	tests := []struct {
		name         string
		elementLevel int
		wantLevel    int
	}{
		{"Level 0", 0, 1},
		{"Level 5 (too high)", 5, 1},
		{"Level -1 (negative)", -1, 1},
		{"Level 100 (way too high)", 100, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			monster := &database.Monster{
				ID:           1,
				Name:         "Test",
				Level:        10,
				HP:           100,
				Element:      "Fire",
				ElementLevel: tt.elementLevel,
				Size:         "Medium",
				Race:         "Formless",
			}

			stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

			require.NoError(t, err)
			assert.Equal(t, tt.wantLevel, stats.ElementLevel, "Invalid element level should default to 1")
		})
	}
}

func TestCalculateMonsterStats_AllValidRaces(t *testing.T) {
	
	calc := calculator.NewCalculator()

	validRaces := []string{
		"Formless", "Undead", "Brute", "Plant", "Insect",
		"Fish", "Demon", "Demi-Human", "Angel", "Dragon",
	}

	for _, race := range validRaces {
		t.Run(race, func(t *testing.T) {
			monster := &database.Monster{
				ID:           1,
				Name:         "Test",
				Level:        10,
				HP:           100,
				Element:      "Neutral",
				ElementLevel: 1,
				Size:         "Medium",
				Race:         race,
			}

			stats, err := calc.CalculateMonsterStats(monster, calculator.FormulaModeRenewal)

			require.NoError(t, err)
			assert.Equal(t, race, stats.Race, "Should preserve race")
		})
	}
}
