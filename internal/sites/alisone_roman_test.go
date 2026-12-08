package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/schema"
)

func TestAlisoneRomanIngredientsAndGroups(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["2 eggs","1 cup flour, sifted","1 tbsp sugar"]}
</script></head><body>
<p class="gh-article-excerpt">Decidedly  good</p>
<section class="gh-content">
<p>For the batter:</p>
<ul><li>2 eggs</li><li>1 cup flour , sifted</li></ul>
<p>Not a heading</p>
<p>For the topping:</p>
<ul><li>1 tbsp sugar</li><li>1 cup flour , sifted</li></ul>
</section></body></html>`)

	description := shard4Field(t, alisoneRomanScraper, "description", ctx)
	if description != "Decidedly  good" {
		t.Fatalf("description = %q", description)
	}

	ingredients := shard4Field(t, alisoneRomanScraper, "ingredients", ctx)
	wantIngredients := []string{"2 eggs", "1 cup flour, sifted", "1 tbsp sugar"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := shard4Field(t, alisoneRomanScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"2 eggs", "1 cup flour, sifted"}, Purpose: "For the batter:"},
		{Ingredients: []string{"1 tbsp sugar"}, Purpose: "For the topping:"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestAlisoneRomanCleanIngredient(t *testing.T) {
	got := alisoneRomanCleanIngredient("  1 cup   flour , sifted ! ")
	want := "1 cup flour, sifted!"
	if got != want {
		t.Fatalf("clean = %q, want %q", got, want)
	}
}

func shard4Context(t *testing.T, html string) *Context {
	t.Helper()
	htmlBytes := []byte(html)
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse dom: %v", err)
	}
	schemaData, err := schema.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return &Context{HTML: htmlBytes, URL: "https://example.com/recipe", DOM: doc, Schema: schemaData}
}

func shard4Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}
