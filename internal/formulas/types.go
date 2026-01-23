package formulas

// DamageRange represents min/max damage with average
type DamageRange struct {
	Min     int     `json:"min"`
	Max     int     `json:"max"`
	Average float64 `json:"average"`
}

// CharacterStats represents calculated character stats
type CharacterStats struct {
	ATK      int
	MATK     int
	HardDEF  int
	SoftDEF  int
	HardMDEF int
	SoftMDEF int
	HIT      int
	FLEE     int
	CRIT     float64
	ASPD     float64
}

// Element types
const (
	ElementNeutral = "Neutral"
	ElementWater   = "Water"
	ElementEarth   = "Earth"
	ElementFire    = "Fire"
	ElementWind    = "Wind"
	ElementPoison  = "Poison"
	ElementHoly    = "Holy"
	ElementDark    = "Dark"
	ElementGhost   = "Ghost"
	ElementUndead  = "Undead"
)

// Size types
const (
	SizeSmall  = "Small"
	SizeMedium = "Medium"
	SizeLarge  = "Large"
)

// Race types
const (
	RaceFormless  = "Formless"
	RaceUndead    = "Undead"
	RaceBrute     = "Brute"
	RacePlant     = "Plant"
	RaceInsect    = "Insect"
	RaceFish      = "Fish"
	RaceDemon     = "Demon"
	RaceDemiHuman = "DemiHuman"
	RaceAngel     = "Angel"
	RaceDragon    = "Dragon"
)
