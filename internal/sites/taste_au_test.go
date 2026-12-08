package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTasteAUIngredientsAndGroups(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["1 cup flour","2 eggs"],"recipeInstructions":"Step 1 Preheat\nMix"}
</script></head><body>
<ul>
  <li class="section-heading"><h3>Filling</h3></li>
  <div class="ingredient-description" data-raw-ingredient="1 cup flour"></div>
  <div class="ingredient-description" data-raw-ingredient="2 eggs"></div>
</ul>
</body></html>`)

	ingredients := shard4Field(t, tasteAUScraper, "ingredients", ctx)
	wantIngredients := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := shard4Field(t, tasteAUScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{{Ingredients: wantIngredients, Purpose: "Filling"}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}

	instructions := shard4Field(t, tasteAUScraper, "instructions", ctx)
	if instructions != "Mix" {
		t.Fatalf("instructions = %q", instructions)
	}
}
