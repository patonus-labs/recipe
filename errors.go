package recipe

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidURL reports a present but unparsable or non-HTTP(S) source URL.
	ErrInvalidURL = errors.New("recipe: invalid source URL")
	// ErrUnsupportedSite reports a host not present in the registry while
	// supported-only mode is enabled. Registered schema-only hosts are
	// supported and do not return this error.
	ErrUnsupportedSite = errors.New("recipe: unsupported site")
	// ErrNotFound reports that no recipe-shaped data was found when no
	// registered site scraper took ownership. A registered site scraper may
	// return an empty partial Recipe with a nil error, matching upstream's
	// scraper-object behavior.
	ErrNotFound = errors.New("recipe: no recipe found")
	// ErrInputTooLarge reports HTML larger than the configured input limit.
	ErrInputTooLarge = errors.New("recipe: input too large")
	// ErrIncomplete reports missing ingredients or instructions when
	// WithRequireComplete is enabled.
	ErrIncomplete = errors.New("recipe: incomplete recipe")
)

// IncompleteError describes the fields that were missing when
// WithRequireComplete was enabled. It unwraps to ErrIncomplete.
type IncompleteError struct {
	// Missing is the same sorted diagnostic set returned in Recipe.Missing.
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
