package database

import "fmt"

// DatabaseError represents a structured error from database operations.
// It provides detailed context about what went wrong, where, and with which entity.
type DatabaseError struct {
	Op      string
	File    string
	Entity  string
	Message string
	Err     error
}

// Error implements the error interface.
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

// Unwrap returns the underlying error for error chain unwrapping.
func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// NewLoadError creates an error for file loading failures.
func NewLoadError(file string, err error) error {
	return &DatabaseError{
		Op:      "Load",
		File:    file,
		Message: "failed to read file",
		Err:     err,
	}
}

// NewParseError creates an error for YAML parsing failures.
// The first form takes (file, err), the second form takes (file, line, reason).
func NewParseError(file string, args ...interface{}) error {
	if len(args) == 1 {
		err, ok := args[0].(error)
		if ok {
			return &DatabaseError{
				Op:      "Parse",
				File:    file,
				Message: "failed to parse YAML",
				Err:     err,
			}
		}
	}

	if len(args) == 2 {
		line, lineOk := args[0].(int)
		reason, reasonOk := args[1].(string)
		if lineOk && reasonOk {
			return &DatabaseError{
				Op:      "Parse",
				File:    file,
				Message: fmt.Sprintf("failed to parse YAML at line %d: %s", line, reason),
			}
		}
	}

	return &DatabaseError{
		Op:      "Parse",
		File:    file,
		Message: "failed to parse YAML",
	}
}

// NewValidationError creates an error for data validation failures.
// The first form takes (file, entity, message).
// The second form takes (file, entity, field, value, reason).
func NewValidationError(file string, entity string, args ...interface{}) error {
	if len(args) == 1 {
		message, ok := args[0].(string)
		if ok {
			return &DatabaseError{
				Op:      "Validate",
				File:    file,
				Entity:  entity,
				Message: message,
			}
		}
	}

	if len(args) == 3 {
		field, fieldOk := args[0].(string)
		value := args[1]
		reason, reasonOk := args[2].(string)
		if fieldOk && reasonOk {
			return &DatabaseError{
				Op:      "Validate",
				File:    file,
				Entity:  entity,
				Message: fmt.Sprintf("%s %v %s", field, value, reason),
			}
		}
	}

	return &DatabaseError{
		Op:      "Validate",
		File:    file,
		Entity:  entity,
		Message: "validation failed",
	}
}

// NewDuplicateIDError creates an error for duplicate ID conflicts.
func NewDuplicateIDError(entityType string, id int, name1, name2 string) error {
	return &DatabaseError{
		Op:      "BuildIndices",
		Entity:  fmt.Sprintf("%s ID %d", entityType, id),
		Message: fmt.Sprintf("duplicate ID: '%s' and '%s' both use ID %d", name1, name2, id),
	}
}
