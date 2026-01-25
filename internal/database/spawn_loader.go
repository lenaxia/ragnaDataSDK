package database

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// spawnLineRegex matches monster spawn lines from rAthena npc scripts.
// Format: mapname,x,y,xs,ys<TAB>monster<TAB>name<TAB>mobid,count,respawn,respawn2[,...]
// Example: prt_fild08,0,0	monster	Poring	1002,20,5000
var spawnLineRegex = regexp.MustCompile(`^([a-z0-9_]+),(\d+),(\d+)(?:,(\d+),(\d+))?\s+monster\s+([^\t]+)\s+(\d+),(\d+)(?:,(\d+))?(?:,(\d+))?`)

// LoadSpawnData loads all mob spawn data from the npc/mobs directory.
//
// It recursively scans the specified directory for .txt files containing
// monster spawn definitions and parses them into SpawnInfo structs.
//
// Parameters:
//   - npcPath: Path to the npc directory (e.g., "/path/to/rathena/npc")
//   - mode: "re" for Renewal, "pre-re" for Classic
//
// Returns:
//   - []SpawnInfo: All parsed spawn entries
//   - error: Any error encountered during loading
func LoadSpawnData(npcPath string, mode string) ([]SpawnInfo, error) {
	mobsDir := filepath.Join(npcPath, mode, "mobs")

	// Check if the mobs directory exists
	if _, err := os.Stat(mobsDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("mobs directory not found: %s", mobsDir)
	}

	var spawns []SpawnInfo

	// Walk through all .txt files in the mobs directory
	err := filepath.Walk(mobsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-.txt files
		if info.IsDir() || !strings.HasSuffix(path, ".txt") {
			return nil
		}

		// Parse the spawn file
		fileSpawns, err := parseSpawnFile(path)
		if err != nil {
			// Log warning but continue processing other files
			fmt.Fprintf(os.Stderr, "Warning: failed to parse %s: %v\n", path, err)
			return nil
		}

		spawns = append(spawns, fileSpawns...)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk mobs directory: %w", err)
	}

	return spawns, nil
}

// parseSpawnFile parses a single mob spawn script file.
func parseSpawnFile(filePath string) ([]SpawnInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var spawns []SpawnInfo
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Try to parse as a spawn line
		spawn, ok := parseSpawnLine(line, filePath)
		if ok {
			spawns = append(spawns, spawn)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return spawns, nil
}

// parseSpawnLine parses a single spawn line and returns a SpawnInfo struct.
//
// Spawn line format:
//
//	mapname,x,y[,xs,ys]<TAB>monster<TAB>name<TAB>mobid,count[,respawn[,respawn2]]
//
// Examples:
//
//	prt_fild08,0,0	monster	Poring	1002,20,5000
//	prt_fild08,305,233,10,10	monster	Poring	1002,2,15000
//	prt_fild02,0,0	monster	Eclipse	1093,1,1800000,1200000
//
// Parameters:
//   - line: The spawn line to parse
//   - sourceFile: The file path this line came from (for debugging)
//
// Returns:
//   - SpawnInfo: The parsed spawn data
//   - bool: true if parsing succeeded, false if line doesn't match spawn format
func parseSpawnLine(line, sourceFile string) (SpawnInfo, bool) {
	matches := spawnLineRegex.FindStringSubmatch(line)
	if matches == nil {
		return SpawnInfo{}, false
	}

	// Extract matched groups
	mapName := matches[1]
	x := atoi(matches[2])
	y := atoi(matches[3])
	width := 0
	height := 0
	if matches[4] != "" {
		width = atoi(matches[4])
	}
	if matches[5] != "" {
		height = atoi(matches[5])
	}
	monsterName := strings.TrimSpace(matches[6])
	monsterID := atoi(matches[7])
	amount := atoi(matches[8])
	respawnTime := 0
	if matches[9] != "" {
		respawnTime = atoi(matches[9])
	}
	respawnVariance := 0
	if matches[10] != "" {
		respawnVariance = atoi(matches[10])
	}

	return SpawnInfo{
		MonsterID:       monsterID,
		MonsterName:     monsterName,
		Map:             mapName,
		X:               x,
		Y:               y,
		Width:           width,
		Height:          height,
		Amount:          amount,
		RespawnTime:     respawnTime,
		RespawnVariance: respawnVariance,
		SourceFile:      sourceFile,
	}, true
}

// atoi converts a string to int, returning 0 if conversion fails.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
