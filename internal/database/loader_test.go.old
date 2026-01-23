package database

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getTestFixturePath() string {
	return filepath.Join("..", "..", "test", "fixtures")
}

func TestLoadDatabase_Success(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")

	require.NoError(t, err)
	require.NotNil(t, db)
	assert.NotNil(t, db.monsters)
	assert.NotNil(t, db.monstersByID)
	assert.NotNil(t, db.items)
	assert.NotNil(t, db.itemsByID)
	assert.NotNil(t, db.dropIndex)
}

func TestLoadDatabase_InvalidPath(t *testing.T) {
	db, err := LoadDatabase("/nonexistent/path", "re")

	assert.Error(t, err)
	assert.Nil(t, db)
	assert.Contains(t, err.Error(), "database path does not exist")
}

func TestGetMonster_ByName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	monster, err := db.GetMonster("Poring")

	require.NoError(t, err)
	require.NotNil(t, monster)
	assert.Equal(t, 1002, monster.ID)
	assert.Equal(t, "Poring", monster.Name)
	assert.Equal(t, "PORING", monster.AegisName)
	assert.Equal(t, 1, monster.Level)
	assert.Equal(t, 55, monster.HP)
	assert.Equal(t, "Small", monster.Size)
	assert.Equal(t, "Plant", monster.Race)
	assert.Equal(t, "Water", monster.Element)
}

func TestGetMonster_ByAegisName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	monster, err := db.GetMonster("SCORPION")

	require.NoError(t, err)
	require.NotNil(t, monster)
	assert.Equal(t, 1001, monster.ID)
	assert.Equal(t, "Scorpion", monster.Name)
	assert.Equal(t, 16, monster.Level)
	assert.Equal(t, "Fire", monster.Element)
}

func TestGetMonster_ByID(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	monster, err := db.GetMonster("1002")

	require.NoError(t, err)
	require.NotNil(t, monster)
	assert.Equal(t, "Poring", monster.Name)
}

func TestGetMonster_NotFound(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	monster, err := db.GetMonster("NonexistentMonster")

	assert.Error(t, err)
	assert.Nil(t, monster)
	assert.Contains(t, err.Error(), "monster not found")
}

func TestGetItem_ByName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	item, err := db.GetItem("Jellopy")

	require.NoError(t, err)
	require.NotNil(t, item)
	assert.Equal(t, 909, item.ID)
	assert.Equal(t, "Jellopy", item.Name)
	assert.Equal(t, "Jellopy", item.AegisName)
	assert.Equal(t, "Etc", item.Type)
	assert.Equal(t, 6, item.Buy)
}

func TestGetItem_ByAegisName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	item, err := db.GetItem("Jellopy")

	require.NoError(t, err)
	require.NotNil(t, item)
	assert.Equal(t, 909, item.ID)
}

func TestGetItem_ByID(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	item, err := db.GetItem("909")

	require.NoError(t, err)
	require.NotNil(t, item)
	assert.Equal(t, "Jellopy", item.Name)
}

func TestGetItem_NotFound(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	item, err := db.GetItem("NonexistentItem")

	assert.Error(t, err)
	assert.Nil(t, item)
	assert.Contains(t, err.Error(), "item not found")
}

func TestGetMonstersDropping_Success(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	sources, err := db.GetMonstersDropping("Jellopy")

	require.NoError(t, err)
	assert.Len(t, sources, 2)

	monsterNames := make(map[string]bool)
	for _, source := range sources {
		monsterNames[source.MonsterName] = true
		assert.Equal(t, "Jellopy", source.ItemName)
		assert.Greater(t, source.DropRate, 0)
	}

	assert.True(t, monsterNames["Poring"])
	assert.True(t, monsterNames["Scorpion"])
}

func TestGetMonstersDropping_NoResults(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	sources, err := db.GetMonstersDropping("NonexistentItem")

	require.NoError(t, err)
	assert.Empty(t, sources)
}

func TestSearchMonsters_ByName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		Name: "poring",
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Poring", results[0].Name)
}

func TestSearchMonsters_ByLevel(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		MinLevel: 10,
		MaxLevel: 20,
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Scorpion", results[0].Name)
}

func TestSearchMonsters_ByElement(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		Elements: []string{"Water"},
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Poring", results[0].Name)
}

func TestSearchMonsters_ByRace(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		Races: []string{"Insect"},
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Scorpion", results[0].Name)
}

func TestSearchMonsters_BySize(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		Sizes: []string{"Small"},
	})

	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestSearchMonsters_WithLimit(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchMonsters(MonsterSearchQuery{
		Limit: 1,
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
}

func TestSearchItems_ByName(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchItems(ItemSearchQuery{
		Name: "jel",
	})

	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "Jellopy", results[0].Name)
}

func TestSearchItems_ByType(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchItems(ItemSearchQuery{
		Type: "Etc",
	})

	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestSearchItems_WithLimit(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	results, err := db.SearchItems(ItemSearchQuery{
		Limit: 2,
	})

	require.NoError(t, err)
	assert.LessOrEqual(t, len(results), 2)
}

func TestMonsterDrops_Parsing(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	monster, err := db.GetMonster("Poring")
	require.NoError(t, err)

	assert.Len(t, monster.Drops, 3)

	dropMap := make(map[string]int)
	for _, drop := range monster.Drops {
		dropMap[drop.Item] = drop.Rate
	}

	assert.Equal(t, 7000, dropMap["Jellopy"])
	assert.Equal(t, 1000, dropMap["Apple"])
	assert.Equal(t, 1, dropMap["Poring_Card"])
}

func TestDropIndex_BuildCorrectly(t *testing.T) {
	db, err := LoadDatabase(getTestFixturePath(), "re")
	require.NoError(t, err)

	sources, err := db.GetMonstersDropping("Scorpion's_Tail")
	require.NoError(t, err)

	assert.Len(t, sources, 1)
	assert.Equal(t, "Scorpion", sources[0].MonsterName)
	assert.Equal(t, 2750, sources[0].DropRate)
}
