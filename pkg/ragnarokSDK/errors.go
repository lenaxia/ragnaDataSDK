package ragnarokSDK

import (
	"errors"
	"fmt"
)

// =============================================================================
// Sentinel Errors
// =============================================================================

// Sentinel errors for common error conditions.
// Use errors.Is() to check for these errors.
//
// Example:
//
//	monster, err := sdk.GetMonsterByID(99999, mode)
//	if errors.Is(err, ragnarokSDK.ErrNotFound) {
//	    // Handle not found case
//	}
var (
	// ErrNotInitialized is returned when an operation is attempted on an uninitialized SDK.
	// This should not occur in normal usage but may happen if SDK initialization failed.
	ErrNotInitialized = errors.New("SDK not initialized")

	// ErrInvalidConfig is returned when SDK configuration is invalid.
	// Example: RathenaDBPath is empty or doesn't exist.
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrDatabaseLoad is returned when database loading fails.
	// Example: rAthena database files are missing or malformed.
	ErrDatabaseLoad = errors.New("failed to load database")

	// ErrNotFound is returned when a requested monster or item is not found.
	// Use NotFoundError for more detailed information about what was not found.
	ErrNotFound = errors.New("not found")

	// ErrMonsterNotFound is returned when a requested monster is not found.
	// This is a more specific variant of ErrNotFound.
	ErrMonsterNotFound = errors.New("monster not found")

	// ErrItemNotFound is returned when a requested item is not found.
	// This is a more specific variant of ErrNotFound.
	ErrItemNotFound = errors.New("item not found")

	// ErrInvalidInput is returned when input parameters are invalid.
	// Use ValidationError for more detailed information about what was invalid.
	ErrInvalidInput = errors.New("invalid input")

	// ErrInvalidQuery is returned when a search query is malformed or invalid.
	// This is a more specific variant of ErrInvalidInput.
	ErrInvalidQuery = errors.New("invalid query")

	// ErrCalculationFailed is returned when a calculation operation fails.
	// Example: Formula computation encounters an error.
	ErrCalculationFailed = errors.New("calculation failed")

	// ErrUnsupportedMode is returned when an unsupported FormulaMode is provided.
	// Valid modes are "re" (Renewal) and "pre-re" (Classic).
	ErrUnsupportedMode = errors.New("unsupported formula mode")
)

// =============================================================================
// Structured Error Types
// =============================================================================

// ValidationError represents an input validation failure.
//
// Use errors.As() to extract field-specific information:
//
//	var validationErr *ragnarokSDK.ValidationError
//	if errors.As(err, &validationErr) {
//	    fmt.Printf("Invalid field: %s\n", validationErr.Field)
//	    fmt.Printf("Invalid value: %v\n", validationErr.Value)
//	}
type ValidationError struct {
	Field   string // Field name that failed validation
	Value   any    // Invalid value that was provided
	Message string // Human-readable explanation
}

