package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestJustAPinchIngredientsFromDataAttributes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul id="recipe-ingredients-list">
		<li class="lead">SAUCE</li>
		<li><strong data-ingrient-quantity>1 cup</strong><span data-ingredient-name>flour</span></li>
		<li><strong data-ingrient-quantity>2</strong><span data-ingredient-name>eggs</span></li>
	</ul>
	</body></html>`)
	got := justAPinchIngredients(ctx)
	want := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestJustAPinchIngredientGroupsUseLeadItems(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul id="recipe-ingredients-list">
		<li class="lead">SAUCE</li>
		<li><strong data-ingrient-quantity>1 cup</strong><span data-ingredient-name>flour</span></li>
		<li><strong data-ingrient-quantity>2</strong><span data-ingredient-name>eggs</span></li>
	</ul>
	</body></html>`)
	value, handled, err := justAPinchIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: "SAUCE"}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
