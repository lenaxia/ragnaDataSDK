package database

import (
	"errors"
	"fmt"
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
		{
			name: "Error with file but no entity or underlying error",
			err: &DatabaseError{
				Op:      "Validate",
				File:    "mob_db.yml",
				Message: "no monsters found",
			},
			expected: "Validate error in mob_db.yml: no monsters found",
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

	unwrapped := dbErr.Unwrap()
	assert.Equal(t, underlyingErr, unwrapped)

	assert.True(t, errors.Is(dbErr, underlyingErr))
}

func TestDatabaseError_UnwrapNil(t *testing.T) {
	dbErr := &DatabaseError{
		Op:      "Load",
		Message: "failed",
		Err:     nil,
	}

	unwrapped := dbErr.Unwrap()
	assert.Nil(t, unwrapped)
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

func TestNewParseError_WithLineNumber(t *testing.T) {
	file := "/path/to/file.yml"

	err := NewParseError(file, 42, "invalid field 'xyz'")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Parse error")
	assert.Contains(t, err.Error(), file)
	assert.Contains(t, err.Error(), "line 42")
	assert.Contains(t, err.Error(), "invalid field 'xyz'")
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

func TestNewValidationError_WithFieldAndValue(t *testing.T) {
	err := NewValidationError("mob_db.yml", "Monster ID 1002 'Poring'", "Level", 250, "must be 1-200")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Validate error")
	assert.Contains(t, err.Error(), "Monster ID 1002")
	assert.Contains(t, err.Error(), "Level")
	assert.Contains(t, err.Error(), "250")
	assert.Contains(t, err.Error(), "must be 1-200")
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

func TestNewDuplicateIDError_Items(t *testing.T) {
	err := NewDuplicateIDError("Item", 1201, "Knife", "Dagger")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "BuildIndices error")
	assert.Contains(t, err.Error(), "Item ID 1201")
	assert.Contains(t, err.Error(), "Knife")
	assert.Contains(t, err.Error(), "Dagger")
}

func TestErrorsAs_DatabaseError(t *testing.T) {
	underlyingErr := errors.New("file not found")
	err := NewLoadError("/path/to/file.yml", underlyingErr)

	var dbErr *DatabaseError
	assert.True(t, errors.As(err, &dbErr))
	assert.Equal(t, "Load", dbErr.Op)
	assert.Contains(t, dbErr.File, "/path/to/file.yml")
}

func TestErrorsIs_PreservesChain(t *testing.T) {
	underlyingErr := fmt.Errorf("permission denied")
	loadErr := NewLoadError("/path/to/file.yml", underlyingErr)

	assert.True(t, errors.Is(loadErr, underlyingErr))
}

func TestDatabaseError_ErrorsAs(t *testing.T) {
	underlyingErr := errors.New("file not found")
	err := NewLoadError("/path/to/file.yml", underlyingErr)

	var dbErr *DatabaseError
	assert.True(t, errors.As(err, &dbErr))
	assert.Equal(t, "Load", dbErr.Op)
	assert.Contains(t, dbErr.File, "/path/to/file.yml")
}
