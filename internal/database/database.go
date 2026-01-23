package database

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

// Database holds all game data with fast O(1) lookup indices.
// After initialization, the database is read-only and thread-safe.
type Database struct {
	// Raw monster data array (from US-1.1)
	monsters []Monster

	// O(1) lookup indices for monsters (US-1.2)
	monstersByID        map[int]*Monster    // By monster ID
	monstersByAegisName map[string]*Monster // By AegisName (case-sensitive)
	monstersByName      map[string]*Monster // By name (case-insensitive, normalized to lowercase)

	// Raw item data array (from US-1.3)
	items []Item

	// O(1) lookup indices for items (US-1.4)
	itemsByID        map[int]*Item    // By item ID
	itemsByAegisName map[string]*Item // By AegisName (case-sensitive)
	itemsByName      map[string]*Item // By name (case-insensitive, normalized to lowercase)

	// Drop index (item name -> monsters that drop it)
	dropIndex map[string][]MonsterDropSource

	// Modifier tables (US-1.6)
	elementTable *ElementTable
	sizeTable    *SizeTable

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
	if err := db.buildMonsterIndices(); err != nil {
		return fmt.Errorf("failed to build monster indices: %w", err)
	}

	// Load items
	items, err := LoadItems(dbPath, db.mode)
	if err != nil {
		return fmt.Errorf("failed to load items: %w", err)
	}
	db.items = items

	// Build item indices
	if err := db.buildItemIndices(); err != nil {
		return fmt.Errorf("failed to build item indices: %w", err)
	}

	// Build drop index (US-1.5)
	if err := db.buildDropTables(); err != nil {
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
// It tries in order: numeric ID, AegisName, then Name (case-insensitive).
// Returns error if not found.
func (db *Database) GetMonster(identifier string) (*Monster, error) {
	// Try to parse as ID
	var id int
	if _, err := fmt.Sscanf(identifier, "%d", &id); err == nil {
		if monster, ok := db.GetMonsterByID(id); ok {
			return monster, nil
		}
	}

	// Try AegisName (case-sensitive)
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
	Name      string
	Type      string
	SubType   string
	MinAttack int
	MaxAttack int
	Jobs      []string
	Limit     int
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

		// Passed all filters
		results = append(results, item)

		// Check limit
		if query.Limit > 0 && len(results) >= query.Limit {
			break
		}
	}

	return results, nil
}
