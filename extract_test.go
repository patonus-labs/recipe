package recipe

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

const simpleSchemaHTML = `<html lang="en"><head><script type="application/ld+json">{
  "@context": "https://schema.org",
  "@type": "Recipe",
  "name": "Test Recipe",
  "author": {"@type": "Person", "name": "Tester"},
  "description": "A test recipe.",
  "recipeIngredient": ["1 slice of bread", "5g margarine"],
  "recipeInstructions": ["spread the margarine on the bread"],
  "recipeYield": "1 serving",
  "totalTime": "PT10M"
}</script></head></html>`

func TestScrapeSchema(t *testing.T) {
	t.Parallel()
	got, err := Scrape([]byte(simpleSchemaHTML), "", WithSupportedOnly(false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Test Recipe" {
		t.Fatalf("Title = %q", got.Title)
	}
	if got.Author != "Tester" {
		t.Fatalf("Author = %q", got.Author)
	}
	if len(got.Ingredients) != 2 {
		t.Fatalf("Ingredients = %v", got.Ingredients)
	}
	if len(got.Instructions) != 1 || got.Instructions[0] != "spread the margarine on the bread" {
		t.Fatalf("Instructions = %v", got.Instructions)
	}
	if got.TotalTime.String() != "10m0s" {
		t.Fatalf("TotalTime = %v", got.TotalTime)
	}
	for _, field := range []Field{FieldTitle, FieldAuthor, FieldIngredients, FieldInstructions, FieldYields, FieldTotalTime} {
		for _, missing := range got.Missing {
			if missing == field {
				t.Fatalf("Missing unexpectedly contains %s: %v", field, got.Missing)
			}
		}
	}
}

func TestScrapeNotFound(t *testing.T) {
	t.Parallel()
	got, err := Scrape([]byte(`<html></html>`), "", WithSupportedOnly(false))
	if got != nil {
		t.Fatalf("Recipe = %#v", got)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestScrapeOpenGraphFallback(t *testing.T) {
	t.Parallel()
	html := `<html><head>
<meta property="og:title" content="OG Recipe">
<meta property="og:description" content="OG description">
<meta property="og:image" content="https://example.org/image.png">
</head></html>`
	got, err := Scrape([]byte(html), "", WithSupportedOnly(false), WithSimpleOpenGraph())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "OG Recipe" || got.Description != "OG description" || got.Image != "https://example.org/image.png" {
		t.Fatalf("recipe = %#v", got)
	}
}

func TestScrapeRequireComplete(t *testing.T) {
	t.Parallel()
	html := `<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Empty"}</script></head></html>`
	got, err := Scrape([]byte(html), "", WithSupportedOnly(false), WithRequireComplete())
	if !errors.Is(err, ErrIncomplete) {
		t.Fatalf("error = %v, want ErrIncomplete", err)
	}
	if got == nil {
		t.Fatal("partial recipe is nil")
	}
	var incomplete *IncompleteError
	if !errors.As(err, &incomplete) {
		t.Fatalf("error = %T, want *IncompleteError", err)
	}
	for _, field := range []Field{FieldIngredients, FieldInstructions} {
		if !slices.Contains(incomplete.Missing, field) {
			t.Fatalf("IncompleteError.Missing = %v, want %s", incomplete.Missing, field)
		}
	}
}

func TestScrapeInvalidURL(t *testing.T) {
	t.Parallel()
	_, err := Scrape([]byte("<html></html>"), "://bad", WithSupportedOnly(false))
	if !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("error = %v, want ErrInvalidURL", err)
	}
}

func TestScrapeUnsupportedSite(t *testing.T) {
	t.Parallel()
	_, err := Scrape([]byte("<html></html>"), "https://example.com/recipe")
	if !errors.Is(err, ErrUnsupportedSite) {
		t.Fatalf("error = %v, want ErrUnsupportedSite", err)
	}
}

func TestScrapeRatingsWithoutCount(t *testing.T) {
	t.Parallel()
	html := `<html><head><script type="application/ld+json">{
  "@context": "https://schema.org",
  "@type": "Recipe",
  "name": "Rated Recipe",
  "recipeIngredient": ["1 thing"],
  "recipeInstructions": ["do it"],
  "aggregateRating": {"@type": "AggregateRating", "ratingValue": "5"}
}</script></head></html>`
	got, err := Scrape([]byte(html), "")
	if err != nil {
		t.Fatal(err)
	}
	if got.RatingValue == nil || *got.RatingValue != 5 {
		t.Fatalf("RatingValue = %v", got.RatingValue)
	}
	for _, field := range got.Missing {
		if field == FieldRatings {
			t.Fatalf("Missing unexpectedly contains ratings: %v", got.Missing)
		}
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestScrapeReaderPreservesReadErrors(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("connection reset")
	_, err := ScrapeReader(failingReader{err: sentinel}, "")
	if err == nil {
		t.Fatal("ScrapeReader returned nil error")
	}
	if errors.Is(err, ErrNotFound) {
		t.Fatalf("read error matched ErrNotFound: %v", err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("read error lost cause: %v", err)
	}
}

func TestScrapeReaderNilReader(t *testing.T) {
	t.Parallel()
	if _, err := ScrapeReader(nil, ""); err == nil {
		t.Fatal("ScrapeReader(nil) returned nil error")
	}
}

func TestNilOptionIsIgnored(t *testing.T) {
	t.Parallel()
	if _, err := Scrape(nil, "", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestScrapeRejectsUnsupportedURLSchemes(t *testing.T) {
	t.Parallel()
	for _, sourceURL := range []string{
		"javascript://example.com/recipe",
		"ftp://example.com/recipe",
		"file://example.com/recipe",
		"data://example.com/recipe",
	} {
		if _, err := Scrape([]byte("<html></html>"), sourceURL, WithSupportedOnly(false)); !errors.Is(err, ErrInvalidURL) {
			t.Fatalf("Scrape(%q) error = %v, want ErrInvalidURL", sourceURL, err)
		}
	}
}

func TestScrapeSanitizesActiveURLFields(t *testing.T) {
	t.Parallel()
	html := `<html><head>
<meta property="og:title" content="Title">
<meta property="og:image" content="javascript:alert(1)">
<link rel="canonical" href="javascript:alert(2)">
</head></html>`
	got, err := Scrape([]byte(html), "", WithSupportedOnly(false), WithSimpleOpenGraph())
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != "" {
		t.Fatalf("Image = %q, want empty", got.Image)
	}
	if got.CanonicalURL != "" {
		t.Fatalf("CanonicalURL = %q, want empty", got.CanonicalURL)
	}
}

func TestScrapeInputLimit(t *testing.T) {
	t.Parallel()
	html := []byte(strings.Repeat("x", 11))
	if _, err := Scrape(html, "", WithSupportedOnly(false), WithMaxInputBytes(10)); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("error = %v, want ErrInputTooLarge", err)
	}
	if _, err := Scrape(html, "", WithSupportedOnly(false), WithMaxInputBytes(11)); errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("error = %v, did not want ErrInputTooLarge", err)
	}
}

func TestSupportedSchemaOnlyHostUsesGenericExtraction(t *testing.T) {
	t.Parallel()
	got, err := Scrape([]byte(simpleSchemaHTML), "https://allrecipes.com/recipe/1")
	if err != nil {
		t.Fatalf("Scrape: %v", err)
	}
	if got.Title != "Test Recipe" {
		t.Fatalf("Title = %q", got.Title)
	}
}

func TestScrapeReaderInputLimit(t *testing.T) {
	t.Parallel()
	got, err := ScrapeReader(strings.NewReader(strings.Repeat("x", 11)), "", WithSupportedOnly(false), WithMaxInputBytes(10))
	if got != nil {
		t.Fatalf("Recipe = %#v, want nil", got)
	}
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("error = %v, want ErrInputTooLarge", err)
	}
}

func TestScrapeMalformedUTF8MicrodataDoesNotPanic(t *testing.T) {
	t.Parallel()
	html := []byte("<div itemscope itemtype=\"Recipe\"><b itemprop=\"\xa4sChemA.org0\">x</b></div>")
	if _, err := Scrape(html, "", WithSupportedOnly(false)); err != nil && !errors.Is(err, ErrNotFound) {
		t.Fatalf("Scrape: %v", err)
	}
}
