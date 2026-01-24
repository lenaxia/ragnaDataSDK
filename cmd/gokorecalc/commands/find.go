package commands

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/commands/output"
	"github.com/lenaxia/goKoreCalcSDK/pkg/ragnarokSDK"
	"github.com/spf13/cobra"
)

var (
	findMinSuccess float64
	findMaxLevel   int
	findFormat     string
	findOutputFile string
)

func newFindCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "find <character.json>",
		Short: "Find suitable monsters for character",
		Long: `Find monsters suitable for hunting based on character stats and criteria.

Shows success rate, time to kill, and farming efficiency for each monster.
Results are sorted by efficiency (exp per second) by default.

Examples:
  gokorecalc find char.json
  gokorecalc find char.json --min-success 80
  gokorecalc find char.json --max-level 50
  gokorecalc find char.json --format csv --output targets.csv`,
		Args: cobra.ExactArgs(1),
		RunE: runFindCommand,
	}

	cmd.Flags().Float64Var(&findMinSuccess, "min-success", 70.0, "Minimum success rate (0-100)")
	cmd.Flags().IntVar(&findMaxLevel, "max-level", 0, "Maximum monster level")
	cmd.Flags().StringVar(&findFormat, "format", "", "Output format (table, json, csv)")
	cmd.Flags().StringVarP(&findOutputFile, "output", "o", "", "Save results to file")

	return cmd
}

func runFindCommand(cmd *cobra.Command, args []string) error {
	charFile := args[0]
	mode := ragnarokSDK.FormulaMode(getCurrentMode())

	data, err := os.ReadFile(charFile)
	if err != nil {
		return fmt.Errorf("failed to read character file: %w", err)
	}

	var char ragnarokSDK.CharacterInput
	if err := json.Unmarshal(data, &char); err != nil {
		return fmt.Errorf("failed to parse character file: %w", err)
	}

	criteria := ragnarokSDK.SuitabilityCriteria{
		MinSuccessRate: findMinSuccess / 100.0,
		MaxResults:     20,
		SortBy:         "efficiency",
	}

	if findMaxLevel > 0 {
		criteria.LevelMax = findMaxLevel
	}

	results, err := sdk.FindSuitableMonsters(char, criteria, mode)
	if err != nil {
		return fmt.Errorf("find failed: %w", err)
	}

	if len(results) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No suitable monsters found with the given criteria.")
		return nil
	}

	format := findFormat
	if format == "" {
		format = getOutputFormat()
	}

	if findOutputFile != "" {
		return saveResults(results, format, findOutputFile)
	}

	formatter := output.NewFormatter(format, noColor)
	return formatter.FormatSuitableMonsters(results, cmd.OutOrStdout())
}

func saveResults(results []ragnarokSDK.SuitableMonster, format string, filename string) error {
	switch format {
	case "json":
		return saveJSON(results, filename)
	case "csv":
		return saveCSV(results, filename)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

func saveJSON(results []ragnarokSDK.SuitableMonster, filename string) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return os.WriteFile(filename, data, 0644)
}

func saveCSV(results []ragnarokSDK.SuitableMonster, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"Rank", "Monster", "Level", "Success Rate", "Time to Kill", "Exp/Kill", "Efficiency"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	for i, result := range results {
		row := []string{
			fmt.Sprintf("%d", i+1),
			result.Monster.Name,
			fmt.Sprintf("%d", result.Monster.Level),
			fmt.Sprintf("%.1f%%", result.Matchup.SuccessRate*100),
			fmt.Sprintf("%.1fs", result.Matchup.TimeToKill),
			fmt.Sprintf("%d", result.Monster.BaseExp),
			fmt.Sprintf("%.2f", result.Efficiency),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	return nil
}

func init() {
	rootCmd.AddCommand(newFindCommand())
}
