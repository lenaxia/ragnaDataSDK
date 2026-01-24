# User Story 7.1: Basic CLI Tool Structure

**Epic:** Epic 7 - CLI Tools, Examples & Production Deployment  
**Story ID:** US-7.1  
**Status:** Not Started  
**Priority:** Critical (P0)  
**Effort Estimate:** 2 days  
**Dependencies:** Epic 6 (SDK API Layer)

---

## Related Documents

- **Epic:** [EPIC-07-cli-examples-deployment.md](../EPIC-07-cli-examples-deployment.md)
- **SDK API LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **HLD:** [SDK Pure Data Design](../../design/2026-01-22_01_sdk_pure_data_design.md)

---

## User Story Statement

**As a** CLI user  
**I want to** use goKoreCalc from the command line  
**So that** I can analyze monsters and matchups without writing code

---

## Context & Background

The CLI tool provides a user-friendly interface to the goKoreCalcSDK library. It enables users to:

1. **Query monster information** quickly from terminal
2. **Analyze combat matchups** with simple commands
3. **Find suitable hunting targets** based on character stats
4. **Search for item drop sources** efficiently
5. **Use in scripts** via JSON output mode

**Key Design Considerations:**
- Follow Go CLI best practices (cobra framework)
- Support both interactive and non-interactive modes
- Provide clear, actionable error messages
- Enable piping and scripting with JSON output
- Load configuration from files to avoid repetition
- Use colored output for better readability (optional)

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** CLI binary builds successfully
  - `go build -o gokorecalc ./cmd/gokorecalc` creates executable
  - Binary runs on Linux, macOS, Windows
  - Cross-compilation works for all platforms
  
- [ ] **AC2:** Help text shows available commands
  - `gokorecalc --help` displays usage information
  - Lists all available commands
  - Shows global flags
  - Provides examples
  
- [ ] **AC3:** Version flag shows SDK version
  - `gokorecalc --version` prints version info
  - Includes build date and commit hash
  - Shows Go version used to build
  
- [ ] **AC4:** Config file support
  - Loads config from `~/.gokorecalc/config.yaml`
  - `--config <path>` flag overrides default location
  - Validates config file format
  - Provides clear errors for invalid config
  
- [ ] **AC5:** Proper exit codes
  - Exit 0 on success
  - Exit 1 on error
  - Exit 2 on usage error
  - Scriptable error handling
  
- [ ] **AC6:** Colored output
  - Success messages in green
  - Errors in red
  - Warnings in yellow
  - Disable with `--no-color` flag
  - Auto-disable when piped
  
- [ ] **AC7:** Interactive and non-interactive modes
  - Non-interactive: standard CLI commands
  - Interactive: REPL mode with prompts
  - Detect TTY to choose mode automatically

### Quality Requirements

- [ ] **AC8:** Fast startup time
  - CLI starts in <100ms
  - Lazy-load SDK only when needed
  - Cache compiled configs
  
- [ ] **AC9:** Clear error messages
  - User-friendly error descriptions
  - Suggest corrections for typos
  - Include context in errors
  
- [ ] **AC10:** Cross-platform compatibility
  - Works on Linux, macOS, Windows
  - Path handling works on all platforms
  - Terminal colors work correctly

---

## Technical Implementation Guide

### Step 1: Project Structure

```
cmd/
  gokorecalc/
    main.go              # Entry point
    commands/
      root.go            # Root command setup
      monster.go         # Monster command
      matchup.go         # Matchup command
      find.go            # Find command
      drops.go           # Drops command
      item.go            # Item command
      interactive.go     # Interactive mode
      config.go          # Config management
    config/
      config.go          # Config loading
      defaults.go        # Default values
    output/
      formatter.go       # Output formatting
      table.go           # Table output
      json.go            # JSON output
    version/
      version.go         # Version info
```

### Step 2: Main Entry Point

**File:** `cmd/gokorecalc/main.go`

```go
package main

import (
	"fmt"
	"os"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

### Step 3: Root Command Setup

**File:** `cmd/gokorecalc/commands/root.go`

```go
package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	
	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
)

var (
	cfgFile string
	sdk     *ragnarokSDK.SDK
	verbose bool
	noColor bool
	jsonOutput bool
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gokorecalc",
	Short: "Ragnarok Online Combat Calculator CLI",
	Long: `goKoreCalc is a command-line tool for analyzing Ragnarok Online combat matchups.
	
It provides commands to query monster information, analyze combat effectiveness,
find suitable hunting targets, and search for item drop sources.

Examples:
  gokorecalc monster Poring
  gokorecalc matchup character.json "Orc Warrior"
  gokorecalc find character.json --min-success 80
  gokorecalc drops Jellopy`,
	
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Initialize SDK only when needed
		if cmd.Name() == "help" || cmd.Name() == "version" || cmd.Name() == "config" {
			return nil
		}
		return initSDK()
	},
	
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if sdk != nil {
			return sdk.Close()
		}
		return nil
	},
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", 
		"config file (default is $HOME/.gokorecalc/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, 
		"verbose output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, 
		"disable colored output")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, 
		"output in JSON format")
	
	// Bind to viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("no_color", rootCmd.PersistentFlags().Lookup("no-color"))
	viper.BindPFlag("json_output", rootCmd.PersistentFlags().Lookup("json"))
}

