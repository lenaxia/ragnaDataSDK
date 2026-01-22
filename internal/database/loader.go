package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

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

type Database struct {
	monsters     map[string]*MonsterInfo
	monstersByID map[int]*MonsterInfo
	items        map[string]*ItemInfo
	itemsByID    map[int]*ItemInfo
	dropIndex    map[string][]MonsterDropSource
}

type MobDBFile struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []MonsterInfo `yaml:"Body"`
}

type ItemDBFile struct {
	Header struct {
		Type    string `yaml:"Type"`
		Version int    `yaml:"Version"`
	} `yaml:"Header"`
	Body []ItemInfo `yaml:"Body"`
}

func LoadDatabase(dbPath, mode string) (*Database, error) {
	db := &Database{
		monsters:     make(map[string]*MonsterInfo),
		monstersByID: make(map[int]*MonsterInfo),
		items:        make(map[string]*ItemInfo),
		itemsByID:    make(map[int]*ItemInfo),
		dropIndex:    make(map[string][]MonsterDropSource),
	}

	modePath := filepath.Join(dbPath, mode)
	if _, err := os.Stat(modePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("database path does not exist: %s", modePath)
	}

	if err := db.loadMonsters(modePath); err != nil {
		return nil, fmt.Errorf("failed to load monsters: %w", err)
	}

	if err := db.loadItems(modePath); err != nil {
		return nil, fmt.Errorf("failed to load items: %w", err)
	}

	db.buildDropIndex()

	return db, nil
}

func (db *Database) loadMonsters(path string) error {
	mobFile := filepath.Join(path, "mob_db.yml")
	data, err := os.ReadFile(mobFile)
	if err != nil {
		return fmt.Errorf("failed to read mob_db.yml: %w", err)
	}

	var mobDB MobDBFile
	if err := yaml.Unmarshal(data, &mobDB); err != nil {
		return fmt.Errorf("failed to parse mob_db.yml: %w", err)
	}

	for i := range mobDB.Body {
		monster := &mobDB.Body[i]
		db.monsters[monster.Name] = monster
		db.monsters[monster.AegisName] = monster
		db.monstersByID[monster.ID] = monster
	}

	return nil
}

func (db *Database) loadItems(path string) error {
	itemFiles := []string{"item_db.yml", "item_db_equip.yml", "item_db_etc.yml"}

	for _, filename := range itemFiles {
		itemFile := filepath.Join(path, filename)
		if _, err := os.Stat(itemFile); os.IsNotExist(err) {
			continue
		}

		data, err := os.ReadFile(itemFile)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", filename, err)
		}

		var itemDB ItemDBFile
		if err := yaml.Unmarshal(data, &itemDB); err != nil {
			return fmt.Errorf("failed to parse %s: %w", filename, err)
		}

		for i := range itemDB.Body {
			item := &itemDB.Body[i]
			db.items[item.Name] = item
			db.items[item.AegisName] = item
			db.itemsByID[item.ID] = item
		}
	}

	return nil
}

func (db *Database) buildDropIndex() {
	for _, monster := range db.monstersByID {
		for _, drop := range monster.Drops {
			source := MonsterDropSource{
				MonsterID:   monster.ID,
				MonsterName: monster.Name,
				DropRate:    drop.Rate,
				ItemName:    drop.Item,
			}
			db.dropIndex[drop.Item] = append(db.dropIndex[drop.Item], source)
		}

		for _, drop := range monster.MvpDrops {
			source := MonsterDropSource{
				MonsterID:   monster.ID,
				MonsterName: monster.Name,
				DropRate:    drop.Rate,
				ItemName:    drop.Item,
			}
			db.dropIndex[drop.Item] = append(db.dropIndex[drop.Item], source)
		}
	}
}

func (db *Database) GetMonster(identifier string) (*MonsterInfo, error) {
	if id, err := strconv.Atoi(identifier); err == nil {
		if monster, exists := db.monstersByID[id]; exists {
			return monster, nil
		}
	}

	if monster, exists := db.monsters[identifier]; exists {
		return monster, nil
	}

	return nil, fmt.Errorf("monster not found: %s", identifier)
}

func (db *Database) GetItem(identifier string) (*ItemInfo, error) {
	if id, err := strconv.Atoi(identifier); err == nil {
		if item, exists := db.itemsByID[id]; exists {
			return item, nil
		}
	}

	if item, exists := db.items[identifier]; exists {
		return item, nil
	}

	return nil, fmt.Errorf("item not found: %s", identifier)
}

func (db *Database) GetMonstersDropping(itemName string) ([]MonsterDropSource, error) {
	sources, exists := db.dropIndex[itemName]
	if !exists || len(sources) == 0 {
		return []MonsterDropSource{}, nil
	}

	return sources, nil
}

func (db *Database) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error) {
	results := []*MonsterInfo{}

	for _, monster := range db.monstersByID {
		if !matchesMonsterQuery(monster, query) {
			continue
		}
		results = append(results, monster)
	}

	if query.Limit > 0 && len(results) > query.Limit {
		results = results[:query.Limit]
	}

	return results, nil
}

func (db *Database) SearchItems(query ItemSearchQuery) ([]*ItemInfo, error) {
	results := []*ItemInfo{}

	for _, item := range db.itemsByID {
		if !matchesItemQuery(item, query) {
			continue
		}
		results = append(results, item)
	}

	if query.Limit > 0 && len(results) > query.Limit {
		results = results[:query.Limit]
	}

	return results, nil
}

func matchesMonsterQuery(monster *MonsterInfo, query MonsterSearchQuery) bool {
	if query.Name != "" {
		lowerName := strings.ToLower(monster.Name)
		lowerQuery := strings.ToLower(query.Name)
		if !strings.Contains(lowerName, lowerQuery) {
			return false
		}
	}

	if query.MinLevel > 0 && monster.Level < query.MinLevel {
		return false
	}

	if query.MaxLevel > 0 && monster.Level > query.MaxLevel {
		return false
	}

	if len(query.Elements) > 0 {
		found := false
		for _, elem := range query.Elements {
			if strings.EqualFold(monster.Element, elem) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if len(query.Races) > 0 {
		found := false
		for _, race := range query.Races {
			if strings.EqualFold(monster.Race, race) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if len(query.Sizes) > 0 {
		found := false
		for _, size := range query.Sizes {
			if strings.EqualFold(monster.Size, size) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if query.MinBaseExp > 0 && monster.BaseExp < query.MinBaseExp {
		return false
	}

	if query.MaxBaseExp > 0 && monster.BaseExp > query.MaxBaseExp {
		return false
	}

	return true
}

func matchesItemQuery(item *ItemInfo, query ItemSearchQuery) bool {
	if query.Name != "" {
		lowerName := strings.ToLower(item.Name)
		lowerQuery := strings.ToLower(query.Name)
		if !strings.Contains(lowerName, lowerQuery) {
			return false
		}
	}

	if query.Type != "" && !strings.EqualFold(item.Type, query.Type) {
		return false
	}

	if query.SubType != "" && !strings.EqualFold(item.SubType, query.SubType) {
		return false
	}

	if query.MinAttack > 0 && item.Attack < query.MinAttack {
		return false
	}

	if query.MaxAttack > 0 && item.Attack > query.MaxAttack {
		return false
	}

	return true
}
