package sites

import (
	"reflect"
	"testing"
)

func expectP7Shard7Field(t *testing.T, scraper *Scraper, ctx *Context, name string, want any) {
	t.Helper()
	field, ok := scraper.Fields[name]
	if !ok {
		t.Fatalf("missing field %q", name)
	}
	got, handled, err := field(ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", name, handled, err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}

func TestAlbertCzInstructionsFiltersNumberedSteps(t *testing.T) {
	cases := map[string]string{
		"1.\n2.\nServe warm.": "Serve warm.",
		"٣.\nKeep this line":  "Keep this line",
		"Step 1.\nStep 2.\n":  "Step 1.\nStep 2.\n",
		"1. Chop onions":      "1. Chop onions",
	}
	for input, want := range cases {
		if got := albertCzInstructions(input); got != want {
			t.Errorf("albertCzInstructions(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAlbertCzMetaDescriptionWins(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="description" content="Meta description"/>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Soup","description":"Schema description","recipeCategory":"","recipeIngredient":["1 carrot"],"recipeInstructions":[]}</script>
	</head><body></body></html>`)
	expectP7Shard7Field(t, albertCzScraper, ctx, "description", "Meta description")
	value, handled, err := albertCzScraper.Fields["category"](ctx)
	if err != nil || handled || value != nil {
		t.Fatalf("category = %#v handled=%v err=%v, want absent", value, handled, err)
	}
	expectP7Shard7Field(t, albertCzScraper, ctx, "author", "Albert")
	expectP7Shard7Field(t, albertCzScraper, ctx, "site_name", "Albert")
}

func TestAlbertCzInstructionsFieldUsesSchema(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Soup","recipeIngredient":["1 carrot"],"recipeInstructions":["1.","Add carrot."]}</script>
	</head><body></body></html>`)
	expectP7Shard7Field(t, albertCzScraper, ctx, "instructions", "Add carrot.")
}
