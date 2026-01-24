package ragnarokSDK

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// =============================================================================
// US-6.06: Drop Source Search
// =============================================================================

// GetMonstersDropping finds all monsters that drop the specified item (by ID) for the given formula mode.
// Results are sorted by drop rate (descending), then by monster level (ascending), then by monster ID.
// Returns an empty slice if no monsters drop the item or if minRate > all drop rates.
//
// Parameters:
//   - itemID: The item ID to search for
//   - minRate: Minimum drop rate filter (0.0-1.0). Use 0.0 to get all droppers.
//   - mode: Formula mode (Renewal or Classic) for monster stats
//
// Returns:
//   - []MonsterDropInfo: List of monsters that drop the item, sorted by drop rate descending
//   - error: ErrNotFound if item doesn't exist, or validation error for invalid minRate
//
// Acceptance Criteria:
//   - AC1: Returns monsters by item ID
//   - AC3: MonsterDropInfo includes complete information
//   - AC4: Results sorted by drop rate (descending), level (ascending), ID (ascending)
//   - AC5: Minimum drop rate filter works, never includes 0% rates
//   - AC6: Returns empty slice (not error) for items with no droppers
//   - AC10: FormulaMode affects monster stats returned
func (s *SDK) GetMonstersDropping(itemID int, minRate float64, mode FormulaMode) ([]MonsterDropInfo, error) {
	// Validate minRate (AC5)
	if minRate < 0.0 || minRate > 1.0 {
		return nil, NewInvalidInputError("GetMonstersDropping", fmt.Sprintf("minRate must be between 0.0 and 1.0, got %.2f", minRate))
	}

	// Get item to verify it exists and get its name
	dbItem, err := s.dbMgr.GetItem(fmt.Sprintf("%d", itemID), toInternalMode(mode))
	if err != nil {
		return nil, NewNotFoundError("GetMonstersDropping", "item", fmt.Sprintf("ID %d", itemID))
	}

	// Get monsters dropping this item from database
	dbSources, found := s.dbMgr.GetMonstersDropping(dbItem.Name, toInternalMode(mode))
	if !found || len(dbSources) == 0 {
		// AC6: Return empty slice (not error) if no monsters drop item
		return []MonsterDropInfo{}, nil
	}

	// Convert to MonsterDropInfo with complete monster information
	var droppers []MonsterDropInfo
	for _, dbSource := range dbSources {
		// AC5: Skip zero drop rates
		if dbSource.DropRate <= 0.0 {
			continue
		}

		// AC5: Apply minimum rate filter
		if dbSource.DropRate < minRate {
			continue
		}

		// Get complete monster information
		dbMonster, err := s.dbMgr.GetMonster(fmt.Sprintf("%d", dbSource.MonsterID), toInternalMode(mode))
		if err != nil {
			// Skip monsters that can't be loaded
			continue
		}

		// Find drop rank (position in monster's drop table)
		dropRank := s.calculateDropRank(dbMonster, dbItem.Name, mode)

		// Convert to public MonsterDropInfo type (AC3: includes complete Monster)
		dropInfo := MonsterDropInfo{
			Monster:    *s.convertMonster(dbMonster, mode),
			DropRate:   dbSource.DropRate,
			DropAmount: dbSource.Amount,
			DropRank:   dropRank,
		}

		droppers = append(droppers, dropInfo)
	}

	// AC4: Sort by drop rate (desc), then level (asc), then ID (asc)
	sortMonsterDropInfo(droppers)

	return droppers, nil
}

// GetMonstersDroppingByName finds all monsters that drop the specified item (by name) for the given formula mode.
// This is a convenience wrapper around GetMonstersDropping that looks up the item by name first.
//
// Parameters:
//   - itemName: The item name to search for (case-insensitive)
//   - minRate: Minimum drop rate filter (0.0-1.0). Use 0.0 to get all droppers.
//   - mode: Formula mode (Renewal or Classic) for monster stats
//
// Returns:
//   - []MonsterDropInfo: List of monsters that drop the item, sorted by drop rate descending
//   - error: ErrNotFound if item doesn't exist, or validation error for empty name or invalid minRate
//
// Acceptance Criteria:
//   - AC2: Looks up item by name, then finds dropping monsters
//   - AC2: Returns ErrNotFound if item doesn't exist
func (s *SDK) GetMonstersDroppingByName(itemName string, minRate float64, mode FormulaMode) ([]MonsterDropInfo, error) {
	// Validate item name
	if itemName == "" {
		return nil, NewInvalidInputError("GetMonstersDroppingByName", "item name cannot be empty")
	}

	// Look up item by name (AC2)
	item, err := s.GetItemByName(itemName, mode)
	if err != nil {
		// Error already includes context (ErrNotFound or other)
		return nil, err
	}

	// Use ID-based lookup
	return s.GetMonstersDropping(item.ID, minRate, mode)
}

// calculateDropRank calculates the rank/position of an item in a monster's drop table.
// Returns 1 for the highest drop rate, 2 for second highest, etc.
// This helps users understand if an item is a main drop or rare drop.
func (s *SDK) calculateDropRank(monster *database.Monster, itemName string, mode FormulaMode) int {
	// Sort drops by rate descending to find rank
	type dropWithInfo struct {
		itemName string
		rate     int
	}

	var drops []dropWithInfo
	for _, drop := range monster.Drops {
		drops = append(drops, dropWithInfo{
			itemName: drop.Item,
			rate:     drop.Rate,
		})
	}

	// Sort by rate descending
	sort.Slice(drops, func(i, j int) bool {
		return drops[i].rate > drops[j].rate
	})

	// Find rank (1-indexed) using case-insensitive match
	normalizedItemName := strings.ToLower(itemName)
	for i, drop := range drops {
		if strings.ToLower(drop.itemName) == normalizedItemName {
			return i + 1
		}
	}

	// Not found - return 0 (shouldn't happen if data is consistent)
	return 0
}

// sortMonsterDropInfo sorts drop info by rate (desc), level (asc), ID (asc)
// This implements AC4: Results sorted by drop rate, secondary sort by level, tertiary by ID
func sortMonsterDropInfo(drops []MonsterDropInfo) {
	sort.Slice(drops, func(i, j int) bool {
		// Primary: Drop rate descending (highest first)
		if drops[i].DropRate != drops[j].DropRate {
			return drops[i].DropRate > drops[j].DropRate
		}

		// Secondary: Monster level ascending (easier monsters first at same rate)
		if drops[i].Monster.Level != drops[j].Monster.Level {
			return drops[i].Monster.Level < drops[j].Monster.Level
		}

		// Tertiary: Monster ID ascending (deterministic)
		return drops[i].Monster.ID < drops[j].Monster.ID
	})
}
