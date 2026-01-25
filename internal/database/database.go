package database

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lenaxia/ragnaDataSDK/internal/logger"
	"github.com/lenaxia/ragnaDataSDK/internal/types"
)

// Database holds all game data with fast O(1) lookup indices.
// After initialization, the database is read-only and thread-safe.
type Database struct {
	// Raw monster data array (from US-1.1)
	monsters []Monster

	// O(1) lookup indices for monsters (US-1.2)
	monstersByID        map[int]*Monster    // By monster ID
	monstersByAegisName map[string]*Monster // By AegisName (case-insensitive, normalized to lowercase)
	monstersByName      map[string]*Monster // By name (case-insensitive, normalized to lowercase)

	// Raw item data array (from US-1.3)
	items []Item

	// O(1) lookup indices for items (US-1.4)
	itemsByID        map[int]*Item    // By item ID
	itemsByAegisName map[string]*Item // By AegisName (case-sensitive)
	itemsByName      map[string]*Item // By name (case-insensitive, normalized to lowercase)

	// Drop index (item name -> monsters that drop it)
	dropIndex map[string][]MonsterDropSource

	// Spawn data (mode-specific)
	spawns []SpawnInfo
	// Spawn indices for fast lookup
	spawnsByMonsterID map[int][]SpawnInfo    // Monster ID -> spawn locations
	spawnsByMap       map[string][]SpawnInfo // Map name -> all spawns on map

	// Modifier tables (US-1.6)
	elementTable *ElementTable
	sizeTable    *SizeTable

	// NPC loader (mode-independent, shared across both RE/Pre-RE)
	// npcLoader *NPCLoader // Currently unused

	// Thread safety for concurrent access
	mu sync.RWMutex

	// Database mode
	mode string // "re" or "pre-re"
}

// NewDatabase creates a new database instance for the specified mode.
func NewDatabase(mode string) *Database {
	return &Database{
		mode:                mode,
		monsters:            make([]Monster, 0),
		monstersByID:        make(map[int]*Monster),
		monstersByAegisName: make(map[string]*Monster),
		monstersByName:      make(map[string]*Monster),
		items:               make([]Item, 0),
		itemsByID:           make(map[int]*Item),
		itemsByAegisName:    make(map[string]*Item),
		itemsByName:         make(map[string]*Item),
		dropIndex:           make(map[string][]MonsterDropSource),
		spawns:              make([]SpawnInfo, 0),
		spawnsByMonsterID:   make(map[int][]SpawnInfo),
		spawnsByMap:         make(map[string][]SpawnInfo),
	}
}

// Load loads all game data from the specified database path.
// This includes monsters, items, and modifier tables.
// The dbPath should point to the directory containing re/ and pre-re/ subdirectories.
func (db *Database) Load(dbPath string) error {
	// Load monsters
	monstersPath := filepath.Join(dbPath, db.mode, "mob_db.yml")
	monsters, err := LoadMonsters(monstersPath)
	if err != nil {
		return fmt.Errorf("failed to load monsters: %w", err)
	}
	db.monsters = monsters

	// Build monster indices
	err = db.buildMonsterIndices()
	if err != nil {
		return fmt.Errorf("failed to build monster indices: %w", err)
	}

	// Load items
	items, err := LoadItems(dbPath, db.mode)
	if err != nil {
		return fmt.Errorf("failed to load items: %w", err)
	}
	db.items = items

	// Build item indices
	err = db.buildItemIndices()
	if err != nil {
		return fmt.Errorf("failed to build item indices: %w", err)
	}

	// Build drop index (US-1.5)
	err = db.buildDropTables()
	if err != nil {
		return fmt.Errorf("failed to build drop tables: %w", err)
	}

	// Load element table (US-1.6)
	elementTablePath := filepath.Join(dbPath, db.mode, "attr_fix.yml")
	elementTable, err := LoadElementTable(elementTablePath)
	if err != nil {
		return fmt.Errorf("failed to load element table: %w", err)
	}
	db.elementTable = elementTable

	// Load size table (US-1.6)
	sizeTablePath := filepath.Join(dbPath, db.mode, "size_fix.yml")
	sizeTable, err := LoadSizeTable(sizeTablePath)
	if err != nil {
		return fmt.Errorf("failed to load size table: %w", err)
	}
	db.sizeTable = sizeTable

	// Load spawn data (optional - log warning but don't fail if npc directory missing)
	npcPath := filepath.Join(dbPath, "..", "npc")
	spawns, err := LoadSpawnData(npcPath, db.mode)
	if err != nil {
		logger.Warn("failed to load spawn data: %v (this is optional)", err)
	} else {
		db.spawns = spawns
		// Build spawn indices
		if err := db.buildSpawnIndices(); err != nil {
			logger.Warn("failed to build spawn indices: %v", err)
		}
	}

	return nil
}

