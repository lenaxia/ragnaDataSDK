package iroanalyzer

type Config struct {
	RathenaDBPath string
	Mode          string
	CacheEnabled  bool
}

type MonsterInfo struct {
	ID              int             `json:"id" yaml:"Id"`
	AegisName       string          `json:"aegis_name" yaml:"AegisName"`
	Name            string          `json:"name" yaml:"Name"`
	Level           int             `json:"level" yaml:"Level"`
	HP              int             `json:"hp" yaml:"Hp"`
	SP              int             `json:"sp" yaml:"Sp"`
	BaseExp         int             `json:"base_exp" yaml:"BaseExp"`
	JobExp          int             `json:"job_exp" yaml:"JobExp"`
	MvpExp          int             `json:"mvp_exp,omitempty" yaml:"MvpExp"`
	Attack          int             `json:"attack" yaml:"Attack"`
	Attack2         int             `json:"attack2" yaml:"Attack2"`
	Defense         int             `json:"defense" yaml:"Defense"`
	MagicDefense    int             `json:"magic_defense" yaml:"MagicDefense"`
	Resistance      int             `json:"resistance,omitempty" yaml:"Resistance"`
	MagicResistance int             `json:"magic_resistance,omitempty" yaml:"MagicResistance"`
	STR             int             `json:"str" yaml:"Str"`
	AGI             int             `json:"agi" yaml:"Agi"`
	VIT             int             `json:"vit" yaml:"Vit"`
	INT             int             `json:"int" yaml:"Int"`
	DEX             int             `json:"dex" yaml:"Dex"`
	LUK             int             `json:"luk" yaml:"Luk"`
	AttackRange     int             `json:"attack_range" yaml:"AttackRange"`
	SkillRange      int             `json:"skill_range" yaml:"SkillRange"`
	ChaseRange      int             `json:"chase_range" yaml:"ChaseRange"`
	Size            string          `json:"size" yaml:"Size"`
	Race            string          `json:"race" yaml:"Race"`
	RaceGroups      map[string]bool `json:"race_groups,omitempty" yaml:"RaceGroups"`
	Element         string          `json:"element" yaml:"Element"`
	ElementLevel    int             `json:"element_level" yaml:"ElementLevel"`
	WalkSpeed       int             `json:"walk_speed" yaml:"WalkSpeed"`
	AttackDelay     int             `json:"attack_delay" yaml:"AttackDelay"`
	AttackMotion    int             `json:"attack_motion" yaml:"AttackMotion"`
	DamageMotion    int             `json:"damage_motion" yaml:"DamageMotion"`
	AI              string          `json:"ai" yaml:"Ai"`
	Class           string          `json:"class,omitempty" yaml:"Class"`
	Modes           map[string]bool `json:"modes,omitempty" yaml:"Modes"`
	Drops           []MonsterDrop   `json:"drops,omitempty" yaml:"Drops"`
	MvpDrops        []MonsterDrop   `json:"mvp_drops,omitempty" yaml:"MvpDrops"`
}

type MonsterDrop struct {
	Item           string `json:"item" yaml:"Item"`
	Rate           int    `json:"rate" yaml:"Rate"`
	StealProtected bool   `json:"steal_protected,omitempty" yaml:"StealProtected"`
}

