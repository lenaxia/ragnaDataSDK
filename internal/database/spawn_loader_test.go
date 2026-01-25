package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoadSpawnData tests loading spawn data from rAthena NPC files.
func TestLoadSpawnData(t *testing.T) {
	// Use actual rAthena database if available
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	npcPath := filepath.Join(rathenaPath, "npc")

	// Skip if rAthena NPC directory doesn't exist
	if _, err := os.Stat(filepath.Join(npcPath, "re", "mobs")); os.IsNotExist(err) {
		t.Skip("rAthena NPC directory not found, skipping spawn loader tests")
	}

	spawns, err := LoadSpawnData(npcPath, "re")
	require.NoError(t, err, "Should load spawn data without error")

	// Verify we loaded a reasonable number of spawns
	assert.Greater(t, len(spawns), 100, "Should load more than 100 spawn entries")
	t.Logf("Loaded %d spawn entries", len(spawns))

	// Verify spawn data structure
	if len(spawns) > 0 {
		spawn := spawns[0]
		assert.NotZero(t, spawn.MonsterID, "Spawn should have monster ID")
		assert.NotEmpty(t, spawn.MonsterName, "Spawn should have monster name")
		assert.NotEmpty(t, spawn.Map, "Spawn should have map name")
		assert.Greater(t, spawn.Amount, 0, "Spawn should have positive amount")
		t.Logf("Sample spawn: %s (ID:%d) on %s - Amount:%d",
			spawn.MonsterName, spawn.MonsterID, spawn.Map, spawn.Amount)
	}
}

// TestLoadSpawnData_PreRenewal tests loading Pre-Renewal spawn data.
func TestLoadSpawnData_PreRenewal(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	npcPath := filepath.Join(rathenaPath, "npc")

	// Skip if Pre-RE directory doesn't exist
	if _, err := os.Stat(filepath.Join(npcPath, "pre-re", "mobs")); os.IsNotExist(err) {
		t.Skip("rAthena Pre-RE NPC directory not found")
	}

	spawns, err := LoadSpawnData(npcPath, "pre-re")
	require.NoError(t, err, "Should load Pre-RE spawn data without error")

	assert.Greater(t, len(spawns), 50, "Should load Pre-RE spawn entries")
	t.Logf("Loaded %d Pre-RE spawn entries", len(spawns))
}

// TestParseSpawnLine tests parsing individual spawn lines.
func TestParseSpawnLine(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		wantValid     bool
		wantMonsterID int
		wantMap       string
		wantAmount    int
		wantRespawn   int
	}{
		{
			name:          "Basic spawn",
			line:          "prt_fild08,0,0	monster	Poring	1002,20,5000",
			wantValid:     true,
			wantMonsterID: 1002,
			wantMap:       "prt_fild08",
			wantAmount:    20,
			wantRespawn:   5000,
		},
		{
			name:          "Spawn with area",
			line:          "prt_fild08,305,233,10,10	monster	Poring	1002,2,15000",
			wantValid:     true,
			wantMonsterID: 1002,
			wantMap:       "prt_fild08",
			wantAmount:    2,
			wantRespawn:   15000,
		},
		{
			name:          "Boss spawn with variance",
			line:          "prt_fild02,0,0	monster	Eclipse	1093,1,1800000,1200000",
			wantValid:     true,
			wantMonsterID: 1093,
			wantMap:       "prt_fild02",
			wantAmount:    1,
			wantRespawn:   1800000,
		},
		{
			name:      "Comment line",
			line:      "// This is a comment",
			wantValid: false,
		},
		{
			name:      "Empty line",
			line:      "",
			wantValid: false,
		},
		{
			name:      "Invalid format",
			line:      "invalid spawn line",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spawn, valid := parseSpawnLine(tt.line, "test.txt")

			assert.Equal(t, tt.wantValid, valid, "Validity should match")

			if tt.wantValid {
				assert.Equal(t, tt.wantMonsterID, spawn.MonsterID, "Monster ID should match")
				assert.Equal(t, tt.wantMap, spawn.Map, "Map should match")
				assert.Equal(t, tt.wantAmount, spawn.Amount, "Amount should match")
				assert.Equal(t, tt.wantRespawn, spawn.RespawnTime, "Respawn time should match")
				assert.Equal(t, "test.txt", spawn.SourceFile, "Source file should be set")
			}
		})
	}
}

