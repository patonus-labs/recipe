package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5AmbitiousKitchenIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><ul>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name"><strong>For the glaze:</strong></span></li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">1</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-name">sugar</span>
			<span class="wprm-recipe-ingredient-notes">sifted</span>
		</li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name"><strong>To serve:</strong></span></li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name">salt</span></li>
	</ul></body></html>`)

	ingredients := ambitiousKitchenIngredients(ctx)
	wantIngredients := []string{"1 cup sugar sifted", "salt"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := ambitiousKitchenIngredientGroups(ctx)
	wantGroups := []grouping.Group{
		{Purpose: "For the glaze:", Ingredients: []string{"1 cup sugar sifted"}},
		{Purpose: "To serve:", Ingredients: []string{"salt"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
