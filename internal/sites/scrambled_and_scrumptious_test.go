package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5ScrambledAndScrumptiousFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="_33"><p>For the batter:</p><ul role="list"><li>1 cup flour</li></ul></div>
		<div class="_66"><ol role="list"><li>Mix well.</li><li>Bake.</li></ol></div>
	</body></html>`)

	ingredients := scrambledAndScrumptiousTexts(ctx, `div._33 ul[role="list"] li`)
	wantIngredients := []string{"1 cup flour"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	instructions := scrambledAndScrumptiousTexts(ctx, `div._66 ol[role="list"] li`)
	wantInstructions := []string{"Mix well.", "Bake."}
	if !reflect.DeepEqual(instructions, wantInstructions) {
		t.Fatalf("instructions = %#v, want %#v", instructions, wantInstructions)
	}

	ctx.Ingredients = ingredients
	value, handled, err := scrambledAndScrumptiousScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("groups: handled=%v err=%v", handled, err)
	}
	groups := value.([]grouping.Group)
	wantGroups := []grouping.Group{{Purpose: "For the batter:", Ingredients: []string{"1 cup flour"}}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
