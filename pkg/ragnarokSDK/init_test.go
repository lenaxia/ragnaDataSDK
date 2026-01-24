package ragnarokSDK

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// =============================================================================
// US-6.1: SDK Initialization Tests
// =============================================================================

func TestNewSDK_Success_WithAllFields(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled: true,
			MaxSize: 500,
		},
		DamageVariance: 0.05,
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	if sdk == nil {
		t.Fatal("Expected non-nil SDK")
	}

	if sdk.config.Mode != FormulaModeRenewal {
		t.Errorf("Expected Mode '%s', got '%s'", FormulaModeRenewal, sdk.config.Mode)
	}

	if sdk.config.Region != "iro" {
		t.Errorf("Expected Region 'iro', got '%s'", sdk.config.Region)
	}

	if sdk.dbMgr == nil {
		t.Error("Expected database manager to be initialized")
	}

	if sdk.calc == nil {
		t.Error("Expected calculator to be initialized")
	}
}

func TestNewSDK_Success_WithDefaults(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := DefaultConfig(dbPath)

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	if sdk.config.Mode != FormulaModeRenewal {
		t.Errorf("Expected default Mode '%s', got '%s'", FormulaModeRenewal, sdk.config.Mode)
	}

	if sdk.config.Region != "iro" {
		t.Errorf("Expected default Region 'iro', got '%s'", sdk.config.Region)
	}

	if !sdk.config.Cache.Enabled {
		t.Error("Expected cache to be enabled by default")
	}

	if sdk.config.Cache.MaxSize != 1000 {
		t.Errorf("Expected default cache size 1000, got %d", sdk.config.Cache.MaxSize)
	}

	if sdk.config.DamageVariance != 0.05 {
		t.Errorf("Expected default damage variance 0.05, got %.2f", sdk.config.DamageVariance)
	}
}

func TestNewSDK_Error_EmptyPath(t *testing.T) {
	config := Config{
		Mode:   FormulaModeRenewal,
		Region: "iro",
	}

	_, err := NewSDK(config)

	if err == nil {
		t.Error("Expected error for empty RathenaDBPath")
	}

	if err != nil && !containsString(err.Error(), "RathenaDBPath") {
		t.Errorf("Expected error to mention RathenaDBPath, got: %v", err)
	}
}

func TestNewSDK_Error_InvalidMode(t *testing.T) {
	dbPath := getTestDBPath()

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          "invalid_mode",
		Region:        "iro",
	}

	_, err := NewSDK(config)

	if err == nil {
		t.Error("Expected error for invalid Mode")
	}

	if err != nil && !containsString(err.Error(), "Mode") && !containsString(err.Error(), "mode") {
		t.Errorf("Expected error to mention Mode, got: %v", err)
	}
}

func TestNewSDK_Error_InvalidRegion(t *testing.T) {
	dbPath := getTestDBPath()

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Region:        "unknown_region",
	}

	_, err := NewSDK(config)

	if err == nil {
		t.Error("Expected error for invalid Region")
	}

	if err != nil && !containsString(err.Error(), "Region") && !containsString(err.Error(), "region") {
		t.Errorf("Expected error to mention Region, got: %v", err)
	}
}

func TestNewSDK_Error_NonexistentPath(t *testing.T) {
	config := Config{
		RathenaDBPath: "/nonexistent/path/that/does/not/exist",
		Mode:          FormulaModeRenewal,
		Region:        "iro",
	}

	_, err := NewSDK(config)

	if err == nil {
		t.Error("Expected error for nonexistent path")
	}
}

func TestNewSDK_Error_NegativeCacheSize(t *testing.T) {
	dbPath := getTestDBPath()

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled: true,
			MaxSize: -100,
		},
	}

	_, err := NewSDK(config)

	if err == nil {
		t.Error("Expected error for negative cache size")
	}

	if err != nil && !containsString(err.Error(), "cache") && !containsString(err.Error(), "Cache") {
		t.Errorf("Expected error to mention cache, got: %v", err)
	}
}

func TestSDK_Close(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := DefaultConfig(dbPath)
	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}

	err = sdk.Close()

	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestSDK_Close_MultipleTimes(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := DefaultConfig(dbPath)
	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}

	err1 := sdk.Close()
	err2 := sdk.Close()
	err3 := sdk.Close()

	if err1 != nil {
		t.Errorf("First Close failed: %v", err1)
	}

	if err2 != nil {
		t.Errorf("Second Close failed: %v", err2)
	}

	if err3 != nil {
		t.Errorf("Third Close failed: %v", err3)
	}
}

func TestSDK_ThreadSafe_Initialization(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := DefaultConfig(dbPath)
	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	// Test concurrent access to SDK methods
	var wg sync.WaitGroup
	errors := make(chan error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		t.Errorf("Concurrent access failed: %v", err)
	}
}

func TestNewSDK_PreRenewalMode(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeClassic,
		Region:        "iro",
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	if sdk.config.Mode != FormulaModeClassic {
		t.Errorf("Expected Mode '%s', got '%s'", FormulaModeClassic, sdk.config.Mode)
	}
}

func TestNewSDK_DifferentRegions(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	regions := []string{"iro", "kro", "jro"}

	for _, region := range regions {
		t.Run(region, func(t *testing.T) {
			config := Config{
				RathenaDBPath: dbPath,
				Mode:          FormulaModeRenewal,
				Region:        region,
			}

			sdk, err := NewSDK(config)
			if err != nil {
				t.Fatalf("NewSDK failed for region %s: %v", region, err)
			}
			defer sdk.Close()

			if sdk.config.Region != region {
				t.Errorf("Expected Region '%s', got '%s'", region, sdk.config.Region)
			}
		})
	}
}

func TestNewSDK_CacheDisabled(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled: false,
		},
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	if sdk.config.Cache.Enabled {
		t.Error("Expected cache to be disabled")
	}
}

func TestNewSDK_CustomCacheSettings(t *testing.T) {
	dbPath := getTestDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Skipf("Test database not found at %s", dbPath)
	}

	config := Config{
		RathenaDBPath: dbPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
		Cache: CacheConfig{
			Enabled: true,
			MaxSize: 2000,
		},
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed: %v", err)
	}
	defer sdk.Close()

	if sdk.config.Cache.MaxSize != 2000 {
		t.Errorf("Expected cache size 2000, got %d", sdk.config.Cache.MaxSize)
	}
}

func TestSDK_FullInitialization_WithRealDatabase(t *testing.T) {
	rathenaPath := os.Getenv("RATHENA_DB_PATH")
	if rathenaPath == "" {
		rathenaPath = filepath.Join(os.Getenv("HOME"), "personal", "rathena", "db")
	}

	if _, err := os.Stat(rathenaPath); os.IsNotExist(err) {
		t.Skipf("RATHENA_DB_PATH not found at %s", rathenaPath)
	}

	config := Config{
		RathenaDBPath: rathenaPath,
		Mode:          FormulaModeRenewal,
		Region:        "iro",
	}

	sdk, err := NewSDK(config)
	if err != nil {
		t.Fatalf("NewSDK failed with real database: %v", err)
	}
	defer sdk.Close()

	// Verify SDK is functional by querying a monster
	monster, err := sdk.GetMonsterByID(1002, FormulaModeRenewal)
	if err != nil {
		t.Errorf("Failed to get monster after initialization: %v", err)
	}

	if monster == nil {
		t.Error("Expected non-nil monster")
	}
}

// =============================================================================
// Helper functions
// =============================================================================

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}
