package ragnarokSDK

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// =============================================================================
// Sentinel Errors Tests
// =============================================================================

func TestSentinelErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{"NotInitialized", ErrNotInitialized},
		{"InvalidConfig", ErrInvalidConfig},
		{"DatabaseLoad", ErrDatabaseLoad},
		{"NotFound", ErrNotFound},
		{"MonsterNotFound", ErrMonsterNotFound},
		{"ItemNotFound", ErrItemNotFound},
		{"InvalidInput", ErrInvalidInput},
		{"InvalidQuery", ErrInvalidQuery},
		{"CalculationFailed", ErrCalculationFailed},
		{"UnsupportedMode", ErrUnsupportedMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.err)
			assert.NotEmpty(t, tt.err.Error())
			// Sentinel errors should be comparable with errors.Is
			assert.True(t, errors.Is(tt.err, tt.err))
		})
	}
}

// =============================================================================
// ValidationError Tests
// =============================================================================

func TestValidationError(t *testing.T) {
	t.Run("with value", func(t *testing.T) {
		err := NewValidationError("BaseLevel", 0, "must be 1-99")

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "BaseLevel")
		assert.Contains(t, err.Error(), "must be 1-99")
		assert.Contains(t, err.Error(), "0")

		// Test type assertion
		var validationErr *ValidationError
		require.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "BaseLevel", validationErr.Field)
		assert.Equal(t, 0, validationErr.Value)
		assert.Equal(t, "must be 1-99", validationErr.Message)
	})

	t.Run("without value", func(t *testing.T) {
		err := NewValidationError("JobClass", nil, "cannot be empty")

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "JobClass")
		assert.Contains(t, err.Error(), "cannot be empty")
		assert.NotContains(t, err.Error(), "got")

		var validationErr *ValidationError
		require.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "JobClass", validationErr.Field)
		assert.Nil(t, validationErr.Value)
	})

	t.Run("unwraps to ErrInvalidInput", func(t *testing.T) {
		err := NewValidationError("STR", -1, "must be positive")
		assert.True(t, errors.Is(err, ErrInvalidInput))
	})

	t.Run("helper function", func(t *testing.T) {
		err := NewValidationError("BaseLevel", 0, "must be 1-99")
		assert.True(t, IsValidationError(err))
		assert.False(t, IsValidationError(nil))
		assert.False(t, IsValidationError(ErrNotFound))
	})
}

// =============================================================================
// NotFoundError Tests
// =============================================================================

func TestNotFoundError_Direct(t *testing.T) {
	t.Run("monster not found", func(t *testing.T) {
		err := &NotFoundError{
			ResourceType: "monster",
			Identifier:   99999,
		}

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "monster")
		assert.Contains(t, err.Error(), "99999")

		// NotFoundError unwraps to specific sentinel error
		// errors.Is checks: err == target || errors.Unwrap(err) == target
		// Our Unwrap() returns ErrMonsterNotFound for "monster" type
		unwrapped := err.Unwrap()
		assert.Equal(t, ErrMonsterNotFound, unwrapped)
		// Note: errors.Is doesn't work bidirectionally - it only checks if err wraps target
		// Since NotFoundError is the wrapper, we check the Unwrap directly
	})

	t.Run("item not found", func(t *testing.T) {
		err := &NotFoundError{
			ResourceType: "item",
			Identifier:   "Poring Card",
		}

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "item")
		assert.Contains(t, err.Error(), "Poring Card")

		// NotFoundError unwraps to specific sentinel error
		unwrapped := err.Unwrap()
		assert.Equal(t, ErrItemNotFound, unwrapped)
	})

	t.Run("generic not found", func(t *testing.T) {
		err := &NotFoundError{
			ResourceType: "character",
			Identifier:   "TestChar",
		}

		// Should unwrap to generic ErrNotFound
		unwrapped := err.Unwrap()
		assert.Equal(t, ErrNotFound, unwrapped)
	})
}

