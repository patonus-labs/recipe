package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestBareFootContessaFields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Test",
	 "recipeIngredient":["1 cup flour","1 tbsp butter"],"recipeInstructions":[]}
	</script></head><body>
	<div class="mb-10"><p>For the dough</p><ul class="h29"><li>1 cup flour</li></ul></div>
	<div class="mb-10"><p>For the filling</p><ul class="h29"><li>1 tbsp butter</li></ul></div>
	<div class="bd4 mb-10 EntryPost__text a-bc-blue"><p>Mix.</p><p>Bake.</p></div>
	<div class="bd4 EntryPost__text a-bc-blue"><p>Ignored.</p></div>
	</body></html>`)

	if got := p5Shard4Field(t, bareFootContessaScraper, "author", ctx); got != "Ina Garten" {
		t.Fatalf("author = %v", got)
	}
	wantIngredients := []string{"1 cup flour", "1 tbsp butter"}
	ingredients := p5Shard4Field(t, bareFootContessaScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v", ingredients)
	}
	if got := p5Shard4Field(t, bareFootContessaScraper, "instructions", ctx); got != "Mix.\nBake." {
		t.Fatalf("instructions = %v", got)
	}
	ctx.Ingredients = wantIngredients
	groups := p5Shard4Field(t, bareFootContessaScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "For the dough"},
		{Ingredients: []string{"1 tbsp butter"}, Purpose: "For the filling"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
