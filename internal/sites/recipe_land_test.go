package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestRecipeLandIngredientRowUsesNoneForMissingCells(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<table id="ingredient_list"><tbody>
		<tr><td><span class="amount">1</span><span class="measure">cup</span><span class="ingred">flour</span></td></tr>
		<tr><td><span class="amount">2</span><span class="ingred">eggs</span></td></tr>
	</tbody></table>
	</body></html>`)
	got := recipeLandIngredients(ctx)
	want := []string{"1 cup flour", "2 None eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestRecipeLandIngredientGroupsSplitAtHeaders(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<table id="ingredient_list"><tbody>
		<tr><th class="i-head">For the crust</th></tr>
		<tr><td><span class="amount">1</span><span class="measure">cup</span><span class="ingred">flour</span></td></tr>
		<tr><th class="i-head">For the filling</th></tr>
		<tr><td><span class="amount">2</span><span class="measure">cups</span><span class="ingred">berries</span></td></tr>
	</tbody></table>
	</body></html>`)
	value, handled, err := recipeLandIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "For the crust"},
		{Ingredients: []string{"2 cups berries"}, Purpose: "For the filling"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
