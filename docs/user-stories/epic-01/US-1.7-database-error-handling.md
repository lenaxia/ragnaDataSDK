# User Story 1.7: Database Error Handling

**Epic:** Epic 1 - Database Loader Foundation  
**Story ID:** US-1.7  
**Status:** Not Started  
**Priority:** Medium  
**Effort:** 0.5 days

## Related Documents

- **Epic:** [EPIC-01-database-loader.md](../EPIC-01-database-loader.md)
- **LLD:** [Database/Loader Domain](../../design/2026-01-22_08_lld_database_loader.md)
- **Previous Story:** [US-1.6: Load Modifier Tables](./US-1.6-load-modifier-tables.md)
- **Next Story:** [US-1.8: Database Thread Safety](./US-1.8-database-thread-safety.md)

---

## User Story

**As a** SDK user  
**I want to** clear, actionable error messages when database loading fails  
**So that** I can diagnose and fix configuration issues quickly

---

## Context & Background

Loading a database can fail in many ways:
- **File not found**: Wrong path or missing file
- **Parse errors**: Invalid YAML syntax
- **Validation errors**: Invalid monster/item data
- **Duplicate IDs**: Data corruption
- **Type mismatches**: Wrong YAML structure

### Current Problem: Vague Errors

```go
// ❌ BAD ERROR - not helpful
err: failed to load: invalid syntax

// ✅ GOOD ERROR - actionable
err: Parse error in db/re/mob_db.yml at line 245 (monster ID 1045 "Orc Warrior"): 
     invalid Attack value "abc" - must be integer
```

### What Users Need

1. **What went wrong**: "File not found" vs "Invalid data"
2. **Where it happened**: File path, line number, entity ID/name
3. **How to fix it**: Clear message about what's invalid
4. **Context**: What operation was being performed

---

## Acceptance Criteria

### 1. Custom Error Types
- [ ] `DatabaseError` struct with fields: Operation, File, Entity, Message, Err
- [ ] Implements standard `error` interface
- [ ] Implements `Unwrap()` for error chains
- [ ] Provides structured information for logging/debugging

### 2. Error Context in File Operations
- [ ] File path included in all file errors
- [ ] "Load" errors for file read failures
- [ ] "Parse" errors for YAML syntax errors
- [ ] Include absolute path when possible

### 3. Error Context in Validation
- [ ] Entity ID and name in validation errors
- [ ] Field name that failed validation
- [ ] Expected vs actual value
- [ ] Example: "Monster ID 1002 'Poring': Level must be 1-200, got 250"

### 4. Error Context in Index Building
- [ ] Duplicate ID errors show both conflicting entities
- [ ] Example: "Duplicate item ID 1201: 'Knife' and 'Dagger' both use same ID"
- [ ] Index type in error (monster vs item)

### 5. Error Wrapping
- [ ] Use `fmt.Errorf` with `%w` to wrap errors
- [ ] Preserve original error in chain
- [ ] Enable `errors.Is()` and `errors.As()` checking
- [ ] Add context at each layer

### 6. Helper Constructor Functions
- [ ] `NewLoadError(file, err)` - File loading errors
- [ ] `NewParseError(file, err)` - YAML parsing errors
- [ ] `NewValidationError(file, entity, message)` - Validation errors
- [ ] `NewDuplicateIDError(entityType, id, name1, name2)` - Duplicate IDs

---

## Technical Implementation Guide

### Step 1: Define Error Types

**File:** `internal/database/errors.go` (NEW FILE)

