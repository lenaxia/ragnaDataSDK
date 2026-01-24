package builders

import (
	"github.com/lenaxia/goKoreCalcSDK/test/mocks"
)

// ItemBuilder provides a fluent API for building test items
type ItemBuilder struct {
	item *mocks.Item
}

// NewItem creates a new item builder with default values
func NewItem() *ItemBuilder {
	return &ItemBuilder{
		item: &mocks.Item{
			ID:        501,
			AegisName: "TEST_ITEM",
			Name:      "Test Item",
			Type:      "Etc",
			Buy:       10,
			Sell:      5,
			Weight:    10,
			Jobs:      make(map[string]bool),
			Classes:   make(map[string]bool),
			Locations: make(map[string]bool),
			Flags:     make(map[string]bool),
		},
	}
}

// ID sets the item ID
func (b *ItemBuilder) ID(id int) *ItemBuilder {
	b.item.ID = id
	return b
}

// AegisName sets the aegis name
func (b *ItemBuilder) AegisName(name string) *ItemBuilder {
	b.item.AegisName = name
	return b
}

// Name sets the display name
func (b *ItemBuilder) Name(name string) *ItemBuilder {
	b.item.Name = name
	return b
}

// Type sets the item type
func (b *ItemBuilder) Type(itemType string) *ItemBuilder {
	b.item.Type = itemType
	return b
}

// SubType sets the item subtype
func (b *ItemBuilder) SubType(subType string) *ItemBuilder {
	b.item.SubType = subType
	return b
}

// Price sets buy and sell prices
func (b *ItemBuilder) Price(buy, sell int) *ItemBuilder {
	b.item.Buy = buy
	b.item.Sell = sell
	return b
}

// Weight sets the weight
func (b *ItemBuilder) Weight(weight int) *ItemBuilder {
	b.item.Weight = weight
	return b
}

// Attack sets the attack value
func (b *ItemBuilder) Attack(atk int) *ItemBuilder {
	b.item.Attack = atk
	return b
}

// MagicAttack sets the magic attack value
func (b *ItemBuilder) MagicAttack(matk int) *ItemBuilder {
	b.item.MagicAttack = matk
	return b
}

// Defense sets the defense value
func (b *ItemBuilder) Defense(def int) *ItemBuilder {
	b.item.Defense = def
	return b
}

// Range sets the attack range
func (b *ItemBuilder) Range(rang int) *ItemBuilder {
	b.item.Range = rang
	return b
}

// Slots sets the number of card slots
func (b *ItemBuilder) Slots(slots int) *ItemBuilder {
	b.item.Slots = slots
	return b
}

// Job adds a job restriction
func (b *ItemBuilder) Job(job string) *ItemBuilder {
	b.item.Jobs[job] = true
	return b
}

// AllJobs allows all jobs to use the item
func (b *ItemBuilder) AllJobs() *ItemBuilder {
	b.item.Jobs["All"] = true
	return b
}

// Class adds a class restriction
func (b *ItemBuilder) Class(class string) *ItemBuilder {
	b.item.Classes[class] = true
	return b
}

// Gender sets the gender restriction
func (b *ItemBuilder) Gender(gender string) *ItemBuilder {
	b.item.Gender = gender
	return b
}

// Location adds an equip location
func (b *ItemBuilder) Location(location string) *ItemBuilder {
	b.item.Locations[location] = true
	return b
}

// WeaponLevel sets the weapon level
func (b *ItemBuilder) WeaponLevel(level int) *ItemBuilder {
	b.item.WeaponLevel = level
	return b
}

// ArmorLevel sets the armor level
func (b *ItemBuilder) ArmorLevel(level int) *ItemBuilder {
	b.item.ArmorLevel = level
	return b
}

// EquipLevel sets the required equip level range
func (b *ItemBuilder) EquipLevel(minLevel, maxLevel int) *ItemBuilder {
	b.item.EquipLevelMin = minLevel
	b.item.EquipLevelMax = maxLevel
	return b
}

// Refineable makes the item refineable
func (b *ItemBuilder) Refineable() *ItemBuilder {
	b.item.Refineable = true
	return b
}

// Gradable makes the item gradable
func (b *ItemBuilder) Gradable() *ItemBuilder {
	b.item.Gradable = true
	return b
}

// View sets the view ID
func (b *ItemBuilder) View(view int) *ItemBuilder {
	b.item.View = view
	return b
}

// AliasName sets the alias name
func (b *ItemBuilder) AliasName(alias string) *ItemBuilder {
	b.item.AliasName = alias
	return b
}

