package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5MarieClaireIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="Article-recipeText"><ul class="Article-recipeItems"><li>ignored</li></ul></div>
		<div class="Article-recipeText">
			<p><strong>For the dough:</strong></p>
			<ul><li>1 cup <b>flour</b></li><li>2 eggs</li></ul>
		</div>
		<div class="Article-recipeText">
			<p><strong>For the glaze:</strong></p>
			<ul><li>1 cup sugar</li></ul>
		</div>
	</body></html>`)

	ingredients := marieClaireIngredients(ctx)
	wantIngredients := []string{"1 cup flour", "2 eggs", "1 cup sugar"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	ctx.Ingredients = ingredients
	value, handled, err := marieClaireScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("groups: handled=%v err=%v", handled, err)
	}
	groups := value.([]grouping.Group)
	wantGroups := []grouping.Group{
		{Purpose: "For the dough:", Ingredients: []string{"1 cup flour", "2 eggs"}},
		{Purpose: "For the glaze:", Ingredients: []string{"1 cup sugar"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
