package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5OhSweetBasilIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="wprm-recipe-ingredient-group">
		<h4>Sauce</h4>
		<ul>
			<li class="wprm-recipe-ingredient">
				<span class="wprm-recipe-ingredient-amount">1</span>
				<span class="wprm-recipe-ingredient-unit">cup</span>
				<span class="wprm-recipe-ingredient-name">sugar</span>
				<span class="wprm-recipe-ingredient-notes">sifted</span>
			</li>
			<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-notes">no name</span></li>
		</ul>
	</div></body></html>`)

	ingredients := ohSweetBasilIngredients(ctx)
	wantIngredients := []string{"1 cup sugar sifted"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	ctx.Ingredients = ingredients
	value, handled, err := ohSweetBasilScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("groups: handled=%v err=%v", handled, err)
	}
	groups := value.([]grouping.Group)
	wantGroups := []grouping.Group{{Purpose: "Sauce", Ingredients: []string{"1 cup sugar sifted"}}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
