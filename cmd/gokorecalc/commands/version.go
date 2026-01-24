package commands

import (
	"fmt"
	"runtime"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/version"
	"github.com/spf13/cobra"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long:  `Print the version number, build date, and commit hash of gokorecalc`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "goKoreCalc %s\n", version.Version)
			fmt.Fprintf(cmd.OutOrStdout(), "  Build Date: %s\n", version.BuildDate)
			fmt.Fprintf(cmd.OutOrStdout(), "  Git Commit: %s\n", version.GitCommit)
			fmt.Fprintf(cmd.OutOrStdout(), "  Database Variant: %s\n", version.DBVariant)
			fmt.Fprintf(cmd.OutOrStdout(), "  Go Version: %s\n", runtime.Version())
			fmt.Fprintf(cmd.OutOrStdout(), "  OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
		},
	}
}
