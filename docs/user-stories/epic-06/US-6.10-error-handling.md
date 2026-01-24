# User Story 6.10: Error Handling

**Epic:** Epic 6 - SDK Public API Layer  
**Story ID:** US-6.10  
**Status:** Not Started  
**Priority:** High (P1)  
**Effort Estimate:** 0.25 days  
**Dependencies:** All previous US-6.* stories

---

## Related Documents

- **Epic:** [EPIC-06-sdk-api-layer.md](../EPIC-06-sdk-api-layer.md)
- **LLD:** [SDK API Layer](../../design/2026-01-22_11_lld_sdk_api_layer.md)
- **Go Error Handling:** [Error Handling and Go](https://go.dev/blog/error-handling-and-go)

---

## User Story Statement

**As a** SDK consumer  
**I want to** receive clear, actionable error messages  
**So that** I can quickly diagnose and fix issues

---

## Context & Background

Good error handling is critical for developer experience. Errors should:

1. **Be clear:** Explain what went wrong
2. **Be actionable:** Suggest how to fix it
3. **Provide context:** Include relevant details (IDs, names, values)
4. **Be type-safe:** Use sentinel errors for programmatic handling
5. **Follow Go conventions:** Use error wrapping, Is/As patterns

**Error Categories:**
- **Validation errors:** Invalid input parameters
- **Not found errors:** Missing monsters/items
- **Initialization errors:** SDK setup failures
- **Calculation errors:** Formula computation failures
- **Database errors:** Data loading failures

---

## Acceptance Criteria

### Functional Requirements

- [ ] **AC1:** Sentinel errors defined for common cases
  - ErrNotInitialized, ErrMonsterNotFound, ErrItemNotFound
  - ErrInvalidConfig, ErrInvalidInput
  - ErrDatabaseLoad, ErrCalculationFailed
  
- [ ] **AC2:** Error messages include context
  - Which field was invalid
  - Which ID was not found
  - What value was out of range
  
- [ ] **AC3:** Errors follow Go conventions
  - Use `fmt.Errorf` with %w for wrapping
  - Support `errors.Is()` and `errors.As()`
  - Return nil on success, error on failure
  
- [ ] **AC4:** Validation errors are specific
  - "BaseLevel must be 1-99, got 0"
  - "monster ID 99999 not found"
  - "MinLevel cannot be greater than MaxLevel"
  
- [ ] **AC5:** Error types for programmatic handling
  - ValidationError with field name
  - NotFoundError with resource type and ID
  - ConfigError with specific issue

### Quality Requirements

- [ ] **AC6:** No panics in library code
  - All errors returned, never panic
  - Recover from internal panics if necessary
  
- [ ] **AC7:** Error documentation
  - All error types documented
  - Common errors listed in godoc
  
- [ ] **AC8:** Consistent error formatting
  - Use standard format: "operation failed: reason"
  - Include context systematically
  
- [ ] **AC9:** Testable error conditions
  - All error paths have unit tests
  - Error messages verified in tests

---

## Technical Implementation Guide

### Step 1: Define Sentinel Errors

**File:** `pkg/ragnarokSDK/errors.go`

```go
package ragnarokSDK

import (
    "errors"
    "fmt"
)

// Sentinel errors for common cases.
// Use errors.Is() to check for these errors.
var (
    // Initialization errors
    ErrNotInitialized = errors.New("SDK not initialized")
    ErrInvalidConfig  = errors.New("invalid configuration")
    ErrDatabaseLoad   = errors.New("failed to load database")
    
    // Lookup errors
    ErrMonsterNotFound = errors.New("monster not found")
    ErrItemNotFound    = errors.New("item not found")
    
    // Validation errors
    ErrInvalidInput = errors.New("invalid input")
    ErrInvalidQuery = errors.New("invalid query")
    
    // Calculation errors
    ErrCalculationFailed = errors.New("calculation failed")
)

// ValidationError represents an input validation failure.
//
// Use errors.As() to extract field-specific information:
//
//    var validationErr *ragnarokSDK.ValidationError
//    if errors.As(err, &validationErr) {
//        fmt.Printf("Invalid field: %s\n", validationErr.Field)
//    }
type ValidationError struct {
    Field   string // Field name that failed validation
    Value   any    // Invalid value
    Message string // Human-readable explanation
}

func (e *ValidationError) Error() string {
    if e.Value != nil {
        return fmt.Sprintf("%s: %s (got %v)", e.Field, e.Message, e.Value)
    }
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// NewValidationError creates a validation error.
func NewValidationError(field string, value any, message string) error {
    return &ValidationError{
        Field:   field,
        Value:   value,
        Message: message,
    }
}

// NotFoundError represents a resource not found error.
//
// Use errors.As() to extract resource information:
//
//    var notFoundErr *ragnarokSDK.NotFoundError
//    if errors.As(err, &notFoundErr) {
//        fmt.Printf("Missing %s: %v\n", notFoundErr.ResourceType, notFoundErr.Identifier)
//    }
type NotFoundError struct {
    ResourceType string // "monster", "item", etc.
    Identifier   any    // ID or name that was not found
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s not found: %v", e.ResourceType, e.Identifier)
}

// NewNotFoundError creates a not found error.
func NewNotFoundError(resourceType string, identifier any) error {
    return &NotFoundError{
        ResourceType: resourceType,
        Identifier:   identifier,
    }
}

// ConfigError represents a configuration error.
type ConfigError struct {
    Field   string // Config field name
    Value   any    // Invalid value
    Message string // Explanation
}

func (e *ConfigError) Error() string {
    if e.Value != nil {
        return fmt.Sprintf("config error: %s - %s (got %v)", e.Field, e.Message, e.Value)
    }
    return fmt.Sprintf("config error: %s - %s", e.Field, e.Message)
}

// NewConfigError creates a configuration error.
func NewConfigError(field string, value any, message string) error {
    return &ConfigError{
        Field:   field,
        Value:   value,
        Message: message,
    }
}
```

### Step 2: Usage Examples in SDK Methods

**File:** `pkg/ragnarokSDK/example_errors.go` (example usage)

```go
package ragnarokSDK

import "fmt"

// Example: Monster lookup with error handling
func (sdk *SDK) GetMonsterByIDExample(id int) (*MonsterInfo, error) {
    // Check initialization
    if !sdk.initialized {
        return nil, ErrNotInitialized
    }
    
    // Validate input
    if id <= 0 {
        return nil, NewValidationError("id", id, "must be positive")
    }
    
    // Look up monster
    monster, err := sdk.db.GetMonsterByID(id)
    if err != nil {
        // Wrap database error with context
        return nil, fmt.Errorf("failed to get monster by ID %d: %w", id, err)
    }
    
    if monster == nil {
        // Return typed error
        return nil, NewNotFoundError("monster", id)
    }
    
    return sdk.convertMonsterToPublic(monster), nil
}

// Example: Character validation with detailed errors
func validateCharacterInputExample(char CharacterInput) error {
    if char.BaseLevel < 1 || char.BaseLevel > 99 {
        return NewValidationError("BaseLevel", char.BaseLevel, "must be 1-99")
    }
    
    if char.JobLevel < 1 || char.JobLevel > 50 {
        return NewValidationError("JobLevel", char.JobLevel, "must be 1-50")
    }
    
    if char.STR < 1 || char.STR > 99 {
        return NewValidationError("STR", char.STR, "must be 1-99")
    }
    
    if char.JobClass == "" {
        return NewValidationError("JobClass", nil, "cannot be empty")
    }
    
    return nil
}

// Example: Config validation with detailed errors
func validateConfigExample(config Config) error {
    if config.RathenaDBPath == "" {
        return NewConfigError("RathenaDBPath", nil, "cannot be empty")
    }
    
    if config.Mode != "re" && config.Mode != "pre-re" {
        return NewConfigError("Mode", config.Mode, "must be 're' or 'pre-re'")
    }
    
    validRegions := map[string]bool{"iro": true, "kro": true, "jro": true}
    if config.Region != "" && !validRegions[config.Region] {
        return NewConfigError("Region", config.Region, "must be 'iro', 'kro', or 'jro'")
    }
    
    if config.Cache.MaxSize < 0 {
        return NewConfigError("Cache.MaxSize", config.Cache.MaxSize, "cannot be negative")
    }
    
    return nil
}
```

---

## Test Coverage Requirements

### Unit Tests

**File:** `pkg/ragnarokSDK/errors_test.go`

```go
func TestSentinelErrors(t *testing.T) {
    tests := []struct {
        name string
        err  error
    }{
        {"NotInitialized", ErrNotInitialized},
        {"MonsterNotFound", ErrMonsterNotFound},
        {"ItemNotFound", ErrItemNotFound},
        {"InvalidConfig", ErrInvalidConfig},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            assert.NotNil(t, tt.err)
            assert.NotEmpty(t, tt.err.Error())
        })
    }
}

func TestValidationError(t *testing.T) {
    err := NewValidationError("BaseLevel", 0, "must be 1-99")
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "BaseLevel")
    assert.Contains(t, err.Error(), "must be 1-99")
    assert.Contains(t, err.Error(), "0")
    
    // Test type assertion
    var validationErr *ValidationError
    require.True(t, errors.As(err, &validationErr))
    assert.Equal(t, "BaseLevel", validationErr.Field)
    assert.Equal(t, 0, validationErr.Value)
}

func TestNotFoundError(t *testing.T) {
    err := NewNotFoundError("monster", 99999)
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "monster")
    assert.Contains(t, err.Error(), "99999")
    
    // Test type assertion
    var notFoundErr *NotFoundError
    require.True(t, errors.As(err, &notFoundErr))
    assert.Equal(t, "monster", notFoundErr.ResourceType)
    assert.Equal(t, 99999, notFoundErr.Identifier)
}

func TestConfigError(t *testing.T) {
    err := NewConfigError("Mode", "invalid", "must be 're' or 'pre-re'")
    
    require.Error(t, err)
    assert.Contains(t, err.Error(), "Mode")
    assert.Contains(t, err.Error(), "invalid")
    
    // Test type assertion
    var configErr *ConfigError
    require.True(t, errors.As(err, &configErr))
    assert.Equal(t, "Mode", configErr.Field)
}

func TestErrorWrapping(t *testing.T) {
    baseErr := NewNotFoundError("monster", 1002)
    wrappedErr := fmt.Errorf("lookup failed: %w", baseErr)
    
    // errors.Is should work with wrapped errors
    assert.True(t, errors.Is(wrappedErr, baseErr))
    
    // errors.As should work with wrapped errors
    var notFoundErr *NotFoundError
    assert.True(t, errors.As(wrappedErr, &notFoundErr))
    assert.Equal(t, "monster", notFoundErr.ResourceType)
}

func TestErrorHandlingInSDKMethods(t *testing.T) {
    sdk := setupTestSDK(t)
    
    // Test not found error
    _, err := sdk.GetMonsterByID(99999)
    require.Error(t, err)
    
    var notFoundErr *NotFoundError
    assert.True(t, errors.As(err, &notFoundErr))
    assert.Equal(t, "monster", notFoundErr.ResourceType)
    assert.Equal(t, 99999, notFoundErr.Identifier)
}
```

---

## API Examples

### Example 1: Basic Error Checking

```go
monster, err := sdk.GetMonsterByID(1002)
if err != nil {
    log.Fatalf("Failed to get monster: %v", err)
}
```

### Example 2: Type-Specific Error Handling

```go
monster, err := sdk.GetMonsterByID(99999)
if err != nil {
    // Check for specific error type
    if errors.Is(err, ragnarokSDK.ErrMonsterNotFound) {
        fmt.Println("Monster doesn't exist")
        return
    }
    
    // Extract details from typed error
    var notFoundErr *ragnarokSDK.NotFoundError
    if errors.As(err, &notFoundErr) {
        fmt.Printf("Resource %s not found: %v\n", 
            notFoundErr.ResourceType, 
            notFoundErr.Identifier)
        return
    }
    
    // Unknown error
    log.Fatalf("Unexpected error: %v", err)
}
```

### Example 3: Validation Error Handling

```go
char := ragnarokSDK.CharacterInput{
    BaseLevel: 0, // Invalid
    STR:       1,
}

result, err := sdk.AnalyzeMatchup(char, 1002)
if err != nil {
    var validationErr *ragnarokSDK.ValidationError
    if errors.As(err, &validationErr) {
        fmt.Printf("Invalid %s: %s\n", 
            validationErr.Field, 
            validationErr.Message)
        // Output: Invalid BaseLevel: must be 1-99
        return
    }
    
    log.Fatalf("Error: %v", err)
}
```

### Example 4: Config Error Handling

```go
sdk, err := ragnarokSDK.NewSDK(ragnarokSDK.Config{
    RathenaDBPath: "",
    Mode:          "invalid",
})
if err != nil {
    var configErr *ragnarokSDK.ConfigError
    if errors.As(err, &configErr) {
        fmt.Printf("Configuration error in %s: %s\n", 
            configErr.Field, 
            configErr.Message)
        return
    }
    
    log.Fatalf("Failed to initialize: %v", err)
}
```

---

## Definition of Done

- [ ] All sentinel errors defined
- [ ] ValidationError, NotFoundError, ConfigError types implemented
- [ ] Error constructors (New*Error functions) implemented
- [ ] All SDK methods use consistent error handling
- [ ] Error messages include context (IDs, field names, values)
- [ ] Unit tests for all error types
- [ ] Integration tests verify error handling
- [ ] Godoc comments on all error types
- [ ] Examples documented
- [ ] No panics in library code

---

## Common Pitfalls

### Pitfall 1: Generic Error Messages
**Problem:** "invalid input" without details  
**Solution:** "BaseLevel must be 1-99, got 0"

### Pitfall 2: Losing Error Context
**Problem:** Returning `err` directly from internal calls  
**Solution:** Use `fmt.Errorf("operation failed: %w", err)`

### Pitfall 3: Not Using Sentinel Errors
**Problem:** String comparison: `err.Error() == "not found"`  
**Solution:** `errors.Is(err, ErrMonsterNotFound)`

### Pitfall 4: Panicking in Library Code
**Problem:** `panic("invalid config")`  
**Solution:** `return nil, ErrInvalidConfig`

### Pitfall 5: Inconsistent Error Formats
**Problem:** Mix of formats across methods  
**Solution:** Use standard format: "operation failed: %w"

---

## Notes

- Error handling is often overlooked but critical for DX
- Good errors save hours of debugging time
- Follow Go conventions for compatibility
- Type-safe errors enable programmatic handling
- Clear messages reduce support burden
