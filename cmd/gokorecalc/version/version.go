package version

var (
	Version   = "dev"
	BuildDate = "unknown"
	GitCommit = "unknown"
	DBVariant = "none"
)

// Set updates version information (called from main.go)
func Set(version, buildDate, dbVariant string) {
	if version != "" {
		Version = version
	}
	if buildDate != "" {
		BuildDate = buildDate
	}
	if dbVariant != "" {
		DBVariant = dbVariant
	}
}
