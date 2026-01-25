package database

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/lenaxia/goKoreCalcSDK/internal/logger"
)

// NPCInfo represents an NPC (Non-Player Character) from rAthena script files.
// NPCs are defined in .txt script files throughout the npc/ directory.
type NPCInfo struct {
	// UniqueName is a combination of map + coordinates to ensure uniqueness
	// Format: "map_name_x_y" (e.g., "prontera_152_326")
	UniqueName string `json:"unique_name"`

	// Name is the display name of the NPC as shown in-game
	Name string `json:"name"`

	// Map is the map name where the NPC is located
	Map string `json:"map"`

	// X is the X coordinate on the map
	X int `json:"x"`

	// Y is the Y coordinate on the map
	Y int `json:"y"`

	// Direction is the facing direction (0-7)
	// 0=North, 1=NW, 2=West, 3=SW, 4=South, 5=SE, 6=East, 7=NE
	Direction int `json:"direction"`

	// SpriteID is the sprite/job ID used for the NPC's appearance
	// Can be numeric (e.g., 113) or constant name (e.g., "4_F_KAFRA1")
	SpriteID string `json:"sprite_id"`

	// Type indicates the NPC type based on script keyword
	// Common types: "script", "warp", "shop", "cashshop", "marketshop"
	Type string `json:"type"`

	// Category is inferred from the directory structure
	// Examples: "merchants", "kafras", "cities", "quests"
	Category string `json:"category"`

	// ScriptFile is the relative path to the source script file
	ScriptFile string `json:"script_file"`
}

// NPCLoader handles loading and parsing NPC data from rAthena script files.
type NPCLoader struct {
	rathenaPath string
	npcs        map[string]*NPCInfo   // Key: UniqueName
	nameIndex   map[string][]*NPCInfo // For name lookups (can have duplicates)
	mapIndex    map[string][]*NPCInfo // For map lookups
}

// NPC script line regex patterns
var (
	// Matches: map_name,x,y,direction<tab>script<tab>NPC_Name<tab>sprite_id,{
	npcScriptPattern = regexp.MustCompile(`^([a-z_0-9]+),(\d+),(\d+),(\d+)\s+(script|duplicate|shop|cashshop|marketshop|trader)\s+([^\t]+)\s+([^\s,{]+)`)

	// Matches: map_name,x,y,direction<tab>warp<tab>Warp_Name<tab>w,h,dest_map,dest_x,dest_y
	// npcWarpPattern = regexp.MustCompile(`^([a-z_0-9]+),(\d+),(\d+),(\d+)\s+warp\s+([^\t]+)\s+`) // Currently unused
)

// NewNPCLoader creates a new NPC loader.
func NewNPCLoader(rathenaPath string) *NPCLoader {
	return &NPCLoader{
		rathenaPath: rathenaPath,
		npcs:        make(map[string]*NPCInfo),
		nameIndex:   make(map[string][]*NPCInfo),
		mapIndex:    make(map[string][]*NPCInfo),
	}
}

// LoadNPCs loads all NPCs from rAthena script files.
func (l *NPCLoader) LoadNPCs() error {
	// The rathenaPath should point to the rathena root directory
	// NPCs are in rathena/npc/, not rathena/db/npc/
	// If rathenaPath ends with /db, go up one level
	npcDir := l.rathenaPath
	if strings.HasSuffix(npcDir, "/db") || strings.HasSuffix(npcDir, "\\db") {
		npcDir = filepath.Dir(npcDir)
	}
	npcDir = filepath.Join(npcDir, "npc")

	// Check if npc directory exists
	if _, err := os.Stat(npcDir); os.IsNotExist(err) {
		return &DatabaseError{
			Op:      "LoadNPCs",
			File:    npcDir,
			Message: "npc directory not found",
			Err:     err,
		}
	}

	// Walk through npc directory
	err := filepath.Walk(npcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-.txt files
		if info.IsDir() || filepath.Ext(path) != ".txt" {
			return nil
		}

		// Parse NPCs from this file
		category := l.inferCategory(path)
		if err := l.parseNPCFile(path, category); err != nil {
			// Log error but continue processing other files
			logger.Warn("failed to parse NPC file %s: %v", path, err)
		}

		return nil
	})

	if err != nil {
		return &DatabaseError{
			Op:      "LoadNPCs",
			Message: "failed to walk npc directory",
			Err:     err,
		}
	}

	return nil
}

// parseNPCFile parses NPCs from a single script file.
func (l *NPCLoader) parseNPCFile(filePath string, category string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	relPath, _ := filepath.Rel(l.rathenaPath, filePath)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Try to parse as script NPC (only script-based NPCs, not warps)
		if npc := l.parseScriptNPC(line, relPath, category); npc != nil {
			l.addNPC(npc)
			continue
		}

		// Skip warp NPCs for now - they're not interactive NPCs
		// We can add them later as a separate feature if needed
	}

	return scanner.Err()
}

