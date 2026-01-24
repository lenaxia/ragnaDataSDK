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

func TestFindCommand_Basic(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	cmd := newFindCommand()
	cmd.SetArgs([]string{charFile})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Suitable Monsters")
}

func TestFindCommand_WithFilters(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	cmd := newFindCommand()
	cmd.SetArgs([]string{charFile, "--min-success", "80", "--max-level", "50"})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)
}

func TestFindCommand_JSONOutput(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	jsonOutput = true
	defer func() { jsonOutput = false }()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	cmd := newFindCommand()
	cmd.SetArgs([]string{charFile})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	require.NoError(t, err)

	var results []ragnarokSDK.SuitableMonster
	err = json.Unmarshal(buf.Bytes(), &results)
	require.NoError(t, err)
}

func TestFindCommand_SaveOutput(t *testing.T) {
	setupTestSDK(t)
	defer cleanupTestSDK()

	charFile := createTestCharacterFile(t)
	defer os.Remove(charFile)

	outputFile := "test_find_output.csv"
	defer os.Remove(outputFile)

	cmd := newFindCommand()
	cmd.SetArgs([]string{charFile, "--format", "csv", "--output", outputFile})

	err := cmd.Execute()
	require.NoError(t, err)

	_, err = os.Stat(outputFile)
	assert.NoError(t, err)
}
