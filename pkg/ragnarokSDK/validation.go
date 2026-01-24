package ragnarokSDK

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// validateConfig validates the SDK configuration
func validateConfig(config *Config) error {
	// Validate RathenaDBPath
	if config.RathenaDBPath == "" {
		return fmt.Errorf("RathenaDBPath cannot be empty")
	}

	// Check if path exists
	absPath, err := filepath.Abs(config.RathenaDBPath)
	if err != nil {
		return fmt.Errorf("invalid RathenaDBPath: %w", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("RathenaDBPath does not exist: %s", absPath)
	}

	// Validate Mode (if not empty)
	if config.Mode != "" && config.Mode != FormulaModeRenewal && config.Mode != FormulaModeClassic {
		return fmt.Errorf("invalid Mode: %s (must be '%s' or '%s')",
			config.Mode, FormulaModeRenewal, FormulaModeClassic)
	}

	// Validate Region (if not empty)
	if config.Region != "" {
		validRegions := map[string]bool{"iro": true, "kro": true, "jro": true}
		if !validRegions[config.Region] {
			return fmt.Errorf("invalid Region: %s (must be 'iro', 'kro', or 'jro')",
				config.Region)
		}
	}

	// Validate cache configuration
	if config.Cache.Enabled && config.Cache.MaxSize < 0 {
		return fmt.Errorf("Cache.MaxSize cannot be negative (got %d)", config.Cache.MaxSize)
	}

	// Validate damage variance
	if config.DamageVariance < 0 || config.DamageVariance > 1 {
		return fmt.Errorf("DamageVariance must be between 0.0 and 1.0 (got %.2f)", config.DamageVariance)
	}

	return nil
}

// applyConfigDefaults applies default values to empty config fields
func applyConfigDefaults(config *Config) {
	// Apply mode default
	if config.Mode == "" {
		config.Mode = FormulaModeRenewal
	}

	// Apply region default
	if config.Region == "" {
		config.Region = "iro"
	}

	// Apply cache defaults
	if config.Cache.MaxSize == 0 {
		config.Cache.MaxSize = 1000
	}
	if config.Cache.DefaultTTL == 0 {
		config.Cache.DefaultTTL = 5 * time.Minute
	}

	// Apply damage variance default
	if config.DamageVariance == 0 {
		config.DamageVariance = 0.05
	}
}
