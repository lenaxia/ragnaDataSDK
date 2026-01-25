package commands

import (
	"fmt"
	"strconv"

	"github.com/lenaxia/ragnaDataSDK/cmd/ragnadata/commands/output"
	"github.com/lenaxia/ragnaDataSDK/pkg/ragnarokSDK"
	"github.com/spf13/cobra"
)

func newSpawnsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "spawns <monster-name|id>",
		Short: "Query monster spawn locations",
		Long: `Query spawn locations for a monster by name or ID.

Shows all maps where the monster spawns, with spawn counts and coordinates.

Examples:
  ragnadata spawns Poring
  ragnadata spawns 1002
  ragnadata spawns "Thief Bug Female"
  ragnadata spawns Poring --json`,
		Args: cobra.ExactArgs(1),
		RunE: runSpawnsCommand,
	}

	return cmd
}

func runSpawnsCommand(cmd *cobra.Command, args []string) error {
	identifier := args[0]
	mode := ragnarokSDK.FormulaMode(getCurrentMode())

	// Get monster to validate it exists and get ID
	var monsterID int
	var monsterName string

	if id, parseErr := strconv.Atoi(identifier); parseErr == nil {
		// Lookup by ID
		monster, err := sdk.GetMonsterByID(id, mode)
		if err != nil {
			return fmt.Errorf("monster not found: %s", identifier)
		}
		monsterID = monster.ID
		monsterName = monster.Name
	} else {
		// Lookup by name
		monster, err := sdk.GetMonsterByName(identifier, mode)
		if err != nil {
			monster, err = sdk.GetMonsterByAegisName(identifier, mode)
			if err != nil {
				return fmt.Errorf("monster not found: %s", identifier)
			}
		}
		monsterID = monster.ID
		monsterName = monster.Name
	}

	// Get spawn locations
	locations, err := sdk.GetMonsterSpawnLocations(monsterID, mode)
	if err != nil {
		return fmt.Errorf("failed to get spawn locations: %w", err)
	}

	if len(locations.Spawns) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "No known spawn locations for: %s (ID: %d)\n", monsterName, monsterID)
		return nil
	}

	formatter := output.NewFormatter(getOutputFormat(), noColor)
	return formatter.FormatSpawnLocations(locations, cmd.OutOrStdout())
}

func init() {
	rootCmd.AddCommand(newSpawnsCommand())
}
