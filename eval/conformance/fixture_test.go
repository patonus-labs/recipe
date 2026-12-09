//go:build conformance

package conformance

import (
	"fmt"
	"os"
	"testing"

	"github.com/patonus-labs/recipe"
	"github.com/patonus-labs/recipe/eval/internal/compare"
)

// TestFixtures is the ported upstream fixture suite. It is enabled only in
// conformance mode so that test-first work can land before the corresponding
// extraction logic. Phase PRs must show zero pending fixtures for their scope.
func TestFixtures(t *testing.T) {
	if os.Getenv("RECIPE_CONFORMANCE") != "1" {
		t.Skip("set RECIPE_CONFORMANCE=1 to run the fixture conformance suite")
	}
	cases, err := Load(Root())
	if err != nil {
		t.Fatal(err)
	}
	host := os.Getenv("RECIPE_CONFORMANCE_HOST")
	cases = Filter(cases, host)
	if len(cases) == 0 {
		t.Fatal("no conformance cases selected")
	}
	fixes := loadFixes(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) { runCase(t, c, fixes) })
	}
}

func TestSchemaOnly(t *testing.T) {
	if os.Getenv("RECIPE_CONFORMANCE_SCHEMA_ONLY") != "1" {
		t.Skip("set RECIPE_CONFORMANCE_SCHEMA_ONLY=1 to run schema-only sites")
	}
	cases, err := Load(Root())
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := SchemaOnlyHosts("../manifest/sites.json")
	if err != nil {
		t.Fatal(err)
	}
	cases = FilterHosts(cases, hosts)
	fixes := loadFixes(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			runCase(t, c, fixes)
		})
	}
}

func runCase(t *testing.T, c Case, fixes Fixes) {
	t.Helper()
	html, err := os.ReadFile(c.HTMLPath)
	if err != nil {
		t.Fatal(err)
	}
	got, err := recipe.Scrape(html, c.Host, recipe.WithSupportedOnly(false))
	if err != nil {
		t.Fatalf("Scrape: %v", err)
	}
	if got == nil {
		t.Fatal("Scrape returned nil recipe")
	}
	result := CheckWithFixes(c, got, fixes, compare.Options{FuzzyThreshold: 0.90, TimeTolerance: 1})
	if result.Error != "" {
		t.Fatalf("candidate error: %s", result.Error)
	}
	for _, field := range result.Fields {
		if !PassingStatus(field.Status) {
			t.Errorf("%s: %s (score %.3f): python=%v go=%v", field.Field, field.Status, field.Score, field.Python, field.Go)
		}
	}
}

func TestOneField(t *testing.T) {
	if os.Getenv("RECIPE_CONFORMANCE_ONE_FIELD") != "1" {
		t.Skip("set RECIPE_CONFORMANCE_ONE_FIELD=1 to run one-field sites")
	}
	cases, err := Load(Root())
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := OneFieldHosts("../manifest/sites.json")
	if err != nil {
		t.Fatal(err)
	}
	cases = FilterHosts(cases, hosts)
	fixes := loadFixes(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) { runCase(t, c, fixes) })
	}
}

func TestMultiField(t *testing.T) {
	if os.Getenv("RECIPE_CONFORMANCE_MULTI_FIELD") != "1" {
		t.Skip("set RECIPE_CONFORMANCE_MULTI_FIELD=1 to run 2-3 field sites")
	}
	cases, err := Load(Root())
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := MultiFieldHosts("../manifest/sites.json")
	if err != nil {
		t.Fatal(err)
	}
	cases = FilterHosts(cases, hosts)
	fixes := loadFixes(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) { runCase(t, c, fixes) })
	}
}

func TestFieldRange(t *testing.T) {
	value := os.Getenv("RECIPE_CONFORMANCE_FIELD_RANGE")
	if value == "" {
		t.Skip("set RECIPE_CONFORMANCE_FIELD_RANGE=min-max to run a field-count cohort")
	}
	var minFields, maxFields int
	if _, err := fmt.Sscanf(value, "%d-%d", &minFields, &maxFields); err != nil {
		t.Fatalf("parse RECIPE_CONFORMANCE_FIELD_RANGE %q: %v", value, err)
	}
	cases, err := Load(Root())
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := FieldRangeHosts("../manifest/sites.json", minFields, maxFields)
	if err != nil {
		t.Fatal(err)
	}
	cases = FilterHosts(cases, hosts)
	fixes := loadFixes(t)
	for _, c := range cases {
		c := c
		t.Run(c.ID, func(t *testing.T) { runCase(t, c, fixes) })
	}
}

func loadFixes(t *testing.T) Fixes {
	t.Helper()
	fixes, err := LoadFixes("../bugs")
	if err != nil {
		t.Fatal(err)
	}
	return fixes
}
