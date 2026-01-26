package ragnarokSDK

import (
	"fmt"
	"sort"

	"github.com/lenaxia/ragnaDataSDK/internal/cache"
	"github.com/lenaxia/ragnaDataSDK/internal/calculator"
	"github.com/lenaxia/ragnaDataSDK/internal/database"
	"github.com/lenaxia/ragnaDataSDK/internal/logger"
	"github.com/lenaxia/ragnaDataSDK/internal/types"
)

// SDK is the main entry point for the Ragnarok Online SDK.
// It provides methods to query monsters, items, and perform combat analysis.
// SDK is thread-safe and should be created via NewSDK.
type SDK struct {
	config      Config
	dbMgr       *database.DatabaseManager
	calc        *calculator.Calculator
	cache       *cache.Cache
	initialized bool
}

// NewSDK creates a new SDK instance with the provided configuration.
// It loads both Renewal and Pre-Renewal databases and initializes the calculator.
// Returns an error if configuration is invalid or database loading fails.
func NewSDK(config Config) (*SDK, error) {
	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Apply defaults to config
	applyConfigDefaults(&config)

	// Load database manager (both RE and Pre-RE)
	dbMgr, err := database.NewDatabaseManager(config.RathenaDBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load database: %w", err)
	}

	// Initialize calculator with both formula providers
	calc := calculator.NewCalculator()

	// Initialize cache if enabled
	var cacheInstance *cache.Cache
	if config.Cache.Enabled {
		cacheInstance = cache.NewLRUCache(config.Cache.MaxSize, config.Cache.DefaultTTL)
	}

	return &SDK{
		config:      config,
		dbMgr:       dbMgr,
		calc:        calc,
		cache:       cacheInstance,
		initialized: true,
	}, nil
}

// Close cleans up SDK resources.
// Always call Close when done using the SDK.
func (s *SDK) Close() error {
	if s.cache != nil {
		s.cache.Clear()
	}
	s.initialized = false
	return nil
}

// =============================================================================
// US-6.2: Monster Lookup Methods
// =============================================================================

// GetMonsterByID retrieves a monster by its numeric ID for the specified formula mode.
// Returns ErrNotFound if the monster does not exist.
func (s *SDK) GetMonsterByID(id int, mode FormulaMode) (*MonsterInfo, error) {
	dbMonster, err := s.dbMgr.GetMonsterByID(id, toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetMonsterByID", "monster", fmt.Sprintf("ID %d", id))
	}
	return s.convertMonster(dbMonster, mode), nil
}

// GetMonsterByName retrieves a monster by its display name (case-insensitive) for the specified formula mode.
// Returns ErrNotFound if the monster does not exist.
func (s *SDK) GetMonsterByName(name string, mode FormulaMode) (*MonsterInfo, error) {
	if name == "" {
		return nil, NewInvalidInputError("GetMonsterByName", "name cannot be empty")
	}
	dbMonster, err := s.dbMgr.GetMonsterByName(name, toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetMonsterByName", "monster", name)
	}
	return s.convertMonster(dbMonster, mode), nil
}

// GetMonsterByAegisName retrieves a monster by its Aegis name (case-insensitive) for the specified formula mode.
// Returns ErrNotFound if the monster does not exist.
func (s *SDK) GetMonsterByAegisName(aegis string, mode FormulaMode) (*MonsterInfo, error) {
	if aegis == "" {
		return nil, NewInvalidInputError("GetMonsterByAegisName", "aegis name cannot be empty")
	}
	dbMonster, err := s.dbMgr.GetMonsterByAegisName(aegis, toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetMonsterByAegisName", "monster", aegis)
	}
	return s.convertMonster(dbMonster, mode), nil
}

// =============================================================================
// US-6.3: Monster Search Methods
// =============================================================================

