package builders

import (
	"github.com/lenaxia/goKoreCalcSDK/test/mocks"
)

// CharacterBuilder provides a fluent API for building test characters
type CharacterBuilder struct {
	char      *mocks.CharacterState
	equipment *mocks.EquipmentSet
}

// NewCharacter creates a new character builder with default values
func NewCharacter() *CharacterBuilder {
	return &CharacterBuilder{
		char: &mocks.CharacterState{
			BaseLevel: 1,
			JobLevel:  1,
			STR:       1,
			AGI:       1,
			VIT:       1,
			INT:       1,
			DEX:       1,
			LUK:       1,
		},
		equipment: &mocks.EquipmentSet{},
	}
}

// BaseLevel sets the base level
func (b *CharacterBuilder) BaseLevel(level int) *CharacterBuilder {
	b.char.BaseLevel = level
	return b
}

// JobLevel sets the job level
func (b *CharacterBuilder) JobLevel(level int) *CharacterBuilder {
	b.char.JobLevel = level
	return b
}

// Stats sets all base stats at once
func (b *CharacterBuilder) Stats(str, agi, vit, int_, dex, luk int) *CharacterBuilder {
	b.char.STR = str
	b.char.AGI = agi
	b.char.VIT = vit
	b.char.INT = int_
	b.char.DEX = dex
	b.char.LUK = luk
	return b
}

// STR sets the STR stat
func (b *CharacterBuilder) STR(str int) *CharacterBuilder {
	b.char.STR = str
	return b
}

// AGI sets the AGI stat
func (b *CharacterBuilder) AGI(agi int) *CharacterBuilder {
	b.char.AGI = agi
	return b
}

// VIT sets the VIT stat
func (b *CharacterBuilder) VIT(vit int) *CharacterBuilder {
	b.char.VIT = vit
	return b
}

// INT sets the INT stat
func (b *CharacterBuilder) INT(int_ int) *CharacterBuilder {
	b.char.INT = int_
	return b
}

// DEX sets the DEX stat
func (b *CharacterBuilder) DEX(dex int) *CharacterBuilder {
	b.char.DEX = dex
	return b
}

// LUK sets the LUK stat
func (b *CharacterBuilder) LUK(luk int) *CharacterBuilder {
	b.char.LUK = luk
	return b
}

// Weapon equips a weapon
func (b *CharacterBuilder) Weapon(weapon *mocks.Item) *CharacterBuilder {
	b.equipment.Weapon = weapon
	return b
}

// OffHand equips an off-hand item
func (b *CharacterBuilder) OffHand(offhand *mocks.Item) *CharacterBuilder {
	b.equipment.OffHand = offhand
	return b
}

// Armor equips armor
func (b *CharacterBuilder) Armor(armor *mocks.Item) *CharacterBuilder {
	b.equipment.Armor = armor
	return b
}

// Garment equips a garment
func (b *CharacterBuilder) Garment(garment *mocks.Item) *CharacterBuilder {
	b.equipment.Garment = garment
	return b
}

// Shoes equips shoes
func (b *CharacterBuilder) Shoes(shoes *mocks.Item) *CharacterBuilder {
	b.equipment.Shoes = shoes
	return b
}

// Accessory1 equips first accessory
func (b *CharacterBuilder) Accessory1(accessory *mocks.Item) *CharacterBuilder {
	b.equipment.Accessory1 = accessory
	return b
}

// Accessory2 equips second accessory
func (b *CharacterBuilder) Accessory2(accessory *mocks.Item) *CharacterBuilder {
	b.equipment.Accessory2 = accessory
	return b
}

// HeadTop equips top headgear
func (b *CharacterBuilder) HeadTop(headgear *mocks.Item) *CharacterBuilder {
	b.equipment.HeadTop = headgear
	return b
}

// HeadMid equips mid headgear
func (b *CharacterBuilder) HeadMid(headgear *mocks.Item) *CharacterBuilder {
	b.equipment.HeadMid = headgear
	return b
}

// HeadLow equips lower headgear
func (b *CharacterBuilder) HeadLow(headgear *mocks.Item) *CharacterBuilder {
	b.equipment.HeadLow = headgear
	return b
}

// BuildState returns the character state
func (b *CharacterBuilder) BuildState() *mocks.CharacterState {
	return b.char
}

// BuildEquipment returns the equipment set
func (b *CharacterBuilder) BuildEquipment() *mocks.EquipmentSet {
	return b.equipment
}

// Build returns both character state and equipment
func (b *CharacterBuilder) Build() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return b.char, b.equipment
}

// Novice creates a level 1 Novice with basic stats
func Novice() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(1).
		JobLevel(1).
		Stats(1, 1, 1, 1, 1, 1).
		Weapon(Knife()).
		Build()
}

// LowLevelSwordman creates a level 10 Swordman
func LowLevelSwordman() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(10).
		JobLevel(5).
		Stats(15, 10, 12, 1, 10, 1).
		Weapon(Knife()).
		Build()
}

// MidLevelSwordman creates a level 25 Swordman
func MidLevelSwordman() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(25).
		JobLevel(15).
		Stats(35, 20, 30, 1, 25, 1).
		Weapon(Falchion()).
		Armor(ChainMail()).
		Build()
}

// HighSTRBuild creates a high STR character for testing
func HighSTRBuild() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(50).
		JobLevel(30).
		Stats(80, 30, 40, 1, 50, 1).
		Weapon(Falchion()).
		Build()
}

// HighAGIBuild creates a high AGI character for testing
func HighAGIBuild() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(50).
		JobLevel(30).
		Stats(40, 80, 30, 1, 50, 1).
		Weapon(Knife()).
		Build()
}

// BalancedBuild creates a balanced stat character
func BalancedBuild() (*mocks.CharacterState, *mocks.EquipmentSet) {
	return NewCharacter().
		BaseLevel(50).
		JobLevel(30).
		Stats(50, 50, 50, 20, 50, 30).
		Weapon(Falchion()).
		Armor(ChainMail()).
		Build()
}