func TestNotFoundError_Constructor(t *testing.T) {
	t.Run("creates SDKError with NotFoundError", func(t *testing.T) {
		err := NewNotFoundError("GetMonsterByID", "monster", "ID 99999")

		require.NotNil(t, err)
		assert.Equal(t, "GetMonsterByID", err.Op)
		assert.Equal(t, "NOT_FOUND", err.Code)
		assert.Contains(t, err.Error(), "GetMonsterByID")
		assert.Contains(t, err.Error(), "monster")
		assert.Contains(t, err.Error(), "99999")

		// Should support type assertion for NotFoundError
		var notFoundErr *NotFoundError
		require.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, "monster", notFoundErr.ResourceType)
		assert.Equal(t, "ID 99999", notFoundErr.Identifier)
	})

	t.Run("helper function", func(t *testing.T) {
		err := NewNotFoundError("GetItemByID", "item", "ID 501")
		assert.True(t, IsNotFoundError(err))
		assert.False(t, IsNotFoundError(nil))
		assert.False(t, IsNotFoundError(ErrInvalidInput))
	})

	t.Run("helper function with sentinel errors", func(t *testing.T) {
		assert.True(t, IsNotFoundError(ErrNotFound))
		assert.True(t, IsNotFoundError(ErrMonsterNotFound))
		assert.True(t, IsNotFoundError(ErrItemNotFound))
	})
}

// =============================================================================
// ConfigError Tests
// =============================================================================

func TestConfigError(t *testing.T) {
	t.Run("with value", func(t *testing.T) {
		err := NewConfigError("Mode", "invalid", "must be 're' or 'pre-re'")

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "Mode")
		assert.Contains(t, err.Error(), "invalid")
		assert.Contains(t, err.Error(), "must be 're' or 'pre-re'")

		// Test type assertion
		var configErr *ConfigError
		require.True(t, errors.As(err, &configErr))
		assert.Equal(t, "Mode", configErr.Field)
		assert.Equal(t, "invalid", configErr.Value)
	})

	t.Run("without value", func(t *testing.T) {
		err := NewConfigError("RathenaDBPath", nil, "cannot be empty")

		require.NotNil(t, err)
		assert.Contains(t, err.Error(), "RathenaDBPath")
		assert.Contains(t, err.Error(), "cannot be empty")
		assert.NotContains(t, err.Error(), "got")
	})

	t.Run("unwraps to ErrInvalidConfig", func(t *testing.T) {
		err := NewConfigError("Region", "xyz", "invalid region")
		assert.True(t, errors.Is(err, ErrInvalidConfig))
	})

	t.Run("helper function", func(t *testing.T) {
		err := NewConfigError("Mode", "bad", "invalid")
		assert.True(t, IsConfigError(err))
		assert.False(t, IsConfigError(nil))
		assert.False(t, IsConfigError(ErrNotFound))
	})
}

// =============================================================================
// SDKError Tests
// =============================================================================

