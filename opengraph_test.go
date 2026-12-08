package recipe

import (
	"errors"
	"testing"
)

func TestOpenGraphRequiresFlag(t *testing.T) {
	t.Parallel()
	html := `<html><head><meta property="og:title" content="OG"></head></html>`
	if _, err := Scrape([]byte(html), "", WithSupportedOnly(false)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

func TestOpenGraphPartial(t *testing.T) {
	t.Parallel()
	html := `<html><head><meta property="og:title" content="Title only"></head></html>`
	got, err := Scrape([]byte(html), "", WithSupportedOnly(false), WithSimpleOpenGraph())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Title only" || got.Description != "" || got.Image != "" {
		t.Fatalf("recipe = %#v", got)
	}
}

func TestSchemaBeatsOpenGraph(t *testing.T) {
	t.Parallel()
	html := `<html><head><meta property="og:title" content="From OG">
<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"From schema","recipeIngredient":["x"],"recipeInstructions":["y"]}</script>
</head></html>`
	got, err := Scrape([]byte(html), "", WithSupportedOnly(false), WithSimpleOpenGraph())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "From schema" {
		t.Fatalf("Title = %q", got.Title)
	}
}
