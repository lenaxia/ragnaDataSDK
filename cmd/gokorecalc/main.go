package main

import (
	"fmt"
	"os"

	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/commands"
	"github.com/lenaxia/goKoreCalcSDK/cmd/gokorecalc/version"
)

// Version information (set by ldflags during build)
var (
	Version   = "dev"
	BuildDate = "unknown"
	DBVariant = "none"
)

func main() {
	// Set version info
	version.Set(Version, BuildDate, DBVariant)

	if err := commands.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