// parseScriptNPC parses a script NPC definition line.
func (l *NPCLoader) parseScriptNPC(line string, scriptFile string, category string) *NPCInfo {
	matches := npcScriptPattern.FindStringSubmatch(line)
	if matches == nil {
		return nil
	}

	// Extract fields
	mapName := matches[1]
	x, _ := strconv.Atoi(matches[2])
	y, _ := strconv.Atoi(matches[3])
	direction, _ := strconv.Atoi(matches[4])
	npcType := matches[5]
	npcName := strings.TrimSpace(matches[6])
	spriteID := strings.TrimSpace(matches[7])

	// Handle duplicate NPCs (format: "Name::unique_id")
	// We want to keep the display name only
	if idx := strings.Index(npcName, "::"); idx != -1 {
		npcName = npcName[:idx]
	}

	// Create unique name
	uniqueName := fmt.Sprintf("%s_%d_%d", mapName, x, y)

	return &NPCInfo{
		UniqueName: uniqueName,
		Name:       npcName,
		Map:        mapName,
		X:          x,
		Y:          y,
		Direction:  direction,
		SpriteID:   spriteID,
		Type:       npcType,
		Category:   category,
		ScriptFile: scriptFile,
	}
}

/*
// parseWarpNPC parses a warp NPC definition line.
func (l *NPCLoader) parseWarpNPC(line string, scriptFile string, category string) *NPCInfo {
	matches := npcWarpPattern.FindStringSubmatch(line)
	if matches == nil {
		return nil
	}

	// Extract fields
	mapName := matches[1]
	x, _ := strconv.Atoi(matches[2])
	y, _ := strconv.Atoi(matches[3])
	direction, _ := strconv.Atoi(matches[4])
	npcName := strings.TrimSpace(matches[5])

	// Create unique name
	uniqueName := fmt.Sprintf("%s_%d_%d", mapName, x, y)

	return &NPCInfo{
		UniqueName: uniqueName,
		Name:       npcName,
		Map:        mapName,
		X:          x,
		Y:          y,
		Direction:  direction,
		SpriteID:   "warp",
		Type:       "warp",
		Category:   category,
		ScriptFile: scriptFile,
	}
}
*/

// addNPC adds an NPC to the loader's indices.
func (l *NPCLoader) addNPC(npc *NPCInfo) {
	// Add to main map
	l.npcs[npc.UniqueName] = npc

	// Add to name index (case-insensitive)
	nameLower := strings.ToLower(npc.Name)
	l.nameIndex[nameLower] = append(l.nameIndex[nameLower], npc)

	// Add to map index
	mapLower := strings.ToLower(npc.Map)
	l.mapIndex[mapLower] = append(l.mapIndex[mapLower], npc)
}

// inferCategory infers NPC category from file path.
func (l *NPCLoader) inferCategory(filePath string) string {
	relPath, _ := filepath.Rel(l.rathenaPath, filePath)
	parts := strings.Split(relPath, string(filepath.Separator))

	// Skip "npc" directory, get first subdirectory
	if len(parts) >= 2 {
		return parts[1]
	}

	return "other"
}

// GetNPCByUniqueName retrieves an NPC by its unique name.
func (l *NPCLoader) GetNPCByUniqueName(uniqueName string) (*NPCInfo, error) {
	npc, exists := l.npcs[uniqueName]
	if !exists {
		return nil, &DatabaseError{
			Op:      "GetNPCByUniqueName",
			Entity:  uniqueName,
			Message: "NPC not found",
		}
	}
	return npc, nil
}

// GetNPCsByName retrieves all NPCs with the given name (case-insensitive).
func (l *NPCLoader) GetNPCsByName(name string) ([]*NPCInfo, error) {
	nameLower := strings.ToLower(name)
	npcs, exists := l.nameIndex[nameLower]
	if !exists || len(npcs) == 0 {
		return nil, &DatabaseError{
			Op:      "GetNPCsByName",
			Entity:  name,
			Message: "NPC not found",
		}
	}
	return npcs, nil
}

// GetNPCsByMap retrieves all NPCs on the given map (case-insensitive).
func (l *NPCLoader) GetNPCsByMap(mapName string) ([]*NPCInfo, error) {
	mapLower := strings.ToLower(mapName)
	npcs, exists := l.mapIndex[mapLower]
	if !exists || len(npcs) == 0 {
		return nil, &DatabaseError{
			Op:      "GetNPCsByMap",
			Entity:  mapName,
			Message: "no NPCs found on map",
		}
	}
	return npcs, nil
}

// GetNPCsByCategory retrieves all NPCs in the given category.
func (l *NPCLoader) GetNPCsByCategory(category string) []*NPCInfo {
	var result []*NPCInfo
	categoryLower := strings.ToLower(category)

	for _, npc := range l.npcs {
		if strings.ToLower(npc.Category) == categoryLower {
			result = append(result, npc)
		}
	}

	return result
}

// GetAllNPCs returns all loaded NPCs.
func (l *NPCLoader) GetAllNPCs() []*NPCInfo {
	result := make([]*NPCInfo, 0, len(l.npcs))
	for _, npc := range l.npcs {
		result = append(result, npc)
	}
	return result
}

// GetNPCCount returns the total number of loaded NPCs.
func (l *NPCLoader) GetNPCCount() int {
	return len(l.npcs)
}
