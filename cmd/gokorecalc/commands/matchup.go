package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/commands/output"
	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
	"github.com/spf13/cobra"
)

var (
	matchupOutputFile string
	matchupLevel      int
	matchupJobLevel   int
	matchupJobClass   string
	matchupStr        int
	matchupAgi        int
	matchupVit        int
	matchupInt        int
	matchupDex        int
	matchupLuk        int
	matchupMaxHP      int
	matchupWeaponID   int
)

func newMatchupCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "matchup <character.json|flags> <monster>",
		Short: "Analyze combat matchup between character and monster",
		Long: `Analyze combat matchup showing success rate, time to kill, and damage ranges.

Load character from JSON file or specify inline with flags.

Examples:
  gokorecalc matchup char.json "Orc Warrior"
  gokorecalc matchup --level 50 --str 50 --weapon-id 1104 "Poring"
  gokorecalc matchup char.json "Orc Warrior" --output results.json
  gokorecalc matchup char.json "Poring" --json`,
		Args: cobra.RangeArgs(1, 2),
		RunE: runMatchupCommand,
	}

	cmd.Flags().StringVarP(&matchupOutputFile, "output", "o", "", "Save results to file")
	cmd.Flags().IntVar(&matchupLevel, "level", 0, "Character level (inline mode)")
	cmd.Flags().IntVar(&matchupStr, "str", 0, "STR stat (inline mode)")
	cmd.Flags().IntVar(&matchupAgi, "agi", 0, "AGI stat (inline mode)")
	cmd.Flags().IntVar(&matchupVit, "vit", 0, "VIT stat (inline mode)")
	cmd.Flags().IntVar(&matchupInt, "int", 0, "INT stat (inline mode)")
	cmd.Flags().IntVar(&matchupDex, "dex", 0, "DEX stat (inline mode)")
	cmd.Flags().IntVar(&matchupLuk, "luk", 0, "LUK stat (inline mode)")
	cmd.Flags().IntVar(&matchupWeaponID, "weapon-id", 0, "Weapon ID (inline mode)")
	cmd.Flags().IntVar(&matchupJobLevel, "job-level", 10, "Job level (inline mode)")
	cmd.Flags().StringVar(&matchupJobClass, "job-class", "Swordman", "Job class (inline mode)")
	cmd.Flags().IntVar(&matchupMaxHP, "max-hp", 1000, "Max HP (inline mode)")

	return cmd
}

func runMatchupCommand(cmd *cobra.Command, args []string) error {
	mode := ragnarokSDK.FormulaMode(getCurrentMode())

	var char ragnarokSDK.CharacterInput
	var monsterName string

	if len(args) == 2 {
		charFile := args[0]
		monsterName = args[1]

		data, err := os.ReadFile(charFile)
		if err != nil {
			return fmt.Errorf("failed to read character file: %w", err)
		}

		if err := json.Unmarshal(data, &char); err != nil {
			return fmt.Errorf("failed to parse character file: %w", err)
		}
	} else if len(args) == 1 {
		if matchupLevel == 0 {
			return fmt.Errorf("either provide character file or use --level and stat flags")
		}

		monsterName = args[0]
		char = ragnarokSDK.CharacterInput{
			BaseLevel: matchupLevel,
			JobLevel:  matchupJobLevel,
			JobClass:  matchupJobClass,
			STR:       matchupStr,
			AGI:       matchupAgi,
			VIT:       matchupVit,
			INT:       matchupInt,
			DEX:       matchupDex,
			LUK:       matchupLuk,
			MaxHP:     matchupMaxHP,
		}

		if matchupWeaponID > 0 {
			char.Equipment.Weapon = &ragnarokSDK.ItemInput{
				ID: matchupWeaponID,
			}
		}
	}

	var monsterID int
	if id, err := strconv.Atoi(monsterName); err == nil {
		monsterID = id
	} else {
		monster, err := sdk.GetMonsterByName(monsterName, mode)
		if err != nil {
			monster, err = sdk.GetMonsterByAegisName(monsterName, mode)
			if err != nil {
				return fmt.Errorf("monster not found: %s", monsterName)
			}
		}
		monsterID = monster.ID
	}

	result, err := sdk.AnalyzeMatchup(char, monsterID, mode)
	if err != nil {
		return fmt.Errorf("matchup calculation failed: %w", err)
	}

	if matchupOutputFile != "" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal result: %w", err)
		}
		if err := os.WriteFile(matchupOutputFile, data, 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Results saved to: %s\n", matchupOutputFile)
		return nil
	}

	formatter := output.NewFormatter(getOutputFormat(), noColor)
	return formatter.FormatMatchup(result, cmd.OutOrStdout())
}

func init() {
	rootCmd.AddCommand(newMatchupCommand())
}
