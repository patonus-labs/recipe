package recipe

import (
	"errors"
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
