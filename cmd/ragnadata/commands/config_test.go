package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigCommand(t *testing.T) {
	t.Run("config command exists", func(t *testing.T) {
		cmd := getRootCommandForTest()
		found := false
		for _, subCmd := range cmd.Commands() {
			if subCmd.Name() == "config" {
				found = true
				break
			}
		}
		assert.True(t, found, "config command should exist")
	})

	t.Run("config command has subcommands", func(t *testing.T) {
		cmd := getRootCommandForTest()
		var configCmd *cobra.Command
		for _, subCmd := range cmd.Commands() {
			if subCmd.Name() == "config" {
				configCmd = subCmd
				break
			}
		}
		require.NotNil(t, configCmd)

		hasShow := false
		hasInit := false
		for _, subCmd := range configCmd.Commands() {
			if subCmd.Name() == "show" {
				hasShow = true
			}
			if subCmd.Name() == "init" {
				hasInit = true
			}
		}
		assert.True(t, hasShow, "config should have show subcommand")
		assert.True(t, hasInit, "config should have init subcommand")
	})

	t.Run("config show displays current configuration", func(t *testing.T) {
		resetViper()
		viper.Set("database.path", "/test/path")
		viper.Set("database.mode", "re")
		viper.Set("database.region", "iro")

		showCmd := newConfigShowCommand()

		buf := new(bytes.Buffer)
		showCmd.SetOut(buf)
		showCmd.SetErr(buf)

		err := showCmd.Execute()
		require.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "Current Configuration")
		assert.Contains(t, output, "/test/path")
		assert.Contains(t, output, "re")
		assert.Contains(t, output, "iro")
	})

	t.Run("config init creates default config file", func(t *testing.T) {
		tmpHome := t.TempDir()
		os.Setenv("HOME", tmpHome)
		defer os.Unsetenv("HOME")

		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"config", "init"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)

		configFile := filepath.Join(tmpHome, ".gokorecalc", "config.yaml")
		assert.FileExists(t, configFile)

		content, err := os.ReadFile(configFile)
		require.NoError(t, err)
		assert.Contains(t, string(content), "database:")
		assert.Contains(t, string(content), "mode: re")
	})

	t.Run("config init fails if file already exists", func(t *testing.T) {
		tmpHome := t.TempDir()
		os.Setenv("HOME", tmpHome)
		defer os.Unsetenv("HOME")

		configDir := filepath.Join(tmpHome, ".gokorecalc")
		configFile := filepath.Join(configDir, "config.yaml")
		err := os.MkdirAll(configDir, 0755)
		require.NoError(t, err)
		err = os.WriteFile(configFile, []byte("existing"), 0644)
		require.NoError(t, err)

		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"config", "init"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err = cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, buf.String(), "already exists")
	})

	t.Run("config show with no config file", func(t *testing.T) {
		resetViper()

		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"config", "show"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "(none)")
	})

	t.Run("config command does not initialize SDK", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"config", "show"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
		assert.Nil(t, getSDKInstance())
	})
}
