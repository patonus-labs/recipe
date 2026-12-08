// Package conformance loads the pinned upstream fixture corpus for Go tests.
//
// The corpus is cached outside the repository and is never committed. Tests
// that need it use the conformance build tag and RECIPE_CONFORMANCE_CORPUS.
package conformance

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/patonus-labs/recipe/eval/internal/corpus"
)

// Case is one upstream fixture and its expected recipe JSON.
type Case struct {
	ID           string
	Host         string
	HTMLPath     string
	ExpectedPath string
	Expected     map[string]any
}

// Load discovers all fixture pairs under <root>/tests/test_data.
func Load(root string) ([]Case, error) {
	discovered, err := corpus.Discover(root)
	if err != nil {
		return nil, err
	}
	cases := make([]Case, 0, len(discovered))
	for _, c := range discovered {
		data, err := os.ReadFile(c.ExpectedPath)
		if err != nil {
			return nil, fmt.Errorf("read expected %s: %w", c.ExpectedPath, err)
		}
		var expected map[string]any
		if err := json.Unmarshal(data, &expected); err != nil {
			return nil, fmt.Errorf("decode expected %s: %w", c.ExpectedPath, err)
		}
		cases = append(cases, Case{
			ID:           c.ID,
			Host:         c.Host,
			HTMLPath:     c.HTMLPath,
			ExpectedPath: c.ExpectedPath,
			Expected:     expected,
		})
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	return cases, nil
}

// Root returns the configured corpus root or the default eval cache path.
func Root() string {
	if root := os.Getenv("RECIPE_CONFORMANCE_CORPUS"); root != "" {
		return root
	}
	return filepath.Join("..", "datasets", "recipe-scrapers-15.14.0")
}

// Filter returns cases whose host matches host, or all cases when host is empty.
func Filter(cases []Case, host string) []Case {
	if host == "" {
		return cases
	}
	var out []Case
	for _, c := range cases {
		if c.Host == host {
			out = append(out, c)
		}
	}
	return out
}

// ExpectedFields returns the expected JSON field names in stable order.
func ExpectedFields(expected map[string]any) []string {
	fields := make([]string, 0, len(expected))
	for field := range expected {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

// IsFixturePath reports whether a path points at an upstream fixture.
func IsFixturePath(path string) bool {
	return strings.HasSuffix(path, ".testhtml")
}
