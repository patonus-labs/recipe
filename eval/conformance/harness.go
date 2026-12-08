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

// SchemaOnlyHosts returns hosts whose upstream class implements no fields
// beyond host. The manifest path defaults to ../manifest/sites.json.
func SchemaOnlyHosts(manifestPath string) (map[string]bool, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Sites []struct {
			Hosts             []string `json:"hosts"`
			ImplementedFields []string `json:"implemented_fields"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, site := range manifest.Sites {
		schemaOnly := true
		for _, field := range site.ImplementedFields {
			if field != "host" {
				schemaOnly = false
				break
			}
		}
		if !schemaOnly {
			continue
		}
		for _, host := range site.Hosts {
			out[host] = true
		}
	}
	return out, nil
}

// FilterHosts returns cases on the given hosts.
func FilterHosts(cases []Case, hosts map[string]bool) []Case {
	if len(hosts) == 0 {
		return cases
	}
	var out []Case
	for _, c := range cases {
		if hosts[c.Host] {
			out = append(out, c)
		}
	}
	return out
}

// OneFieldHosts returns unported hosts whose upstream class implements exactly
// one field beyond host.
func OneFieldHosts(manifestPath string) (map[string]bool, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Sites []struct {
			Hosts             []string `json:"hosts"`
			Status            string   `json:"status"`
			ImplementedFields []string `json:"implemented_fields"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, site := range manifest.Sites {
		count := 0
		for _, field := range site.ImplementedFields {
			if field != "host" {
				count++
			}
		}
		if count != 1 {
			continue
		}
		for _, host := range site.Hosts {
			out[host] = true
		}
	}
	return out, nil
}

// MultiFieldHosts returns hosts whose upstream class implements two or three
// fields beyond host.
func MultiFieldHosts(manifestPath string) (map[string]bool, error) {
	return FieldRangeHosts(manifestPath, 2, 3)
}

// FieldRangeHosts returns hosts whose upstream class implements between min
// and max fields beyond host.
func FieldRangeHosts(manifestPath string, minFields, maxFields int) (map[string]bool, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Sites []struct {
			Hosts             []string `json:"hosts"`
			Status            string   `json:"status"`
			ImplementedFields []string `json:"implemented_fields"`
		} `json:"sites"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, site := range manifest.Sites {
		count := 0
		for _, field := range site.ImplementedFields {
			if field != "host" {
				count++
			}
		}
		if count < minFields || count > maxFields {
			continue
		}
		for _, host := range site.Hosts {
			out[host] = true
		}
	}
	return out, nil
}