```go
package database

import "fmt"

// DatabaseError represents a structured error from database operations
type DatabaseError struct {
	Op      string // Operation: Load, Parse, Validate, BuildIndices
	File    string // File path (if applicable)
	Entity  string // Entity identifier (if applicable): "Monster ID 1002 'Poring'"
	Message string // Human-readable error description
	Err     error  // Underlying error (can be nil)
}

// Error implements the error interface
func (e *DatabaseError) Error() string {
	if e.Entity != "" {
		if e.Err != nil {
			return fmt.Sprintf("%s error in %s [%s]: %s: %v",
				e.Op, e.File, e.Entity, e.Message, e.Err)
		}
		return fmt.Sprintf("%s error in %s [%s]: %s",
			e.Op, e.File, e.Entity, e.Message)
	}

	if e.File != "" {
		if e.Err != nil {
			return fmt.Sprintf("%s error in %s: %s: %v",
				e.Op, e.File, e.Message, e.Err)
		}
		return fmt.Sprintf("%s error in %s: %s",
			e.Op, e.File, e.Message)
	}

	if e.Err != nil {
		return fmt.Sprintf("%s error: %s: %v", e.Op, e.Message, e.Err)
	}
	return fmt.Sprintf("%s error: %s", e.Op, e.Message)
}

// Unwrap returns the underlying error for error chain unwrapping
func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// NewLoadError creates an error for file loading failures
func NewLoadError(file string, err error) error {
	return &DatabaseError{
		Op:      "Load",
		File:    file,
		Message: "failed to read file",
		Err:     err,
	}
}

// NewParseError creates an error for YAML parsing failures
func NewParseError(file string, err error) error {
	return &DatabaseError{
		Op:      "Parse",
		File:    file,
		Message: "failed to parse YAML",
		Err:     err,
	}
}

// NewValidationError creates an error for data validation failures
func NewValidationError(file, entity string, message string) error {
	return &DatabaseError{
		Op:      "Validate",
		File:    file,
		Entity:  entity,
		Message: message,
	}
}

// NewDuplicateIDError creates an error for duplicate ID conflicts
func NewDuplicateIDError(entityType string, id int, name1, name2 string) error {
	return &DatabaseError{
		Op:      "BuildIndices",
		Entity:  fmt.Sprintf("%s ID %d", entityType, id),
		Message: fmt.Sprintf("duplicate ID: '%s' and '%s' both use ID %d", name1, name2, id),
	}
}

// NewDuplicateNameError creates an error for duplicate name conflicts
func NewDuplicateNameError(entityType, fieldName, name, id1, id2 string) error {
	return &DatabaseError{
		Op:      "BuildIndices",
		Entity:  fmt.Sprintf("%s %s '%s'", entityType, fieldName, name),
		Message: fmt.Sprintf("duplicate %s: used by IDs %s and %s", fieldName, id1, id2),
	}
}
```

### Step 2: Update Monster Loading with Error Context

**File:** `internal/database/yaml_loader.go` (update existing - from US-1.1)

```go
// LoadMonsters loads monsters from rAthena YAML file (UPDATED for US-1.7)
func LoadMonsters(filepath string) ([]Monster, error) {
	// Read file
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, NewLoadError(filepath, err)  // Use custom error
	}

	// Parse YAML
	var db YAMLMonsterDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, NewParseError(filepath, err)  // Use custom error
	}

	// Validate monsters
	for i, monster := range db.Body {
		if err := validateMonster(&monster); err != nil {
			entity := fmt.Sprintf("Monster ID %d '%s'", monster.ID, monster.Name)
			return nil, NewValidationError(filepath, entity, err.Error())
		}
	}

	return db.Body, nil
}

// validateMonster checks if a monster has valid data (UPDATED for US-1.7)
func validateMonster(m *Monster) error {
	if m.ID == 0 {
		return fmt.Errorf("ID is required")
	}
	if m.Name == "" {
		return fmt.Errorf("Name is required")
	}
	if len(m.Attack) != 2 {
		return fmt.Errorf("Attack must have exactly 2 values [min, max], got %d", len(m.Attack))
	}
	if m.Level < 1 || m.Level > 200 {
		return fmt.Errorf("Level must be 1-200, got %d", m.Level)
	}

	// Validate enums with helpful messages
	validElements := map[string]bool{
		"Neutral": true, "Water": true, "Earth": true, "Fire": true,
		"Wind": true, "Poison": true, "Holy": true, "Dark": true,
		"Ghost": true, "Undead": true,
	}
	if !validElements[m.Element] {
		return fmt.Errorf("invalid Element '%s' (valid: Neutral, Water, Earth, Fire, Wind, Poison, Holy, Dark, Ghost, Undead)", m.Element)
	}

	validSizes := map[string]bool{"Small": true, "Medium": true, "Large": true}
	if !validSizes[m.Size] {
		return fmt.Errorf("invalid Size '%s' (valid: Small, Medium, Large)", m.Size)
	}

	return nil
}
```

