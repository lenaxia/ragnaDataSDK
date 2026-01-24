package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNPCLoader_LoadNPCs tests loading NPCs from rAthena script files.
func TestNPCLoader_LoadNPCs(t *testing.T) {
	// Use actual rAthena database if available
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	// Skip if rAthena directory doesn't exist
	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found, skipping NPC loader tests")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err, "Should load NPCs without error")

	// Verify we loaded a reasonable number of NPCs
	count := loader.GetNPCCount()
	assert.Greater(t, count, 100, "Should load more than 100 NPCs")
	t.Logf("Loaded %d NPCs", count)
}

// TestNPCLoader_GetNPCsByName tests name-based NPC lookup.
func TestNPCLoader_GetNPCsByName(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test finding Kafra NPCs (should be multiple)
	npcs, err := loader.GetNPCsByName("Kafra Employee")
	require.NoError(t, err, "Should find Kafra Employee NPCs")
	assert.Greater(t, len(npcs), 1, "Should find multiple Kafra Employees")

	// Verify NPC data
	for _, npc := range npcs {
		assert.NotEmpty(t, npc.Name, "NPC should have a name")
		assert.NotEmpty(t, npc.Map, "NPC should have a map")
		assert.NotEmpty(t, npc.UniqueName, "NPC should have a unique name")
		assert.NotEmpty(t, npc.Category, "NPC should have a category")
		t.Logf("Found: %s at %s (%d,%d) - %s", npc.Name, npc.Map, npc.X, npc.Y, npc.Category)
	}
}

// TestNPCLoader_GetNPCsByName_CaseInsensitive tests case-insensitive name lookup.
func TestNPCLoader_GetNPCsByName_CaseInsensitive(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test case-insensitive search
	npcs1, err1 := loader.GetNPCsByName("Kafra Employee")
	npcs2, err2 := loader.GetNPCsByName("kafra employee")
	npcs3, err3 := loader.GetNPCsByName("KAFRA EMPLOYEE")

	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NoError(t, err3)

	assert.Equal(t, len(npcs1), len(npcs2), "Case variations should return same count")
	assert.Equal(t, len(npcs1), len(npcs3), "Case variations should return same count")
}

// TestNPCLoader_GetNPCsByMap tests map-based NPC lookup.
func TestNPCLoader_GetNPCsByMap(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test finding NPCs in Prontera (main city, should have many)
	npcs, err := loader.GetNPCsByMap("prontera")
	require.NoError(t, err, "Should find NPCs in Prontera")
	assert.Greater(t, len(npcs), 5, "Prontera should have multiple NPCs")

	// Verify all NPCs are on the correct map
	for _, npc := range npcs {
		assert.Equal(t, "prontera", npc.Map, "All NPCs should be on prontera map")
		t.Logf("Found: %s at (%d,%d) - %s", npc.Name, npc.X, npc.Y, npc.Type)
	}
}

// TestNPCLoader_GetNPCsByMap_CaseInsensitive tests case-insensitive map lookup.
func TestNPCLoader_GetNPCsByMap_CaseInsensitive(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test case-insensitive search
	npcs1, err1 := loader.GetNPCsByMap("prontera")
	npcs2, err2 := loader.GetNPCsByMap("Prontera")
	npcs3, err3 := loader.GetNPCsByMap("PRONTERA")

	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NoError(t, err3)

	assert.Equal(t, len(npcs1), len(npcs2), "Case variations should return same count")
	assert.Equal(t, len(npcs1), len(npcs3), "Case variations should return same count")
}

