package builders

import (
	"github.com/lenaxia/goKoreCalcSDK/test/mocks"
)

// MonsterBuilder provides a fluent API for building test monsters
type MonsterBuilder struct {
	monster *mocks.Monster
}

// NewMonster creates a new monster builder with default values
func NewMonster() *MonsterBuilder {
	return &MonsterBuilder{
		monster: &mocks.Monster{
			ID:           1002,
			AegisName:    "TEST_MOB",
			Name:         "Test Monster",
			Level:        1,
			HP:           50,
			BaseExp:      10,
			JobExp:       5,
			ATK1:         10,
			ATK2:         15,
			DEF:          0,
			MDEF:         0,
			STR:          1,
			AGI:          1,
			VIT:          1,
			INT:          1,
			DEX:          1,
			LUK:          1,
			AttackRange:  1,
			SkillRange:   1,
			Race:         "Plant",
			Element:      "Water",
			ElementLevel: 1,
			Size:         "Medium",
			WalkSpeed:    400,
			AttackDelay:  1872,
			AttackMotion: 672,
			DamageMotion: 480,
			Modes:        []string{"CanMove", "CanAttack"},
			Drops:        []mocks.Drop{},
			RaceGroups:   []string{},
		},
	}
}

// ID sets the monster ID
func (b *MonsterBuilder) ID(id int) *MonsterBuilder {
	b.monster.ID = id
	return b
}

// AegisName sets the aegis name
func (b *MonsterBuilder) AegisName(name string) *MonsterBuilder {
	b.monster.AegisName = name
	return b
}

// Name sets the display name
func (b *MonsterBuilder) Name(name string) *MonsterBuilder {
	b.monster.Name = name
	return b
}

// Level sets the monster level
func (b *MonsterBuilder) Level(level int) *MonsterBuilder {
	b.monster.Level = level
	return b
}

// HP sets the HP
func (b *MonsterBuilder) HP(hp int) *MonsterBuilder {
	b.monster.HP = hp
	return b
}

// BaseExp sets base experience
func (b *MonsterBuilder) BaseExp(exp int) *MonsterBuilder {
	b.monster.BaseExp = exp
	return b
}

// JobExp sets job experience
func (b *MonsterBuilder) JobExp(exp int) *MonsterBuilder {
	b.monster.JobExp = exp
	return b
}

// ATK sets the ATK range
func (b *MonsterBuilder) ATK(atk1, atk2 int) *MonsterBuilder {
	b.monster.ATK1 = atk1
	b.monster.ATK2 = atk2
	return b
}

// DEF sets the DEF stat
func (b *MonsterBuilder) DEF(def int) *MonsterBuilder {
	b.monster.DEF = def
	return b
}

// MDEF sets the MDEF stat
func (b *MonsterBuilder) MDEF(mdef int) *MonsterBuilder {
	b.monster.MDEF = mdef
	return b
}

// Stats sets all base stats
func (b *MonsterBuilder) Stats(str, agi, vit, int_, dex, luk int) *MonsterBuilder {
	b.monster.STR = str
	b.monster.AGI = agi
	b.monster.VIT = vit
	b.monster.INT = int_
	b.monster.DEX = dex
	b.monster.LUK = luk
	return b
}

// STR sets the STR stat
func (b *MonsterBuilder) STR(str int) *MonsterBuilder {
	b.monster.STR = str
	return b
}

// AGI sets the AGI stat
func (b *MonsterBuilder) AGI(agi int) *MonsterBuilder {
	b.monster.AGI = agi
	return b
}

// VIT sets the VIT stat
func (b *MonsterBuilder) VIT(vit int) *MonsterBuilder {
	b.monster.VIT = vit
	return b
}

// INT sets the INT stat
func (b *MonsterBuilder) INT(int_ int) *MonsterBuilder {
	b.monster.INT = int_
	return b
}

// DEX sets the DEX stat
func (b *MonsterBuilder) DEX(dex int) *MonsterBuilder {
	b.monster.DEX = dex
	return b
}

// LUK sets the LUK stat
func (b *MonsterBuilder) LUK(luk int) *MonsterBuilder {
	b.monster.LUK = luk
	return b
}

