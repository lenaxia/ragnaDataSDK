package database

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getTestFixturesPath() string {
	return filepath.Join("..", "..", "test", "fixtures", "re")
}

func TestLoadMonsters_ValidFile(t *testing.T) {
	fixturePath := filepath.Join(getTestFixturesPath(), "mob_db.yml")

	monsters, err := LoadMonsters(fixturePath)

	require.NoError(t, err, "Should load without errors")
	assert.NotEmpty(t, monsters, "Should have monsters")

	t.Logf("Loaded %d monsters successfully", len(monsters))
}

func TestLoadMonsters_FindPoring(t *testing.T) {
	fixturePath := filepath.Join(getTestFixturesPath(), "mob_db.yml")

	monsters, err := LoadMonsters(fixturePath)
	require.NoError(t, err)

	poring := findMonsterByID(monsters, 1002)
	require.NotNil(t, poring, "Should find Poring (ID 1002)")

	assert.Equal(t, "PORING", poring.AegisName)
	assert.Equal(t, "Poring", poring.Name)
	assert.Equal(t, 1, poring.Level)
	assert.Equal(t, 55, poring.HP)
	assert.Equal(t, "Water", poring.Element)
	assert.Equal(t, 1, poring.ElementLevel)
	assert.Equal(t, "Medium", poring.Size)
	assert.Equal(t, "Plant", poring.Race)
}

func TestLoadMonsters_FindScorpion(t *testing.T) {
	fixturePath := filepath.Join(getTestFixturesPath(), "mob_db.yml")

	monsters, err := LoadMonsters(fixturePath)
	require.NoError(t, err)

	scorpion := findMonsterByID(monsters, 1001)
	require.NotNil(t, scorpion, "Should find Scorpion (ID 1001)")

	assert.Equal(t, "SCORPION", scorpion.AegisName)
	assert.Equal(t, "Scorpion", scorpion.Name)
	assert.Equal(t, 16, scorpion.Level)
	assert.Equal(t, 136, scorpion.HP)
	assert.Equal(t, "Fire", scorpion.Element)
	assert.Equal(t, "Insect", scorpion.Race)
}

func TestLoadMonsters_VerifyDrops(t *testing.T) {
	fixturePath := filepath.Join(getTestFixturesPath(), "mob_db.yml")

	monsters, err := LoadMonsters(fixturePath)
	require.NoError(t, err)

	poring := findMonsterByID(monsters, 1002)
	require.NotNil(t, poring)

	assert.NotEmpty(t, poring.Drops, "Poring should have drops")

	jellopFound := false
	for _, drop := range poring.Drops {
		if drop.Item == "Jellopy" {
			jellopFound = true
			assert.Equal(t, 7000, drop.Rate, "Jellopy should have 70% drop rate (7000/10000)")
		}
	}
	assert.True(t, jellopFound, "Poring should drop Jellopy")
}

func TestLoadMonsters_InvalidFile(t *testing.T) {
	_, err := LoadMonsters("/nonexistent/path/mob_db.yml")

	assert.Error(t, err, "Should error on missing file")
	assert.Contains(t, err.Error(), "Load error")
	assert.Contains(t, err.Error(), "failed to read file")
}

func TestLoadMonsters_InvalidYAML(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "invalid*.yml")
	require.NoError(t, err)
	defer os.Remove(tmpfile.Name())

	_, err = tmpfile.Write([]byte("invalid: yaml: content: [[["))
	require.NoError(t, err)
	tmpfile.Close()

	_, err = LoadMonsters(tmpfile.Name())

	assert.Error(t, err, "Should error on invalid YAML")
	assert.Contains(t, err.Error(), "Parse error")
	assert.Contains(t, err.Error(), "failed to parse YAML")
}

func TestValidateMonster_Valid(t *testing.T) {
	monster := &Monster{
		ID:           1002,
		Name:         "Poring",
		AegisName:    "PORING",
		Level:        1,
		HP:           55,
		Element:      "Water",
		ElementLevel: 1,
		Size:         "Small",
		Race:         "Plant",
	}

	err := validateMonster(monster)
	assert.NoError(t, err, "Valid monster should pass validation")
}

func TestValidateMonster_MissingID(t *testing.T) {
	monster := &Monster{
		Name: "Test Monster",
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID is required")
}

func TestValidateMonster_MissingName(t *testing.T) {
	monster := &Monster{
		ID: 1,
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Name is required")
}

func TestValidateMonster_InvalidElement(t *testing.T) {
	monster := &Monster{
		ID:      1,
		Name:    "Test Monster",
		Element: "InvalidElement",
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Element")
}

func TestValidateMonster_InvalidSize(t *testing.T) {
	monster := &Monster{
		ID:   1,
		Name: "Test Monster",
		Size: "Huge",
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Size")
}

func TestValidateMonster_NegativeLevel(t *testing.T) {
	monster := &Monster{
		ID:    1,
		Name:  "Test Monster",
		Level: -1,
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Level cannot be negative")
}

func TestValidateMonster_NegativeHP(t *testing.T) {
	monster := &Monster{
		ID:   1,
		Name: "Test Monster",
		HP:   -10,
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "HP cannot be negative")
}

func TestValidateMonster_AllowsZeroHP(t *testing.T) {
	monster := &Monster{
		ID:   1,
		Name: "Test Monster",
		HP:   0,
	}

	err := validateMonster(monster)
	assert.NoError(t, err, "Zero HP should be allowed for special NPCs")
}

func TestValidateMonster_AllowsEmptyElementAndSize(t *testing.T) {
	monster := &Monster{
		ID:   1,
		Name: "Test Monster",
	}

	err := validateMonster(monster)
	assert.NoError(t, err, "Empty element and size should be allowed")
}

func findMonsterByID(monsters []Monster, id int) *Monster {
	for i := range monsters {
		if monsters[i].ID == id {
			return &monsters[i]
		}
	}
	return nil
}

func BenchmarkLoadMonsters(b *testing.B) {
	fixturePath := filepath.Join(getTestFixturesPath(), "mob_db.yml")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := LoadMonsters(fixturePath)
		if err != nil {
			b.Fatal(err)
		}
	}
}
