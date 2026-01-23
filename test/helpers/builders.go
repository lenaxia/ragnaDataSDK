package helpers

// CharacterBuilder provides fluent API for building test characters
type CharacterBuilder struct {
	baseLevel  int
	jobLevel   int
	jobClass   string
	str        int
	agi        int
	vit        int
	int_       int
	dex        int
	luk        int
	currentHP  int
	maxHP      int
	currentSP  int
	maxSP      int
	weapon     string
	offHand    string
	armor      string
	garment    string
	shoes      string
	accessory1 string
	accessory2 string
	headTop    string
	headMid    string
	headLow    string
	buffs      []string
}

// NewCharacter creates a new character builder with defaults
func NewCharacter() *CharacterBuilder {
	return &CharacterBuilder{
		baseLevel: 1,
		jobLevel:  1,
		jobClass:  "Novice",
		str:       1,
		agi:       1,
		vit:       1,
		int_:      1,
		dex:       1,
		luk:       1,
		currentHP: 100,
		maxHP:     100,
		currentSP: 50,
		maxSP:     50,
	}
}

// Level sets character levels
func (b *CharacterBuilder) Level(base, job int) *CharacterBuilder {
	b.baseLevel = base
	b.jobLevel = job
	return b
}

// Job sets character job class
func (b *CharacterBuilder) Job(class string) *CharacterBuilder {
	b.jobClass = class
	return b
}

// Stats sets all base stats
func (b *CharacterBuilder) Stats(str, agi, vit, int_, dex, luk int) *CharacterBuilder {
	b.str = str
	b.agi = agi
	b.vit = vit
	b.int_ = int_
	b.dex = dex
	b.luk = luk
	return b
}

// STR sets strength
func (b *CharacterBuilder) STR(str int) *CharacterBuilder {
	b.str = str
	return b
}

// AGI sets agility
func (b *CharacterBuilder) AGI(agi int) *CharacterBuilder {
	b.agi = agi
	return b
}

// VIT sets vitality
func (b *CharacterBuilder) VIT(vit int) *CharacterBuilder {
	b.vit = vit
	return b
}

// INT sets intelligence
func (b *CharacterBuilder) INT(int_ int) *CharacterBuilder {
	b.int_ = int_
	return b
}

// DEX sets dexterity
func (b *CharacterBuilder) DEX(dex int) *CharacterBuilder {
	b.dex = dex
	return b
}

// LUK sets luck
func (b *CharacterBuilder) LUK(luk int) *CharacterBuilder {
	b.luk = luk
	return b
}

// HP sets current and max HP
func (b *CharacterBuilder) HP(current, max int) *CharacterBuilder {
	b.currentHP = current
	b.maxHP = max
	return b
}

// SP sets current and max SP
func (b *CharacterBuilder) SP(current, max int) *CharacterBuilder {
	b.currentSP = current
	b.maxSP = max
	return b
}

// Weapon sets weapon
func (b *CharacterBuilder) Weapon(name string) *CharacterBuilder {
	b.weapon = name
	return b
}

// OffHand sets off-hand item
func (b *CharacterBuilder) OffHand(name string) *CharacterBuilder {
	b.offHand = name
	return b
}

// Armor sets armor
func (b *CharacterBuilder) Armor(name string) *CharacterBuilder {
	b.armor = name
	return b
}

// Garment sets garment
func (b *CharacterBuilder) Garment(name string) *CharacterBuilder {
	b.garment = name
	return b
}

// Shoes sets shoes
func (b *CharacterBuilder) Shoes(name string) *CharacterBuilder {
	b.shoes = name
	return b
}

// Accessory sets accessory (first slot if only one specified)
func (b *CharacterBuilder) Accessory(name string) *CharacterBuilder {
	b.accessory1 = name
	return b
}

// Accessories sets both accessory slots
func (b *CharacterBuilder) Accessories(first, second string) *CharacterBuilder {
	b.accessory1 = first
	b.accessory2 = second
	return b
}

// HeadGear sets all three head slots
func (b *CharacterBuilder) HeadGear(top, mid, low string) *CharacterBuilder {
	b.headTop = top
	b.headMid = mid
	b.headLow = low
	return b
}

// Buffs adds active buffs
func (b *CharacterBuilder) Buffs(buffs ...string) *CharacterBuilder {
	b.buffs = append(b.buffs, buffs...)
	return b
}

// BuildMap returns character as a map (for flexibility in tests)
func (b *CharacterBuilder) BuildMap() map[string]interface{} {
	char := map[string]interface{}{
		"base_level": b.baseLevel,
		"job_level":  b.jobLevel,
		"job_class":  b.jobClass,
		"str":        b.str,
		"agi":        b.agi,
		"vit":        b.vit,
		"int":        b.int_,
		"dex":        b.dex,
		"luk":        b.luk,
		"current_hp": b.currentHP,
		"max_hp":     b.maxHP,
		"current_sp": b.currentSP,
		"max_sp":     b.maxSP,
	}

	if b.weapon != "" {
		char["weapon"] = b.weapon
	}
	if b.offHand != "" {
		char["off_hand"] = b.offHand
	}
	if b.armor != "" {
		char["armor"] = b.armor
	}
	if b.garment != "" {
		char["garment"] = b.garment
	}
	if b.shoes != "" {
		char["shoes"] = b.shoes
	}
	if b.accessory1 != "" {
		char["accessory1"] = b.accessory1
	}
	if b.accessory2 != "" {
		char["accessory2"] = b.accessory2
	}
	if b.headTop != "" {
		char["head_top"] = b.headTop
	}
	if b.headMid != "" {
		char["head_mid"] = b.headMid
	}
	if b.headLow != "" {
		char["head_low"] = b.headLow
	}
	if len(b.buffs) > 0 {
		char["buffs"] = b.buffs
	}

	return char
}

// Common pre-built characters for tests

// NewNovice creates a Level 1 Novice
func NewNovice() *CharacterBuilder {
	return NewCharacter().
		Level(1, 1).
		Job("Novice").
		Stats(1, 1, 1, 1, 1, 1).
		HP(100, 100).
		SP(50, 50)
}

// NewBeginnerSwordman creates a Level 10 Swordman
func NewBeginnerSwordman() *CharacterBuilder {
	return NewCharacter().
		Level(10, 5).
		Job("Swordman").
		Stats(15, 10, 12, 1, 10, 1).
		HP(500, 500).
		SP(100, 100).
		Weapon("Sword")
}

// NewMidSwordman creates a Level 25 Swordman with decent gear
func NewMidSwordman() *CharacterBuilder {
	return NewCharacter().
		Level(25, 15).
		Job("Swordman").
		Stats(35, 20, 30, 1, 25, 1).
		HP(1200, 1500).
		SP(150, 200).
		Weapon("Falchion").
		Armor("Chain Mail").
		Shoes("Sandals")
}

// NewHighSwordman creates a Level 50 Swordman
func NewHighSwordman() *CharacterBuilder {
	return NewCharacter().
		Level(50, 40).
		Job("Knight").
		Stats(70, 40, 50, 1, 50, 1).
		HP(5000, 6000).
		SP(500, 600).
		Weapon("Bastard Sword").
		Armor("Full Plate").
		Shoes("Boots")
}
