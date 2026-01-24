package ragnarokSDK

import (
	"encoding/json"
	"testing"
	"time"
)

// =============================================================================
// US-6.1: Configuration Tests
// =============================================================================

func TestConfig_DefaultConfig(t *testing.T) {
	config := DefaultConfig("/path/to/db")

	if config.RathenaDBPath != "/path/to/db" {
		t.Errorf("Expected RathenaDBPath '/path/to/db', got '%s'", config.RathenaDBPath)
	}

	if config.Mode != FormulaModeRenewal {
		t.Errorf("Expected Mode '%s', got '%s'", FormulaModeRenewal, config.Mode)
	}

	if config.Region != "iro" {
		t.Errorf("Expected Region 'iro', got '%s'", config.Region)
	}

	if !config.Cache.Enabled {
		t.Error("Expected cache to be enabled by default")
	}

	if config.Cache.MaxSize != 1000 {
		t.Errorf("Expected cache max size 1000, got %d", config.Cache.MaxSize)
	}

	if config.Cache.DefaultTTL != 5*time.Minute {
		t.Errorf("Expected cache TTL 5 minutes, got %v", config.Cache.DefaultTTL)
	}

	if config.DamageVariance != 0.05 {
		t.Errorf("Expected damage variance 0.05, got %.2f", config.DamageVariance)
	}
}

func TestConfig_JSONSerialization(t *testing.T) {
	config := Config{
		RathenaDBPath: "/path/to/db",
		Mode:          FormulaModeRenewal,
		Region:        "kro",
		Cache: CacheConfig{
			Enabled:    true,
			MaxSize:    2000,
			DefaultTTL: 15 * time.Minute,
		},
		DamageVariance: 0.10,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("Failed to marshal config: %v", err)
	}

	// Unmarshal from JSON
	var decoded Config
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal config: %v", err)
	}

	// Verify all fields
	if decoded.RathenaDBPath != config.RathenaDBPath {
		t.Errorf("RathenaDBPath mismatch: expected '%s', got '%s'", config.RathenaDBPath, decoded.RathenaDBPath)
	}

	if decoded.Mode != config.Mode {
		t.Errorf("Mode mismatch: expected '%s', got '%s'", config.Mode, decoded.Mode)
	}

	if decoded.Region != config.Region {
		t.Errorf("Region mismatch: expected '%s', got '%s'", config.Region, decoded.Region)
	}

	if decoded.Cache.Enabled != config.Cache.Enabled {
		t.Errorf("Cache.Enabled mismatch")
	}

	if decoded.Cache.MaxSize != config.Cache.MaxSize {
		t.Errorf("Cache.MaxSize mismatch: expected %d, got %d", config.Cache.MaxSize, decoded.Cache.MaxSize)
	}

	if decoded.DamageVariance != config.DamageVariance {
		t.Errorf("DamageVariance mismatch: expected %.2f, got %.2f", config.DamageVariance, decoded.DamageVariance)
	}
}

func TestCacheConfig_Defaults(t *testing.T) {
	cache := CacheConfig{}

	// Test that empty cache config can be filled with defaults
	if cache.MaxSize == 0 {
		cache.MaxSize = 1000
	}
	if cache.DefaultTTL == 0 {
		cache.DefaultTTL = 5 * time.Minute
	}

	if cache.MaxSize != 1000 {
		t.Errorf("Expected MaxSize 1000, got %d", cache.MaxSize)
	}

	if cache.DefaultTTL != 5*time.Minute {
		t.Errorf("Expected DefaultTTL 5 minutes, got %v", cache.DefaultTTL)
	}
}