// initConfig reads in config file and ENV variables
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not find home directory: %v\n", err)
			return
		}

		// Search config in home directory with name ".gokorecalc"
		configDir := filepath.Join(home, ".gokorecalc")
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Read in environment variables that match
	viper.SetEnvPrefix("GOKORE")
	viper.AutomaticEnv()

	// If a config file is found, read it in
	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
		}
	}
	
	// Set defaults
	setDefaults()
}

func setDefaults() {
	viper.SetDefault("database.mode", "re")
	viper.SetDefault("database.region", "iro")
	viper.SetDefault("defaults.min_success_rate", 70)
	viper.SetDefault("defaults.max_results", 20)
	viper.SetDefault("output.format", "table")
	viper.SetDefault("output.color", true)
}

// initSDK initializes the SDK from config
func initSDK() error {
	dbPath := viper.GetString("database.path")
	if dbPath == "" {
		return fmt.Errorf("database path not configured. Set via config file or GOKORE_DATABASE_PATH")
	}
	
	// Expand home directory
	if dbPath[:2] == "~/" {
		home, _ := os.UserHomeDir()
		dbPath = filepath.Join(home, dbPath[2:])
	}
	
	config := ragnarokSDK.Config{
		RathenaDBPath: dbPath,
		Mode:          ragnarokSDK.FormulaMode(viper.GetString("database.mode")),
		Region:        viper.GetString("database.region"),
		Cache: ragnarokSDK.CacheConfig{
			Enabled: true,
			MaxSize: 1000,
		},
	}
	
	var err error
	sdk, err = ragnarokSDK.NewSDK(config)
	if err != nil {
		return fmt.Errorf("failed to initialize SDK: %w", err)
	}
	
	return nil
}

// GetSDK returns the initialized SDK instance
func GetSDK() *ragnarokSDK.SDK {
	return sdk
}

// IsJSONOutput returns true if JSON output is requested
func IsJSONOutput() bool {
	return jsonOutput || viper.GetString("output.format") == "json"
}

// IsColorEnabled returns true if colored output is enabled
func IsColorEnabled() bool {
	if noColor {
		return false
	}
	// Auto-detect if stdout is a terminal
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
```

### Step 4: Version Command

**File:** `cmd/gokorecalc/commands/version.go`

```go
package commands

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
	
	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  `Print the version number, build date, and commit hash of gokorecalc`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("goKoreCalc %s\n", version.Version)
		fmt.Printf("  Build Date: %s\n", version.BuildDate)
		fmt.Printf("  Git Commit: %s\n", version.GitCommit)
		fmt.Printf("  Go Version: %s\n", runtime.Version())
		fmt.Printf("  OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
```

**File:** `cmd/gokorecalc/version/version.go`

```go
package version

var (
	// Version is the semantic version
	Version = "1.0.0"
	
	// BuildDate is the date when the binary was built
	BuildDate = "unknown"
	
	// GitCommit is the git commit hash
	GitCommit = "unknown"
)
```

### Step 5: Config Command

**File:** `cmd/gokorecalc/commands/config_cmd.go`

```go
package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage CLI configuration",
	Long:  `View and modify gokorecalc configuration settings`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Current Configuration:")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		
		if viper.ConfigFileUsed() != "" {
			fmt.Printf("Config File: %s\n\n", viper.ConfigFileUsed())
		} else {
			fmt.Println("Config File: (none)\n")
		}
		
		fmt.Printf("Database:\n")
		fmt.Printf("  Path:   %s\n", viper.GetString("database.path"))
		fmt.Printf("  Mode:   %s\n", viper.GetString("database.mode"))
		fmt.Printf("  Region: %s\n\n", viper.GetString("database.region"))
		
		fmt.Printf("Defaults:\n")
		fmt.Printf("  Min Success Rate: %d%%\n", viper.GetInt("defaults.min_success_rate"))
		fmt.Printf("  Max Results:      %d\n\n", viper.GetInt("defaults.max_results"))
		
		fmt.Printf("Output:\n")
		fmt.Printf("  Format: %s\n", viper.GetString("output.format"))
		fmt.Printf("  Color:  %v\n", viper.GetBool("output.color"))
	},
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create default configuration file",
	Run: func(cmd *cobra.Command, args []string) {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not find home directory: %v\n", err)
			os.Exit(1)
		}
		
		configDir := filepath.Join(home, ".gokorecalc")
		configFile := filepath.Join(configDir, "config.yaml")
		
		// Create directory if it doesn't exist
		if err := os.MkdirAll(configDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not create config directory: %v\n", err)
			os.Exit(1)
		}
		
		// Check if config already exists
		if _, err := os.Stat(configFile); err == nil {
			fmt.Fprintf(os.Stderr, "Config file already exists: %s\n", configFile)
			fmt.Fprintf(os.Stderr, "Use 'gokorecalc config reset' to overwrite\n")
			os.Exit(1)
		}
		
		// Write default config
		defaultConfig := `# goKoreCalc Configuration File

database:
  path: ~/personal/rathena/db  # Path to rAthena database
  mode: re                     # Formula mode: "re" (Renewal) or "pre-re" (Classic)
  region: iro                  # Regional formulas: "iro", "kro", "jro"

defaults:
  character: ~/.gokorecalc/characters/main.json  # Default character file
  min_success_rate: 70         # Minimum success rate for monster search
  max_results: 20              # Maximum results to display

output:
  format: table                # Output format: "table", "json", "csv"
  color: true                  # Enable colored output
  verbose: false               # Show detailed information
`
		
		if err := os.WriteFile(configFile, []byte(defaultConfig), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not write config file: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("✓ Created config file: %s\n", configFile)
		fmt.Println("\nEdit the file to customize your settings.")
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configInitCmd)
}
```

---

## Test Coverage Requirements

### Unit Tests

**File:** `cmd/gokorecalc/commands/root_test.go`

```go
package commands