// SearchMonsters searches for monsters matching the provided criteria for the specified formula mode.
// Supports filtering by level, element, race, size, experience, and behavior flags.
// Returns an empty slice if no monsters match the criteria.
func (s *SDK) SearchMonsters(query MonsterSearchQuery, mode FormulaMode) ([]*MonsterInfo, error) {
	// Validate query
	if err := validateMonsterSearchQuery(query); err != nil {
		return nil, fmt.Errorf("invalid query: %w", err)
	}

	// Apply defaults
	query = applyMonsterSearchDefaults(query)

	// Convert public query to internal query
	dbQuery := database.MonsterSearchQuery{
		Name:       query.NameContains,
		MinLevel:   query.MinLevel,
		MaxLevel:   query.MaxLevel,
		Elements:   query.Elements,
		Races:      query.Races,
		Sizes:      query.Sizes,
		MinBaseExp: query.MinBaseExp,
		MaxBaseExp: query.MaxBaseExp,
		Limit:      0, // We'll apply limit after sorting
	}

	// Search in database
	dbMonsters, err := s.dbMgr.SearchMonsters(dbQuery, toInternalMode(mode))
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Convert to public types and apply behavior filters
	var monsters []*MonsterInfo
	for _, dbMonster := range dbMonsters {
		monsterInfo := s.convertMonster(dbMonster, mode)

		// Apply behavior filters (AC2 - behavior filtering with bool pointers)
		if query.IsAggressive != nil && monsterInfo.IsAggressive != *query.IsAggressive {
			continue
		}
		if query.CanAssist != nil && monsterInfo.CanAssist != *query.CanAssist {
			continue
		}
		if query.IsBoss != nil && monsterInfo.IsBoss != *query.IsBoss {
			continue
		}
		if query.IsPlant != nil && monsterInfo.IsPlant != *query.IsPlant {
			continue
		}

		// Apply spawn location filters
		if query.MinSpawnCount > 0 && monsterInfo.TotalSpawnCount < query.MinSpawnCount {
			continue
		}
		if query.MinMapCount > 0 && monsterInfo.SpawnMapCount < query.MinMapCount {
			continue
		}
		if query.SpawnMap != "" {
			found := false
			for _, spawn := range monsterInfo.SpawnLocations {
				if spawn.Map == query.SpawnMap {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		monsters = append(monsters, monsterInfo)
	}

	// Apply sorting (AC5)
	// Always sort to ensure deterministic ordering for pagination (AC-6.03.4)
	sortMonsters(monsters, query.SortBy, query.SortOrder)

	// Apply pagination (AC4)
	if query.Offset > 0 || query.Limit > 0 {
		monsters = paginateMonsters(monsters, query.Offset, query.Limit)
	}

	return monsters, nil
}

// =============================================================================
// US-6.4: Item Lookup Methods
// =============================================================================

// GetItemByID retrieves an item by its numeric ID for the specified formula mode.
// Returns ErrNotFound if the item does not exist.
func (s *SDK) GetItemByID(id int, mode FormulaMode) (*ItemInfo, error) {
	dbItem, err := s.dbMgr.GetItem(fmt.Sprintf("%d", id), toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetItemByID", "item", fmt.Sprintf("ID %d", id))
	}
	return convertItem(dbItem), nil
}

// GetItemByName retrieves an item by its display name (case-insensitive) for the specified formula mode.
// Returns ErrNotFound if the item does not exist.
func (s *SDK) GetItemByName(name string, mode FormulaMode) (*ItemInfo, error) {
	if name == "" {
		return nil, NewInvalidInputError("GetItemByName", "name cannot be empty")
	}
	dbItem, err := s.dbMgr.GetItem(name, toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetItemByName", "item", name)
	}
	return convertItem(dbItem), nil
}

// GetItemByAegisName retrieves an item by its Aegis name (case-sensitive) for the specified formula mode.
// Returns ErrNotFound if the item does not exist.
func (s *SDK) GetItemByAegisName(aegis string, mode FormulaMode) (*ItemInfo, error) {
	if aegis == "" {
		return nil, NewInvalidInputError("GetItemByAegisName", "aegis name cannot be empty")
	}
	dbItem, err := s.dbMgr.GetItem(aegis, toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetItemByAegisName", "item", aegis)
	}
	return convertItem(dbItem), nil
}

// =============================================================================
// US-6.5: Item Search Methods
// =============================================================================

// SearchItems searches for items matching the provided criteria for the specified formula mode.
// Supports filtering by type, attack, jobs, and more.
// Returns an empty slice if no items match the criteria.
func (s *SDK) SearchItems(query ItemSearchQuery, mode FormulaMode) ([]*ItemInfo, error) {
	// Validate query
	if err := validateItemSearchQuery(query); err != nil {
		return nil, fmt.Errorf("invalid query: %w", err)
	}

	// Apply defaults
	query = applyItemSearchDefaults(query)

	// Convert public query to internal query
	dbQuery := database.ItemSearchQuery{
		Name:             query.NameContains,
		Type:             query.Type,
		SubType:          query.SubType,
		MinAttack:        query.MinAttack,
		MaxAttack:        query.MaxAttack,
		MinDefense:       query.MinDefense,
		MaxDefense:       query.MaxDefense,
		MinMATK:          query.MinMATK,
		MaxMATK:          query.MaxMATK,
		MaxWeight:        query.MaxWeight,
		MaxRequiredLevel: query.MaxRequiredLevel,
		Jobs:             query.Jobs,
		MinSlots:         query.MinSlots,
		MustBeRefineable: query.MustBeRefineable,
		MustBeTradeable:  query.MustBeTradeable,
		Limit:            0, // We'll apply limit after sorting
	}

	// Search in database
	dbItems, err := s.dbMgr.SearchItems(dbQuery, toInternalMode(mode))
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Convert to public types
	items := make([]*ItemInfo, len(dbItems))
	for i, dbItem := range dbItems {
		items[i] = convertItem(dbItem)
	}

	// Apply sorting (AC5) - always sort for deterministic pagination
	sortItems(items, query.SortBy, query.SortOrder)

	// Apply pagination (AC4)
	if query.Offset > 0 || query.Limit > 0 {
		items = paginateItems(items, query.Offset, query.Limit)
	}

	return items, nil
}

// =============================================================================
// US-6.6: Drop Source Search
// =============================================================================

// FindMonstersByDrop finds all monsters that drop the specified item for the given formula mode.
// Results are sorted by drop rate in descending order.
// Returns an empty slice if no monsters drop the item or if minRate > all drop rates.
func (s *SDK) FindMonstersByDrop(itemID int, minRate float64, mode FormulaMode) ([]MonsterDropSource, error) {
	// Get item to find its name
	dbItem, err := s.dbMgr.GetItem(fmt.Sprintf("%d", itemID), toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("FindMonstersByDrop", "item", fmt.Sprintf("ID %d", itemID))
	}

	// Get monsters dropping this item
	dbSources, found := s.dbMgr.GetMonstersDropping(dbItem.Name, toInternalMode(mode))
	if !found {
		return []MonsterDropSource{}, nil
	}

	// Convert and filter by min rate
	var sources []MonsterDropSource
	for _, dbSource := range dbSources {
		if dbSource.DropRate >= minRate {
			sources = append(sources, MonsterDropSource{
				MonsterID:   dbSource.MonsterID,
				MonsterName: dbSource.MonsterName,
				DropRate:    dbSource.DropRate,
				ItemName:    dbSource.ItemName,
			})
		}
	}

	// Sort by drop rate descending
	sort.Slice(sources, func(i, j int) bool {
		return sources[i].DropRate > sources[j].DropRate
	})

	return sources, nil
}

// =============================================================================
// US-6.7: Matchup Analysis Method
// =============================================================================

// AnalyzeMatchup performs a comprehensive combat analysis between a character and a monster.
// Returns detailed matchup statistics including damage, hit rates, time-to-kill, and survival rates.
func (s *SDK) AnalyzeMatchup(char CharacterInput, monsterID int, mode FormulaMode) (*MatchupResult, error) {
	// Validate inputs
	if err := validateCharacterInput(char); err != nil {
		return nil, NewInvalidInputError("AnalyzeMatchup", err.Error())
	}

	// Get monster
	dbMonster, err := s.dbMgr.GetMonster(fmt.Sprintf("%d", monsterID), toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("AnalyzeMatchup", "monster", fmt.Sprintf("ID %d", monsterID))
	}

	// Convert character input to calculator format
	calcInput := convertToCalcInput(char)

	// Perform matchup analysis
	calcResult, err := s.calc.AnalyzeMatchup(calcInput, dbMonster, toCalcMode(mode))
	if err != nil {
		return nil, fmt.Errorf("matchup analysis failed: %w", err)
	}

	// Convert calculator result to public type
	return convertMatchupResult(calcResult), nil
}

// =============================================================================
// US-6.8: Find Suitable Monsters
// =============================================================================

// FindSuitableMonsters finds monsters suitable for hunting based on character stats and criteria.
// Results are sorted by efficiency (experience per second) by default.
// Returns an empty slice if no monsters meet the criteria.
// Implements US-6.08: Find Suitable Monsters Method
func (s *SDK) FindSuitableMonsters(char CharacterInput, criteria SuitabilityCriteria, mode FormulaMode) ([]SuitableMonster, error) {
	// AC1: Validate character input
	if err := validateCharacterInput(char); err != nil {
		return nil, NewInvalidInputError("FindSuitableMonsters", err.Error())
	}

	// AC2, AC6: Validate and apply defaults to criteria
	criteria = applySuitabilityCriteriaDefaults(criteria, char.BaseLevel)
	if err := validateSuitabilityCriteria(criteria); err != nil {
		return nil, fmt.Errorf("invalid criteria: %w", err)
	}

	// AC5: Pre-filter monsters by level and boss status
	candidates := s.preFilterMonstersForSuitability(criteria, mode)

	// AC5: Limit candidates to avoid excessive calculations (3x buffer)
	maxCandidates := criteria.MaxResults * 3
	if len(candidates) > maxCandidates {
		candidates = candidates[:maxCandidates]
	}

	// Convert character input
	calcInput := convertToCalcInput(char)

	// AC1: Batch analyze matchups
	suitable := make([]SuitableMonster, 0) // Use make to avoid nil slice
	for _, dbMonster := range candidates {
		// Analyze matchup
		matchup, err := s.calc.AnalyzeMatchup(calcInput, dbMonster, toCalcMode(mode))
		if err != nil {
			continue // Skip monsters that fail analysis
		}

		// AC2: Apply success rate and time filters
		if matchup.SuccessRate < criteria.MinSuccessRate {
			continue
		}
		if matchup.TimeToKill > criteria.MaxTimeToKill {
			continue
		}

		// AC3: Calculate efficiency and exp per second
		expPerSecond := float64(dbMonster.BaseExp) / matchup.TimeToKill
		efficiency := expPerSecond * matchup.SuccessRate

		suitable = append(suitable, SuitableMonster{
			Monster:      *s.convertMonster(dbMonster, mode),
			Matchup:      *convertMatchupResult(matchup),
			Efficiency:   efficiency,
			ExpPerSecond: expPerSecond,
		})
	}

	// AC4: Sort by criteria
	sortSuitableMonsters(suitable, criteria.SortBy)

	// AC2: Limit results
	if len(suitable) > criteria.MaxResults {
		suitable = suitable[:criteria.MaxResults]
	}

	return suitable, nil
}

// =============================================================================
// Helper functions for type conversion
// =============================================================================

// toInternalMode converts public FormulaMode to internal types.FormulaMode
func toInternalMode(mode FormulaMode) types.FormulaMode {
	if mode == FormulaModeRenewal {
		return types.FormulaModeRenewal
	}
	return types.FormulaModeClassic
}

// toCalcMode converts public FormulaMode to calculator.FormulaMode
func toCalcMode(mode FormulaMode) calculator.FormulaMode {
	if mode == FormulaModeRenewal {
		return calculator.FormulaModeRenewal
	}
	return calculator.FormulaModeClassic
}

// convertMonster converts internal database.Monster to public MonsterInfo
func (s *SDK) convertMonster(m *database.Monster, mode FormulaMode) *MonsterInfo {
	drops := make([]ItemDrop, len(m.Drops))
	for i, d := range m.Drops {
		drops[i] = ItemDrop{
			ItemID:         s.resolveItemID(d.Item, mode),
			ItemName:       d.Item,
			Rate:           float64(d.Rate) / 10000.0,
			Amount:         d.Amount,
			StealProtected: d.StealProtected,
		}
		if drops[i].Amount == 0 {
			drops[i].Amount = 1
		}
	}
	sort.Slice(drops, func(i, j int) bool {
		return drops[i].Rate > drops[j].Rate
	})

	mvpDrops := make([]ItemDrop, len(m.MvpDrops))
	for i, d := range m.MvpDrops {
		mvpDrops[i] = ItemDrop{
			ItemID:         s.resolveItemID(d.Item, mode),
			ItemName:       d.Item,
			Rate:           float64(d.Rate) / 10000.0,
			Amount:         d.Amount,
			StealProtected: d.StealProtected,
		}
		if mvpDrops[i].Amount == 0 {
			mvpDrops[i].Amount = 1
		}
	}
	sort.Slice(mvpDrops, func(i, j int) bool {
		return mvpDrops[i].Rate > mvpDrops[j].Rate
	})

	// Extract behavior flags from Class field and Race field
	isBoss := m.Class == "Boss"
	isPlant := m.Race == "Plant"

	// Extract behavior flags from Modes map and AI field
	isAggressive := false
	canAssist := false

	// First check Modes map (some databases use this)
	if m.Modes != nil {
		isAggressive = m.Modes["Aggressive"] || m.Modes["Angry"]
		canAssist = m.Modes["Assist"] || m.Modes["ChangeChase"]

		// Override isBoss if Mvp mode is set
		if m.Modes["Mvp"] {
			isBoss = true
		}
	}

	// Parse AI field for behavior flags based on rAthena MONSTER_TYPE constants
	// Source: rathena/src/map/mob.hpp
	// The AI field maps to mode bitmasks that define monster behavior
	if m.Ai != "" {
		var aiNum int
		if _, err := fmt.Sscanf(m.Ai, "%d", &aiNum); err != nil || aiNum == 0 {
			// Try parsing as hex if decimal parse failed or resulted in 0
			_, _ = fmt.Sscanf(m.Ai, "%x", &aiNum)
		}

		// Map AI codes to mode bitmasks (from rAthena source)
		// Only including common types - full list in rathena/src/map/mob.hpp
		var mode int
		switch aiNum {
		case 1:
			mode = 0x81 // MD_CANMOVE | MD_CANATTACK
		case 2:
			mode = 0x83 // MD_CANMOVE | MD_LOOTER | MD_CANATTACK
		case 3:
			mode = 0x1089 // MD_CANMOVE | MD_ASSIST | MD_CANATTACK | ...
		case 4:
			mode = 0x3885 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 5:
			mode = 0x2085 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 7:
			mode = 0x108B // MD_CANMOVE | MD_ASSIST | MD_CANATTACK | ...
		case 8:
			mode = 0x7085 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 9:
			mode = 0x3095 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 13:
			mode = 0x308D // MD_CANMOVE | MD_AGGRESSIVE | MD_ASSIST | MD_CANATTACK | ...
		case 17:
			mode = 0x91 // MD_CANMOVE | MD_CANATTACK | ...
		case 19:
			mode = 0x3095 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 20:
			mode = 0x3295 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 21:
			mode = 0x3695 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | MD_CHANGECHASE | ...
		case 24:
			mode = 0xA1 // MD_CANMOVE | MD_CANATTACK | ...
		case 26:
			mode = 0xB695 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK | ...
		case 27:
			mode = 0x8084 // MD_CANMOVE | MD_AGGRESSIVE | MD_CANATTACK
		default:
			mode = 0 // Unknown AI, treat as passive
		}

		// Mode flag constants (from rathena/src/common/mmo.hpp)
		const (
			MD_AGGRESSIVE = 0x0000004
			MD_ASSIST     = 0x0000008
		)

		// Check actual mode flags
		isAggressive = (mode & MD_AGGRESSIVE) != 0
		canAssist = (mode & MD_ASSIST) != 0
	}

	// Get spawn locations for this monster
	spawnLocations := make([]SpawnInfo, 0)
	totalSpawnCount := 0
	uniqueMaps := make(map[string]bool)
	internalSpawns := s.dbMgr.GetSpawnsByMonsterID(m.ID, toInternalMode(mode))
	for _, spawn := range internalSpawns {
		spawnLocations = append(spawnLocations, SpawnInfo{
			MonsterID:       spawn.MonsterID,
			MonsterName:     spawn.MonsterName,
			Map:             spawn.Map,
			X:               spawn.X,
			Y:               spawn.Y,
			Width:           spawn.Width,
			Height:          spawn.Height,
			Amount:          spawn.Amount,
			RespawnTime:     spawn.RespawnTime,
			RespawnVariance: spawn.RespawnVariance,
			SourceFile:      spawn.SourceFile,
		})
		totalSpawnCount += spawn.Amount
		uniqueMaps[spawn.Map] = true
	}

	return &MonsterInfo{
		ID:              m.ID,
		AegisName:       m.AegisName,
		Name:            m.Name,
		Level:           m.Level,
		HP:              m.HP,
		SP:              m.SP,
		BaseExp:         m.BaseExp,
		JobExp:          m.JobExp,
		MvpExp:          m.MvpExp,
		ATK:             m.Attack,
		ATK2:            m.Attack2,
		DEF:             m.Defense,
		MDEF:            m.MagicDefense,
		Resistance:      m.Resistance,
		MagicResistance: m.MagicResistance,
		STR:             m.Str,
		AGI:             m.Agi,
		VIT:             m.Vit,
		INT:             m.Int,
		DEX:             m.Dex,
		LUK:             m.Luk,
		AttackRange:     m.AttackRange,
		SkillRange:      m.SkillRange,
		ChaseRange:      m.ChaseRange,
		Size:            m.Size,
		Race:            m.Race,
		RaceGroups:      m.RaceGroups,
		Element:         m.Element,
		ElementLevel:    m.ElementLevel,
		WalkSpeed:       m.WalkSpeed,
		AttackDelay:     m.AttackDelay,
		AttackMotion:    m.AttackMotion,
		DamageMotion:    m.DamageMotion,
		AI:              m.Ai,
		Class:           m.Class,
		Modes:           m.Modes,
		IsAggressive:    isAggressive,
		CanAssist:       canAssist,
		IsBoss:          isBoss,
		IsPlant:         isPlant,
		Drops:           drops,
		MvpDrops:        mvpDrops,
		SpawnLocations:  spawnLocations,
		TotalSpawnCount: totalSpawnCount,
		SpawnMapCount:   len(uniqueMaps),
	}
}

// resolveItemID resolves an item name to its ID using the database manager.
// Returns -1 if the item cannot be resolved.
func (s *SDK) resolveItemID(itemName string, mode FormulaMode) int {
	dbItem, err := s.dbMgr.GetItem(itemName, toInternalMode(mode))
	if err != nil {
		// Item not found - return -1 to indicate unresolved
		// Silently ignore unknown items (they may be from future updates)
		// To enable warnings, set RAGNADATA_DEBUG=1 environment variable
		logger.Warn("monster drops unknown item: %s", itemName)
		return -1
	}
	return dbItem.ID
}

// convertItem converts internal database.Item to public ItemInfo
func convertItem(i *database.Item) *ItemInfo {
	return &ItemInfo{
		ID:            i.ID,
		AegisName:     i.AegisName,
		Name:          i.Name,
		Type:          i.Type,
		SubType:       i.SubType,
		Buy:           i.Buy,
		Sell:          i.Sell,
		Weight:        i.Weight,
		ATK:           i.Attack,
		MATK:          i.MagicAttack,
		DEF:           i.Defense,
		Range:         i.Range,
		Slots:         i.Slots,
		Jobs:          i.Jobs,
		Classes:       i.Classes,
		Gender:        i.Gender,
		Locations:     i.Locations,
		WeaponLevel:   i.WeaponLevel,
		EquipLevelMin: i.EquipLevelMin,
		EquipLevelMax: i.EquipLevelMax,
		Refineable:    i.Refineable,
		Script:        i.Script,
		EquipScript:   i.EquipScript,
		UnequipScript: i.UnEquipScript,
	}
}

// convertToCalcInput converts public CharacterInput to calculator.CharacterInput
func convertToCalcInput(char CharacterInput) calculator.CharacterInput {
	return calculator.CharacterInput{
		BaseLevel: char.BaseLevel,
		JobLevel:  char.JobLevel,
		JobClass:  char.JobClass,
		STR:       char.STR,
		AGI:       char.AGI,
		VIT:       char.VIT,
		INT:       char.INT,
		DEX:       char.DEX,
		LUK:       char.LUK,
		MaxHP:     char.MaxHP,
		Equipment: calculator.EquipmentSet{}, // Equipment conversion TODO
	}
}

// convertMatchupResult converts calculator.MatchupResult to public MatchupResult
func convertMatchupResult(r *calculator.MatchupResult) *MatchupResult {
	return &MatchupResult{
		MonsterID:         r.MonsterID,
		MonsterName:       r.MonsterName,
		PlayerDamage:      convertDamageRange(r.PlayerDamage),
		PlayerCritDamage:  convertDamageRange(r.PlayerCritDamage),
		MonsterDamage:     convertDamageRange(r.MonsterDamage),
		PlayerHitRate:     r.PlayerHitRate,
		PlayerFleeRate:    r.PlayerFleeRate,
		PlayerCritRate:    r.PlayerCritRate,
		MonsterHitRate:    r.MonsterHitRate,
		MonsterFleeRate:   r.MonsterFleeRate,
		TimeToKill:        r.TimeToKill,
		HitsToKill:        r.HitsToKill,
		ActualHits:        r.ActualHits,
		EffectiveDamage:   r.EffectiveDamage,
		SurvivalRate:      r.SurvivalRate,
		TimeUntilDeath:    r.TimeUntilDeath,
		HitsToTakeDeath:   r.HitsToTakeDeath,
		ExpectedHitsTaken: r.ExpectedHitsTaken,
		SuccessRate:       r.SuccessRate,
	}
}

// convertDamageRange converts calculator.DamageRange to public DamageRange
func convertDamageRange(d calculator.DamageRange) DamageRange {
	return DamageRange{
		Min:     d.Min,
		Max:     d.Max,
		Average: d.Average,
	}
}

// validateCharacterInput validates character input
func validateCharacterInput(char CharacterInput) error {
	if char.BaseLevel < 1 {
		return fmt.Errorf("base level must be >= 1")
	}
	if char.JobLevel < 0 {
		return fmt.Errorf("job level must be >= 0")
	}
	if char.STR < 1 || char.AGI < 1 || char.VIT < 1 || char.INT < 1 || char.DEX < 1 || char.LUK < 1 {
		return fmt.Errorf("all stats must be >= 1")
	}
	if char.MaxHP < 1 {
		return fmt.Errorf("max HP must be >= 1")
	}
	return nil
}

// applySuitabilityCriteriaDefaults applies default values to suitability criteria (US-6.08 AC6)
func applySuitabilityCriteriaDefaults(criteria SuitabilityCriteria, charLevel int) SuitabilityCriteria {
	if criteria.MinSuccessRate == 0 {
		criteria.MinSuccessRate = 0.70
	}
	if criteria.MaxTimeToKill == 0 {
		criteria.MaxTimeToKill = 60.0
	}
	if criteria.LevelMin == 0 {
		criteria.LevelMin = charLevel - 5
		if criteria.LevelMin < 1 {
			criteria.LevelMin = 1
		}
	}
	if criteria.LevelMax == 0 {
		criteria.LevelMax = charLevel + 5
	}
	if criteria.MaxResults == 0 {
		criteria.MaxResults = 10
	}
	if criteria.SortBy == "" {
		criteria.SortBy = "efficiency"
	}
	return criteria
}

// validateSuitabilityCriteria validates suitability criteria (US-6.08 AC2, AC9)
func validateSuitabilityCriteria(criteria SuitabilityCriteria) error {
	if criteria.MinSuccessRate < 0.0 || criteria.MinSuccessRate > 1.0 {
		return fmt.Errorf("MinSuccessRate must be 0.0-1.0, got %.2f", criteria.MinSuccessRate)
	}
	if criteria.MaxTimeToKill <= 0 {
		return fmt.Errorf("MaxTimeToKill must be positive, got %.2f", criteria.MaxTimeToKill)
	}
	if criteria.MaxResults <= 0 {
		return fmt.Errorf("MaxResults must be positive, got %d", criteria.MaxResults)
	}
	if criteria.MaxResults > 50 {
		return fmt.Errorf("MaxResults too large (max 50), got %d", criteria.MaxResults)
	}

	validSortBy := map[string]bool{
		"efficiency":   true,
		"exp":          true,
		"success_rate": true,
		"time_to_kill": true,
	}
	if !validSortBy[criteria.SortBy] {
		return fmt.Errorf("invalid SortBy: %s", criteria.SortBy)
	}

	return nil
}

// preFilterMonstersForSuitability pre-filters monsters by level and boss status (US-6.08 AC5)
func (s *SDK) preFilterMonstersForSuitability(criteria SuitabilityCriteria, mode FormulaMode) []*database.Monster {
	// Get all monsters from the database
	dbMonsters, _ := s.dbMgr.SearchMonsters(database.MonsterSearchQuery{
		MinLevel: criteria.LevelMin,
		MaxLevel: criteria.LevelMax,
		Limit:    0,
	}, toInternalMode(mode))

	// Filter out boss monsters
	filtered := make([]*database.Monster, 0, len(dbMonsters))
	for _, monster := range dbMonsters {
		// Skip boss monsters (they're not good for farming)
		if monster.Class == "Boss" {
			continue
		}
		if monster.Modes != nil && monster.Modes["Mvp"] {
			continue
		}
		filtered = append(filtered, monster)
	}

	return filtered
}

// sortSuitableMonsters sorts monsters by the specified criteria (US-6.08 AC4)
func sortSuitableMonsters(monsters []SuitableMonster, sortBy string) {
	sort.Slice(monsters, func(i, j int) bool {
		// Primary sort by specified field
		switch sortBy {
		case "efficiency":
			if monsters[i].Efficiency != monsters[j].Efficiency {
				return monsters[i].Efficiency > monsters[j].Efficiency // Descending
			}
		case "exp":
			if monsters[i].Monster.BaseExp != monsters[j].Monster.BaseExp {
				return monsters[i].Monster.BaseExp > monsters[j].Monster.BaseExp // Descending
			}
		case "success_rate":
			if monsters[i].Matchup.SuccessRate != monsters[j].Matchup.SuccessRate {
				return monsters[i].Matchup.SuccessRate > monsters[j].Matchup.SuccessRate // Descending
			}
		case "time_to_kill":
			if monsters[i].Matchup.TimeToKill != monsters[j].Matchup.TimeToKill {
				return monsters[i].Matchup.TimeToKill < monsters[j].Matchup.TimeToKill // Ascending
			}
		default:
			if monsters[i].Efficiency != monsters[j].Efficiency {
				return monsters[i].Efficiency > monsters[j].Efficiency
			}
		}

		// Secondary sort: monster level ascending (easier monsters first) when primary is equal
		if monsters[i].Monster.Level != monsters[j].Monster.Level {
			return monsters[i].Monster.Level < monsters[j].Monster.Level
		}

		// Tertiary sort: ID for determinism when level is also equal
		return monsters[i].Monster.ID < monsters[j].Monster.ID
	})
}

// validateMonsterSearchQuery validates the monster search query parameters
// Returns an error if any parameter is invalid
func validateMonsterSearchQuery(query MonsterSearchQuery) error {
	// Validate level range
	if query.MinLevel < 0 {
		return fmt.Errorf("MinLevel cannot be negative")
	}
	if query.MaxLevel < 0 {
		return fmt.Errorf("MaxLevel cannot be negative")
	}
	if query.MaxLevel > 0 && query.MinLevel > query.MaxLevel {
		return fmt.Errorf("MinLevel cannot be greater than MaxLevel")
	}

	// Validate base exp range
	if query.MaxBaseExp > 0 && query.MinBaseExp > query.MaxBaseExp {
		return fmt.Errorf("MinBaseExp cannot be greater than MaxBaseExp")
	}

	// Validate pagination
	if query.Limit < 0 {
		return fmt.Errorf("Limit cannot be negative")
	}
	if query.Offset < 0 {
		return fmt.Errorf("Offset cannot be negative")
	}

	// Validate sort options
	validSortBy := map[string]bool{
		"":         true, // default/empty is valid
		"level":    true,
		"hp":       true,
		"base_exp": true,
		"job_exp":  true,
		"name":     true,
	}
	if !validSortBy[query.SortBy] {
		return fmt.Errorf("invalid SortBy: %s (must be one of: level, hp, base_exp, job_exp, name)", query.SortBy)
	}

	validSortOrder := map[string]bool{
		"":     true, // default/empty is valid
		"asc":  true,
		"desc": true,
	}
	if !validSortOrder[query.SortOrder] {
		return fmt.Errorf("invalid SortOrder: %s (must be: asc or desc)", query.SortOrder)
	}

	return nil
}

// applyMonsterSearchDefaults applies default values to the search query
func applyMonsterSearchDefaults(query MonsterSearchQuery) MonsterSearchQuery {
	// Apply default sort order if not specified
	if query.SortOrder == "" {
		query.SortOrder = "asc"
	}
	return query
}

// validateItemSearchQuery validates the item search query parameters
// Returns an error if any parameter is invalid
func validateItemSearchQuery(query ItemSearchQuery) error {
	// Validate attack range
	if query.MinAttack < 0 {
		return fmt.Errorf("MinAttack cannot be negative")
	}
	if query.MaxAttack < 0 {
		return fmt.Errorf("MaxAttack cannot be negative")
	}
	if query.MaxAttack > 0 && query.MinAttack > query.MaxAttack {
		return fmt.Errorf("MinAttack cannot be greater than MaxAttack")
	}

	// Validate defense range
	if query.MinDefense < 0 {
		return fmt.Errorf("MinDefense cannot be negative")
	}
	if query.MaxDefense < 0 {
		return fmt.Errorf("MaxDefense cannot be negative")
	}
	if query.MaxDefense > 0 && query.MinDefense > query.MaxDefense {
		return fmt.Errorf("MinDefense cannot be greater than MaxDefense")
	}

	// Validate MATK range
	if query.MinMATK < 0 {
		return fmt.Errorf("MinMATK cannot be negative")
	}
	if query.MaxMATK < 0 {
		return fmt.Errorf("MaxMATK cannot be negative")
	}
	if query.MaxMATK > 0 && query.MinMATK > query.MaxMATK {
		return fmt.Errorf("MinMATK cannot be greater than MaxMATK")
	}

	// Validate weight
	if query.MaxWeight < 0 {
		return fmt.Errorf("MaxWeight cannot be negative")
	}

	// Validate level
	if query.MaxRequiredLevel < 0 {
		return fmt.Errorf("MaxRequiredLevel cannot be negative")
	}

	// Validate slots
	if query.MinSlots < 0 {
		return fmt.Errorf("MinSlots cannot be negative")
	}

	// Validate pagination
	if query.Limit < 0 {
		return fmt.Errorf("Limit cannot be negative")
	}
	if query.Offset < 0 {
		return fmt.Errorf("Offset cannot be negative")
	}

	// Validate sort options
	validSortBy := map[string]bool{
		"":               true, // default/empty is valid
		"attack":         true,
		"defense":        true,
		"matk":           true,
		"weight":         true,
		"required_level": true,
		"name":           true,
	}
	if !validSortBy[query.SortBy] {
		return fmt.Errorf("invalid SortBy: %s (must be one of: attack, defense, matk, weight, required_level, name)", query.SortBy)
	}

	validSortOrder := map[string]bool{
		"":     true, // default/empty is valid
		"asc":  true,
		"desc": true,
	}
	if !validSortOrder[query.SortOrder] {
		return fmt.Errorf("invalid SortOrder: %s (must be: asc or desc)", query.SortOrder)
	}

	return nil
}

// applyItemSearchDefaults applies default values to the item search query
func applyItemSearchDefaults(query ItemSearchQuery) ItemSearchQuery {
	// Apply default sort by if not specified
	if query.SortBy == "" {
		query.SortBy = "name"
	}
	// Apply default sort order if not specified
	if query.SortOrder == "" {
		query.SortOrder = "asc"
	}
	return query
}

// sortMonsters sorts monsters by the specified field and order (AC5)
// Supports: "level", "hp", "base_exp", "job_exp", "name"
// Default sort order is "asc"; "desc" reverses the order
// Secondary sort by ID for deterministic ordering (AC4)
func sortMonsters(monsters []*MonsterInfo, sortBy, sortOrder string) {
	sort.Slice(monsters, func(i, j int) bool {
		var less bool

		// Primary sort by specified field
		switch sortBy {
		case "":
			// Empty sortBy: use ID-based sorting for deterministic pagination (AC-6.03.4)
			less = monsters[i].ID < monsters[j].ID
		case "level":
			if monsters[i].Level != monsters[j].Level {
				less = monsters[i].Level < monsters[j].Level
			} else {
				// Secondary sort by ID for determinism
				less = monsters[i].ID < monsters[j].ID
			}
		case "hp":
			if monsters[i].HP != monsters[j].HP {
				less = monsters[i].HP < monsters[j].HP
			} else {
				less = monsters[i].ID < monsters[j].ID
			}
		case "base_exp":
			if monsters[i].BaseExp != monsters[j].BaseExp {
				less = monsters[i].BaseExp < monsters[j].BaseExp
			} else {
				less = monsters[i].ID < monsters[j].ID
			}
		case "job_exp":
			if monsters[i].JobExp != monsters[j].JobExp {
				less = monsters[i].JobExp < monsters[j].JobExp
			} else {
				less = monsters[i].ID < monsters[j].ID
			}
		case "name":
			if monsters[i].Name != monsters[j].Name {
				less = monsters[i].Name < monsters[j].Name
			} else {
				less = monsters[i].ID < monsters[j].ID
			}
		default:
			// Default to ID sort
			less = monsters[i].ID < monsters[j].ID
		}

		// Reverse for descending order
		if sortOrder == "desc" {
			return !less
		}
		return less
	})
}

// =============================================================================
// Spawn Location Query Methods
// =============================================================================

// GetMonsterSpawnLocations retrieves all spawn locations for a given monster.
// Returns spawn information including maps, coordinates, spawn amounts, and respawn times.
// Returns empty MonsterLocationInfo if the monster has no known spawn locations.
func (s *SDK) GetMonsterSpawnLocations(monsterID int, mode FormulaMode) (*MonsterLocationInfo, error) {
	// Get monster info to validate it exists
	monster, err := s.GetMonsterByID(monsterID, mode)
	if err != nil {
		return nil, err
	}

	// Get spawn data from database manager
	internalSpawns := s.dbMgr.GetSpawnsByMonsterID(monsterID, toInternalMode(mode))

	// Convert to SDK types
	spawns := make([]SpawnInfo, len(internalSpawns))
	mapSet := make(map[string]bool)

	for i, spawn := range internalSpawns {
		spawns[i] = SpawnInfo{
			MonsterID:       spawn.MonsterID,
			MonsterName:     spawn.MonsterName,
			Map:             spawn.Map,
			X:               spawn.X,
			Y:               spawn.Y,
			Width:           spawn.Width,
			Height:          spawn.Height,
			Amount:          spawn.Amount,
			RespawnTime:     spawn.RespawnTime,
			RespawnVariance: spawn.RespawnVariance,
			SourceFile:      spawn.SourceFile,
		}
		mapSet[spawn.Map] = true
	}

	// Extract unique map names and sort them
	maps := make([]string, 0, len(mapSet))
	for mapName := range mapSet {
		maps = append(maps, mapName)
	}
	sort.Strings(maps)

	return &MonsterLocationInfo{
		MonsterID:   monsterID,
		MonsterName: monster.Name,
		Maps:        maps,
		Spawns:      spawns,
	}, nil
}

// GetMapSpawns retrieves all monster spawns on a specific map.
// Returns a summary of all monsters that spawn on the map with their counts.
// Returns empty MapSpawnSummary if the map has no known spawns.
func (s *SDK) GetMapSpawns(mapName string, mode FormulaMode) (*MapSpawnSummary, error) {
	if mapName == "" {
		return nil, NewInvalidInputError("GetMapSpawns", "mapName cannot be empty")
	}

	// Get spawn data from database manager
	internalSpawns := s.dbMgr.GetSpawnsByMap(mapName, toInternalMode(mode))

	// Aggregate by monster ID
	monsterSpawns := make(map[int]*MonsterSpawnSummary)

	for _, spawn := range internalSpawns {
		summary, exists := monsterSpawns[spawn.MonsterID]
		if !exists {
			summary = &MonsterSpawnSummary{
				MonsterID:      spawn.MonsterID,
				MonsterName:    spawn.MonsterName,
				TotalCount:     0,
				SpawnLocations: 0,
			}
			monsterSpawns[spawn.MonsterID] = summary
		}
		summary.TotalCount += spawn.Amount
		summary.SpawnLocations++
	}

	// Convert map to sorted slice
	monsters := make([]MonsterSpawnSummary, 0, len(monsterSpawns))
	for _, summary := range monsterSpawns {
		monsters = append(monsters, *summary)
	}

	// Sort by total count (descending), then by name
	sort.Slice(monsters, func(i, j int) bool {
		if monsters[i].TotalCount != monsters[j].TotalCount {
			return monsters[i].TotalCount > monsters[j].TotalCount
		}
		return monsters[i].MonsterName < monsters[j].MonsterName
	})

	return &MapSpawnSummary{
		Map:      mapName,
		Monsters: monsters,
	}, nil
}

// =============================================================================
// Helper Methods
// =============================================================================

// paginateMonsters applies offset and limit to monsters slice
func paginateMonsters(monsters []*MonsterInfo, offset, limit int) []*MonsterInfo {
	if offset >= len(monsters) {
		return []*MonsterInfo{}
	}
	end := len(monsters)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	return monsters[offset:end]
}

// sortItems sorts items by the specified field and order (AC5)
// Supports: "attack", "defense", "matk", "weight", "required_level", "name"
// Default sort order is "asc"; "desc" reverses the order
// Secondary sort by ID for deterministic ordering (AC4)
func sortItems(items []*ItemInfo, sortBy, sortOrder string) {
	sort.Slice(items, func(i, j int) bool {
		var less bool

		// Primary sort by specified field
		switch sortBy {
		case "attack":
			if items[i].ATK != items[j].ATK {
				less = items[i].ATK < items[j].ATK
			} else {
				// Secondary sort by ID for determinism
				less = items[i].ID < items[j].ID
			}
		case "defense":
			if items[i].DEF != items[j].DEF {
				less = items[i].DEF < items[j].DEF
			} else {
				less = items[i].ID < items[j].ID
			}
		case "matk":
			if items[i].MATK != items[j].MATK {
				less = items[i].MATK < items[j].MATK
			} else {
				less = items[i].ID < items[j].ID
			}
		case "weight":
			if items[i].Weight != items[j].Weight {
				less = items[i].Weight < items[j].Weight
			} else {
				less = items[i].ID < items[j].ID
			}
		case "required_level":
			if items[i].EquipLevelMin != items[j].EquipLevelMin {
				less = items[i].EquipLevelMin < items[j].EquipLevelMin
			} else {
				less = items[i].ID < items[j].ID
			}
		case "name":
			if items[i].Name != items[j].Name {
				less = items[i].Name < items[j].Name
			} else {
				less = items[i].ID < items[j].ID
			}
		default:
			// Default to name sort for deterministic ordering
			if items[i].Name != items[j].Name {
				less = items[i].Name < items[j].Name
			} else {
				less = items[i].ID < items[j].ID
			}
		}

		// Reverse for descending order
		if sortOrder == "desc" {
			return !less
		}
		return less
	})
}

// paginateItems applies offset and limit to items slice
func paginateItems(items []*ItemInfo, offset, limit int) []*ItemInfo {
	if offset >= len(items) {
		return []*ItemInfo{}
	}
	end := len(items)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	return items[offset:end]
}
