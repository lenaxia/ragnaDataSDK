package calculator

import (
	"fmt"
	"strings"

	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// CalculatePlayerStats computes comprehensive combat statistics for a character based on the provided input.
// It validates the character input, aggregates equipment bonuses, and delegates formula calculations
// to the configured FormulaProvider for the specified mode. Returns calculated CombatStats including ATK, MATK, DEF, MDEF,
// HIT, FLEE, CRIT, ASPD, element/race/size attributes, and damage modifiers.
// Returns an error if the character input is invalid (e.g., negative levels, missing job class, or stats < 1)
// or if the formula mode is not supported.
func (c *Calculator) CalculatePlayerStats(input CharacterInput, mode FormulaMode) (*CombatStats, error) {
	if err := c.validateCharacterInput(input); err != nil {
		return nil, fmt.Errorf("invalid character input: %w", err)
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	provider := c.getProvider(mode)

	equipmentATK := c.sumEquipmentATK(input.Equipment)
	equipmentMATK := c.sumEquipmentMATK(input.Equipment)
	equipmentDEF := c.sumEquipmentDEF(input.Equipment)
	equipmentMDEF := c.sumEquipmentMDEF(input.Equipment)
	equipmentHIT := c.sumEquipmentBonus(input.Equipment, "HIT")
	equipmentFLEE := c.sumEquipmentBonus(input.Equipment, "FLEE")
	equipmentCRIT := c.sumEquipmentBonus(input.Equipment, "CRIT")

	atk := provider.CalculateATK(input.BaseLevel, input.STR, input.DEX, equipmentATK)
	matk := provider.CalculateMATK(input.BaseLevel, input.INT, input.DEX)
	matk += equipmentMATK

	hardDEF, softDEF := provider.CalculateDEF(input.BaseLevel, input.VIT, equipmentDEF)
	def := hardDEF + softDEF

	hardMDEF, softMDEF := provider.CalculateMDEF(input.BaseLevel, input.INT, equipmentMDEF)
	mdef := hardMDEF + softMDEF

	hit := provider.CalculateHIT(input.BaseLevel, input.DEX, input.LUK, equipmentHIT)
	flee := provider.CalculateFLEE(input.BaseLevel, input.AGI, input.LUK, equipmentFLEE)
	critRate := provider.CalculateCRIT(input.LUK, equipmentCRIT)

	crit := int(critRate * 100)

	baseASPD := c.getBaseASPD(input.JobClass)
	aspd := provider.CalculateASPD(baseASPD, input.AGI, input.DEX, input.JobClass)

	element := c.getPlayerElement(input.Equipment)

	elementMods := c.extractElementModifiers(input.Equipment)
	raceMods := c.extractRaceModifiers(input.Equipment)
	sizeMods := c.extractSizeModifiers(input.Equipment)

	return &CombatStats{
		ATK:              atk,
		MATK:             matk,
		DEF:              def,
		MDEF:             mdef,
		HIT:              hit,
		FLEE:             flee,
		CRIT:             crit,
		ASPD:             aspd,
		Element:          element,
		Race:             "Human",
		Size:             "Medium",
		ElementModifiers: elementMods,
		RaceModifiers:    raceMods,
		SizeModifiers:    sizeMods,
	}, nil
}

func (c *Calculator) validateCharacterInput(input CharacterInput) error {
	if input.BaseLevel < 1 {
		return fmt.Errorf("base level must be >= 1, got %d", input.BaseLevel)
	}
	if input.JobLevel < 0 {
		return fmt.Errorf("job level must be >= 0, got %d", input.JobLevel)
	}
	if input.JobClass == "" {
		return fmt.Errorf("job class cannot be empty")
	}
	if input.STR < 1 || input.AGI < 1 || input.VIT < 1 ||
		input.INT < 1 || input.DEX < 1 || input.LUK < 1 {
		return fmt.Errorf("all stats must be >= 1")
	}

	return nil
}

func (c *Calculator) sumEquipmentATK(eq EquipmentSet) int {
	total := 0

	if eq.Weapon != nil {
		total += eq.Weapon.ATK
		total += eq.Weapon.Refinement * 2

		if bonus, ok := eq.Weapon.Bonuses["ATK"]; ok {
			total += bonus
		}
	}

	return total
}

func (c *Calculator) sumEquipmentMATK(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor,
		eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}

	for _, item := range items {
		if item != nil {
			total += item.MATK
			if bonus, ok := item.Bonuses["MATK"]; ok {
				total += bonus
			}
		}
	}

	return total
}

func (c *Calculator) sumEquipmentDEF(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Shield, eq.Helm, eq.Armor, eq.Garment, eq.Boots}

	for _, item := range items {
		if item != nil {
			total += item.DEF
			total += item.Refinement

			if bonus, ok := item.Bonuses["DEF"]; ok {
				total += bonus
			}
		}
	}

	return total
}

func (c *Calculator) sumEquipmentMDEF(eq EquipmentSet) int {
	total := 0
	items := []*Item{eq.Shield, eq.Helm, eq.Armor, eq.Garment, eq.Boots}

	for _, item := range items {
		if item != nil {
			total += item.MDEF
			if bonus, ok := item.Bonuses["MDEF"]; ok {
				total += bonus
			}
		}
	}

	return total
}