### Step 3: Update Item Loading with Error Context

**File:** `internal/database/items.go` (update existing - from US-1.3)

```go
// LoadItems loads items from multiple rAthena YAML files (UPDATED for US-1.7)
func LoadItems(dbPath string, mode string) ([]Item, error) {
	var allItems []Item

	files := []struct {
		name     string
		required bool
	}{
		{"item_db_equip.yml", true},
		{"item_db_etc.yml", true},
		{"item_db_usable.yml", false},
	}

	for _, fileInfo := range files {
		filePath := filepath.Join(dbPath, mode, fileInfo.name)

		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			if fileInfo.required {
				return nil, NewLoadError(filePath, fmt.Errorf("required file not found"))
			}
			continue
		}

		items, err := loadItemFile(filePath)
		if err != nil {
			// Error already wrapped by loadItemFile
			return nil, fmt.Errorf("failed to load %s: %w", fileInfo.name, err)
		}

		allItems = append(allItems, items...)
	}

	// Validate all items with context
	for i, item := range allItems {
		if err := validateItem(&item); err != nil {
			entity := fmt.Sprintf("Item ID %d '%s'", item.ID, item.Name)
			return nil, NewValidationError("item database", entity, err.Error())
		}
		applyItemDefaults(&allItems[i])
	}

	return allItems, nil
}

// loadItemFile loads a single item database YAML file (UPDATED for US-1.7)
func loadItemFile(filePath string) ([]Item, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, NewLoadError(filePath, err)
	}

	var db YAMLItemDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return nil, NewParseError(filePath, err)
	}

	if db.Header.Type != "ITEM_DB" {
		return nil, NewParseError(filePath, fmt.Errorf("invalid database type: expected ITEM_DB, got %s", db.Header.Type))
	}

	return db.Body, nil
}

// validateItem checks if an item has valid data (UPDATED for US-1.7)
func validateItem(item *Item) error {
	if item.ID <= 0 {
		return fmt.Errorf("ID must be positive, got %d", item.ID)
	}
	if item.AegisName == "" {
		return fmt.Errorf("AegisName is required")
	}
	if item.Name == "" {
		return fmt.Errorf("Name is required")
	}
	if item.Type == "" {
		return fmt.Errorf("Type is required")
	}

	validTypes := map[string]bool{
		"Weapon": true, "Armor": true, "Healing": true, "Usable": true,
		"Card": true, "Etc": true, "Ammo": true, "DelayConsume": true, "Cash": true,
	}
	if !validTypes[item.Type] {
		return fmt.Errorf("invalid Type '%s' (valid: Weapon, Armor, Healing, Usable, Card, Etc, Ammo, DelayConsume, Cash)", item.Type)
	}

	if item.Weight < 0 {
		return fmt.Errorf("Weight cannot be negative, got %d", item.Weight)
	}
	if item.Slots < 0 || item.Slots > 4 {
		return fmt.Errorf("Slots must be 0-4, got %d", item.Slots)
	}

	if item.Gender != "" {
		validGenders := map[string]bool{"Male": true, "Female": true, "Both": true}
		if !validGenders[item.Gender] {
			return fmt.Errorf("invalid Gender '%s' (valid: Male, Female, Both)", item.Gender)
		}
	}

	return nil
}
```

