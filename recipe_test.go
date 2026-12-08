package recipe

import (
	"errors"
	"strings"
	"testing"
)

func TestScrapeContract(t *testing.T) {
	t.Parallel()

	got, err := Scrape([]byte("<html></html>"), "https://example.com/recipe")
	if got != nil {
		t.Fatalf("Scrape returned %#v, want nil recipe", got)
	}
	if !errors.Is(err, ErrUnsupportedSite) {
		t.Fatalf("Scrape error = %v, want ErrUnsupportedSite", err)
	}
}

func TestScrapeReaderContract(t *testing.T) {
	t.Parallel()

	got, err := ScrapeReader(strings.NewReader("<html></html>"), "")
	if got != nil {
		t.Fatalf("ScrapeReader returned %#v, want nil recipe", got)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("ScrapeReader error = %v, want ErrNotFound", err)
	}
}

func TestSupportedHostsEmpty(t *testing.T) {
	t.Parallel()

	hosts := SupportedHosts()
	if hosts == nil {
		t.Fatal("SupportedHosts returned nil, want an empty slice")
	}
	if len(hosts) != 0 {
		t.Fatalf("SupportedHosts = %v, want empty", hosts)
	}
}

func TestDefaultOptions(t *testing.T) {
	t.Parallel()

	cfg := newConfig(nil)
	if !cfg.bestImage {
		t.Error("bestImage default = false, want true")
	}
	if !cfg.supportedOnly {
		t.Error("supportedOnly default = false, want true")
	}
	if cfg.simpleOpenGraph {
		t.Error("simpleOpenGraph default = true, want false")
	}
	if cfg.requireComplete {
		t.Error("requireComplete default = true, want false")
	}
}

func TestOptions(t *testing.T) {
	t.Parallel()

	cfg := newConfig([]Option{
		WithBestImage(false),
		WithSupportedOnly(false),
		WithSimpleOpenGraph(),
		WithRequireComplete(),
	})
	if cfg.bestImage {
		t.Error("bestImage = true, want false")
	}
	if cfg.supportedOnly {
		t.Error("supportedOnly = true, want false")
	}
	if !cfg.simpleOpenGraph {
		t.Error("simpleOpenGraph = false, want true")
	}
	if !cfg.requireComplete {
		t.Error("requireComplete = false, want true")
	}
}

func TestIncompleteError(t *testing.T) {
	t.Parallel()

	err := &IncompleteError{Missing: []Field{FieldIngredients, FieldInstructions}}
	if !errors.Is(err, ErrIncomplete) {
		t.Fatal("IncompleteError does not unwrap to ErrIncomplete")
	}
	if got := err.Error(); !strings.Contains(got, "ingredients") || !strings.Contains(got, "instructions") {
		t.Fatalf("Error() = %q, want both fields", got)
	}

	var nilErr *IncompleteError
	if got := nilErr.Error(); got != ErrIncomplete.Error() {
		t.Fatalf("nil Error() = %q, want %q", got, ErrIncomplete.Error())
	}
}

func TestRecipeZeroValue(t *testing.T) {
	t.Parallel()

	var r Recipe
	if r.PrepTime != 0 {
		t.Error("zero Recipe has non-zero PrepTime")
	}
	if r.RatingValue != nil || r.RatingCount != nil {
		t.Error("zero Recipe has non-nil rating pointers")
	}
	if r.IngredientGroups != nil {
		t.Error("zero Recipe has non-nil IngredientGroups")
	}
}

func TestRecipeFieldConstants(t *testing.T) {
	t.Parallel()

	fields := []Field{
		FieldTitle, FieldDescription, FieldAuthor, FieldSiteName, FieldLanguage,
		FieldCanonicalURL, FieldImage, FieldIngredients, FieldInstructions,
		FieldCategories, FieldCuisine, FieldYields, FieldPrepTime, FieldCookTime,
		FieldTotalTime, FieldRatings, FieldNutrients, FieldEquipment, FieldKeywords,
		FieldDiets, FieldCookingMethod, FieldNotes, FieldIngredientGroups,
	}
	seen := make(map[Field]bool, len(fields))
	for _, field := range fields {
		if field == "" {
			t.Fatal("empty Field constant")
		}
		if seen[field] {
			t.Fatalf("duplicate Field constant %q", field)
		}
		seen[field] = true
	}
}