import (
	"testing"
	
	"github.com/stretchr/testify/assert"
)

func TestRootCommand(t *testing.T) {
	t.Run("help flag works", func(t *testing.T) {
		rootCmd.SetArgs([]string{"--help"})
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})
	
	t.Run("version flag works", func(t *testing.T) {
		rootCmd.SetArgs([]string{"--version"})
		err := rootCmd.Execute()
		assert.NoError(t, err)
	})
	
	t.Run("invalid flag returns error", func(t *testing.T) {
		rootCmd.SetArgs([]string{"--invalid-flag"})
		err := rootCmd.Execute()
		assert.Error(t, err)
	})
}

func TestConfigLoading(t *testing.T) {
	t.Run("loads default config", func(t *testing.T) {
		initConfig()
		assert.Equal(t, "re", viper.GetString("database.mode"))
		assert.Equal(t, "iro", viper.GetString("database.region"))
	})
	
	t.Run("respects config file", func(t *testing.T) {
		// Test with custom config
		cfgFile = "testdata/test-config.yaml"
		initConfig()
		// Verify custom values loaded
	})
}

func TestIsColorEnabled(t *testing.T) {
	t.Run("disabled with --no-color", func(t *testing.T) {
		noColor = true
		assert.False(t, IsColorEnabled())
	})
	
	t.Run("auto-detects terminal", func(t *testing.T) {
		noColor = false
		// Result depends on whether test is run in terminal
		_ = IsColorEnabled()
	})
}
```

### Integration Tests

**File:** `cmd/gokorecalc/commands/integration_test.go`

```go
package commands

import (
	"bytes"
	"os"
	"testing"
	
	"github.com/stretchr/testify/assert"
)

func TestCLIIntegration(t *testing.T) {
	// Set up test database path
	os.Setenv("GOKORE_DATABASE_PATH", "../../testdata/rathena-db")
	defer os.Unsetenv("GOKORE_DATABASE_PATH")
	
	t.Run("full command execution", func(t *testing.T) {
		// Redirect stdout
		oldStdout := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w
		
		// Execute command
		rootCmd.SetArgs([]string{"monster", "Poring"})
		err := rootCmd.Execute()
		
		// Restore stdout
		w.Close()
		os.Stdout = oldStdout
		
		// Check output
		var buf bytes.Buffer
		buf.ReadFrom(r)
		
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "Poring")
	})
}
```

---

## API Examples

### Basic Usage

```bash
# Show help
gokorecalc --help

# Show version
gokorecalc --version

# Initialize config
gokorecalc config init

# Show current config
gokorecalc config show

# Use custom config
gokorecalc --config /path/to/config.yaml monster Poring

# Enable verbose output
gokorecalc -v monster Poring

# JSON output
gokorecalc --json monster Poring

# Disable colors
gokorecalc --no-color monster Poring
```

### Scripting Examples

```bash
#!/bin/bash

# Get monster info as JSON
MONSTER_DATA=$(gokorecalc --json monster "Orc Warrior")

# Parse JSON with jq
MONSTER_HP=$(echo $MONSTER_DATA | jq -r '.hp')
echo "Orc Warrior HP: $MONSTER_HP"

# Check exit code
if gokorecalc monster "NonExistent" 2>/dev/null; then
    echo "Monster found"
else
    echo "Monster not found (exit code: $?)"
fi
```

---

## Definition of Done

- [ ] CLI binary builds successfully on all platforms
- [ ] All commands show help text correctly
- [ ] Version command displays correct information
- [ ] Config file loads and validates correctly
- [ ] Exit codes work as specified
- [ ] Colored output works and can be disabled
- [ ] Unit tests pass (>85% coverage)
- [ ] Integration tests pass
- [ ] Documentation complete
- [ ] Code reviewed and approved

---

## Notes

- Use `github.com/spf13/cobra` for CLI framework
- Use `github.com/spf13/viper` for configuration
- Use `github.com/fatih/color` for colored output
- Follow POSIX CLI conventions
- Support both long and short flags where appropriate
- Provide clear error messages with suggestions
