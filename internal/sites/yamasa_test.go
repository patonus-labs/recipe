package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestYamasaAuthorHeaderAndFallback(t *testing.T) {
	ctx := testContext(t, `<html><body>
<table class="stats"><tr><th><span>Author</span></th><td><span> kachasan </span></td></tr></table>
</body></html>`)
	if got := shard4Field(t, yamasaScraper, "author", ctx); got != "kachasan" {
		t.Fatalf("author = %#v", got)
	}

	fallback := testContext(t, `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"x","author":{"@type":"Person","name":"YAMASA"}}
</script></head><body></body></html>`)
	if got := shard4Field(t, yamasaScraper, "author", fallback); got != "YAMASA" {
		t.Fatalf("author fallback = %#v", got)
	}
}

func TestYamasaIngredientsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"x",
 "recipeInstructions":[
   {"@type":"HowToStep","text":"PREPARATION"},
   {"@type":"HowToStep","text":"Chop the celery."},
   {"@type":"HowToStep","text":"Stir-fry."}
 ]}
</script></head><body>
<div class="ingredients">
  <div class="ingredient">as you like&nbsp;<a>Celery leaves</a></div>
  <div class="ingredient">1:1:1* <a>Sugar</a></div>
</div>
</body></html>`)

	ingredients := shard4Field(t, yamasaScraper, "ingredients", ctx)
	want := []string{"as you like Celery leaves", "1:1:1* Sugar"}
	if !reflect.DeepEqual(ingredients, want) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, want)
	}
	if got := shard4Field(t, yamasaScraper, "instructions", ctx); got != "Chop the celery.\nStir-fry." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestYamasaIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="ingredients">
  <div class="ingredient">1 cup flour</div>
  <div class="ingredient">2 eggs</div>
  <div class="group-head">Side</div>
  <div class="ingredient">1 onion</div>
</div>
</body></html>`)
	ctx.Ingredients = []string{"1 cup flour", "2 eggs", "1 onion"}

	groups := shard4Field(t, yamasaScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}},
		{Ingredients: []string{"1 onion"}, Purpose: "Side"},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
