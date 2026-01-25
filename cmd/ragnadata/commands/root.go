package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile    string
	sdk        *ragnarokSDK.SDK
	verbose    bool
	noColor    bool
	jsonOutput bool
)

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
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
			if shouldSkipSDKInit(cmd) {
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

	cobra.OnInitialize(func() { initConfigForCmd(cfgFile) })

	cmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default is $HOME/.gokorecalc/config.yaml)")
	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"verbose output")
	cmd.PersistentFlags().BoolVar(&noColor, "no-color", false,
		"disable colored output")
	cmd.PersistentFlags().BoolVar(&jsonOutput, "json", false,
		"output in JSON format")

	_ = viper.BindPFlag("verbose", cmd.PersistentFlags().Lookup("verbose"))
	_ = viper.BindPFlag("no_color", cmd.PersistentFlags().Lookup("no-color"))
	_ = viper.BindPFlag("json_output", cmd.PersistentFlags().Lookup("json"))

	cmd.AddCommand(newVersionCommand())
	cmd.AddCommand(newConfigCommand())

	return cmd
}

var rootCmd = newRootCommand()

func Execute() error {
	return rootCmd.Execute()
}

func initConfigForCmd(configFile string) {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: could not find home directory: %v\n", err)
			}
			return
		}

		configDir := filepath.Join(home, ".gokorecalc")
		viper.AddConfigPath(configDir)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.SetEnvPrefix("GOKORE")
	viper.AutomaticEnv()

	_ = viper.BindEnv("database.path", "RAGNADATA_DATABASE_PATH")
	_ = viper.BindEnv("database.mode", "RAGNADATA_DATABASE_MODE")
	_ = viper.BindEnv("database.region", "RAGNADATA_DATABASE_REGION")

	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
		}
	}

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

func initSDK() error {
	dbPath := viper.GetString("database.path")
	if dbPath == "" {
		return fmt.Errorf("database path not configured. Set via config file or RAGNADATA_DATABASE_PATH")
	}

	if len(dbPath) >= 2 && dbPath[:2] == "~/" {
		home, _ := os.UserHomeDir()
		dbPath = filepath.Join(home, dbPath[2:])
	}

	mode := ragnarokSDK.FormulaMode(viper.GetString("database.mode"))
	if mode != ragnarokSDK.FormulaModeRenewal && mode != ragnarokSDK.FormulaModeClassic {
		mode = ragnarokSDK.FormulaModeRenewal
	}

	config := ragnarokSDK.Config{
		RathenaDBPath: dbPath,
		Mode:          mode,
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

func shouldSkipSDKInit(cmd *cobra.Command) bool {
	name := cmd.Name()
	if name == "help" || name == "version" || name == "config" || name == "show" || name == "init" {
		return true
	}

	if cmd.Parent() != nil {
		parentName := cmd.Parent().Name()
		if parentName == "config" {
			return true
		}
	}

	return false
}

func getSDK() *ragnarokSDK.SDK {
	return sdk
}

func GetSDK() *ragnarokSDK.SDK {
	return sdk
}

func IsJSONOutput() bool {
	return jsonOutput || viper.GetString("output.format") == "json"
}

func IsColorEnabled() bool {
	if noColor {
		return false
	}
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