func TestSDKError(t *testing.T) {
	t.Run("with message", func(t *testing.T) {
		err := &SDKError{
			Op:      "GetMonsterByID",
			Err:     ErrNotFound,
			Message: "monster not found: ID 99999",
			Code:    "NOT_FOUND",
		}

		assert.Contains(t, err.Error(), "GetMonsterByID")
		assert.Contains(t, err.Error(), "monster not found: ID 99999")
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("without message", func(t *testing.T) {
		err := &SDKError{
			Op:   "Init",
			Err:  ErrInvalidConfig,
			Code: "INVALID_CONFIG",
		}

		assert.Contains(t, err.Error(), "Init")
		assert.Contains(t, err.Error(), "invalid configuration")
	})

	t.Run("unwrap", func(t *testing.T) {
		err := &SDKError{
			Op:      "Test",
			Err:     ErrNotFound,
			Message: "test error",
			Code:    "NOT_FOUND",
		}

		assert.Equal(t, ErrNotFound, err.Unwrap())
		assert.True(t, errors.Is(err, ErrNotFound))
	})
}

// =============================================================================
// Error Constructor Tests
// =============================================================================

func TestNewInvalidConfigError(t *testing.T) {
	err := NewInvalidConfigError("NewSDK", "RathenaDBPath cannot be empty")

	require.NotNil(t, err)
	assert.Equal(t, "NewSDK", err.Op)
	assert.Equal(t, "INVALID_CONFIG", err.Code)
	assert.Contains(t, err.Error(), "RathenaDBPath cannot be empty")
	assert.True(t, errors.Is(err, ErrInvalidConfig))
}

func TestNewInvalidInputError(t *testing.T) {
	err := NewInvalidInputError("AnalyzeMatchup", "base level must be >= 1")

	require.NotNil(t, err)
	assert.Equal(t, "AnalyzeMatchup", err.Op)
	assert.Equal(t, "INVALID_INPUT", err.Code)
	assert.Contains(t, err.Error(), "base level must be >= 1")
	assert.True(t, errors.Is(err, ErrInvalidInput))
}

func TestNewUnsupportedModeError(t *testing.T) {
	err := NewUnsupportedModeError("GetMonsterByID", "invalid")

	require.NotNil(t, err)
	assert.Equal(t, "GetMonsterByID", err.Op)
	assert.Equal(t, "UNSUPPORTED_MODE", err.Code)
	assert.Contains(t, err.Error(), "invalid")
	assert.Contains(t, err.Error(), "re")
	assert.Contains(t, err.Error(), "pre-re")
	assert.True(t, errors.Is(err, ErrUnsupportedMode))
}

// =============================================================================
// Error Wrapping Tests
// =============================================================================

func TestErrorWrapping(t *testing.T) {
	t.Run("wrap SDKError with fmt.Errorf", func(t *testing.T) {
		baseErr := NewNotFoundError("GetMonsterByID", "monster", "ID 1002")
		wrappedErr := fmt.Errorf("lookup failed: %w", baseErr)

		// errors.As should work with wrapped SDKError
		var sdkErr *SDKError
		assert.True(t, errors.As(wrappedErr, &sdkErr))
		assert.Equal(t, "GetMonsterByID", sdkErr.Op)

		// errors.As should work with NotFoundError embedded in SDKError
		var notFoundErr *NotFoundError
		assert.True(t, errors.As(wrappedErr, &notFoundErr))
		assert.Equal(t, "monster", notFoundErr.ResourceType)
	})

	t.Run("wrap ValidationError", func(t *testing.T) {
		baseErr := NewValidationError("BaseLevel", 0, "must be 1-99")
		wrappedErr := fmt.Errorf("validation failed: %w", baseErr)

		assert.True(t, errors.Is(wrappedErr, ErrInvalidInput))

		var validationErr *ValidationError
		assert.True(t, errors.As(wrappedErr, &validationErr))
		assert.Equal(t, "BaseLevel", validationErr.Field)
	})

	t.Run("wrap ConfigError", func(t *testing.T) {
		baseErr := NewConfigError("Mode", "bad", "invalid")
		wrappedErr := fmt.Errorf("config validation failed: %w", baseErr)

		assert.True(t, errors.Is(wrappedErr, ErrInvalidConfig))

		var configErr *ConfigError
		assert.True(t, errors.As(wrappedErr, &configErr))
		assert.Equal(t, "Mode", configErr.Field)
	})
}

// =============================================================================
// Error Comparison Tests
// =============================================================================

func TestErrorComparison(t *testing.T) {
	t.Run("different sentinel errors are distinct", func(t *testing.T) {
		assert.False(t, errors.Is(ErrNotFound, ErrInvalidInput))
		assert.False(t, errors.Is(ErrMonsterNotFound, ErrItemNotFound))
		assert.False(t, errors.Is(ErrInvalidConfig, ErrInvalidQuery))
	})

	t.Run("specific errors relate to generic ones", func(t *testing.T) {
		monsterErr := &NotFoundError{ResourceType: "monster", Identifier: 1}
		assert.True(t, errors.Is(monsterErr, ErrMonsterNotFound))

		itemErr := &NotFoundError{ResourceType: "item", Identifier: 1}
		assert.True(t, errors.Is(itemErr, ErrItemNotFound))
	})
}

// =============================================================================
// Integration Tests (Error Handling in SDK Methods)
// =============================================================================

func TestErrorHandlingInSDKMethods(t *testing.T) {
	// Skip if test data not available
	if _, err := os.Stat("../../testdata/db"); os.IsNotExist(err) {
		t.Skip("Test data not available")
	}

	// Setup test SDK
	config := Config{
		RathenaDBPath: "../../testdata/db",
		Mode:          FormulaModeRenewal,
	}
	sdk, err := NewSDK(config)
	require.NoError(t, err)
	defer sdk.Close()

	t.Run("GetMonsterByID - not found", func(t *testing.T) {
		_, err := sdk.GetMonsterByID(99999, FormulaModeRenewal)
		require.Error(t, err)

		// Should be a NotFoundError
		assert.True(t, IsNotFoundError(err))

		// Should support errors.Is
		assert.True(t, errors.Is(err, ErrNotFound))

		// Should support errors.As for SDKError
		var sdkErr *SDKError
		assert.True(t, errors.As(err, &sdkErr))
		assert.Equal(t, "GetMonsterByID", sdkErr.Op)
		assert.Equal(t, "NOT_FOUND", sdkErr.Code)

		// Should support errors.As for NotFoundError
		var notFoundErr *NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, "monster", notFoundErr.ResourceType)
		assert.Equal(t, "ID 99999", notFoundErr.Identifier)
	})

	t.Run("GetMonsterByName - empty name", func(t *testing.T) {
		_, err := sdk.GetMonsterByName("", FormulaModeRenewal)
		require.Error(t, err)

		// Should be an InvalidInputError
		assert.True(t, errors.Is(err, ErrInvalidInput))

		var sdkErr *SDKError
		assert.True(t, errors.As(err, &sdkErr))
		assert.Equal(t, "GetMonsterByName", sdkErr.Op)
		assert.Contains(t, err.Error(), "cannot be empty")
	})

	t.Run("GetItemByID - not found", func(t *testing.T) {
		_, err := sdk.GetItemByID(99999, FormulaModeRenewal)
		require.Error(t, err)

		assert.True(t, IsNotFoundError(err))

		var notFoundErr *NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, "item", notFoundErr.ResourceType)
	})

	t.Run("AnalyzeMatchup - invalid character", func(t *testing.T) {
		invalidChar := CharacterInput{
			BaseLevel: 0, // Invalid
			STR:       1,
		}

		_, err := sdk.AnalyzeMatchup(invalidChar, 1002, FormulaModeRenewal)
		require.Error(t, err)

		assert.True(t, errors.Is(err, ErrInvalidInput))
		assert.Contains(t, err.Error(), "base level")
	})

	t.Run("SearchMonsters - invalid query", func(t *testing.T) {
		invalidQuery := MonsterSearchQuery{
			MinLevel: 50,
			MaxLevel: 10, // MaxLevel < MinLevel
		}

		_, err := sdk.SearchMonsters(invalidQuery, FormulaModeRenewal)
		require.Error(t, err)

		assert.True(t, errors.Is(err, ErrInvalidInput))
		assert.Contains(t, err.Error(), "MinLevel cannot be greater than MaxLevel")
	})
}