// TestNPCLoader_GetNPCByUniqueName tests unique name lookup.
func TestNPCLoader_GetNPCByUniqueName(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Get NPCs from Prontera
	npcs, err := loader.GetNPCsByMap("prontera")
	require.NoError(t, err)
	require.Greater(t, len(npcs), 0, "Should have NPCs in Prontera")

	// Test lookup by unique name
	firstNPC := npcs[0]
	npc, err := loader.GetNPCByUniqueName(firstNPC.UniqueName)
	require.NoError(t, err, "Should find NPC by unique name")
	assert.Equal(t, firstNPC.Name, npc.Name, "Should return correct NPC")
	assert.Equal(t, firstNPC.Map, npc.Map, "Should return correct NPC")
	assert.Equal(t, firstNPC.X, npc.X, "Should return correct NPC")
	assert.Equal(t, firstNPC.Y, npc.Y, "Should return correct NPC")
}

// TestNPCLoader_GetNPCsByCategory tests category-based filtering.
func TestNPCLoader_GetNPCsByCategory(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test getting Kafra NPCs (should be in "kafras" category)
	kafras := loader.GetNPCsByCategory("kafras")
	assert.Greater(t, len(kafras), 0, "Should find Kafra NPCs")

	for _, npc := range kafras {
		assert.Equal(t, "kafras", npc.Category, "All NPCs should be in kafras category")
	}

	// Test getting merchant NPCs
	merchants := loader.GetNPCsByCategory("merchants")
	assert.Greater(t, len(merchants), 0, "Should find merchant NPCs")

	for _, npc := range merchants {
		assert.Equal(t, "merchants", npc.Category, "All NPCs should be in merchants category")
	}

	t.Logf("Found %d Kafras, %d Merchants", len(kafras), len(merchants))
}

// TestNPCLoader_NotFound tests error handling for not found cases.
func TestNPCLoader_NotFound(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	// Test not found by name
	_, err = loader.GetNPCsByName("NonexistentNPCName12345")
	assert.Error(t, err, "Should error for nonexistent NPC name")

	// Test not found by map
	_, err = loader.GetNPCsByMap("nonexistent_map_12345")
	assert.Error(t, err, "Should error for nonexistent map")

	// Test not found by unique name
	_, err = loader.GetNPCByUniqueName("nonexistent_0_0")
	assert.Error(t, err, "Should error for nonexistent unique name")
}

// TestNPCLoader_NPCTypes tests that different NPC types are loaded correctly.
func TestNPCLoader_NPCTypes(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	allNPCs := loader.GetAllNPCs()

	// Count different types
	typeCount := make(map[string]int)
	for _, npc := range allNPCs {
		typeCount[npc.Type]++
	}

	// Should have multiple types
	assert.Greater(t, len(typeCount), 1, "Should have multiple NPC types")

	// Common types should exist
	assert.Greater(t, typeCount["script"], 0, "Should have script NPCs")

	t.Logf("NPC Type Distribution:")
	for npcType, count := range typeCount {
		t.Logf("  %s: %d", npcType, count)
	}
}

// TestNPCLoader_Categories tests that NPCs are categorized correctly.
func TestNPCLoader_Categories(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena")
	}

	if _, err := os.Stat(filepath.Join(rathenaPath, "npc")); os.IsNotExist(err) {
		t.Skip("rAthena database not found")
	}

	loader := NewNPCLoader(rathenaPath)
	err := loader.LoadNPCs()
	require.NoError(t, err)

	allNPCs := loader.GetAllNPCs()

	// Count different categories
	categoryCount := make(map[string]int)
	for _, npc := range allNPCs {
		categoryCount[npc.Category]++
	}

	// Should have multiple categories
	assert.Greater(t, len(categoryCount), 3, "Should have multiple categories")

	t.Logf("NPC Category Distribution:")
	for category, count := range categoryCount {
		t.Logf("  %s: %d", category, count)
	}
}

// TestNPCLoader_InvalidPath tests error handling for invalid paths.
func TestNPCLoader_InvalidPath(t *testing.T) {
	loader := NewNPCLoader("/nonexistent/path/to/rathena")
	err := loader.LoadNPCs()
	assert.Error(t, err, "Should error for invalid path")
}