// Race sets the race
func (b *MonsterBuilder) Race(race string) *MonsterBuilder {
	b.monster.Race = race
	return b
}

// RaceGroups sets race groups
func (b *MonsterBuilder) RaceGroups(groups ...string) *MonsterBuilder {
	b.monster.RaceGroups = groups
	return b
}

// Element sets the element and level
func (b *MonsterBuilder) Element(element string, level int) *MonsterBuilder {
	b.monster.Element = element
	b.monster.ElementLevel = level
	return b
}

// Size sets the size
func (b *MonsterBuilder) Size(size string) *MonsterBuilder {
	b.monster.Size = size
	return b
}

// Ranges sets attack and skill range
func (b *MonsterBuilder) Ranges(attackRange, skillRange int) *MonsterBuilder {
	b.monster.AttackRange = attackRange
	b.monster.SkillRange = skillRange
	return b
}

// Timing sets combat timing values
func (b *MonsterBuilder) Timing(walkSpeed, attackDelay, attackMotion, damageMotion int) *MonsterBuilder {
	b.monster.WalkSpeed = walkSpeed
	b.monster.AttackDelay = attackDelay
	b.monster.AttackMotion = attackMotion
	b.monster.DamageMotion = damageMotion
	return b
}

// Modes sets AI modes
func (b *MonsterBuilder) Modes(modes ...string) *MonsterBuilder {
	b.monster.Modes = modes
	return b
}

// AddDrop adds an item drop
func (b *MonsterBuilder) AddDrop(itemID int, rate float64, amount int) *MonsterBuilder {
	b.monster.Drops = append(b.monster.Drops, mocks.Drop{
		ItemID:         itemID,
		Rate:           rate,
		Amount:         amount,
		StealProtected: false,
	})
	return b
}

// AddProtectedDrop adds a steal-protected item drop
func (b *MonsterBuilder) AddProtectedDrop(itemID int, rate float64, amount int) *MonsterBuilder {
	b.monster.Drops = append(b.monster.Drops, mocks.Drop{
		ItemID:         itemID,
		Rate:           rate,
		Amount:         amount,
		StealProtected: true,
	})
	return b
}

// Build returns the constructed monster
func (b *MonsterBuilder) Build() *mocks.Monster {
	return b.monster
}

// Poring creates a Poring monster
func Poring() *mocks.Monster {
	return NewMonster().
		ID(1002).
		AegisName("PORING").
		Name("Poring").
		Level(1).
		HP(50).
		BaseExp(10).
		JobExp(5).
		ATK(7, 10).
		DEF(0).
		MDEF(0).
		Stats(1, 1, 1, 0, 6, 1).
		Element("Water", 1).
		Size("Medium").
		Race("Plant").
		AddDrop(909, 0.70, 1).  // Jellopy
		AddDrop(1202, 0.01, 1). // Knife
		Build()
}

// OrcWarrior creates an Orc Warrior monster
func OrcWarrior() *mocks.Monster {
	return NewMonster().
		ID(1023).
		AegisName("ORC_WARRIOR").
		Name("Orc Warrior").
		Level(24).
		HP(1200).
		BaseExp(360).
		JobExp(180).
		ATK(71, 102).
		DEF(24).
		MDEF(5).
		Stats(20, 12, 20, 10, 24, 10).
		Element("Earth", 1).
		Size("Medium").
		Race("Demi-Human").
		AddDrop(998, 0.30, 1). // Iron
		Build()
}

// GhostringCard creates a high-level ghost monster
func Ghostring() *mocks.Monster {
	return NewMonster().
		ID(1120).
		AegisName("GHOSTRING").
		Name("Ghostring").
		Level(85).
		HP(8000).
		BaseExp(5000).
		JobExp(2500).
		ATK(150, 200).
		DEF(40).
		MDEF(30).
		Stats(40, 50, 30, 20, 80, 30).
		Element("Ghost", 4).
		Size("Medium").
		Race("Formless").
		Modes("CanMove", "Aggressive", "CanAttack").
		AddDrop(4047, 0.01, 1). // Ghostring Card
		Build()
}
