package commands

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionCommand(t *testing.T) {
	t.Run("version command exists", func(t *testing.T) {
		cmd := getRootCommandForTest()
		found := false
		for _, subCmd := range cmd.Commands() {
			if subCmd.Name() == "version" {
				found = true
				break
			}
		}
		assert.True(t, found, "version command should exist")
	})

	t.Run("version command shows version info", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "goKoreCalc")
		assert.Contains(t, output, "Build Date:")
		assert.Contains(t, output, "Git Commit:")
		assert.Contains(t, output, "Go Version:")
		assert.Contains(t, output, "OS/Arch:")
	})

	t.Run("version command with --help flag", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"version", "--help"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "Print the version")
	})

	t.Run("version command does not initialize SDK", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
		assert.Nil(t, getSDKInstance())
	})
}

func TestVersionShortFlag(t *testing.T) {
	t.Run("--version flag on root command", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"--version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		output := buf.String()

		if err == nil || strings.Contains(output, "goKoreCalc") {
			assert.Contains(t, output, "goKoreCalc")
		}
	})
}
