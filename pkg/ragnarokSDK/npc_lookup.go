package ragnarokSDK

import (
	"github.com/lenaxia/goKoreCalcSDK/internal/database"
)

// =============================================================================
// NPC Lookup Methods
// =============================================================================

// GetNPCByUniqueName retrieves an NPC by its unique name (map_x_y format).
//
// The unique name is a combination of map name and coordinates, ensuring
// each NPC can be uniquely identified even if multiple NPCs share the same name.
//
// Example:
//
//	npc, err := sdk.GetNPCByUniqueName("prontera_152_326")
//	if err != nil {
//	    // Handle error
//	}
//	fmt.Printf("Found: %s at %s (%d,%d)\n", npc.Name, npc.Map, npc.X, npc.Y)
//
// Returns ErrNotFound if the NPC does not exist.
func (s *SDK) GetNPCByUniqueName(uniqueName string) (*NPCInfo, error) {
	if uniqueName == "" {
		return nil, NewInvalidInputError("GetNPCByUniqueName", "unique name cannot be empty")
	}

	dbNPC, err := s.dbMgr.GetNPCByUniqueName(uniqueName)
	if err != nil {
		return nil, NewNotFoundError("GetNPCByUniqueName", "NPC", uniqueName)
	}

	return s.convertNPC(dbNPC), nil
}

// GetNPCsByName retrieves all NPCs with the given name (case-insensitive).
//
// Multiple NPCs may share the same name but exist in different locations.
// For example, "Kafra Employee" exists in many cities.
//
// Example:
//
//	npcs, err := sdk.GetNPCsByName("Kafra Employee")
//	if err != nil {
//	    // Handle error
//	}
//	for _, npc := range npcs {
//	    fmt.Printf("%s at %s (%d,%d)\n", npc.Name, npc.Map, npc.X, npc.Y)
//	}
//
// Returns ErrNotFound if no NPCs with that name exist.
func (s *SDK) GetNPCsByName(name string) ([]*NPCInfo, error) {
	if name == "" {
		return nil, NewInvalidInputError("GetNPCsByName", "name cannot be empty")
	}

	dbNPCs, err := s.dbMgr.GetNPCsByName(name)
	if err != nil {
		return nil, NewNotFoundError("GetNPCsByName", "NPC", name)
	}

	// Convert to public types
	result := make([]*NPCInfo, len(dbNPCs))
	for i, dbNPC := range dbNPCs {
		result[i] = s.convertNPC(dbNPC)
	}

	return result, nil
}

// GetNPCsByMap retrieves all NPCs on the given map (case-insensitive).
//
// This is useful for finding all interactive NPCs in a specific location.
//
// Example:
//
//	npcs, err := sdk.GetNPCsByMap("prontera")
//	if err != nil {
//	    // Handle error
//	}
//	fmt.Printf("Found %d NPCs in Prontera\n", len(npcs))
//
// Returns ErrNotFound if the map has no NPCs or doesn't exist.
func (s *SDK) GetNPCsByMap(mapName string) ([]*NPCInfo, error) {
	if mapName == "" {
		return nil, NewInvalidInputError("GetNPCsByMap", "map name cannot be empty")
	}

	dbNPCs, err := s.dbMgr.GetNPCsByMap(mapName)
	if err != nil {
		return nil, NewNotFoundError("GetNPCsByMap", "NPCs on map", mapName)
	}

	// Convert to public types
	result := make([]*NPCInfo, len(dbNPCs))
	for i, dbNPC := range dbNPCs {
		result[i] = s.convertNPC(dbNPC)
	}

	return result, nil
}

// GetNPCsByCategory retrieves all NPCs in the given category.
//
// Categories are inferred from the directory structure of rAthena's npc/ folder.
// Common categories: "kafras", "merchants", "cities", "quests"
//
// Example:
//
//	kafras := sdk.GetNPCsByCategory("kafras")
//	fmt.Printf("Found %d Kafra employees\n", len(kafras))
//
// Returns an empty slice if no NPCs exist in that category.
func (s *SDK) GetNPCsByCategory(category string) []*NPCInfo {
	dbNPCs := s.dbMgr.GetNPCsByCategory(category)

	// Convert to public types
	result := make([]*NPCInfo, len(dbNPCs))
	for i, dbNPC := range dbNPCs {
		result[i] = s.convertNPC(dbNPC)
	}

	return result
}

// GetAllNPCs returns all loaded NPCs.
//
// This can be useful for building custom search functionality or
// analyzing NPC distribution across the game world.
//
// Example:
//
//	allNPCs := sdk.GetAllNPCs()
//	fmt.Printf("Total NPCs loaded: %d\n", len(allNPCs))
//
// Returns an empty slice if no NPCs are loaded.
func (s *SDK) GetAllNPCs() []*NPCInfo {
	dbNPCs := s.dbMgr.GetAllNPCs()

	// Convert to public types
	result := make([]*NPCInfo, len(dbNPCs))
	for i, dbNPC := range dbNPCs {
		result[i] = s.convertNPC(dbNPC)
	}

	return result
}

// GetNPCCount returns the total number of loaded NPCs.
//
// This is useful for checking if NPCs were loaded successfully.
//
// Example:
//
//	count := sdk.GetNPCCount()
//	if count == 0 {
//	    fmt.Println("Warning: No NPCs loaded")
//	}
func (s *SDK) GetNPCCount() int {
	return s.dbMgr.GetNPCCount()
}

// =============================================================================
// Internal Conversion
// =============================================================================

// convertNPC converts an internal NPC to the public API type.
func (s *SDK) convertNPC(dbNPC *database.NPCInfo) *NPCInfo {
	if dbNPC == nil {
		return nil
	}

	return &NPCInfo{
		UniqueName: dbNPC.UniqueName,
		Name:       dbNPC.Name,
		Map:        dbNPC.Map,
		X:          dbNPC.X,
		Y:          dbNPC.Y,
		Direction:  dbNPC.Direction,
		SpriteID:   dbNPC.SpriteID,
		Type:       dbNPC.Type,
		Category:   dbNPC.Category,
		ScriptFile: dbNPC.ScriptFile,
	}
}