// TestDatabase_BuildSpawnIndices tests building spawn lookup indices.
func TestDatabase_BuildSpawnIndices(t *testing.T) {
	db := NewDatabase("re")

	// Add test spawn data
	db.spawns = []SpawnInfo{
		{MonsterID: 1002, MonsterName: "Poring", Map: "prt_fild08", Amount: 20},
		{MonsterID: 1002, MonsterName: "Poring", Map: "prt_fild01", Amount: 10},
		{MonsterID: 1053, MonsterName: "Thief Bug Female", Map: "prt_fild05", Amount: 5},
	}

	err := db.buildSpawnIndices()
	require.NoError(t, err, "Should build indices without error")

	// Test lookup by monster ID
	poringSpawns := db.GetSpawnsByMonsterID(1002)
	assert.Len(t, poringSpawns, 2, "Poring should have 2 spawn locations")

	// Test lookup by map
	mapSpawns := db.GetSpawnsByMap("prt_fild08")
	assert.Len(t, mapSpawns, 1, "prt_fild08 should have 1 spawn entry")
	assert.Equal(t, "Poring", mapSpawns[0].MonsterName)

	// Test non-existent monster
	noSpawns := db.GetSpawnsByMonsterID(9999)
	assert.Len(t, noSpawns, 0, "Non-existent monster should return empty slice")

	// Test non-existent map
	noMapSpawns := db.GetSpawnsByMap("nonexistent_map")
	assert.Len(t, noMapSpawns, 0, "Non-existent map should return empty slice")
}

// TestDatabase_GetAllSpawns tests getting all spawn entries.
func TestDatabase_GetAllSpawns(t *testing.T) {
	db := NewDatabase("re")

	db.spawns = []SpawnInfo{
		{MonsterID: 1002, MonsterName: "Poring", Map: "prt_fild08", Amount: 20},
		{MonsterID: 1053, MonsterName: "Thief Bug Female", Map: "prt_fild05", Amount: 5},
	}

	err := db.buildSpawnIndices()
	require.NoError(t, err)

	allSpawns := db.GetAllSpawns()
	assert.Len(t, allSpawns, 2, "Should return all spawns")

	// Verify it's a copy (modifying return value doesn't affect original)
	allSpawns[0].Amount = 999
	assert.Equal(t, 20, db.spawns[0].Amount, "Original should not be modified")
}

// TestDatabase_GetSpawnCount tests spawn counting.
func TestDatabase_GetSpawnCount(t *testing.T) {
	db := NewDatabase("re")

	assert.Equal(t, 0, db.GetSpawnCount(), "Empty database should have 0 spawns")

	db.spawns = []SpawnInfo{
		{MonsterID: 1002, MonsterName: "Poring", Map: "prt_fild08", Amount: 20},
		{MonsterID: 1053, MonsterName: "Thief Bug Female", Map: "prt_fild05", Amount: 5},
	}

	assert.Equal(t, 2, db.GetSpawnCount(), "Should count spawns correctly")
}

// TestLoadSpawnData_Integration tests full spawn loading integration.
func TestLoadSpawnData_Integration(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	npcPath := filepath.Join(rathenaPath, "npc")

	// Skip if rAthena directory doesn't exist
	if _, err := os.Stat(filepath.Join(npcPath, "re", "mobs")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	spawns, err := LoadSpawnData(npcPath, "re")
	require.NoError(t, err)

	// Build a map to test specific monsters
	spawnsByMonster := make(map[int][]SpawnInfo)
	for _, spawn := range spawns {
		spawnsByMonster[spawn.MonsterID] = append(spawnsByMonster[spawn.MonsterID], spawn)
	}

	// Poring (1002) should spawn in multiple locations
	if poringSpawns, exists := spawnsByMonster[1002]; exists {
		assert.Greater(t, len(poringSpawns), 1, "Poring should spawn in multiple locations")

		// Verify spawn data integrity
		for _, spawn := range poringSpawns {
			assert.Equal(t, 1002, spawn.MonsterID)
			assert.Contains(t, spawn.MonsterName, "Poring")
			assert.NotEmpty(t, spawn.Map, "Map should not be empty")
			assert.Greater(t, spawn.Amount, 0, "Amount should be positive")
		}

		t.Logf("Poring spawns on %d different maps", len(poringSpawns))
	}
}

// TestParseSpawnLine_EdgeCases tests edge cases in spawn line parsing.
func TestParseSpawnLine_EdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantValid bool
	}{
		{
			name:      "Spawn with tabs",
			line:      "prt_fild08,0,0\tmonster\tPoring\t1002,20,5000",
			wantValid: true,
		},
		{
			name:      "Spawn with name containing spaces",
			line:      "prt_fild08,0,0\tmonster\tThief Bug Female\t1053,5,5000",
			wantValid: true,
		},
		{
			name:      "Spawn with no respawn time",
			line:      "prt_fild08,0,0\tmonster\tPoring\t1002,20",
			wantValid: true,
		},
		{
			name:      "Line with warp (not monster)",
			line:      "prt_fild08,100,100,0\twarp\tPortal\t1,1,prontera,150,150",
			wantValid: false,
		},
		{
			name:      "Line with script",
			line:      "prontera,150,150,4\tscript\tKafra\t112,{",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, valid := parseSpawnLine(tt.line, "test.txt")
			assert.Equal(t, tt.wantValid, valid, "Validity should match expected")
		})
	}
}
