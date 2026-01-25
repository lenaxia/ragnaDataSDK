package database

import (
	"fmt"
	"strings"
)

// buildMonsterIndices creates lookup maps for fast O(1) queries.
// This function should be called after loading monsters from YAML.
// It builds three indices: by ID, by AegisName (case-sensitive), and by Name (case-insensitive).
//
// Returns an error if:
//   - Duplicate monster IDs are found (data corruption)
//   - Duplicate AegisNames are found (data corruption)
//
// Note: Duplicate names are allowed (e.g., event versions of monsters).
func (db *Database) buildMonsterIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices (in case of reload)
	db.monstersByID = make(map[int]*Monster)
	db.monstersByAegisName = make(map[string]*Monster)
	db.monstersByName = make(map[string]*Monster)

	// Build all indices in single pass O(n)
	for i := range db.monsters {
		monster := &db.monsters[i]

		// Index by ID (primary key - must be unique)
		if existing, exists := db.monstersByID[monster.ID]; exists {
			return NewDuplicateIDError("Monster", monster.ID, existing.Name, monster.Name)
		}
		db.monstersByID[monster.ID] = monster

		// Index by AegisName (case-sensitive)
		if existing, exists := db.monstersByAegisName[monster.AegisName]; exists {
			return &DatabaseError{
				Op:     "BuildIndices",
				Entity: fmt.Sprintf("Monster AegisName '%s'", monster.AegisName),
				Message: fmt.Sprintf("duplicate AegisName: '%s' (ID:%d) and '%s' (ID:%d)",
					existing.Name, existing.ID, monster.Name, monster.ID),
			}
		}
		db.monstersByAegisName[monster.AegisName] = monster

		// Index by Name (case-insensitive)
		normalizedName := strings.ToLower(monster.Name)
		if _, exists := db.monstersByName[normalizedName]; exists {
			// WARNING: Some monster names ARE duplicated in rAthena
			// Example: "Poring" normal vs "Poring" event version
			// We keep the first one encountered and skip duplicates
			// This is acceptable because IDs are unique
			continue
		}
		db.monstersByName[normalizedName] = monster
	}

	return nil
}

// GetMonsterByID returns a monster by ID (O(1) lookup).
// Returns (monster, true) if found, (nil, false) if not found.
func (db *Database) GetMonsterByID(id int) (*Monster, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	monster, exists := db.monstersByID[id]
	return monster, exists
}

// GetMonsterByAegisName returns a monster by AegisName (O(1) case-sensitive lookup).
// AegisName is case-sensitive: "PORING" works, "poring" doesn't.
// Returns (monster, true) if found, (nil, false) if not found.
func (db *Database) GetMonsterByAegisName(aegisName string) (*Monster, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	monster, exists := db.monstersByAegisName[aegisName]
	return monster, exists
}

// GetMonsterByName returns a monster by name (O(1) case-insensitive lookup).
// "Poring", "poring", "PORING" all find the same monster.
// Returns (monster, true) if found, (nil, false) if not found.
func (db *Database) GetMonsterByName(name string) (*Monster, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	normalizedName := strings.ToLower(name)
	monster, exists := db.monstersByName[normalizedName]
	return monster, exists
}

// GetMonsterCount returns the number of loaded monsters.
func (db *Database) GetMonsterCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.monsters)
}

// GetAllMonsters returns all monsters as a slice.
// Returns a copy of the slice to prevent external modification.
func (db *Database) GetAllMonsters() []Monster {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Return copy to maintain encapsulation
	result := make([]Monster, len(db.monsters))
	copy(result, db.monsters)
	return result
}

// buildItemIndices creates lookup maps for fast O(1) item queries.
// This function should be called after loading items from YAML.
// It builds three indices: by ID, by AegisName (case-sensitive), and by Name (case-insensitive).
//
// Returns an error if:
//   - Duplicate item IDs are found (data corruption)
//   - Duplicate AegisNames are found (data corruption)
//
// Note: Duplicate names are allowed (e.g., quest versions of items).
func (db *Database) buildItemIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices (in case of reload)
	db.itemsByID = make(map[int]*Item)
	db.itemsByAegisName = make(map[string]*Item)
	db.itemsByName = make(map[string]*Item)

	// Build all indices in single pass O(n)
	for i := range db.items {
		item := &db.items[i]

		// Index by ID (primary key - must be unique)
		if existing, exists := db.itemsByID[item.ID]; exists {
			return NewDuplicateIDError("Item", item.ID, existing.Name, item.Name)
		}
		db.itemsByID[item.ID] = item

		// Index by AegisName (must be unique, case-sensitive)
		if existing, exists := db.itemsByAegisName[item.AegisName]; exists {
			return &DatabaseError{
				Op:     "BuildIndices",
				Entity: fmt.Sprintf("Item AegisName '%s'", item.AegisName),
				Message: fmt.Sprintf("duplicate AegisName: '%s' (ID:%d) and '%s' (ID:%d)",
					existing.Name, existing.ID, item.Name, item.ID),
			}
		}
		db.itemsByAegisName[item.AegisName] = item

		// Index by Name (case-insensitive, duplicates allowed)
		normalizedName := strings.ToLower(item.Name)
		if _, exists := db.itemsByName[normalizedName]; exists {
			// WARNING: Some item names ARE duplicated in rAthena
			// Example: "Apple" (normal) vs "Apple" (quest version with different IDs)
			// We keep the first one encountered and skip duplicates
			// This is acceptable because IDs are unique
			continue
		}
		db.itemsByName[normalizedName] = item
	}

	return nil
}