// GetElementModifier returns the damage modifier for an element matchup.
// Returns 1.0 (neutral) if element or level is invalid.
func (db *Database) GetElementModifier(attackElement, defenseElement string, defenseLevel int) float64 {
	if db.elementTable == nil {
		return 1.0
	}
	return db.elementTable.GetModifier(attackElement, defenseElement, defenseLevel)
}

// GetSizeModifier returns the damage modifier for a weapon type vs monster size.
// Returns 1.0 (neutral) if weapon type or size is invalid/not found.
func (db *Database) GetSizeModifier(weaponType, targetSize string) float64 {
	if db.sizeTable == nil {
		return 1.0
	}
	return db.sizeTable.GetModifier(weaponType, targetSize)
}

// LoadDatabase is a convenience function to create and load a database in one step.
func LoadDatabase(dbPath, mode string) (*Database, error) {
	db := NewDatabase(mode)
	if err := db.Load(dbPath); err != nil {
		return nil, err
	}
	return db, nil
}

// GetMonster retrieves a monster by identifier (ID, AegisName, or Name).
// It tries in order: numeric ID, AegisName (case-insensitive), then Name (case-insensitive).
// Returns error if not found.
func (db *Database) GetMonster(identifier string) (*Monster, error) {
	// Try to parse as ID
	var id int
	if _, err := fmt.Sscanf(identifier, "%d", &id); err == nil {
		if monster, ok := db.GetMonsterByID(id); ok {
			return monster, nil
		}
	}

	// Try AegisName (case-insensitive)
	if monster, ok := db.GetMonsterByAegisName(identifier); ok {
		return monster, nil
	}

	// Try Name (case-insensitive)
	if monster, ok := db.GetMonsterByName(identifier); ok {
		return monster, nil
	}

	return nil, fmt.Errorf("monster not found: %s", identifier)
}

// GetItem retrieves an item by identifier (ID, AegisName, or Name).
// It tries in order: numeric ID, AegisName, then Name (case-insensitive).
// Returns error if not found.
func (db *Database) GetItem(identifier string) (*Item, error) {
	// Try to parse as ID
	var id int
	if _, err := fmt.Sscanf(identifier, "%d", &id); err == nil {
		if item, ok := db.GetItemByID(id); ok {
			return item, nil
		}
	}

	// Try AegisName (case-sensitive)
	if item, ok := db.GetItemByAegisName(identifier); ok {
		return item, nil
	}

	// Try Name (case-insensitive)
	if item, ok := db.GetItemByName(identifier); ok {
		return item, nil
	}

	return nil, fmt.Errorf("item not found: %s", identifier)
}

// MonsterSearchQuery represents search criteria for monsters
type MonsterSearchQuery struct {
	Name       string
	MinLevel   int
	MaxLevel   int
	Elements   []string
	Races      []string
	Sizes      []string
	MinBaseExp int
	MaxBaseExp int
	Map        string
	Limit      int
}

