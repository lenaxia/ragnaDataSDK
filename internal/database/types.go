package database

// Monster represents a game monster/mob from rAthena's mob_db.yml
type Monster struct {
	ID        int    `yaml:"Id"`
	AegisName string `yaml:"AegisName"`
	Name      string `yaml:"Name"`

	Level   int `yaml:"Level"`
	HP      int `yaml:"Hp"`
	SP      int `yaml:"Sp"`
	BaseExp int `yaml:"BaseExp"`
	JobExp  int `yaml:"JobExp"`
	MvpExp  int `yaml:"MvpExp,omitempty"`

	Attack          int `yaml:"Attack"`
	Attack2         int `yaml:"Attack2"`
	Defense         int `yaml:"Defense"`
	MagicDefense    int `yaml:"MagicDefense"`
	Resistance      int `yaml:"Resistance,omitempty"`
	MagicResistance int `yaml:"MagicResistance,omitempty"`

	Str int `yaml:"Str"`
	Agi int `yaml:"Agi"`
	Vit int `yaml:"Vit"`
	Int int `yaml:"Int"`
	Dex int `yaml:"Dex"`
	Luk int `yaml:"Luk"`

	AttackRange int `yaml:"AttackRange"`
	SkillRange  int `yaml:"SkillRange"`
	ChaseRange  int `yaml:"ChaseRange"`

	Size         string          `yaml:"Size"`
	Race         string          `yaml:"Race"`
	RaceGroups   map[string]bool `yaml:"RaceGroups,omitempty"`
	Element      string          `yaml:"Element"`
	ElementLevel int             `yaml:"ElementLevel"`

	WalkSpeed    int `yaml:"WalkSpeed"`
	AttackDelay  int `yaml:"AttackDelay"`
	AttackMotion int `yaml:"AttackMotion"`
	DamageMotion int `yaml:"DamageMotion"`

	Ai    string          `yaml:"Ai"`
	Class string          `yaml:"Class,omitempty"`
	Modes map[string]bool `yaml:"Modes,omitempty"`

	Drops    []Drop `yaml:"Drops,omitempty"`
	MvpDrops []Drop `yaml:"MvpDrops,omitempty"`
}

// Drop represents an item drop from a monster
type Drop struct {
	Item           string `yaml:"Item"`
	Rate           int    `yaml:"Rate"`
	Amount         int    `yaml:"Amount,omitempty"`
	StealProtected bool   `yaml:"StealProtected,omitempty"`
}

// Item represents an item from rAthena's item_db*.yml files
type Item struct {
	ID        int    `yaml:"Id"`
	AegisName string `yaml:"AegisName"`
	Name      string `yaml:"Name"`
	Type      string `yaml:"Type"`
	SubType   string `yaml:"SubType,omitempty"`

	Buy    int `yaml:"Buy,omitempty"`
	Sell   int `yaml:"Sell,omitempty"`
	Weight int `yaml:"Weight,omitempty"`

	Attack      int `yaml:"Attack,omitempty"`
	MagicAttack int `yaml:"MagicAttack,omitempty"`
	Defense     int `yaml:"Defense,omitempty"`
	Range       int `yaml:"Range,omitempty"`

	Slots      int  `yaml:"Slots,omitempty"`
	Refineable bool `yaml:"Refineable,omitempty"`
	Gradable   bool `yaml:"Gradable,omitempty"`
	View       int  `yaml:"View,omitempty"`

	WeaponLevel   int `yaml:"WeaponLevel,omitempty"`
	ArmorLevel    int `yaml:"ArmorLevel,omitempty"`
	EquipLevelMin int `yaml:"EquipLevelMin,omitempty"`
	EquipLevelMax int `yaml:"EquipLevelMax,omitempty"`

	Jobs      map[string]bool `yaml:"Jobs,omitempty"`
	Classes   map[string]bool `yaml:"Classes,omitempty"`
	Gender    string          `yaml:"Gender,omitempty"`
	Locations map[string]bool `yaml:"Locations,omitempty"`

	Script        string `yaml:"Script,omitempty"`
	EquipScript   string `yaml:"EquipScript,omitempty"`
	UnEquipScript string `yaml:"UnEquipScript,omitempty"`

	Trade ItemTrade `yaml:"Trade,omitempty"`
	Flags ItemFlags `yaml:"Flags,omitempty"`
	Stack ItemStack `yaml:"Stack,omitempty"`
	Delay ItemDelay `yaml:"Delay,omitempty"`
	NoUse ItemNoUse `yaml:"NoUse,omitempty"`
}