// Error implements the error interface for ValidationError.
func (e *ValidationError) Error() string {
	if e.Value != nil {
		return fmt.Sprintf("%s: %s (got %v)", e.Field, e.Message, e.Value)
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Unwrap returns ErrInvalidInput for errors.Is() compatibility.
func (e *ValidationError) Unwrap() error {
	return ErrInvalidInput
}

// NotFoundError represents a resource not found error.
//
// Use errors.As() to extract resource information:
//
//	var notFoundErr *ragnarokSDK.NotFoundError
//	if errors.As(err, &notFoundErr) {
//	    fmt.Printf("Missing %s: %v\n", notFoundErr.ResourceType, notFoundErr.Identifier)
//	}
type NotFoundError struct {
	ResourceType string // Type of resource: "monster", "item", etc.
	Identifier   any    // ID or name that was not found
}

// Error implements the error interface for NotFoundError.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s not found: %v", e.ResourceType, e.Identifier)
}

// Unwrap returns the appropriate sentinel error for errors.Is() compatibility.
func (e *NotFoundError) Unwrap() error {
	switch e.ResourceType {
	case "monster":
		return ErrMonsterNotFound
	case "item":
		return ErrItemNotFound
	default:
		return ErrNotFound
	}
}

// ConfigError represents a configuration error.
//
// Use errors.As() to extract configuration details:
//
//	var configErr *ragnarokSDK.ConfigError
//	if errors.As(err, &configErr) {
//	    fmt.Printf("Config error in %s: %s\n", configErr.Field, configErr.Message)
//	}
type ConfigError struct {
	Field   string // Config field name
	Value   any    // Invalid value
	Message string // Explanation
}

// Error implements the error interface for ConfigError.
func (e *ConfigError) Error() string {
	if e.Value != nil {
		return fmt.Sprintf("config error: %s - %s (got %v)", e.Field, e.Message, e.Value)
	}
	return fmt.Sprintf("config error: %s - %s", e.Field, e.Message)
}

// Unwrap returns ErrInvalidConfig for errors.Is() compatibility.
func (e *ConfigError) Unwrap() error {
	return ErrInvalidConfig
}

// SDKError represents a structured error with context.
//
// Provides detailed error information including:
//   - Operation that failed
//   - Error code for programmatic handling
//   - Human-readable message
//   - Underlying error for error chain
//
// All SDK methods return errors that wrap SDKError for structured error handling.
//
// Example:
//
//	monster, err := sdk.GetMonsterByID(99999, mode)
//	if err != nil {
//	    var sdkErr *ragnarokSDK.SDKError
//	    if errors.As(err, &sdkErr) {
//	        fmt.Printf("Operation: %s\n", sdkErr.Op)
//	        fmt.Printf("Code: %s\n", sdkErr.Code)
//	        fmt.Printf("Message: %s\n", sdkErr.Message)
//	    }
//	}
type SDKError struct {
	// Op is the operation that failed.
	// Example: "GetMonsterByID", "AnalyzeMatchup"
	Op string

	// Err is the underlying error.
	// Can be one of the sentinel errors (ErrNotFound, ErrInvalidInput, etc.)
	Err error

	// Message is a human-readable error message with context.
	// Example: "monster not found: ID 99999"
	Message string

	// Code is an error code for programmatic handling.
	// Valid codes: "NOT_FOUND", "INVALID_CONFIG", "INVALID_INPUT", "UNSUPPORTED_MODE"
	Code string
}

// Error implements the error interface.
//
// Returns a formatted error message with operation, message, and underlying error.
func (e *SDKError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%s: %s: %v", e.Op, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

// Unwrap returns the underlying error.
//
// Enables error chain unwrapping with errors.Is() and errors.As().
// Example:
//
//	if errors.Is(err, ragnarokSDK.ErrNotFound) {
//	    // Handle not found case
//	}
func (e *SDKError) Unwrap() error {
	return e.Err
}

// =============================================================================
// Error Constructors
// =============================================================================

// NewValidationError creates a validation error with field details.
//
// Used when input parameters fail validation.
//
// Parameters:
//   - field: The field name that failed validation
//   - value: The invalid value that was provided
//   - message: Human-readable explanation of why validation failed
//
// Example:
//
//	if level < 1 || level > 99 {
//	    return NewValidationError("BaseLevel", level, "must be 1-99")
//	}
func NewValidationError(field string, value any, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Value:   value,
		Message: message,
	}
}

// NewNotFoundError creates a not found error.
//
// Used when a monster, item, or other entity is not found in the database.
//
// Parameters:
//   - op: The operation that failed (e.g., "GetMonsterByID")
//   - entityType: The type of entity (e.g., "monster", "item")
//   - identifier: The identifier used (e.g., "ID 99999", "Poring")
//
// Example:
//
//	return NewNotFoundError("GetMonsterByID", "monster", fmt.Sprintf("ID %d", id))
func NewNotFoundError(op, entityType, identifier string) *SDKError {
	// Create the underlying NotFoundError for type assertions
	notFoundErr := &NotFoundError{
		ResourceType: entityType,
		Identifier:   identifier,
	}

	return &SDKError{
		Op:      op,
		Err:     notFoundErr,
		Message: fmt.Sprintf("%s not found: %s", entityType, identifier),
		Code:    "NOT_FOUND",
	}
}

// NewConfigError creates a configuration error.
//
// Used when SDK configuration is invalid or incomplete.
//
// Parameters:
//   - field: The config field name
//   - value: The invalid value
//   - message: Explanation of why the config is invalid
//
// Example:
//
//	return NewConfigError("RathenaDBPath", "", "cannot be empty")
func NewConfigError(field string, value any, message string) *ConfigError {
	return &ConfigError{
		Field:   field,
		Value:   value,
		Message: message,
	}
}

// NewInvalidConfigError creates a new invalid configuration error (legacy).
//
// Deprecated: Use NewConfigError for more detailed error information.
//
// Parameters:
//   - op: The operation that failed (usually "NewSDK")
//   - reason: The reason for the invalid configuration
//
// Example:
//
//	return NewInvalidConfigError("NewSDK", "RathenaDBPath cannot be empty")
func NewInvalidConfigError(op, reason string) *SDKError {
	return &SDKError{
		Op:      op,
		Err:     ErrInvalidConfig,
		Message: reason,
		Code:    "INVALID_CONFIG",
	}
}

// NewInvalidInputError creates a new invalid input error.
//
// Used when input parameters are invalid or out of range.
//
// Parameters:
//   - op: The operation that failed (e.g., "AnalyzeMatchup")
//   - reason: The reason for the invalid input
//
// Example:
//
//	return NewInvalidInputError("AnalyzeMatchup", "base level must be >= 1")
func NewInvalidInputError(op, reason string) *SDKError {
	return &SDKError{
		Op:      op,
		Err:     ErrInvalidInput,
		Message: reason,
		Code:    "INVALID_INPUT",
	}
}

// NewUnsupportedModeError creates a new unsupported mode error.
//
// Used when an invalid FormulaMode is provided.
//
// Parameters:
//   - op: The operation that failed
//   - mode: The invalid FormulaMode provided
//
// Example:
//
//	return NewUnsupportedModeError("GetMonsterByID", mode)
func NewUnsupportedModeError(op string, mode FormulaMode) *SDKError {
	return &SDKError{
		Op:      op,
		Err:     ErrUnsupportedMode,
		Message: fmt.Sprintf("unsupported formula mode: %s (supported: %s, %s)", mode, FormulaModeRenewal, FormulaModeClassic),
		Code:    "UNSUPPORTED_MODE",
	}
}

// =============================================================================
// Error Checking Utilities
// =============================================================================

// IsNotFoundError checks if an error is a not found error.
//
// This is a convenience function for checking if an error indicates
// that a requested entity was not found.
//
// Example:
//
//	monster, err := sdk.GetMonsterByID(99999, mode)
//	if ragnarokSDK.IsNotFoundError(err) {
//	    // Handle not found case
//	}
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	// Check for SDKError with NOT_FOUND code
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == "NOT_FOUND"
	}
	// Check for NotFoundError directly
	var notFoundErr *NotFoundError
	if errors.As(err, &notFoundErr) {
		return true
	}
	// Check for sentinel errors
	return errors.Is(err, ErrNotFound) ||
		errors.Is(err, ErrMonsterNotFound) ||
		errors.Is(err, ErrItemNotFound)
}

// IsValidationError checks if an error is a validation error.
//
// This is a convenience function for checking if an error indicates
// that input validation failed.
//
// Example:
//
//	result, err := sdk.AnalyzeMatchup(char, monsterID, mode)
//	if ragnarokSDK.IsValidationError(err) {
//	    // Handle validation error
//	}
func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	var validationErr *ValidationError
	return errors.As(err, &validationErr)
}

// IsConfigError checks if an error is a configuration error.
//
// This is a convenience function for checking if an error indicates
// that configuration is invalid.
//
// Example:
//
//	sdk, err := ragnarokSDK.NewSDK(config)
//	if ragnarokSDK.IsConfigError(err) {
//	    // Handle config error
//	}
func IsConfigError(err error) bool {
	if err == nil {
		return false
	}
	// Check for ConfigError directly
	var configErr *ConfigError
	if errors.As(err, &configErr) {
		return true
	}
	// Check for SDKError with INVALID_CONFIG code
	if sdkErr, ok := err.(*SDKError); ok {
		return sdkErr.Code == "INVALID_CONFIG"
	}
	// Check for sentinel error
	return errors.Is(err, ErrInvalidConfig)
}