### Step 4: Update Index Building with Error Context

**File:** `internal/database/indices.go` (update existing - from US-1.2, US-1.4)

```go
// buildMonsterIndices creates lookup maps for fast queries (UPDATED for US-1.7)
func (db *Database) buildMonsterIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices
	db.monstersByID = make(map[int]*Monster)
	db.monstersByAegisName = make(map[string]*Monster)
	db.monstersByName = make(map[string]*Monster)

	for i := range db.monsters {
		monster := &db.monsters[i]

		// Index by ID with better error
		if existing, exists := db.monstersByID[monster.ID]; exists {
			return NewDuplicateIDError("Monster", monster.ID, existing.Name, monster.Name)
		}
		db.monstersByID[monster.ID] = monster

		// Index by AegisName with better error
		if existing, exists := db.monstersByAegisName[monster.AegisName]; exists {
			return &DatabaseError{
				Op:      "BuildIndices",
				Entity:  fmt.Sprintf("Monster AegisName '%s'", monster.AegisName),
				Message: fmt.Sprintf("duplicate AegisName: '%s' (ID:%d) and '%s' (ID:%d)",
					existing.Name, existing.ID, monster.Name, monster.ID),
			}
		}
		db.monstersByAegisName[monster.AegisName] = monster

		// Index by Name (allow duplicates, skip silently)
		normalizedName := strings.ToLower(monster.Name)
		if _, exists := db.monstersByName[normalizedName]; !exists {
			db.monstersByName[normalizedName] = monster
		}
	}

	return nil
}

// buildItemIndices creates lookup maps for fast item queries (UPDATED for US-1.7)
func (db *Database) buildItemIndices() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// Clear existing indices
	db.itemsByID = make(map[int]*Item)
	db.itemsByAegisName = make(map[string]*Item)
	db.itemsByName = make(map[string]*Item)
	db.itemsByType = make(map[string]map[string][]*Item)

	for i := range db.items {
		item := &db.items[i]

		// Index by ID with better error
		if existing, exists := db.itemsByID[item.ID]; exists {
			return NewDuplicateIDError("Item", item.ID, existing.Name, item.Name)
		}
		db.itemsByID[item.ID] = item

		// Index by AegisName with better error
		if existing, exists := db.itemsByAegisName[item.AegisName]; exists {
			return &DatabaseError{
				Op:      "BuildIndices",
				Entity:  fmt.Sprintf("Item AegisName '%s'", item.AegisName),
				Message: fmt.Sprintf("duplicate AegisName: '%s' (ID:%d) and '%s' (ID:%d)",
					existing.Name, existing.ID, item.Name, item.ID),
			}
		}
		db.itemsByAegisName[item.AegisName] = item

		// Index by Name (allow duplicates)
		normalizedName := strings.ToLower(item.Name)
		if _, exists := db.itemsByName[normalizedName]; !exists {
			db.itemsByName[normalizedName] = item
		}

		// Index by Type/SubType
		itemType := item.Type
		subType := item.SubType
		if subType == "" {
			subType = "_default"
		}
		if db.itemsByType[itemType] == nil {
			db.itemsByType[itemType] = make(map[string][]*Item)
		}
		db.itemsByType[itemType][subType] = append(db.itemsByType[itemType][subType], item)
	}

	return nil
}
```

### Step 5: Write Comprehensive Tests

**File:** `internal/database/errors_test.go` (NEW FILE)

