package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatchupCommand_WithFile(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	cmd := newMatchupCommand()
	cmd.SetArgs([]string{charFile, "Poring"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Matchup Analysis")
	assert.Contains(t, output, "Success Rate")
	assert.Contains(t, output, "Time to Kill")
}

func TestMatchupCommand_WithInlineFlags(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	cmd := newMatchupCommand()
	cmd.SetArgs([]string{
		"--level", "30",
		"--str", "40",
		"--agi", "30",
		"--vit", "25",
		"--int", "10",
		"--dex", "30",
		"--luk", "10",
		"--weapon-id", "1104",
		"Poring",
	})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Success Rate")
}

func TestMatchupCommand_JSONOutput(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	jsonOutput = true
	defer func() { jsonOutput = false }()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	cmd := newMatchupCommand()
	cmd.SetArgs([]string{charFile, "Poring"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	var result ragnarokSDK.MatchupResult
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)
	assert.Greater(t, result.SuccessRate, 0.0)
}

func TestMatchupCommand_SaveOutput(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	outputFile := "test_matchup_output.json"
	defer os.Remove(outputFile)

	cmd := newMatchupCommand()
	cmd.SetArgs([]string{charFile, "Poring", "--output", outputFile})

	err := cmd.Execute()
	require.NoError(t, err)

	_, err = os.Stat(outputFile)
	assert.NoError(t, err)
}

func createTestCharacterFile(t *testing.T) string {
	char := map[string]interface{}{
		"base_level": 30,
		"job_level":  20,
		"job_class":  "Swordman",
		"str":        40,
		"agi":        30,
		"vit":        25,
		"int":        10,
		"dex":        30,
		"luk":        10,
		"max_hp":     1500,
		"equipment": map[string]interface{}{
			"weapon": map[string]interface{}{
				"id": 1104,
			},
		},
	}

	data, err := json.Marshal(char)
	require.NoError(t, err)

	file, err := os.CreateTemp("", "char_*.json")
	require.NoError(t, err)

	_, err = file.Write(data)
	require.NoError(t, err)

	file.Close()
	return file.Name()
}