func (c *Calculator) sumEquipmentBonus(eq EquipmentSet, bonusType string) int {
	total := 0
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor,
		eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}

	for _, item := range items {
		if item != nil {
			if bonus, ok := item.Bonuses[bonusType]; ok {
				total += bonus
			}
		}
	}

	return total
}

func (c *Calculator) getBaseASPD(jobClass string) float64 {
	baseASPDs := map[string]float64{
		"Novice":   150.0,
		"Swordman": 150.0,
		"Mage":     140.0,
		"Archer":   160.0,
		"Acolyte":  145.0,
		"Merchant": 148.0,
		"Thief":    165.0,
	}

	if aspd, ok := baseASPDs[jobClass]; ok {
		return aspd
	}

	return 150.0
}

func (c *Calculator) getPlayerElement(eq EquipmentSet) string {
	if eq.Armor != nil && eq.Armor.Element != "" {
		return eq.Armor.Element
	}
	return "Neutral"
}

func (c *Calculator) extractElementModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor,
		eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}

	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "element_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}

	return mods
}

func (c *Calculator) extractRaceModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor,
		eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}

	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "race_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}

	return mods
}

func (c *Calculator) extractSizeModifiers(eq EquipmentSet) map[string]float64 {
	mods := make(map[string]float64)
	items := []*Item{eq.Weapon, eq.Shield, eq.Helm, eq.Armor,
		eq.Garment, eq.Boots, eq.Accessory1, eq.Accessory2}

	for _, item := range items {
		if item != nil {
			for _, card := range item.CardEffects {
				if card.Type == "size_mod" {
					mods[card.Target] += card.Value
				}
			}
		}
	}

	return mods
}

// CalculateMonsterStats extracts combat-relevant stats from monster data.
// It validates monster input, extracts base stats, calculates derived stats (HIT, FLEE),
// normalizes element and size, and handles data inconsistencies (e.g., inverted ATK range).
// Returns an error if monster is nil, HP <= 0, Level < 1, or Race is empty.
func (c *Calculator) CalculateMonsterStats(monster *database.Monster, mode FormulaMode) (*MonsterStats, error) {
	if monster == nil {
		return nil, fmt.Errorf("monster cannot be nil")
	}

	if err := c.validateFormulaMode(mode); err != nil {
		return nil, err
	}

	if monster.Level < 1 {
		return nil, fmt.Errorf("monster level must be >= 1, got %d", monster.Level)
	}
	if monster.HP <= 0 {
		return nil, fmt.Errorf("monster HP must be > 0, got %d", monster.HP)
	}
	if monster.Race == "" {
		return nil, fmt.Errorf("monster race cannot be empty")
	}

	atk1 := monster.Attack
	atk2 := monster.Attack2

	if atk1 > atk2 {
		atk1, atk2 = atk2, atk1
	}

	def := monster.Defense
	mdef := monster.MagicDefense
	hp := monster.HP

	hit := monster.Level + monster.Dex
	flee := monster.Level + monster.Agi

	element, elementLevel := c.normalizeElement(monster.Element, monster.ElementLevel)
	size := c.normalizeSize(monster.Size)

	return &MonsterStats{
		ATK1:         atk1,
		ATK2:         atk2,
		DEF:          def,
		MDEF:         mdef,
		HIT:          hit,
		FLEE:         flee,
		HP:           hp,
		LUK:          monster.Luk,
		Element:      element,
		ElementLevel: elementLevel,
		Size:         size,
		Race:         monster.Race,
	}, nil
}

// normalizeElement validates and normalizes element name and level.
// Returns "Neutral" and level 1 for invalid elements.
// Element level is clamped to 1-4 range.
// Handles case-insensitive element names (e.g., "fire", "Fire", "FIRE" all map to "Fire").
func (c *Calculator) normalizeElement(element string, level int) (string, int) {
	if element == "" {
		return "Neutral", 1
	}

	// Normalize to Title case for case-insensitive matching
	var normalized string
	lower := strings.ToLower(element)
	if len(lower) > 0 {
		normalized = strings.ToUpper(string(lower[0])) + lower[1:]
	} else {
		normalized = ""
	}

	validElements := map[string]bool{
		"Neutral": true, "Water": true, "Earth": true, "Fire": true,
		"Wind": true, "Poison": true, "Holy": true, "Dark": true,
		"Ghost": true, "Undead": true,
	}

	if !validElements[normalized] {
		return "Neutral", 1
	}

	if level < 1 || level > 4 {
		return normalized, 1
	}

	return normalized, level
}

// normalizeSize normalizes size string to standard format (Small, Medium, Large).
// Supports full names and abbreviations ("s", "m", "l").
// Returns "Medium" for empty or invalid sizes.
func (c *Calculator) normalizeSize(size string) string {
	switch size {
	case "Small", "small", "s":
		return "Small"
	case "Medium", "medium", "m":
		return "Medium"
	case "Large", "large", "l":
		return "Large"
	default:
		return "Medium"
	}
}
