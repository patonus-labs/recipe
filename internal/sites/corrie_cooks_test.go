package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5CorrieCooksIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><ul>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name"><strong>For the cookies:</strong></span></li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">3</span>
			<span class="wprm-recipe-ingredient-unit">cups</span>
			<span class="wprm-recipe-ingredient-name">flour</span>
			<span class="wprm-recipe-ingredient-notes">sifted</span>
		</li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-notes">no name</span></li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name"><strong>For the glaze:</strong></span></li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">1</span>
			<span class="wprm-recipe-ingredient-name">cup sugar</span>
		</li>
	</ul></body></html>`)

	ingredients := corrieCooksIngredients(ctx)
	wantIngredients := []string{"3 cups flour sifted", "1 cup sugar"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := corrieCooksIngredientGroups(ctx)
	wantGroups := []grouping.Group{
		{Purpose: "For the cookies:", Ingredients: []string{"3 cups flour sifted"}},
		{Purpose: "For the glaze:", Ingredients: []string{"1 cup sugar"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