```go
package database

import (
	"errors"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestDatabaseError_Error(t *testing.T) {
	testCases := []struct {
		name     string
		err      *DatabaseError
		expected string
	}{
		{
			name: "Full error with all fields",
			err: &DatabaseError{
				Op:      "Load",
				File:    "/path/to/file.yml",
				Entity:  "Monster ID 1002 'Poring'",
				Message: "invalid data",
				Err:     errors.New("underlying error"),
			},
			expected: "Load error in /path/to/file.yml [Monster ID 1002 'Poring']: invalid data: underlying error",
		},
		{
			name: "Error without underlying error",
			err: &DatabaseError{
				Op:      "Validate",
				File:    "mob_db.yml",
				Entity:  "Monster ID 1002",
				Message: "Level out of range",
			},
			expected: "Validate error in mob_db.yml [Monster ID 1002]: Level out of range",
		},
		{
			name: "Error without entity",
			err: &DatabaseError{
				Op:      "Parse",
				File:    "item_db.yml",
				Message: "invalid YAML syntax",
				Err:     errors.New("line 42"),
			},
			expected: "Parse error in item_db.yml: invalid YAML syntax: line 42",
		},
		{
			name: "Error without file",
			err: &DatabaseError{
				Op:      "BuildIndices",
				Message: "duplicate ID found",
				Err:     errors.New("ID 1002"),
			},
			expected: "BuildIndices error: duplicate ID found: ID 1002",
		},
		{
			name: "Minimal error",
			err: &DatabaseError{
				Op:      "Load",
				Message: "failed",
			},
			expected: "Load error: failed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.err.Error())
		})
	}
}

func TestDatabaseError_Unwrap(t *testing.T) {
	underlyingErr := errors.New("underlying error")
	dbErr := &DatabaseError{
		Op:      "Load",
		Message: "failed",
		Err:     underlyingErr,
	}

	// Test Unwrap
	unwrapped := dbErr.Unwrap()
	assert.Equal(t, underlyingErr, unwrapped)

	// Test errors.Is
	assert.True(t, errors.Is(dbErr, underlyingErr))
}

func TestNewLoadError(t *testing.T) {
	file := "/path/to/file.yml"
	underlyingErr := errors.New("file not found")

	err := NewLoadError(file, underlyingErr)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Load error")
	assert.Contains(t, err.Error(), file)
	assert.Contains(t, err.Error(), "failed to read file")
	assert.True(t, errors.Is(err, underlyingErr))
}

func TestNewParseError(t *testing.T) {
	file := "/path/to/file.yml"
	underlyingErr := errors.New("invalid YAML")

	err := NewParseError(file, underlyingErr)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Parse error")
	assert.Contains(t, err.Error(), file)
	assert.Contains(t, err.Error(), "failed to parse YAML")
	assert.True(t, errors.Is(err, underlyingErr))
}

func TestNewValidationError(t *testing.T) {
	file := "mob_db.yml"
	entity := "Monster ID 1002 'Poring'"
	message := "Level must be 1-200, got 250"

	err := NewValidationError(file, entity, message)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Validate error")
	assert.Contains(t, err.Error(), file)
	assert.Contains(t, err.Error(), entity)
	assert.Contains(t, err.Error(), message)
}

func TestNewDuplicateIDError(t *testing.T) {
	err := NewDuplicateIDError("Monster", 1002, "Poring", "Poring Clone")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "BuildIndices error")
	assert.Contains(t, err.Error(), "Monster ID 1002")
	assert.Contains(t, err.Error(), "Poring")
	assert.Contains(t, err.Error(), "Poring Clone")
	assert.Contains(t, err.Error(), "duplicate ID")
}

func TestLoadMonsters_FileNotFound(t *testing.T) {
	_, err := LoadMonsters("/nonexistent/file.yml")

	assert.Error(t, err)
	
	// Check if it's a DatabaseError
	var dbErr *DatabaseError
	assert.True(t, errors.As(err, &dbErr))
	assert.Equal(t, "Load", dbErr.Op)
	assert.Contains(t, dbErr.File, "nonexistent")
}

func TestLoadMonsters_ValidationError(t *testing.T) {
	// This would need a test fixture with invalid data
	// For now, test that validation errors are properly wrapped
	
	monster := &Monster{
		ID:      0, // Invalid: must be > 0
		Name:    "Test",
		Attack:  []int{10, 20},
		Element: "Fire",
		Size:    "Medium",
		Level:   1,
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ID")
}

func TestValidateMonster_InvalidLevel(t *testing.T) {
	monster := &Monster{
		ID:      1002,
		Name:    "Poring",
		Attack:  []int{1, 1},
		Element: "Water",
		Size:    "Medium",
		Level:   250, // Invalid: max is 200
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Level must be 1-200")
	assert.Contains(t, err.Error(), "250")
}

func TestValidateMonster_InvalidElement(t *testing.T) {
	monster := &Monster{
		ID:      1002,
		Name:    "Poring",
		Attack:  []int{1, 1},
		Element: "InvalidElement",
		Size:    "Medium",
		Level:   1,
	}

	err := validateMonster(monster)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Element")
	assert.Contains(t, err.Error(), "InvalidElement")
	assert.Contains(t, err.Error(), "valid:")
}

func TestValidateItem_InvalidType(t *testing.T) {
	item := &Item{
		ID:        1201,
		AegisName: "Knife",
		Name:      "Knife",
		Type:      "InvalidType",
	}

	err := validateItem(item)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid Type")
	assert.Contains(t, err.Error(), "InvalidType")
	assert.Contains(t, err.Error(), "valid:")
}

func TestBuildMonsterIndices_DuplicateID(t *testing.T) {
	db := NewDatabase("re")
	db.monsters = []Monster{
		{ID: 1002, AegisName: "PORING", Name: "Poring"},
		{ID: 1002, AegisName: "PORING2", Name: "Poring Clone"},
	}

	err := db.buildMonsterIndices()
	assert.Error(t, err)
	
	var dbErr *DatabaseError
	assert.True(t, errors.As(err, &dbErr))
	assert.Equal(t, "BuildIndices", dbErr.Op)
	assert.Contains(t, err.Error(), "duplicate")
	assert.Contains(t, err.Error(), "1002")
	assert.Contains(t, err.Error(), "Poring")
	assert.Contains(t, err.Error(), "Poring Clone")
}

func TestBuildItemIndices_DuplicateID(t *testing.T) {
	db := NewDatabase("re")
	db.items = []Item{
		{ID: 1201, AegisName: "Knife", Name: "Knife", Type: "Weapon"},
		{ID: 1201, AegisName: "Knife2", Name: "Knife Clone", Type: "Weapon"},
	}

	err := db.buildItemIndices()
	assert.Error(t, err)
	
	var dbErr *DatabaseError
	assert.True(t, errors.As(err, &dbErr))
	assert.Equal(t, "BuildIndices", dbErr.Op)
	assert.Contains(t, err.Error(), "duplicate")
	assert.Contains(t, err.Error(), "1201")
}
```

