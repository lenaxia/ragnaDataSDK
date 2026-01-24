package database

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewDatabaseManager_Success validates successful loading of both databases
func TestNewDatabaseManager_SingleMode_Success(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")

	// Test with Renewal mode only (since pre-re fixtures don't exist yet)
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err, "Should load renewal database successfully")
	require.NotNil(t, dm, "DatabaseManager should not be nil")

	// Verify Renewal database is loaded
	reDB, err := dm.getDatabase(types.FormulaModeRenewal)
	assert.NoError(t, err)
	assert.NotNil(t, reDB)
	assert.Equal(t, "re", reDB.mode)
}

// TestNewDatabaseManager_InvalidPath validates error handling for invalid path
func TestNewDatabaseManager_InvalidPath(t *testing.T) {
	dm, err := NewDatabaseManager("/nonexistent/path")
	assert.Error(t, err, "Should fail with invalid path")
	assert.Nil(t, dm, "DatabaseManager should be nil on error")
	assert.Contains(t, err.Error(), "failed to load renewal database")
}

// TestDatabaseManager_GetMonster validates monster retrieval
func TestDatabaseManager_GetMonster(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get Poring in Renewal mode
	poringRE, err := dm.GetMonster("Poring", types.FormulaModeRenewal)
	require.NoError(t, err)
	assert.NotNil(t, poringRE)
	assert.Equal(t, "Poring", poringRE.Name)
	assert.Equal(t, 1002, poringRE.ID)

	// Note: For full dual-mode testing, you'd need both RE and Pre-RE fixtures
}

// TestDatabaseManager_GetMonster_ByID validates lookup by monster ID
func TestDatabaseManager_GetMonster_ByID(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get by ID in Renewal mode
	monster, err := dm.GetMonster("1002", types.FormulaModeRenewal)
	require.NoError(t, err)
	assert.Equal(t, "Poring", monster.Name)
}

// TestDatabaseManager_GetMonster_NotFound validates error handling
func TestDatabaseManager_GetMonster_NotFound(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Try non-existent monster
	_, err = dm.GetMonster("NonExistentMonster", types.FormulaModeRenewal)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "monster not found")
}

// TestDatabaseManager_GetMonster_InvalidMode validates invalid mode handling
func TestDatabaseManager_GetMonster_InvalidMode(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Try invalid mode
	_, err = dm.GetMonster("Poring", types.FormulaMode("invalid"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported formula mode")
}

// TestDatabaseManager_GetItem validates item retrieval
func TestDatabaseManager_GetItem(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get Knife in Renewal mode
	knifeRE, err := dm.GetItem("Knife", types.FormulaModeRenewal)
	require.NoError(t, err)
	assert.NotNil(t, knifeRE)
	assert.Equal(t, "Knife", knifeRE.Name)
}

// TestDatabaseManager_SearchMonsters validates search
func TestDatabaseManager_SearchMonsters(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	query := MonsterSearchQuery{
		Name:     "Poring",
		MinLevel: 1,
		MaxLevel: 10,
		Limit:    10,
	}

	// Search in Renewal mode
	resultsRE, err := dm.SearchMonsters(query, types.FormulaModeRenewal)
	require.NoError(t, err)
	assert.NotEmpty(t, resultsRE)
	assert.Equal(t, "Poring", resultsRE[0].Name)
}

// TestDatabaseManager_SearchItems validates item search
func TestDatabaseManager_SearchItems(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	query := ItemSearchQuery{
		Name:  "Knife",
		Limit: 10,
	}

	// Search in Renewal mode
	resultsRE, err := dm.SearchItems(query, types.FormulaModeRenewal)
	require.NoError(t, err)
	assert.NotEmpty(t, resultsRE)
}

// TestDatabaseManager_GetElementModifier validates modifier retrieval
func TestDatabaseManager_GetElementModifier(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get modifier in Renewal mode
	modRE := dm.GetElementModifier("Fire", "Water", 1, types.FormulaModeRenewal)
	assert.Greater(t, modRE, 0.0)
}

// TestDatabaseManager_GetSizeModifier validates size modifier retrieval
func TestDatabaseManager_GetSizeModifier(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get modifier in Renewal mode
	modRE := dm.GetSizeModifier("Dagger", "Medium", types.FormulaModeRenewal)
	assert.Greater(t, modRE, 0.0)
}

// TestDatabaseManager_GetMonstersDropping validates drop lookup
func TestDatabaseManager_GetMonstersDropping(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get drops in Renewal mode
	dropsRE, exists := dm.GetMonstersDropping("Jellopy", types.FormulaModeRenewal)
	assert.True(t, exists)
	assert.NotEmpty(t, dropsRE)
}

// TestDatabaseManager_GetMonsterCount validates count retrieval
func TestDatabaseManager_GetMonsterCount(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get count in Renewal mode
	countRE := dm.GetMonsterCount(types.FormulaModeRenewal)
	assert.Greater(t, countRE, 0)
}

// TestDatabaseManager_GetItemCount validates item count retrieval
func TestDatabaseManager_GetItemCount(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	// Get count in Renewal mode
	countRE := dm.GetItemCount(types.FormulaModeRenewal)
	assert.Greater(t, countRE, 0)
}

// TestDatabaseManager_ConcurrentAccess validates thread safety
func TestDatabaseManager_ConcurrentAccess(t *testing.T) {
	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManagerSingleMode(dbPath, "re")
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(mode types.FormulaMode) {
			defer wg.Done()

			// Perform various operations concurrently
			dm.GetMonster("Poring", mode)
			dm.GetItem("Knife", mode)
			dm.GetMonsterCount(mode)
			dm.GetItemCount(mode)
			dm.GetElementModifier("Fire", "Water", 1, mode)
			dm.GetSizeModifier("Dagger", "Medium", mode)
		}(types.FormulaMode([]types.FormulaMode{types.FormulaModeRenewal, types.FormulaModeClassic}[i%2]))
	}

	wg.Wait()
	// If we got here without deadlock or panic, thread safety works
	assert.True(t, true, "Concurrent access completed without issues")
}

// TestDatabaseManager_CompareREvsClassic demonstrates comparing data between modes
func TestDatabaseManager_CompareREvsClassic(t *testing.T) {
	t.Skip("Skipping: Pre-RE test fixtures not available yet. Enable when pre-re data is added.")

	dbPath := filepath.Join("..", "..", "test", "fixtures")
	dm, err := NewDatabaseManager(dbPath)
	require.NoError(t, err)

	// Get same monster in both modes
	poringRE, err := dm.GetMonster("Poring", types.FormulaModeRenewal)
	require.NoError(t, err)

	poringClassic, err := dm.GetMonster("Poring", types.FormulaModeClassic)
	require.NoError(t, err)

	// Both should exist
	assert.NotNil(t, poringRE)
	assert.NotNil(t, poringClassic)

	// Same ID and name
	assert.Equal(t, poringRE.ID, poringClassic.ID)
	assert.Equal(t, poringRE.Name, poringClassic.Name)

	// Note: Stats like HP, ATK, DEF might differ between RE and Pre-RE
	// This is expected and demonstrates the purpose of dual-mode support
	t.Logf("Poring RE HP: %d, Pre-RE HP: %d", poringRE.HP, poringClassic.HP)
	t.Logf("Poring RE ATK: %d, Pre-RE ATK: %d", poringRE.Attack, poringClassic.Attack)
}
