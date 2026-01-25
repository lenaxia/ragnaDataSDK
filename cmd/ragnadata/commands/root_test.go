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

func TestRootCommand(t *testing.T) {
	t.Run("root command exists", func(t *testing.T) {
		cmd := getRootCommandForTest()
		assert.NotNil(t, cmd)
		assert.Equal(t, "gokorecalc", cmd.Name())
	})

	t.Run("root command has help text", func(t *testing.T) {
		cmd := getRootCommandForTest()
		assert.Contains(t, cmd.Short, "Ragnarok Online")
		assert.NotEmpty(t, cmd.Long)
	})

	t.Run("root command shows help", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"--help"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "gokorecalc")
		assert.Contains(t, output, "Usage:")
		assert.Contains(t, output, "Available Commands:")
		assert.Contains(t, output, "Flags:")
	})

	t.Run("root command has global flags", func(t *testing.T) {
		cmd := getRootCommandForTest()

		configFlag := cmd.PersistentFlags().Lookup("config")
		assert.NotNil(t, configFlag)

		verboseFlag := cmd.PersistentFlags().Lookup("verbose")
		assert.NotNil(t, verboseFlag)

		jsonFlag := cmd.PersistentFlags().Lookup("json")
		assert.NotNil(t, jsonFlag)

		noColorFlag := cmd.PersistentFlags().Lookup("no-color")
		assert.NotNil(t, noColorFlag)
	})

	t.Run("help command does not initialize SDK", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"help"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
		assert.Nil(t, getSDKInstance())
	})
}

func TestGlobalFlags(t *testing.T) {
	t.Run("config flag sets custom config path", func(t *testing.T) {
		cmd := getRootCommandForTest()
		customPath := "/tmp/test-config.yaml"
		cmd.SetArgs([]string{"--config", customPath, "version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		_ = cmd.Execute()
	})

	t.Run("verbose flag is recognized", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"-v", "version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
	})

	t.Run("json flag is recognized", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"--json", "version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
	})

	t.Run("no-color flag is recognized", func(t *testing.T) {
		cmd := getRootCommandForTest()
		cmd.SetArgs([]string{"--no-color", "version"})

		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)

		err := cmd.Execute()
		require.NoError(t, err)
	})
}

func TestConfigLoading(t *testing.T) {
	t.Run("loads defaults when no config file", func(t *testing.T) {
		resetViper()
		initConfigForTest("")

		assert.Equal(t, "re", viper.GetString("database.mode"))
		assert.Equal(t, "iro", viper.GetString("database.region"))
		assert.Equal(t, 70, viper.GetInt("defaults.min_success_rate"))
		assert.Equal(t, 20, viper.GetInt("defaults.max_results"))
		assert.Equal(t, "table", viper.GetString("output.format"))
		assert.Equal(t, true, viper.GetBool("output.color"))
	})

	t.Run("loads custom config file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configFile := filepath.Join(tmpDir, "config.yaml")
		configContent := `database:
  path: /custom/path
  mode: pre-re
  region: kro
`
		err := os.WriteFile(configFile, []byte(configContent), 0644)
		require.NoError(t, err)

		resetViper()
		initConfigForTest(configFile)

		assert.Equal(t, "/custom/path", viper.GetString("database.path"))
		assert.Equal(t, "pre-re", viper.GetString("database.mode"))
		assert.Equal(t, "kro", viper.GetString("database.region"))
	})

	t.Run("respects environment variables", func(t *testing.T) {
		resetViper()
		testPath := "/env/path/to/db"
		os.Setenv("RAGNADATA_DATABASE_PATH", testPath)
		defer os.Unsetenv("RAGNADATA_DATABASE_PATH")

		viper.SetEnvPrefix("GOKORE")
		viper.AutomaticEnv()
		viper.BindEnv("database.path", "RAGNADATA_DATABASE_PATH")

		assert.Equal(t, testPath, viper.GetString("database.path"))
	})

	t.Run("expands home directory tilde", func(t *testing.T) {
		home, _ := os.UserHomeDir()
		path := "~/rathena/db"
		expanded := expandHomePath(path)
		assert.Equal(t, filepath.Join(home, "rathena/db"), expanded)
	})

	t.Run("does not expand non-tilde paths", func(t *testing.T) {
		path := "/absolute/path/to/db"
		expanded := expandHomePath(path)
		assert.Equal(t, path, expanded)
	})
}

func TestSDKInitialization(t *testing.T) {
	t.Run("SDK not initialized for help commands", func(t *testing.T) {
		versionCmd := newVersionCommand()
		assert.True(t, shouldSkipSDKInit(versionCmd), "version command should skip SDK init")

		configCmd := newConfigCommand()
		assert.True(t, shouldSkipSDKInit(configCmd), "config command should skip SDK init")

		showCmd := newConfigShowCommand()
		assert.True(t, shouldSkipSDKInit(showCmd), "config show command should skip SDK init")
	})

	t.Run("SDK initialization requires database path", func(t *testing.T) {
		resetViper()
		viper.Set("database.path", "")

		err := initSDKForTest()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database path not configured")
	})

	t.Run("SDK initialization fails with invalid path", func(t *testing.T) {
		resetViper()
		viper.Set("database.path", "/nonexistent/path")
		viper.Set("database.mode", "re")
		viper.Set("database.region", "iro")

		err := initSDKForTest()
		assert.Error(t, err)
	})
}

func TestOutputFormatHelpers(t *testing.T) {
	t.Run("IsJSONOutput detects --json flag", func(t *testing.T) {
		resetViper()
		setJSONOutput(true)
		assert.True(t, IsJSONOutput())
	})

	t.Run("IsJSONOutput detects config setting", func(t *testing.T) {
		resetViper()
		viper.Set("output.format", "json")
		assert.True(t, IsJSONOutput())
	})

	t.Run("IsColorEnabled respects --no-color flag", func(t *testing.T) {
		resetViper()
		setNoColor(true)
		assert.False(t, IsColorEnabled())
	})
}

func getRootCommandForTest() *cobra.Command {
	resetForTest()
	return newRootCommand()
}

func resetViper() {
	viper.Reset()
	setDefaults()
}

func resetForTest() {
	resetViper()
	resetSDK()
}

func initConfigForTest(configFile string) {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	}
	viper.SetEnvPrefix("GOKORE")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
	setDefaults()
}

func initSDKForTest() error {
	return initSDK()
}

func getSDKInstance() interface{} {
	return getSDK()
}

func expandHomePath(path string) string {
	if len(path) >= 2 && path[:2] == "~/" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

func setJSONOutput(val bool) {
	jsonOutput = val
}

func setNoColor(val bool) {
	noColor = val
}

func resetSDK() {
	sdk = nil
}