---

## Implementation Steps

### Phase 1: Define Error Types (1 hour)
1. Create `errors.go` file
2. Define `DatabaseError` struct
3. Implement `Error()` method with formatting
4. Implement `Unwrap()` method
5. Create constructor helper functions

### Phase 2: Update Monster Loading (1 hour)
1. Update `LoadMonsters()` to use `NewLoadError` and `NewParseError`
2. Update `validateMonster()` with detailed messages
3. Include valid values in enum error messages

### Phase 3: Update Item Loading (1 hour)
1. Update `LoadItems()` and `loadItemFile()` with error wrappers
2. Update `validateItem()` with detailed messages
3. Ensure file paths included in all errors

### Phase 4: Update Index Building (30 minutes)
1. Update `buildMonsterIndices()` with `NewDuplicateIDError`
2. Update `buildItemIndices()` with `NewDuplicateIDError`
3. Improve AegisName duplicate errors

### Phase 5: Testing (2 hours)
1. Test `DatabaseError` formatting
2. Test `Unwrap()` functionality
3. Test constructor functions
4. Test error messages from real operations
5. Test `errors.Is()` and `errors.As()` work correctly
6. Achieve 90%+ code coverage

---

## Testing Checklist

- [ ] Test DatabaseError.Error() formatting
- [ ] Test DatabaseError.Unwrap()
- [ ] Test errors.Is() works
- [ ] Test errors.As() works
- [ ] Test NewLoadError constructor
- [ ] Test NewParseError constructor
- [ ] Test NewValidationError constructor
- [ ] Test NewDuplicateIDError constructor
- [ ] Test file not found error message
- [ ] Test parse error message
- [ ] Test validation error with entity context
- [ ] Test duplicate ID error with both names
- [ ] Test invalid element error shows valid values
- [ ] Test invalid type error shows valid values
- [ ] Test level out of range error shows value
- [ ] Achieve 90%+ code coverage

