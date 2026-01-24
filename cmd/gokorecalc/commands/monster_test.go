package commands

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMonsterCommand_ByName(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{"Poring"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Poring")
	assert.Contains(t, output, "ID:")
	assert.Contains(t, output, "Level:")
}

func TestMonsterCommand_ByID(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{"1002"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "1002")
}

func TestMonsterCommand_JSONOutput(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	jsonOutput = true
	defer func() { jsonOutput = false }()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{"Poring"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	var monster ragnarokSDK.MonsterInfo
	err = json.Unmarshal(buf.Bytes(), &monster)
	require.NoError(t, err)
	assert.Equal(t, "Poring", monster.Name)
}

func TestMonsterCommand_ListWithWildcard(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{"Por*", "--list"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Poring")
}

func TestMonsterCommand_NotFound(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{"NonexistentMonster"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	assert.Error(t, err)
}

func TestMonsterCommand_NoArguments(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMonsterCommand()
	cmd.SetArgs([]string{})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	assert.Error(t, err)
}

func setupTestSDK(t *testing.T) {
	dbPath := getTestDatabasePath()
	config := ragnarokSDK.Config{
		RathenaDBPath: dbPath,
		Mode:          ragnarokSDK.FormulaModeRenewal,
		Region:        "iro",
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 100,
		},
	}

	var err error
	sdk, err = ragnarokSDK.NewSDK(config)
	require.NoError(t, err, "Failed to initialize test SDK")
}

func cleanupTestSDK() {
	if sdk != nil {
		sdk.Close()
		sdk = nil
	}
}

func getTestDatabasePath() string {
	return "../../../test/fixtures"
}