// Flag adds a flag
func (b *ItemBuilder) Flag(flag string) *ItemBuilder {
	b.item.Flags[flag] = true
	return b
}

// Script sets the item script
func (b *ItemBuilder) Script(script string) *ItemBuilder {
	b.item.Script = script
	return b
}

// EquipScript sets the equip script
func (b *ItemBuilder) EquipScript(script string) *ItemBuilder {
	b.item.EquipScript = script
	return b
}

// UnEquipScript sets the unequip script
func (b *ItemBuilder) UnEquipScript(script string) *ItemBuilder {
	b.item.UnEquipScript = script
	return b
}

// Delay sets item usage delay
func (b *ItemBuilder) Delay(duration int, status string) *ItemBuilder {
	b.item.Delay = &mocks.ItemDelay{
		Duration: duration,
		Status:   status,
	}
	return b
}

// Stack sets item stacking configuration
func (b *ItemBuilder) Stack(amount int, inventory, cart, storage, guildStorage bool) *ItemBuilder {
	b.item.Stack = &mocks.ItemStack{
		Amount:       amount,
		Inventory:    inventory,
		Cart:         cart,
		Storage:      storage,
		GuildStorage: guildStorage,
	}
	return b
}

// Trade configures trade restrictions
func (b *ItemBuilder) Trade(noDrop, noTrade, noSell, noStorage bool) *ItemBuilder {
	b.item.Trade = &mocks.ItemTrade{
		NoDrop:    noDrop,
		NoTrade:   noTrade,
		NoSell:    noSell,
		NoStorage: noStorage,
	}
	return b
}

// Build returns the constructed item
func (b *ItemBuilder) Build() *mocks.Item {
	return b.item
}

// Knife creates a basic Knife weapon
func Knife() *mocks.Item {
	return NewItem().
		ID(1201).
		AegisName("KNIFE").
		Name("Knife").
		Type("Weapon").
		SubType("Dagger").
		Price(50, 25).
		Weight(40).
		Attack(17).
		Range(1).
		Slots(3).
		WeaponLevel(1).
		AllJobs().
		Location("Right_Hand").
		EquipLevel(1, 0).
		Refineable().
		Build()
}

// Falchion creates a Falchion sword
func Falchion() *mocks.Item {
	return NewItem().
		ID(1104).
		AegisName("FALCHION").
		Name("Falchion").
		Type("Weapon").
		SubType("Sword").
		Price(1500, 750).
		Weight(60).
		Attack(39).
		Range(1).
		Slots(3).
		WeaponLevel(1).
		Job("Swordman").
		Job("Knight").
		Job("Crusader").
		Location("Right_Hand").
		EquipLevel(4, 0).
		Refineable().
		Build()
}

// ChainMail creates Chain Mail armor
func ChainMail() *mocks.Item {
	return NewItem().
		ID(2314).
		AegisName("CHAIN_MAIL").
		Name("Chain Mail").
		Type("Armor").
		SubType("Armor").
		Price(6500, 3250).
		Weight(330).
		Defense(55).
		Slots(1).
		ArmorLevel(1).
		Job("Swordman").
		Job("Knight").
		Job("Crusader").
		Location("Armor").
		EquipLevel(13, 0).
		Refineable().
		Build()
}

// RedPotion creates a Red Potion consumable
func RedPotion() *mocks.Item {
	return NewItem().
		ID(501).
		AegisName("RED_POTION").
		Name("Red Potion").
		Type("Healing").
		Price(50, 25).
		Weight(7).
		AllJobs().
		Script("itemheal rand(45,65),0;").
		Stack(100, true, true, true, true).
		Delay(1000, "").
		Build()
}

// Jellopy creates a Jellopy item (common drop)
func Jellopy() *mocks.Item {
	return NewItem().
		ID(909).
		AegisName("JELLOPY").
		Name("Jellopy").
		Type("Etc").
		Price(6, 3).
		Weight(1).
		AllJobs().
		Stack(30000, true, true, true, true).
		Build()
}

// FireBrand creates a Fire Brand (fire element sword)
func FireBrand() *mocks.Item {
	return NewItem().
		ID(13402).
		AegisName("FIRE_BRAND").
		Name("Fire Brand").
		Type("Weapon").
		SubType("Sword").
		Price(30000, 15000).
		Weight(120).
		Attack(100).
		Range(1).
		Slots(0).
		WeaponLevel(3).
		Job("Swordman").
		Job("Knight").
		Location("Right_Hand").
		EquipLevel(40, 0).
		Script("bonus bAtkEle,Ele_Fire;").
		Refineable().
		Build()
}
