package iroanalyzer

import (
	"fmt"
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

type SDK struct {
	config Config
	db     *database.Database
}

func NewSDK(config Config) (*SDK, error) {
	if config.RathenaDBPath == "" {
		return nil, fmt.Errorf("RathenaDBPath is required")
	}

	if config.Mode == "" {
		config.Mode = "re"
	}

	db, err := database.LoadDatabase(config.RathenaDBPath, config.Mode)
	if err != nil {
		return nil, fmt.Errorf("failed to load database: %w", err)
	}

	return &SDK{
		config: config,
		db:     db,
	}, nil
}

func (s *SDK) GetMonster(identifier string) (*MonsterInfo, error) {
	if identifier == "" {
		return nil, fmt.Errorf("identifier cannot be empty")
	}

	monster, err := s.db.GetMonster(identifier)
	if err != nil {
		return nil, fmt.Errorf("monster not found: %w", err)
	}

	return convertMonsterInfo(monster), nil
}

func (s *SDK) GetItem(identifier string) (*ItemInfo, error) {
	if identifier == "" {
		return nil, fmt.Errorf("identifier cannot be empty")
	}

	item, err := s.db.GetItem(identifier)
	if err != nil {
		return nil, fmt.Errorf("item not found: %w", err)
	}

	return convertItemInfo(item), nil
}

func (s *SDK) SearchMonsters(query MonsterSearchQuery) ([]*MonsterInfo, error) {
	dbQuery := database.MonsterSearchQuery{
		Name:       query.Name,
		MinLevel:   query.MinLevel,
		MaxLevel:   query.MaxLevel,
		Elements:   query.Elements,
		Races:      query.Races,
		Sizes:      query.Sizes,
		MinBaseExp: query.MinBaseExp,
		MaxBaseExp: query.MaxBaseExp,
		Map:        query.Map,
		Limit:      query.Limit,
	}

	dbResults, err := s.db.SearchMonsters(dbQuery)
	if err != nil {
		return nil, err
	}

	results := make([]*MonsterInfo, len(dbResults))
	for i, dbMonster := range dbResults {
		results[i] = convertMonsterInfo(dbMonster)
	}

	return results, nil
}

func (s *SDK) SearchItems(query ItemSearchQuery) ([]*ItemInfo, error) {
	dbQuery := database.ItemSearchQuery{
		Name:      query.Name,
		Type:      query.Type,
		SubType:   query.SubType,
		MinAttack: query.MinAttack,
		MaxAttack: query.MaxAttack,
		Jobs:      query.Jobs,
		Limit:     query.Limit,
	}

	dbResults, err := s.db.SearchItems(dbQuery)
	if err != nil {
		return nil, err
	}

	results := make([]*ItemInfo, len(dbResults))
	for i, dbItem := range dbResults {
		results[i] = convertItemInfo(dbItem)
	}

	return results, nil
}

func (s *SDK) GetMonstersDropping(itemName string) ([]MonsterDropSource, error) {
	if itemName == "" {
		return nil, fmt.Errorf("itemName cannot be empty")
	}

	dbSources, ok := s.db.GetMonstersDropping(itemName)
	if !ok {
		return []MonsterDropSource{}, nil // Empty result, not an error
	}

	sources := make([]MonsterDropSource, len(dbSources))
	for i, dbSource := range dbSources {
		sources[i] = MonsterDropSource{
			MonsterID:   dbSource.MonsterID,
			MonsterName: dbSource.MonsterName,
			DropRate:    int(dbSource.DropRate * 10000), // Convert back to rAthena format
			ItemName:    dbSource.ItemName,
		}
	}

	return sources, nil
}

func (s *SDK) CalculateMatchup(req MatchupRequest) (*MatchupResult, error) {
	if req.MonsterID == 0 && req.MonsterName == "" {
		return nil, fmt.Errorf("either MonsterID or MonsterName must be provided")
	}

	return nil, fmt.Errorf("CalculateMatchup not yet implemented - Phase 2")
}

func convertMonsterInfo(db *database.MonsterInfo) *MonsterInfo {
	drops := make([]MonsterDrop, len(db.Drops))
	for i, d := range db.Drops {
		drops[i] = MonsterDrop{
			Item:           d.Item,
			Rate:           d.Rate,
			StealProtected: d.StealProtected,
		}
	}

	mvpDrops := make([]MonsterDrop, len(db.MvpDrops))
	for i, d := range db.MvpDrops {
		mvpDrops[i] = MonsterDrop{
			Item:           d.Item,
			Rate:           d.Rate,
			StealProtected: d.StealProtected,
		}
	}

	return &MonsterInfo{
		ID:              db.ID,
		AegisName:       db.AegisName,
		Name:            db.Name,
		Level:           db.Level,
		HP:              db.HP,
		SP:              db.SP,
		BaseExp:         db.BaseExp,
		JobExp:          db.JobExp,
		MvpExp:          db.MvpExp,
		Attack:          db.Attack,
		Attack2:         db.Attack2,
		Defense:         db.Defense,
		MagicDefense:    db.MagicDefense,
		Resistance:      db.Resistance,
		MagicResistance: db.MagicResistance,
		STR:             db.Str,
		AGI:             db.Agi,
		VIT:             db.Vit,
		INT:             db.Int,
		DEX:             db.Dex,
		LUK:             db.Luk,
		AttackRange:     db.AttackRange,
		SkillRange:      db.SkillRange,
		ChaseRange:      db.ChaseRange,
		Size:            db.Size,
		Race:            db.Race,
		RaceGroups:      db.RaceGroups,
		Element:         db.Element,
		ElementLevel:    db.ElementLevel,
		WalkSpeed:       db.WalkSpeed,
		AttackDelay:     db.AttackDelay,
		AttackMotion:    db.AttackMotion,
		DamageMotion:    db.DamageMotion,
		AI:              db.Ai,
		Class:           db.Class,
		Modes:           db.Modes,
		Drops:           drops,
		MvpDrops:        mvpDrops,
	}
}

func convertItemInfo(db *database.ItemInfo) *ItemInfo {
	return &ItemInfo{
		ID:            db.ID,
		AegisName:     db.AegisName,
		Name:          db.Name,
		Type:          db.Type,
		SubType:       db.SubType,
		Buy:           db.Buy,
		Sell:          db.Sell,
		Weight:        db.Weight,
		Attack:        db.Attack,
		MagicAttack:   db.MagicAttack,
		Defense:       db.Defense,
		Range:         db.Range,
		Slots:         db.Slots,
		Jobs:          db.Jobs,
		Classes:       db.Classes,
		Gender:        db.Gender,
		Locations:     db.Locations,
		WeaponLevel:   db.WeaponLevel,
		EquipLevelMin: db.EquipLevelMin,
		EquipLevelMax: db.EquipLevelMax,
		Refineable:    db.Refineable,
		Script:        db.Script,
		EquipScript:   db.EquipScript,
		UnequipScript: db.UnEquipScript, // Note: Database uses UnEquipScript
	}
}