// ItemTrade represents trade restrictions on an item
type ItemTrade struct {
	Override       int  `yaml:"Override,omitempty"`
	NoDrop         bool `yaml:"NoDrop,omitempty"`
	NoTrade        bool `yaml:"NoTrade,omitempty"`
	TradePartner   bool `yaml:"TradePartner,omitempty"`
	NoSell         bool `yaml:"NoSell,omitempty"`
	NoCart         bool `yaml:"NoCart,omitempty"`
	NoStorage      bool `yaml:"NoStorage,omitempty"`
	NoGuildStorage bool `yaml:"NoGuildStorage,omitempty"`
	NoMail         bool `yaml:"NoMail,omitempty"`
	NoAuction      bool `yaml:"NoAuction,omitempty"`
}

// ItemFlags represents item behavior flags
type ItemFlags struct {
	BuyingStore  bool   `yaml:"BuyingStore,omitempty"`
	DeadBranch   bool   `yaml:"DeadBranch,omitempty"`
	Container    bool   `yaml:"Container,omitempty"`
	UniqueId     bool   `yaml:"UniqueId,omitempty"`
	BindOnEquip  bool   `yaml:"BindOnEquip,omitempty"`
	DropAnnounce bool   `yaml:"DropAnnounce,omitempty"`
	NoConsume    bool   `yaml:"NoConsume,omitempty"`
	DropEffect   string `yaml:"DropEffect,omitempty"`
}

// ItemStack represents stack settings for an item
type ItemStack struct {
	Amount       int  `yaml:"Amount,omitempty"`
	Inventory    bool `yaml:"Inventory,omitempty"`
	Cart         bool `yaml:"Cart,omitempty"`
	Storage      bool `yaml:"Storage,omitempty"`
	GuildStorage bool `yaml:"GuildStorage,omitempty"`
}

// ItemDelay represents use delay for an item
type ItemDelay struct {
	Duration int    `yaml:"Duration,omitempty"`
	Status   string `yaml:"Status,omitempty"`
}

// ItemNoUse represents usage restrictions for an item
type ItemNoUse struct {
	Override int  `yaml:"Override,omitempty"`
	Sitting  bool `yaml:"Sitting,omitempty"`
}

// ItemInfo is an alias for Item for backward compatibility
type ItemInfo = Item

// MonsterInfo is an alias for Monster for backward compatibility
type MonsterInfo = Monster

// MonsterDropSource represents a monster that drops an item
type MonsterDropSource struct {
	MonsterID      int     `json:"monster_id"`
	MonsterName    string  `json:"monster_name"`
	DropRate       float64 `json:"drop_rate"`
	Amount         int     `json:"amount"`
	ItemName       string  `json:"item_name"`
	StealProtected bool    `json:"steal_protected"`
	IsMVPDrop      bool    `json:"is_mvp_drop"`
}

// ElementTable stores element modifier data for damage calculations
// Structure: [attackElement][defenseElement][defenseLevel-1] → modifier (0.0-2.0+)
type ElementTable struct {
	Modifiers map[string]map[string][]float64
}

// SizeTable stores size modifier data for physical damage
// Structure: [weaponType][targetSize] → modifier (typically 0.75-1.0)
type SizeTable struct {
	Modifiers map[string]map[string]float64
}

// SpawnInfo represents a monster spawn location from NPC mob spawn scripts.
type SpawnInfo struct {
	MonsterID       int
	MonsterName     string
	Map             string
	X               int
	Y               int
	Width           int
	Height          int
	Amount          int
	RespawnTime     int
	RespawnVariance int
	SourceFile      string
}