// SearchMonsters searches for monsters matching the query criteria.
// Returns empty slice if no matches found.
func (db *Database) SearchMonsters(query MonsterSearchQuery) ([]*Monster, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var results []*Monster

	for i := range db.monsters {
		monster := &db.monsters[i]

		// Filter by name (case-insensitive partial match)
		if query.Name != "" {
			if !strings.Contains(strings.ToLower(monster.Name), strings.ToLower(query.Name)) {
				continue
			}
		}

		// Filter by level range
		if query.MinLevel > 0 && monster.Level < query.MinLevel {
			continue
		}
		if query.MaxLevel > 0 && monster.Level > query.MaxLevel {
			continue
		}

		// Filter by elements
		if len(query.Elements) > 0 {
			found := false
			for _, elem := range query.Elements {
				if strings.EqualFold(monster.Element, elem) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Filter by races
		if len(query.Races) > 0 {
			found := false
			for _, race := range query.Races {
				if strings.EqualFold(monster.Race, race) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Filter by sizes
		if len(query.Sizes) > 0 {
			found := false
			for _, size := range query.Sizes {
				if strings.EqualFold(monster.Size, size) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Filter by base exp range
		if query.MinBaseExp > 0 && monster.BaseExp < query.MinBaseExp {
			continue
		}
		if query.MaxBaseExp > 0 && monster.BaseExp > query.MaxBaseExp {
			continue
		}

		// Passed all filters
		results = append(results, monster)

		// Check limit
		if query.Limit > 0 && len(results) >= query.Limit {
			break
		}
	}

	return results, nil
}

// ItemSearchQuery represents search criteria for items
type ItemSearchQuery struct {
	// Name filtering
	Name string // Partial name match (case-insensitive)

	// Type filtering
	Type    string
	SubType string

	// Stat filtering
	MinAttack  int
	MaxAttack  int
	MinDefense int
	MaxDefense int
	MinMATK    int
	MaxMATK    int
	MaxWeight  int

	// Level filtering
	MaxRequiredLevel int // EquipLevelMin must be <= this value

	// Job filtering
	Jobs []string // Must match at least one job

	// Property filtering
	MinSlots         int
	MustBeRefineable bool
	MustBeTradeable  bool

	// Pagination
	Limit int
}

// SearchItems searches for items matching the query criteria.
// Returns empty slice if no matches found.
func (db *Database) SearchItems(query ItemSearchQuery) ([]*Item, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var results []*Item

	for i := range db.items {
		item := &db.items[i]

		// Filter by name (case-insensitive partial match)
		if query.Name != "" {
			if !strings.Contains(strings.ToLower(item.Name), strings.ToLower(query.Name)) {
				continue
			}
		}

		// Filter by type
		if query.Type != "" && !strings.EqualFold(item.Type, query.Type) {
			continue
		}

		// Filter by subtype
		if query.SubType != "" && !strings.EqualFold(item.SubType, query.SubType) {
			continue
		}

		// Filter by attack range
		if query.MinAttack > 0 && item.Attack < query.MinAttack {
			continue
		}
		if query.MaxAttack > 0 && item.Attack > query.MaxAttack {
			continue
		}

		// Filter by defense range
		if query.MinDefense > 0 && item.Defense < query.MinDefense {
			continue
		}
		if query.MaxDefense > 0 && item.Defense > query.MaxDefense {
			continue
		}

		// Filter by MATK range
		if query.MinMATK > 0 && item.MagicAttack < query.MinMATK {
			continue
		}
		if query.MaxMATK > 0 && item.MagicAttack > query.MaxMATK {
			continue
		}

		// Filter by weight
		if query.MaxWeight > 0 && item.Weight > query.MaxWeight {
			continue
		}

		// Filter by required level
		if query.MaxRequiredLevel > 0 && item.EquipLevelMin > query.MaxRequiredLevel {
			continue
		}

		// Filter by jobs
		if len(query.Jobs) > 0 && item.Jobs != nil {
			found := false
			for _, job := range query.Jobs {
				if item.Jobs[job] {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Filter by slots
		if query.MinSlots > 0 && item.Slots < query.MinSlots {
			continue
		}

		// Filter by refineable
		if query.MustBeRefineable && !item.Refineable {
			continue
		}

		// Filter by tradeable (NoTrade=false means tradeable)
		if query.MustBeTradeable && item.Trade.NoTrade {
			continue
		}

		// Passed all filters
		results = append(results, item)

		// Check limit
		if query.Limit > 0 && len(results) >= query.Limit {
			break
		}
	}

	return results, nil
}

// =============================================================================
// DatabaseManager: Dual-Mode Database Support
// =============================================================================

// DatabaseManager holds both Renewal (RE) and Pre-Renewal (Pre-RE) databases,
// allowing runtime selection via FormulaMode parameter.
// This provides seamless switching between game modes without recreating database instances.
type DatabaseManager struct {
	databases map[types.FormulaMode]*Database
	npcLoader *NPCLoader // Shared across both modes (NPCs are mode-independent)
	mu        sync.RWMutex
}

// NewDatabaseManager creates a new DatabaseManager and loads both RE and Pre-RE databases.
// This allows runtime selection of database mode via FormulaMode parameter.
// Returns error if either database fails to load.
func NewDatabaseManager(dbPath string) (*DatabaseManager, error) {
	// Load Renewal database
	reDB := NewDatabase("re")
	if err := reDB.Load(dbPath); err != nil {
		return nil, fmt.Errorf("failed to load renewal database: %w", err)
	}

	// Load Pre-Renewal database
	preReDB := NewDatabase("pre-re")
	if err := preReDB.Load(dbPath); err != nil {
		return nil, fmt.Errorf("failed to load pre-renewal database: %w", err)
	}

	// Load NPCs (mode-independent, from npc/ directory)
	npcLoader := NewNPCLoader(dbPath)
	if err := npcLoader.LoadNPCs(); err != nil {
		// Log warning but don't fail - NPCs are optional
		logger.Warn("failed to load NPCs: %v", err)
	}

	return &DatabaseManager{
		databases: map[types.FormulaMode]*Database{
			types.FormulaModeRenewal: reDB,
			types.FormulaModeClassic: preReDB,
		},
		npcLoader: npcLoader,
	}, nil
}

// NewDatabaseManagerSingleMode creates a DatabaseManager with only one mode loaded.
// This is useful for environments where only RE or Pre-RE data is available.
// The mode parameter should be "re" or "pre-re".
func NewDatabaseManagerSingleMode(dbPath, mode string) (*DatabaseManager, error) {
	db := NewDatabase(mode)
	if err := db.Load(dbPath); err != nil {
		return nil, fmt.Errorf("failed to load database: %w", err)
	}

	// Map the database mode string to FormulaMode
	var formulaMode types.FormulaMode
	if mode == "re" {
		formulaMode = types.FormulaModeRenewal
	} else {
		formulaMode = types.FormulaModeClassic
	}

	return &DatabaseManager{
		databases: map[types.FormulaMode]*Database{
			formulaMode: db,
		},
	}, nil
}

// getDatabase returns the database for the given mode (internal helper)
func (dm *DatabaseManager) getDatabase(mode types.FormulaMode) (*Database, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	db, ok := dm.databases[mode]
	if !ok {
		return nil, fmt.Errorf("unsupported formula mode: %s", mode)
	}
	return db, nil
}

// GetMonster retrieves a monster by identifier for the specified mode.
// It tries in order: numeric ID, AegisName, then Name (case-insensitive).
func (dm *DatabaseManager) GetMonster(identifier string, mode types.FormulaMode) (*Monster, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	return db.GetMonster(identifier)
}

// GetMonsterByID retrieves a monster by ID for the specified mode.
func (dm *DatabaseManager) GetMonsterByID(id int, mode types.FormulaMode) (*Monster, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	monster, ok := db.GetMonsterByID(id)
	if !ok {
		return nil, fmt.Errorf("monster not found: ID %d", id)
	}
	return monster, nil
}

// GetMonsterByName retrieves a monster by name (case-sensitive) for the specified mode.
func (dm *DatabaseManager) GetMonsterByName(name string, mode types.FormulaMode) (*Monster, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	monster, ok := db.GetMonsterByName(name)
	if !ok {
		return nil, fmt.Errorf("monster not found: name %s", name)
	}
	return monster, nil
}

// GetMonsterByAegisName retrieves a monster by Aegis name (case-sensitive) for the specified mode.
func (dm *DatabaseManager) GetMonsterByAegisName(aegis string, mode types.FormulaMode) (*Monster, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	monster, ok := db.GetMonsterByAegisName(aegis)
	if !ok {
		return nil, fmt.Errorf("monster not found: Aegis name %s", aegis)
	}
	return monster, nil
}

// GetItem retrieves an item by identifier for the specified mode.
// It tries in order: numeric ID, AegisName, then Name (case-insensitive).
func (dm *DatabaseManager) GetItem(identifier string, mode types.FormulaMode) (*Item, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	return db.GetItem(identifier)
}

// SearchMonsters searches for monsters matching the query criteria in the specified mode.
func (dm *DatabaseManager) SearchMonsters(query MonsterSearchQuery, mode types.FormulaMode) ([]*Monster, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	return db.SearchMonsters(query)
}

// SearchItems searches for items matching the query criteria in the specified mode.
func (dm *DatabaseManager) SearchItems(query ItemSearchQuery, mode types.FormulaMode) ([]*Item, error) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, err
	}
	return db.SearchItems(query)
}

// =============================================================================
// NPC Operations
// =============================================================================

// GetNPCByUniqueName retrieves an NPC by its unique name (map_x_y format).
func (dm *DatabaseManager) GetNPCByUniqueName(uniqueName string) (*NPCInfo, error) {
	if dm.npcLoader == nil {
		return nil, fmt.Errorf("NPC data not loaded")
	}
	return dm.npcLoader.GetNPCByUniqueName(uniqueName)
}

// GetNPCsByName retrieves all NPCs with the given name (case-insensitive).
func (dm *DatabaseManager) GetNPCsByName(name string) ([]*NPCInfo, error) {
	if dm.npcLoader == nil {
		return nil, fmt.Errorf("NPC data not loaded")
	}
	return dm.npcLoader.GetNPCsByName(name)
}

// GetNPCsByMap retrieves all NPCs on the given map (case-insensitive).
func (dm *DatabaseManager) GetNPCsByMap(mapName string) ([]*NPCInfo, error) {
	if dm.npcLoader == nil {
		return nil, fmt.Errorf("NPC data not loaded")
	}
	return dm.npcLoader.GetNPCsByMap(mapName)
}

// GetNPCsByCategory retrieves all NPCs in the given category.
func (dm *DatabaseManager) GetNPCsByCategory(category string) []*NPCInfo {
	if dm.npcLoader == nil {
		return nil
	}
	return dm.npcLoader.GetNPCsByCategory(category)
}

// GetAllNPCs returns all loaded NPCs.
func (dm *DatabaseManager) GetAllNPCs() []*NPCInfo {
	if dm.npcLoader == nil {
		return nil
	}
	return dm.npcLoader.GetAllNPCs()
}

// GetNPCCount returns the total number of loaded NPCs.
func (dm *DatabaseManager) GetNPCCount() int {
	if dm.npcLoader == nil {
		return 0
	}
	return dm.npcLoader.GetNPCCount()
}

// GetElementModifier returns the damage modifier for an element matchup in the specified mode.
func (dm *DatabaseManager) GetElementModifier(attackElement, defenseElement string, defenseLevel int, mode types.FormulaMode) float64 {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return 1.0
	}
	return db.GetElementModifier(attackElement, defenseElement, defenseLevel)
}

// GetSizeModifier returns the damage modifier for a weapon type vs monster size in the specified mode.
func (dm *DatabaseManager) GetSizeModifier(weaponType, targetSize string, mode types.FormulaMode) float64 {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return 1.0
	}
	return db.GetSizeModifier(weaponType, targetSize)
}

// GetMonstersDropping returns all monsters that drop a specific item in the specified mode.
func (dm *DatabaseManager) GetMonstersDropping(itemName string, mode types.FormulaMode) ([]MonsterDropSource, bool) {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return nil, false
	}
	return db.GetMonstersDropping(itemName)
}

// GetMonsterCount returns the number of monsters in the specified mode's database.
func (dm *DatabaseManager) GetMonsterCount(mode types.FormulaMode) int {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return 0
	}
	return db.GetMonsterCount()
}

// GetItemCount returns the number of items in the specified mode's database.
func (dm *DatabaseManager) GetItemCount(mode types.FormulaMode) int {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return 0
	}
	return db.GetItemCount()
}

// GetSpawnsByMonsterID returns all spawn locations for a given monster ID in the specified mode.
func (dm *DatabaseManager) GetSpawnsByMonsterID(monsterID int, mode types.FormulaMode) []SpawnInfo {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return []SpawnInfo{}
	}
	return db.GetSpawnsByMonsterID(monsterID)
}

// GetSpawnsByMap returns all monster spawns on a given map in the specified mode.
func (dm *DatabaseManager) GetSpawnsByMap(mapName string, mode types.FormulaMode) []SpawnInfo {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return []SpawnInfo{}
	}
	return db.GetSpawnsByMap(mapName)
}

// GetAllSpawns returns all spawn entries in the specified mode.
func (dm *DatabaseManager) GetAllSpawns(mode types.FormulaMode) []SpawnInfo {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return []SpawnInfo{}
	}
	return db.GetAllSpawns()
}

// GetSpawnCount returns the number of spawn entries in the specified mode's database.
func (dm *DatabaseManager) GetSpawnCount(mode types.FormulaMode) int {
	db, err := dm.getDatabase(mode)
	if err != nil {
		return 0
	}
	return db.GetSpawnCount()
}
