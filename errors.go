package recipe

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidURL reports a present but unparsable source URL.
	ErrInvalidURL = errors.New("recipe: invalid source URL")
	// ErrUnsupportedSite reports a host not present in the registry while
	// supported-only mode is enabled.
	ErrUnsupportedSite = errors.New("recipe: unsupported site")
	// ErrNotFound reports that no recipe-shaped data was found.
	ErrNotFound = errors.New("recipe: no recipe found")
	// ErrIncomplete reports missing ingredients or instructions when
	// WithRequireComplete is enabled.
	ErrIncomplete = errors.New("recipe: incomplete recipe")
)

// IncompleteError describes which required fields were missing. It unwraps to
// ErrIncomplete.
type IncompleteError struct {
	Missing []Field
}

// Error implements error.
func (e *IncompleteError) Error() string {
	if e == nil || len(e.Missing) == 0 {
		return ErrIncomplete.Error()
	}
	fields := make([]string, len(e.Missing))
	for i, field := range e.Missing {
		fields[i] = string(field)
	}
	return fmt.Sprintf("%s: missing %s", ErrIncomplete, strings.Join(fields, ", "))
}

// Unwrap returns ErrIncomplete.
func (e *IncompleteError) Unwrap() error {
	return ErrIncomplete
}
