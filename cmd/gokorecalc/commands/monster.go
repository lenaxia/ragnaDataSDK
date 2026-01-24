package commands

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/commands/output"
	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
	"github.com/spf13/cobra"
)

var (
	monsterListFlag bool
)

func newMonsterCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "monster <name|id>",
		Short: "Query monster information",
		Long: `Query monster information by name, ID, or Aegis name.

Supports wildcards with --list flag to search for multiple monsters.

Examples:
  gokorecalc monster Poring
  gokorecalc monster 1002
  gokorecalc monster "Orc*" --list
  gokorecalc monster Poring --json`,
		Args: cobra.ExactArgs(1),
		RunE: runMonsterCommand,
	}

	cmd.Flags().BoolVar(&monsterListFlag, "list", false, "List monsters matching wildcard pattern")

	return cmd
}

func runMonsterCommand(cmd *cobra.Command, args []string) error {
	identifier := args[0]
	mode := ragnarokSDK.FormulaMode(getCurrentMode())

	if monsterListFlag || strings.Contains(identifier, "*") {
		return searchMonsters(identifier, mode, cmd)
	}

	return lookupMonster(identifier, mode, cmd)
}

func lookupMonster(identifier string, mode ragnarokSDK.FormulaMode, cmd *cobra.Command) error {
	var monster *ragnarokSDK.MonsterInfo
	var err error

	if id, parseErr := strconv.Atoi(identifier); parseErr == nil {
		monster, err = sdk.GetMonsterByID(id, mode)
	} else {
		monster, err = sdk.GetMonsterByName(identifier, mode)
		if err != nil {
			monster, err = sdk.GetMonsterByAegisName(identifier, mode)
		}
	}

	if err != nil {
		return fmt.Errorf("monster not found: %s", identifier)
	}

	formatter := output.NewFormatter(getOutputFormat(), noColor)
	return formatter.FormatMonster(monster, cmd.OutOrStdout())
}

func searchMonsters(pattern string, mode ragnarokSDK.FormulaMode, cmd *cobra.Command) error {
	pattern = strings.TrimSpace(pattern)
	pattern = strings.ReplaceAll(pattern, "*", "")

	query := ragnarokSDK.MonsterSearchQuery{
		NameContains: pattern,
		Limit:        50,
		SortBy:       "level",
		SortOrder:    "asc",
	}

	monsters, err := sdk.SearchMonsters(query, mode)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if len(monsters) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "No monsters found matching: %s\n", pattern)
		return nil
	}

	formatter := output.NewFormatter(getOutputFormat(), noColor)
	return formatter.FormatMonsterList(monsters, cmd.OutOrStdout())
}

func getCurrentMode() string {
	mode := os.Getenv("GOKORE_DATABASE_MODE")
	if mode == "" {
		mode = "re"
	}
	return mode
}

func getOutputFormat() string {
	if jsonOutput {
		return "json"
	}
	return "table"
}

func init() {
	rootCmd.AddCommand(newMonsterCommand())
}