// =============================================================================
// Error Message Quality Tests
// =============================================================================

func TestErrorMessages(t *testing.T) {
	t.Run("error messages include context", func(t *testing.T) {
		tests := []struct {
			name     string
			err      error
			contains []string
		}{
			{
				name:     "ValidationError includes field and value",
				err:      NewValidationError("BaseLevel", 0, "must be 1-99"),
				contains: []string{"BaseLevel", "0", "must be 1-99"},
			},
			{
				name:     "NotFoundError includes type and identifier",
				err:      NewNotFoundError("GetMonsterByID", "monster", "ID 99999"),
				contains: []string{"monster", "99999", "GetMonsterByID"},
			},
			{
				name:     "ConfigError includes field and reason",
				err:      NewConfigError("Mode", "bad", "must be 're' or 'pre-re'"),
				contains: []string{"Mode", "bad", "must be 're' or 'pre-re'"},
			},
			{
				name:     "UnsupportedModeError includes mode and valid modes",
				err:      NewUnsupportedModeError("GetMonsterByID", "invalid"),
				contains: []string{"invalid", "re", "pre-re"},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				errMsg := tt.err.Error()
				for _, substr := range tt.contains {
					assert.Contains(t, errMsg, substr,
						"Error message should include '%s': %s", substr, errMsg)
				}
			})
		}
	})

	t.Run("error messages are actionable", func(t *testing.T) {
		// Messages should tell users what's wrong and how to fix it
		err := NewValidationError("BaseLevel", 0, "must be 1-99")
		assert.Contains(t, err.Error(), "must be 1-99", "Should tell user valid range")

		err2 := NewConfigError("Mode", "bad", "must be 're' or 'pre-re'")
		assert.Contains(t, err2.Error(), "must be 're' or 'pre-re'", "Should tell user valid values")
	})
}