type ItemInfo struct {
	ID            int             `json:"id" yaml:"Id"`
	AegisName     string          `json:"aegis_name" yaml:"AegisName"`
	Name          string          `json:"name" yaml:"Name"`
	Type          string          `json:"type" yaml:"Type"`
	SubType       string          `json:"sub_type,omitempty" yaml:"SubType"`
	Buy           int             `json:"buy,omitempty" yaml:"Buy"`
	Sell          int             `json:"sell,omitempty" yaml:"Sell"`
	Weight        int             `json:"weight,omitempty" yaml:"Weight"`
	Attack        int             `json:"attack,omitempty" yaml:"Attack"`
	MagicAttack   int             `json:"magic_attack,omitempty" yaml:"MagicAttack"`
	Defense       int             `json:"defense,omitempty" yaml:"Defense"`
	Range         int             `json:"range,omitempty" yaml:"Range"`
	Slots         int             `json:"slots,omitempty" yaml:"Slots"`
	Jobs          map[string]bool `json:"jobs,omitempty" yaml:"Jobs"`
	Classes       map[string]bool `json:"classes,omitempty" yaml:"Classes"`
	Gender        string          `json:"gender,omitempty" yaml:"Gender"`
	Locations     map[string]bool `json:"locations,omitempty" yaml:"Locations"`
	WeaponLevel   int             `json:"weapon_level,omitempty" yaml:"WeaponLevel"`
	EquipLevelMin int             `json:"equip_level_min,omitempty" yaml:"EquipLevelMin"`
	EquipLevelMax int             `json:"equip_level_max,omitempty" yaml:"EquipLevelMax"`
	Refineable    bool            `json:"refineable,omitempty" yaml:"Refineable"`
	Script        string          `json:"script,omitempty" yaml:"Script"`
	EquipScript   string          `json:"equip_script,omitempty" yaml:"EquipScript"`
	UnequipScript string          `json:"unequip_script,omitempty" yaml:"UnequipScript"`
}

type CharacterState struct {
	BaseLevel int               `json:"base_level"`
	JobLevel  int               `json:"job_level"`
	JobClass  string            `json:"job_class"`
	STR       int               `json:"str"`
	AGI       int               `json:"agi"`
	VIT       int               `json:"vit"`
	INT       int               `json:"int"`
	DEX       int               `json:"dex"`
	LUK       int               `json:"luk"`
	Weapon    string            `json:"weapon,omitempty"`
	Equipment map[string]string `json:"equipment,omitempty"`
	Skills    map[string]int    `json:"skills,omitempty"`
}

type DamageStats struct {
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Average float64 `json:"average"`
}

type MatchupRequest struct {
	MonsterID   int            `json:"monster_id,omitempty"`
	MonsterName string         `json:"monster_name,omitempty"`
	Character   CharacterState `json:"character"`
	Scenario    string         `json:"scenario,omitempty"`
}

type MatchupResult struct {
	MonsterID        int         `json:"monster_id"`
	MonsterName      string      `json:"monster_name"`
	MonsterLevel     int         `json:"monster_level"`
	SuccessRate      float64     `json:"success_rate"`
	TimeToKill       float64     `json:"time_to_kill"`
	PlayerDamage     DamageStats `json:"player_damage"`
	MonsterDamage    DamageStats `json:"monster_damage"`
	PlayerHitRate    float64     `json:"player_hit_rate"`
	MonsterHitRate   float64     `json:"monster_hit_rate"`
	PlayerDodgeRate  float64     `json:"player_dodge_rate"`
	DeathProbability float64     `json:"death_probability"`
}

type MonsterDropSource struct {
	MonsterID   int    `json:"monster_id"`
	MonsterName string `json:"monster_name"`
	DropRate    int    `json:"drop_rate"`
	ItemName    string `json:"item_name"`
}

type MonsterSearchQuery struct {
	Name       string   `json:"name,omitempty"`
	MinLevel   int      `json:"min_level,omitempty"`
	MaxLevel   int      `json:"max_level,omitempty"`
	Elements   []string `json:"elements,omitempty"`
	Races      []string `json:"races,omitempty"`
	Sizes      []string `json:"sizes,omitempty"`
	MinBaseExp int      `json:"min_base_exp,omitempty"`
	MaxBaseExp int      `json:"max_base_exp,omitempty"`
	Map        string   `json:"map,omitempty"`
	Limit      int      `json:"limit,omitempty"`
}

type ItemSearchQuery struct {
	Name      string   `json:"name,omitempty"`
	Type      string   `json:"type,omitempty"`
	SubType   string   `json:"sub_type,omitempty"`
	MinAttack int      `json:"min_attack,omitempty"`
	MaxAttack int      `json:"max_attack,omitempty"`
	Jobs      []string `json:"jobs,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}
