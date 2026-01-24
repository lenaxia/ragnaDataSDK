package database

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lenaxia/goKoreCalcSDK/internal/logger"
)

// buildDropTables generates reverse index: item name → monsters that drop it.
// Must be called AFTER monsters and items are loaded and indexed.
// This function builds a map from item names (case-insensitive) to lists of monsters that drop them.
//
// The function:
//   - Iterates through all monsters and their drop lists
//   - Resolves item names to Item objects using case-insensitive lookup
//   - Converts drop rates from rAthena format (0-10000) to decimal (0.0-1.0)
//   - Handles both regular drops and MVP drops
//   - Sorts each item's drop list by rate (highest first)
//   - Skips invalid items (logs warning instead of failing)
//
// Returns an error only if there's a critical failure. Invalid item names are
// logged but don't prevent the drop table from being built.
func (db *Database) buildDropTables() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing drop table
	db.dropIndex = make(map[string][]MonsterDropSource)

	// Track items that don't exist (for warning)
	missingItems := make(map[string]bool)

	// Iterate through all monsters
	for i := range db.monsters {
		monster := &db.monsters[i]

		// Process regular drops
		for _, drop := range monster.Drops {
			if err := db.addDropToTable(monster, drop, false, &missingItems); err != nil {
				// Log but don't fail - invalid drops shouldn't break database
				logger.Warn("%v", err)
			}
		}

		// Process MVP drops (if present)
		for _, drop := range monster.MvpDrops {
			if err := db.addDropToTable(monster, drop, true, &missingItems); err != nil {
				logger.Warn("%v", err)
			}
		}
	}

	// Sort each drop list by rate (highest first)
	for itemName := range db.dropIndex {
		sort.Slice(db.dropIndex[itemName], func(i, j int) bool {
			return db.dropIndex[itemName][i].DropRate > db.dropIndex[itemName][j].DropRate
		})
	}

	// Report statistics (only in debug mode)
	logger.Info("Built drop table: %d items have drops from monsters", len(db.dropIndex))
	if len(missingItems) > 0 {
		logger.Warn("%d item names in drops couldn't be resolved", len(missingItems))
	}

	return nil
}

// addDropToTable adds a single drop entry to the drop table.
// This is a helper function called by buildDropTables.
//
// Parameters:
//   - monster: pointer to the monster that drops the item
//   - drop: the drop entry with item name, rate, etc.
//   - isMVP: whether this is an MVP drop (vs regular drop)
//   - missingItems: map to track items that couldn't be resolved
//
// Returns an error if the item name can't be resolved to an actual item.
func (db *Database) addDropToTable(monster *Monster, drop Drop, isMVP bool, missingItems *map[string]bool) error {
	// Resolve item name to Item object
	// Note: GetItemByName does case-insensitive lookup and requires RLock,
	// but we're already in a Lock() from buildDropTables, so we need direct access
	item, exists := db.resolveItemByNameUnsafe(drop.Item)
	if !exists {
		// Track missing items
		if !(*missingItems)[drop.Item] {
			(*missingItems)[drop.Item] = true
		}
		return fmt.Errorf("monster %s (ID:%d) drops unknown item: %s",
			monster.Name, monster.ID, drop.Item)
	}

	// Convert rate from rAthena format (0-10000) to decimal (0.0-1.0)
	dropRate := float64(drop.Rate) / 10000.0

	// Default amount to 1 if not specified
	amount := drop.Amount
	if amount == 0 {
		amount = 1
	}

	// Create drop entry
	monsterDrop := MonsterDropSource{
		MonsterID:      monster.ID,
		MonsterName:    monster.Name,
		DropRate:       dropRate,
		Amount:         amount,
		ItemName:       item.Name,
		StealProtected: drop.StealProtected,
		IsMVPDrop:      isMVP,
	}

	// Add to drop table using normalized (lowercase) item name as key
	normalizedName := strings.ToLower(item.Name)
	db.dropIndex[normalizedName] = append(db.dropIndex[normalizedName], monsterDrop)

	return nil
}

// resolveItemByNameUnsafe resolves item name to item pointer without locking.
// UNSAFE: Must only be called when db.mu.Lock() is already held.
//
// This function performs case-insensitive lookups in the following order:
// 1. Try exact match with AegisName (case-sensitive)
// 2. Try case-insensitive name lookup
//
// Returns (item, true) if found, (nil, false) if not found.
func (db *Database) resolveItemByNameUnsafe(name string) (*Item, bool) {
	// First try exact match with AegisName (case-sensitive)
	if item, exists := db.itemsByAegisName[name]; exists {
		return item, true
	}

	// Then try case-insensitive name lookup
	normalizedName := strings.ToLower(name)
	if item, exists := db.itemsByName[normalizedName]; exists {
		return item, true
	}

	return nil, false
}

// GetMonstersDropping returns all monsters that drop a specific item.
// Results are sorted by drop rate (highest first).
//
// The item name lookup is case-insensitive: "Jellopy", "jellopy", and "JELLOPY"
// all refer to the same item.
//
// Returns:
//   - ([]MonsterDropSource, true) if the item has drops
//   - ([]MonsterDropSource{}, false) if the item has no drops or doesn't exist
//
// Thread-safe: Uses RLock for concurrent read access.
func (db *Database) GetMonstersDropping(itemName string) ([]MonsterDropSource, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	// Normalize item name to lowercase for case-insensitive lookup
	normalizedName := strings.ToLower(itemName)

	drops, exists := db.dropIndex[normalizedName]
	if !exists || len(drops) == 0 {
		return []MonsterDropSource{}, false
	}

	// Return copy to prevent external modification
	result := make([]MonsterDropSource, len(drops))
	copy(result, drops)
	return result, true
}