---

## Performance Requirements

- [ ] Error creation: <1µs (negligible overhead)
- [ ] Error formatting: <10µs
- [ ] No heap allocations in hot paths (errors are exceptional)

---

## Common Pitfalls to Avoid

### 1. Losing Error Context
```go
// ❌ WRONG - loses original error
if err != nil {
    return fmt.Errorf("failed: %s", err.Error())
}

// ✅ CORRECT - preserves error chain
if err != nil {
    return fmt.Errorf("failed: %w", err)
}
```

### 2. Not Including File Path
```go
// ❌ WRONG - user doesn't know which file
return errors.New("parse error")

// ✅ CORRECT - includes context
return NewParseError(filepath, err)
```

### 3. Vague Validation Messages
```go
// ❌ WRONG - what's wrong? what's valid?
return fmt.Errorf("invalid value")

// ✅ CORRECT - specific, actionable
return fmt.Errorf("Level must be 1-200, got %d", m.Level)
```

### 4. Not Using Structured Errors
```go
// ❌ WRONG - just a string, can't programmatically check
return fmt.Errorf("duplicate ID: %d", id)

// ✅ CORRECT - structured, can use errors.As()
return NewDuplicateIDError("Monster", id, name1, name2)
```

---

## Definition of Done

- [ ] All acceptance criteria met
- [ ] DatabaseError struct defined
- [ ] Error() and Unwrap() implemented
- [ ] Constructor functions created
- [ ] Monster loading uses custom errors
- [ ] Item loading uses custom errors
- [ ] Index building uses custom errors
- [ ] All error messages include context (file, entity, field)
- [ ] Invalid enum errors show valid values
- [ ] Duplicate ID errors show conflicting names
- [ ] All unit tests written and passing (15+ tests)
- [ ] Test coverage ≥90%
- [ ] Error messages are clear and actionable
- [ ] errors.Is() and errors.As() work correctly
- [ ] Code reviewed
- [ ] No linting errors
- [ ] Documentation comments added

---

## Example Error Messages

### Good Error Messages

```
Load error in /home/user/rathena/db/re/mob_db.yml: failed to read file: permission denied

Parse error in /home/user/rathena/db/re/mob_db.yml: failed to parse YAML: line 245: mapping values are not allowed in this context

Validate error in mob_db.yml [Monster ID 1045 'Orc Warrior']: Level must be 1-200, got 250

Validate error in item_db.yml [Item ID 1201 'Knife']: invalid Type 'InvalidType' (valid: Weapon, Armor, Healing, Usable, Card, Etc, Ammo, DelayConsume, Cash)

BuildIndices error [Monster ID 1002]: duplicate ID: 'Poring' and 'Poring Clone' both use ID 1002

BuildIndices error [Item AegisName 'Knife']: duplicate AegisName: 'Knife' (ID:1201) and 'Dagger' (ID:1202)
```

---

## Next Steps

After completing this story:
1. Review all error messages for clarity
2. Update documentation with common errors and solutions
3. Consider adding error codes for programmatic handling (future enhancement)
4. Move to **US-1.8: Database Thread Safety** (final story in Epic 1)
