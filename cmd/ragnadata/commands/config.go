package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage CLI configuration",
		Long:  `View and modify gokorecalc configuration settings`,
	}

	cmd.AddCommand(newConfigShowCommand())
	cmd.AddCommand(newConfigInitCommand())

	return cmd
}

func newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "Current Configuration:")
			fmt.Fprintln(cmd.OutOrStdout(), "━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

			if viper.ConfigFileUsed() != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Config File: %s\n\n", viper.ConfigFileUsed())
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "Config File: (none)")
				fmt.Fprintln(cmd.OutOrStdout())
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Database:")
			fmt.Fprintf(cmd.OutOrStdout(), "  Path:   %s\n", viper.GetString("database.path"))
			fmt.Fprintf(cmd.OutOrStdout(), "  Mode:   %s\n", viper.GetString("database.mode"))
			fmt.Fprintf(cmd.OutOrStdout(), "  Region: %s\n\n", viper.GetString("database.region"))

			fmt.Fprintln(cmd.OutOrStdout(), "Defaults:")
			fmt.Fprintf(cmd.OutOrStdout(), "  Min Success Rate: %d%%\n", viper.GetInt("defaults.min_success_rate"))
			fmt.Fprintf(cmd.OutOrStdout(), "  Max Results:      %d\n\n", viper.GetInt("defaults.max_results"))

			fmt.Fprintln(cmd.OutOrStdout(), "Output:")
			fmt.Fprintf(cmd.OutOrStdout(), "  Format: %s\n", viper.GetString("output.format"))
			fmt.Fprintf(cmd.OutOrStdout(), "  Color:  %v\n", viper.GetBool("output.color"))
		},
	}
}

func newConfigInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create default configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("could not find home directory: %w", err)
			}

			configDir := filepath.Join(home, ".gokorecalc")
			configFile := filepath.Join(configDir, "config.yaml")

			if err := os.MkdirAll(configDir, 0755); err != nil {
				return fmt.Errorf("could not create config directory: %w", err)
			}

			if _, err := os.Stat(configFile); err == nil {
				return fmt.Errorf("config file already exists: %s\nUse 'gokorecalc config reset' to overwrite", configFile)
			}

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
				return fmt.Errorf("could not write config file: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "✓ Created config file: %s\n", configFile)
			fmt.Fprintln(cmd.OutOrStdout(), "\nEdit the file to customize your settings.")
			return nil
		},
	}
}
