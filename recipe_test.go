package recipe

import (
	"errors"
	"slices"
	"sort"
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

func TestSupportedHosts(t *testing.T) {
	t.Parallel()

	hosts := SupportedHosts()
	if len(hosts) < 700 {
		t.Fatalf("SupportedHosts returned %d hosts, want the generated registry", len(hosts))
	}
	if !sort.StringsAreSorted(hosts) {
		t.Fatal("SupportedHosts is not sorted")
	}
	for _, want := range []string{"kwestiasmaku.com", "aniagotuje.pl", "kuchnialidla.pl", "zajadam.pl", "gotujmy.pl"} {
		found := slices.Contains(hosts, want)
		if !found {
			t.Fatalf("SupportedHosts does not contain %s", want)
		}
	}
	hosts[0] = "mutated.example"
	if again := SupportedHosts(); again[0] == "mutated.example" {
		t.Fatal("SupportedHosts did not return a copy")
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
	if cfg.maxInputBytes != defaultMaxInputBytes {
		t.Errorf("maxInputBytes default = %d, want %d", cfg.maxInputBytes, defaultMaxInputBytes)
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

func TestScrapeStructuredFields(t *testing.T) {
	t.Parallel()

	html := []byte(`<!doctype html><html><head>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
"recipeCategory":["Dessert","Baking"],
"recipeInstructions":[
 {"@type":"HowToSection","name":"Batter","itemListElement":[
   {"@type":"HowToStep","name":"Mix","text":"Stir the batter.","image":"https://example.com/mix.jpg"},
   {"@type":"HowToTip","text":"Tip: do not overmix."}
 ]},
 {"@type":"HowToStep","text":"Bake for 30 minutes."}
]}
</script></head><body></body></html>`)

	got, err := Scrape(html, "https://example.com/recipe", WithSupportedOnly(false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Cake" {
		t.Fatalf("title = %q", got.Title)
	}
	if len(got.Categories) != 2 || got.Categories[0] != "Dessert" || got.Categories[1] != "Baking" {
		t.Fatalf("categories = %#v", got.Categories)
	}
	if len(got.InstructionsStructured) != 3 {
		t.Fatalf("structured instructions = %#v", got.InstructionsStructured)
	}
	first := got.InstructionsStructured[0]
	if first.Section != "Batter" || first.Name != "Mix" || first.Text != "Stir the batter." || first.ImageURL != "https://example.com/mix.jpg" || first.Kind != InstructionKindStep {
		t.Fatalf("first instruction = %#v", first)
	}
	if got.InstructionsStructured[1].Kind != InstructionKindTip {
		t.Fatalf("tip kind = %q", got.InstructionsStructured[1].Kind)
	}
	// The flat upstream representation keeps section and step names as lines;
	// the structured view separates them.
	if len(got.Instructions) != 4 || got.Instructions[0] != "Batter" || got.Instructions[1] != "Mix" {
		t.Fatalf("flat instructions = %#v", got.Instructions)
	}
}

func TestSetSiteFieldCategoryList(t *testing.T) {
	t.Parallel()
	var got Recipe
	if !setSiteField(&got, "category", []string{"altijd-lekker", "diner", "kerst"}) {
		t.Fatal("category field was not handled")
	}
	if got.Category != "altijd-lekker, diner, kerst" {
		t.Fatalf("category = %q", got.Category)
	}
	if len(got.Categories) != 3 || got.Categories[0] != "altijd-lekker" {
		t.Fatalf("categories = %#v", got.Categories)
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

func TestSupportedHostsAllAcceptedByDefault(t *testing.T) {
	t.Parallel()
	html := []byte(simpleSchemaHTML)
	for _, host := range SupportedHosts() {
		if _, err := Scrape(html, "https://"+host+"/recipe"); err != nil {
			t.Errorf("%s: %v", host, err)
		}
	}
}