// GetItemByID returns an item by ID (O(1) lookup).
// Returns (item, true) if found, (nil, false) if not found.
func (db *Database) GetItemByID(id int) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	item, exists := db.itemsByID[id]
	return item, exists
}

// GetItemByAegisName returns an item by AegisName (O(1) lookup).
// AegisName is case-sensitive: "Knife" works, "knife" doesn't.
// Returns (item, true) if found, (nil, false) if not found.
func (db *Database) GetItemByAegisName(aegisName string) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	item, exists := db.itemsByAegisName[aegisName]
	return item, exists
}

// GetItemByName returns an item by name (O(1) case-insensitive lookup).
// "Knife", "knife", "KNIFE" all find the same item.
// Returns (item, true) if found, (nil, false) if not found.
func (db *Database) GetItemByName(name string) (*Item, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	normalizedName := strings.ToLower(name)
	item, exists := db.itemsByName[normalizedName]
	return item, exists
}

// GetItemCount returns the number of loaded items.
func (db *Database) GetItemCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.items)
}

// GetAllItems returns all items as a slice.
// Returns a copy of the slice to prevent external modification.
func (db *Database) GetAllItems() []Item {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Return copy to maintain encapsulation
	result := make([]Item, len(db.items))
	copy(result, db.items)
	return result
}

// buildSpawnIndices creates lookup maps for fast O(1) spawn queries.
// This function should be called after loading spawn data from NPC files.
// It builds two indices: by monster ID and by map name.
func (db *Database) buildSpawnIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices (in case of reload)
	db.spawnsByMonsterID = make(map[int][]SpawnInfo)
	db.spawnsByMap = make(map[string][]SpawnInfo)

	// Build indices in single pass O(n)
	for _, spawn := range db.spawns {
		// Index by monster ID
		db.spawnsByMonsterID[spawn.MonsterID] = append(db.spawnsByMonsterID[spawn.MonsterID], spawn)

		// Index by map name
		db.spawnsByMap[spawn.Map] = append(db.spawnsByMap[spawn.Map], spawn)
	}

	return nil
}

// GetSpawnsByMonsterID returns all spawn locations for a given monster ID.
// Returns empty slice if monster has no spawn locations.
func (db *Database) GetSpawnsByMonsterID(monsterID int) []SpawnInfo {
	db.mu.RLock()
	defer db.mu.RUnlock()

	spawns, exists := db.spawnsByMonsterID[monsterID]
	if !exists {
		return []SpawnInfo{}
	}

	// Return copy to prevent external modification
	result := make([]SpawnInfo, len(spawns))
	copy(result, spawns)
	return result
}

// GetSpawnsByMap returns all monster spawns on a given map.
// Returns empty slice if map has no spawns.
func (db *Database) GetSpawnsByMap(mapName string) []SpawnInfo {
	db.mu.RLock()
	defer db.mu.RUnlock()

	spawns, exists := db.spawnsByMap[mapName]
	if !exists {
		return []SpawnInfo{}
	}

	// Return copy to prevent external modification
	result := make([]SpawnInfo, len(spawns))
	copy(result, spawns)
	return result
}

// GetAllSpawns returns all spawn entries.
// Returns a copy of the slice to prevent external modification.
func (db *Database) GetAllSpawns() []SpawnInfo {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Return copy to maintain encapsulation
	result := make([]SpawnInfo, len(db.spawns))
	copy(result, db.spawns)
	return result
}

// GetSpawnCount returns the number of loaded spawn entries.
func (db *Database) GetSpawnCount() int {
	db.mu.RLock()
	defer db.mu.RUnlock()

	return len(db.spawns)
}
